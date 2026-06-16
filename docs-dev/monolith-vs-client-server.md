# Crush 架构设计：单体与 Client/Server 的双模式

## 一、一句话总结

**默认 `crush` 是单体进程，所有逻辑直接在内存中调用，不走任何网络。Client/Server 模式是一层可选的 HTTP 外壳，通过 `CRUSH_CLIENT_SERVER=1` 激活，本质上是把同一个 `app.App` 引擎包装成 REST 服务供远程访问。**

---

## 二、两种模式对比

```
┌─────────────────────────────────────────────────────────┐
│                    默认模式（单体）                        │
│                                                         │
│    ┌──────┐      接口调用        ┌────────────────┐     │
│    │ TUI  │ ─── Workspace ───► │   app.App      │     │
│    └──────┘      直接转发        │   (核心引擎)     │     │
│                                └────────────────┘     │
│                                                         │
│   进程数：1          通信方式：函数调用                    │
│   client.Client：不使用    http.Server：不创建            │
└─────────────────────────────────────────────────────────┘


┌─────────────────────────────────────────────────────────┐
│                Client/Server 模式                        │
│                                                         │
│  ┌──────┐          HTTP           ┌──────────────────┐  │
│  │ TUI  │── ClientWorkspace ──►  │  http.Server     │  │
│  └──────┘    client.Client        │  ├─ GET/POST...  │  │
│                                    │  └─ Backend     │  │
│                                    │     └─ app.App  │  │
│                                    └──────────────────┘  │
│                                                         │
│   进程数：2          通信方式：HTTP over Unix socket/TCP   │
│   client.Client：使用    http.Server：使用                │
└─────────────────────────────────────────────────────────┘
```

关键点：**两个模式下，核心引擎都是 `app.App`**，它的代码完全相同。

---

## 三、核心引擎：app.App

`internal/app/app.go` 是 Crush 真正的"大脑"，包括：

```go
type App struct {
    Sessions         session.Service      // SQLite 会话 CRUD
    Messages         message.Service      // 消息存储
    History          history.Service      // 文件操作历史
    Permissions      permission.Service   // 权限决策
    FileTracker      filetracker.Service  // 文件读取追踪
    AgentCoordinator agent.Coordinator   // Agent 调度器
    LSPManager       *lsp.Manager        // LSP 生命周期管理
    Skills           *skills.Manager     // Agent Skills 发现
    events           *pubsub.Broker      // 事件总线
    // ...
}
```

这个 `App` 在两种模式下**完全相同**——同样的 SQLite 操作、同样的 LLM 调用、同样的 LSP 启动逻辑。

---

## 四、默认模式：单体

### 4.1 启动流程

```go
// root.go setupLocalWorkspace()
func setupLocalWorkspace(cmd *cobra.Command) (workspace.Workspace, func(), error) {
    // 1. 加载配置
    store, _ := config.Init(cwd, dataDir, debug)

    // 2. 创建数据目录、注册项目
    os.MkdirAll(dataDir, 0o700)
    projects.Register(cwd, dataDir)

    // 3. 打开数据库
    conn, _ := db.Connect(ctx, dataDir)

    // 4. 扫描 Skills
    skillsMgr := skills.DiscoverFromConfig(...)

    // 5. 创建核心引擎 —— 唯一实例
    appInstance, _ := app.New(ctx, conn, store, skillsMgr)

    // 6. 包装为 Workspace 接口
    ws := workspace.NewAppWorkspace(appInstance, store)
    return ws, func() { appInstance.Shutdown() }, nil
}
```

### 4.2 运行时调用路径

```
用户输入 prompt → 回车
  │
  ├─ TUI Update() → com.Workspace.AgentRun(ctx, sessionID, prompt)
  │
  ├─ AppWorkspace.AgentRun()
  │     └─ w.app.AgentCoordinator.SendMessage(...)   ← 直接函数调用
  │           │
  │           ├─ 调用 LLM API
  │           ├─ 执行工具 (bash, edit, view...)
  │           ├─ 保存消息到 SQLite
  │           └─ pubsub.Publish(msg)                   ← 进程内事件
  │
  ├─ AppWorkspace.Subscribe() 收到事件
  │     └─ w.app.Subscribe(program)
  │           └─ events.Subscribe() → for msg := range ch {
  │                 program.Send(msg)                   ← 投递到 TUI
  │              }
  │
  └─ TUI Update(msg) 收到消息 → 界面刷新
```

全程没有任何 `client.Client`、`http.Server`、JSON 序列化。一切在同一个 goroutine 树上完成。

---

## 五、Client/Server 模式：HTTP 外壳

当 `CRUSH_CLIENT_SERVER=1` 时，架构变为两层。

