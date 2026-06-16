# Crush Client-Server 通信架构设计

## 一、设计目标

- **零配置**：本地启动无需指定端口，自动绑定到平台原生 IPC 机制
- **传输透明**：上层所有通信走标准 HTTP/1.1 + HTTP/2（h2c），传输介质可插拔替换
- **安全隔离**：本地通信天然受文件系统权限/ACL 保护，API key 等敏感数据不暴露给同机其他用户
- **远程可选**：同一套代码同时支持 Unix socket、Windows named pipe、TCP 三种传输

---

## 二、核心思路

```
┌──────────────────────┐          ┌──────────────────────┐
│       Client         │          │       Server         │
│                      │          │                      │
│   http.Client        │  HTTP    │   http.Server        │
│   ├─ Transport       │ over     │   ├─ ServeMux        │
│   │  └─ DialContext ─┼─────────►│   └─ Handler         │
│   └─ Do(req)         │          │                      │
└──────────────────────┘          └──────────────────────┘
                    ▲
                    │
            ┌───────┴───────┐
            │ Custom Dialer │
            ├───────────────┤
            │ unix socket   │
            │ named pipe    │
            │ tcp           │
            └───────────────┘
```

**一切走 HTTP，只替换传输层**。没有 gRPC，没有自定义 RPC 协议，就是 `net/http`。区别仅在于 HTTP 报文跑在什么介质上。

---

## 三、地址格式

统一使用 `scheme://address` 格式，由 `ParseHostURL` 解析：

| 示例 | scheme | address | 平台 |
|------|--------|---------|------|
| `unix:///tmp/crush-1000.sock` | `unix` | `/tmp/crush-1000.sock` | Linux/macOS |
| `npipe:////./pipe/crush-1000` | `npipe` | `//./pipe/crush-1000` | Windows |
| `tcp://127.0.0.1:8080` | `tcp` | `127.0.0.1:8080` | 全平台 |

### ParseHostURL 实现

```go
func ParseHostURL(host string) (*url.URL, error) {
    proto, addr, _ := strings.Cut(host, "://")
    // 对 tcp 类型进一步解析 host 和 path
    return &url.URL{Scheme: proto, Host: addr}, nil
}
```

默认地址生成：

```go
func DefaultHost() string {
    // Linux/macOS:  unix:///run/user/1000/crush-1000.sock
    // Windows:      npipe:////./pipe/crush-1000.sock
}
```

---

## 四、Server 端实现

### 4.1 监听器创建

利用 Go 的 `//go:build` 构建标签实现平台分离：

**Linux/macOS** (`net_other.go`, `//go:build !windows`)：

```go
func listen(network, address string) (net.Listener, bool, error) {
    if network == "unix" && address != "" {
        // 僵尸 socket 检测：200ms 快速拨号探测
        conn, err := net.DialTimeout("unix", address, 200ms)
        if err == nil {
            conn.Close()  // 有进程在监听，走正常的"地址已被占用"
        } else if isStaleSocketErr(err) {
            os.Remove(address)  // 僵尸文件，清理后重新绑定
            removedStale = true
        }
    }
    return net.Listen(network, address)
}
```

**Windows** (`net_windows.go`, `//go:build windows`)：

```go
func listen(network, address string) (net.Listener, bool, error) {
    if network == "npipe" {
        cfg := &winio.PipeConfig{
            MessageMode:      true,
            InputBufferSize:  65536,
            OutputBufferSize: 65536,
        }
        return winio.ListenPipe(address, cfg)
    }
    return net.Listen(network, address)
}
```

### 4.2 HTTP Server 创建

```go
func NewServer(cfg *config.ConfigStore, network, address string) *Server {
    s.backend = backend.New(...)
    s.installHandler()
    if network == "tcp" {
        s.h.Addr = address  // TCP 模式设置监听地址
    }
    return s
}

func (s *Server) installHandler() {
    mux := http.NewServeMux()
    // 纯标准 HTTP 路由
    mux.HandleFunc("GET /v1/health",   c.handleGetHealth)
    mux.HandleFunc("POST /v1/agent",   c.handlePostWorkspaceAgent)
    mux.HandleFunc("GET /v1/sessions", c.handleGetWorkspaceSessions)
    // ... 全部 59 个端点

    s.h = &http.Server{
        Protocols: &p,  // HTTP/1.1 + h2c
        Handler:   mux,
    }
}
```

注意：TCP 时需要设置 `s.h.Addr`，Unix socket/named pipe 时留空（由 listener 控制地址）。

---

## 五、Client 端实现

### 5.1 自定义 Dialer

核心就是替换 `http.Transport` 的 `DialContext`：

```go
func NewClient(path, network, address string) (*Client, error) {
    tr := http.DefaultTransport.(*http.Transport).Clone()
    tr.Protocols = p  // HTTP/1.1 + h2c
    tr.DialContext = c.dialer
    // 本地 IPC 禁用压缩（无意义）
    if network == "npipe" || network == "unix" {
        tr.DisableCompression = true
    }
    c.h = &http.Client{Transport: tr}
    return c, nil
}
```

### 5.2 dialer 的多态实现

```go
func (c *Client) dialer(ctx context.Context, _, _ string) (net.Conn, error) {
    d := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
    switch c.network {
    case "npipe":
        return dialPipeContext(ctx, c.addr)  // → winio.DialPipeContext()
    case "unix":
        return d.DialContext(ctx, "unix", c.addr)  // → 标准库
    default:
        return d.DialContext(ctx, c.network, c.addr)  // tcp → 标准库
    }
}
```

`dialPipeContext` 同样用 `//go:build windows` 分离：

```go
// dial_windows.go
func dialPipeContext(ctx context.Context, address string) (net.Conn, error) {
    return winio.DialPipeContext(ctx, address)
}

// dial_other.go (!windows)
func dialPipeContext(ctx context.Context, address string) (net.Conn, error) {
    return nil, syscall.EAFNOSUPPORT
}
```

### 5.3 发起请求

一旦 Transport 就绪，后续所有请求就是标准 HTTP 调用：

```go
func (c *Client) sendReq(ctx context.Context, method, path string, ...) (*http.Response, error) {
    url := url.URL{Path: path.Join("/v1", path)}.String()
    req, _ := http.NewRequestWithContext(ctx, method, url, body)
    return c.h.Do(req)
}
```

上层完全不需要知道底层走的是 Unix socket 还是 named pipe 还是 TCP。

---

## 六、SSE（Server-Sent Events）实现

实时事件推送使用标准 SSE 协议（`Content-Type: text/event-stream`）：

**Server 端**：

```go
func (c *controllerV1) handleGetWorkspaceEvents(w http.ResponseWriter, r *http.Request) {
    flusher := http.NewResponseController(w)
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.WriteHeader(http.StatusOK)
    flusher.Flush()

    for {
        select {
        case <-r.Context().Done():
            return
        case ev, ok := <-events:
            fmt.Fprintf(w, "data: %s\n\n", jsonBytes)
            flusher.Flush()
        }
    }
}
```

**Client 端**：标准 `http.Client` 的 `Do(req)` 拿到 `resp.Body`，逐行读取 `data:` 行即可。关闭连接即取消订阅。

---

## 七、Client/Server 模式激活流程

```
用户执行 crush
      │
      ▼
 setupWorkspace()
      │
      ├─ useClientServer() == false → setupLocalWorkspace()
      │     └─ 进程内直接创建 app.App，不走网络
      │
      └─ useClientServer() == true  → setupClientServerWorkspace()
            │
            ├─ connectToServer(hostURL)
            │     ├─ ensureServer(hostURL)
            │     │     ├─ unix/npipe: 检测 socket 是否存在
            │     │     │     ├─ 不存在 → 自动 spawn & wait 就绪
            │     │     │     └─ 存在   → 检查版本，必要时重启
            │     │     └─ tcp: 不自动管理（需手动起 server）
            │     └─ client.NewClient() + c.CreateWorkspace()
            │
            └─ workspace.NewClientWorkspace(c, ws)
                  └─ 所有后续操作转 REST 调用
```

`useClientServer()` 通过环境变量控制：

```go
func useClientServer() bool {
    v, _ := strconv.ParseBool(os.Getenv("CRUSH_CLIENT_SERVER"))
    return v
}
```

---

## 八、外部依赖

| 依赖 | 用途 | 平台 |
|------|------|------|
| `net/http` | HTTP Server + Client | 全平台 |
| `net` | TCP/Unix socket dialer & listener | 全平台 |
| **`github.com/Microsoft/go-winio`** | Windows named pipe 的 dial & listen | Windows only |

仅 **一个** 外部依赖，其余全是 Go 标准库。

---

## 九、复刻清单

如果需要在自己的项目中实现相同架构，需要做：

1. **地址抽象**：实现 `ParseHostURL(scheme://address)` 解析函数 + `DefaultHost()` 平台默认值
2. **平台分离的 listener**：用 `//go:build` 为 `unix`/`npipe`/`tcp` 分别实现 `listen(network, addr)`
3. **自定义 DialContext**：clone `http.DefaultTransport`，把 `DialContext` 替换为按 network 分发的 dialer
4. **Windows named pipe**：引入 `go-winio`，在 `_windows.go` 中用 `ListenPipe`/`DialPipeContext`
5. **Server 创建**：`http.ServeMux` 注册路由 → `http.Server{Handler: mux}` → `Serve(ln)`，TCP 时额外设置 `Addr`
6. **Client SDK**：封装 `http.Client`，暴露形如 `GetWorkspaces()`/`SendMessage()` 的领域方法
7. **SSE**：Server 端 `text/event-stream` + `Flusher.Flush()`，Client 端逐行读 `resp.Body`