### 5.1 Server 端

Server 端在 `app.App` 外面套了两层：

```
http.ServeMux (59个 REST 端点)
    │
    ▼
controllerV1                       ← 协议层：解析 HTTP、JSON 编解码
    │
    ▼
backend.Backend                    ← 业务层：多 workspace 管理、多 client 协调
    │
    ▼
app.App                            ← 核心引擎（和单体模式相同）
```

- **`controllerV1`**（`internal/server/proto.go`）：纯 HTTP 适配，把 JSON 请求转为 Go 参数，调用 Backend，把结果 JSON 编码返回
- **`backend.Backend`**（`internal/backend/backend.go`）：管理多个 `app.App` 实例（一个 workspace 一个），处理多客户端 SSE 订阅、权限竞争等

Server 启动：

```bash
crush server --host tcp://0.0.0.0:8080    # 手动启动独立进程
# 或
CRUSH_CLIENT_SERVER=1 crush               # 自动拉起 server
```

### 5.2 Client 端

```go
// root.go setupClientServerWorkspace()
func setupClientServerWorkspace(cmd *cobra.Command) (workspace.Workspace, func(), error) {
    // 1. 连接 server（自动拉起或已有）
    c, protoWs, cleanup, _ := connectToServer(cmd)

    // 2. 包装为 Workspace 接口
    clientWs := workspace.NewClientWorkspace(c, *protoWs)

    // 3. 初始化 agent
    clientWs.InitCoderAgent(ctx)

    return clientWs, cleanup, nil
}
```

### 5.3 运行时调用路径

```
用户输入 prompt → 回车
  │
  ├─ TUI Update() → com.Workspace.AgentRun(ctx, sessionID, prompt)
  │
  ├─ ClientWorkspace.AgentRun()
  │     └─ w.client.SendMessage(ctx, wsID, sessionID, "", prompt)
  │           └─ POST /v1/workspaces/{id}/agent    ← HTTP 请求
  │                 │
  │                 ▼  在 Server 进程:
  │           controllerV1.handlePostWorkspaceAgent
  │                 └─ backend.SendMessage(wsID, msg)
  │                       └─ app.AgentCoordinator.SendMessage(...)
  │                             ├─ 调用 LLM API
  │                             ├─ 执行工具
  │                             ├─ 保存消息
  │                             └─ pubsub.Publish(msg)
  │                                   │
  │                                   ▼  SSE 推送到 Client:
  ├─ ClientWorkspace.Subscribe()
  │     └─ client.SubscribeEvents(ctx, wsID)   ← GET /events (SSE)
  │           └─ 解析 "data: {...}" → pubsub.Payload
  │                 └─ translateEvent → tea.Msg
  │                       └─ program.Send(msg)
  │
  └─ TUI Update(msg) 收到消息 → 界面刷新
```

---

## 六、各层职责对照

| 层 | 单体模式 | Client/Server 模式 | 职责 |
|----|---------|-------------------|------|
| TUI | 相同 | 相同 | Bubble Tea，只知道 `Workspace` 接口 |
| Common | `DefaultCommon(ws)` | 相同 | 包装 Workspace + Theme |
| Workspace 接口 | 相同 | 相同 | 约 50 个方法的前端契约 |
| 实现 | `AppWorkspace` | `ClientWorkspace` | 转发到 `app.App` 或 `client.Client` |
| HTTP SDK | **不使用** | `client.Client` | 71 个方法映射 59 个 REST 端点 |
| HTTP 传输 | **不使用** | Unix socket / named pipe / TCP | 自定义 DialContext |
| HTTP Server | **不使用** | `http.ServeMux` + `controllerV1` | REST + SSE 端点 |
| 业务编排 | **不使用** | `backend.Backend` | 多 workspace、多 client、事件代理 |
| 核心引擎 | `app.App` | `app.App`（完全相同的代码） | Agent、Session、LSP、MCP、DB |

---

## 七、设计意图

```
app.App          核心引擎 —— 无论哪种模式都在用它
    │
    ├── 默认模式：TUI 直接抱着它用（函数调用）
    │
    └── C/S 模式：给它外面套了三层
          backend.Backend          ← 多租户管理
          server.controllerV1      ← HTTP 适配
          client.Client            ← HTTP 客户端 SDK
```

Client/Server 不是"另一种架构"，而是在单体基础上**不做任何改动**，只是把 `app.App` 的调用从"函数调用"替换为"HTTP 调用"。这得益于：

1. **`Workspace` 接口**隔离了前端和实现
2. **`backend.Backend`** 只在 server 侧多套了一层多 workspace 管理
3. **`client.Client`** 是标准的 HTTP SDK，可被 TUI、CLI、第三方复用
