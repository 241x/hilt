# Crush TUI + Client + Server 三层架构设计

## 一、架构全景图

```
┌─────────────────────────────────────────────────────────────────┐
│                         TUI (Bubble Tea)                        │
│                                                                 │
│  UI Model ──► Common ──► workspace.Workspace (接口)              │
│    │                          │                                 │
│    │ tea.Msg ◄── Subscribe ◄──┤                                 │
│    │ (事件驱动)                 │ (方法调用)                       │
└────┼─────────────────────────┼─────────────────────────────────┘
     │                         │
     │    ┌────────────────────┴────────────────────┐
     │    │          两种实现，一行 if 切换              │
     │    ├────────────────────┬────────────────────┤
     │    │   AppWorkspace     │  ClientWorkspace   │
     │    │   (本地模式)         │  (C/S 模式)         │
     │    ├────────────────────┼────────────────────┤
     │    │ 直接持有 app.App    │  持有 client.Client │
     │    │ 进程内调用           │  HTTP over socket  │
     │    │                   │  SSE 流解析         │
     │    │                   │  proto ↔ domain 转换│
     │    └────────┬──────────┴─────────┬──────────┘
     │             │                    │
     │    ┌────────▼────────┐  ┌────────▼──────────┐
     │    │    app.App      │  │  client.Client    │
     │    │  (Agent调度器、   │  │  (HTTP SDK)       │
     │    │   DB、PubSub、    │  │  GET/POST /v1/...│
     │    │   LSP、MCP...)   │  │  JSON ↔ Go struct │
     │    └─────────────────┘  └────────┬──────────┘
     │                                   │
     │                          ┌────────▼──────────┐
     │                          │   HTTP Server     │
     │                          │  (http.ServeMux   │
     │                          │   59个REST端点)    │
     │                          └───────────────────┘
```

---

## 二、核心抽象：Workspace 接口

整个系统的关键是一张接口表 `workspace.Workspace`（`internal/workspace/workspace.go`），约 50 个方法，覆盖了前端需要的所有操作：

```go
type Workspace interface {
    // 会话
    CreateSession(ctx, title) (Session, error)
    ListSessions(ctx) ([]Session, error)
    DeleteSession(ctx, sessionID) error
    ...

    // Agent
    AgentRun(ctx, sessionID, prompt, attachments...) error
    AgentCancel(sessionID)
    AgentIsBusy() bool
    ...

    // 配置
    Config() *config.Config
    UpdatePreferredModel(...)
    ...

    // 权限
    PermissionGrant(req) bool
    PermissionSkipRequests() bool
    ...

    // LSP / MCP / 文件追踪 / Skills / 项目初始化 ...

    // 事件订阅
    Subscribe(program *tea.Program)
    Shutdown()
}
```

TUI **只依赖这个接口**，不 import `internal/client` 也不 import `internal/app`。

---

## 三、TUI 如何拿到 Workspace

在 `internal/cmd/root.go:107-137`，启动流程只有几行：

```go
// 1. 创建 workspace（内部根据 CRUSH_CLIENT_SERVER 决定实现）
ws, cleanup, err := setupWorkspaceWithProgressBar(cmd)

// 2. 包装为 Common（Theme + Workspace 的组合）
com := common.DefaultCommon(ws)

// 3. 注入给 TUI Model
model := ui.New(com, sessionID, continueLast)

// 4. 启动 Bubble Tea
program := tea.NewProgram(model, ...)
go ws.Subscribe(program)   // 启动事件流
program.Run()
```

### 3.1 Common 结构体

`internal/ui/common/common.go`：

```go
type Common struct {
    Workspace workspace.Workspace
    Styles    *styles.Styles
}
```

所有 UI 组件（Chat、Sidebar、Dialog 等）都通过 `com *common.Common` 拿到 `Workspace`，从而调用 `com.Workspace.AgentRun()`、`com.Workspace.ListSessions()` 等方法。

### 3.2 两种模式的切换

`setupWorkspace()`（`root.go:240`）通过一行 `if` 决定走哪条路径：

```go
func setupWorkspace(cmd *cobra.Command) (workspace.Workspace, func(), error) {
    if useClientServer() {        // → CRUSH_CLIENT_SERVER=1
        return setupClientServerWorkspace(cmd)
    }
    return setupLocalWorkspace(cmd)
}
```

| 模式 | 返回 | 实现 |
|------|------|------|
| 本地（默认） | `AppWorkspace` | 包裹进程内的 `app.App` |
| Client/Server | `ClientWorkspace` | 包裹远程 `client.Client` SDK |

TUI 完全不知道也不关心返回的是哪种实现。

---

## 四、本地模式：AppWorkspace

`internal/workspace/app_workspace.go`：

```go
type AppWorkspace struct {
    app   *app.App
    store *config.ConfigStore
}

func (w *AppWorkspace) CreateSession(ctx context.Context, title string) (session.Session, error) {
    return w.app.Sessions.Create(ctx, title)  // 直接调用 app.App
}
```

特征：

- **零网络开销**：所有方法都是直接函数调用
- **Subscribe**：直接 `w.app.Subscribe(program)`，走进程内 pub/sub
- **Shutdown**：直接 `w.app.Shutdown()`

本地模式下没有 `client.Client`、没有 HTTP、没有序列化——`app.App` 本身就是 agent 运行时。

---

## 五、Client/Server 模式：ClientWorkspace

`internal/workspace/client_workspace.go`：

```go
type ClientWorkspace struct {
    client *client.Client      // HTTP SDK
    ws     proto.Workspace     // 缓存的 workspace 快照
    skills *skills.Manager     // 本地 skill 镜像
}

func (w *ClientWorkspace) CreateSession(ctx context.Context, title string) (session.Session, error) {
    sess, err := w.client.CreateSession(ctx, w.workspaceID(), title)  // HTTP 调用
    return protoToSession(*sess), nil   // proto 类型 → domain 类型
}
```

特征：

- **每个方法都是 HTTP 调用**：`client.Client` 的方法对 1:1 映射 REST 端点
- **类型转换**：`proto.Session` ↔ `session.Session`，`proto.Message` ↔ `message.Message` 等
- **缓存刷新**：配置变更后自动从 server 重新拉取 workspace 快照
- **Subscribe**：走 SSE 流 + 事件翻译

### 5.1 ClientWorkspace.Subscribe 实现

```go
func (w *ClientWorkspace) Subscribe(program *tea.Program) {
    evc, _ := w.client.SubscribeEvents(context.Background(), w.workspaceID())
    //     ↑ 建立 SSE 长连接，返回 <-chan any

    for ev := range evc {
        translated := w.translateEvent(ev)
        //  proto.LSPEvent → LSPEvent
        //  proto.Message   → message.Message
        //  ...
        if translated != nil {
            program.Send(translated)   // 投递为 Bubble Tea 消息
        }
    }
}
```

这里有三层转换：

1. **client.Client** 解析 SSE 的 `data:` 行 → `pubsub.Payload` → `pubsub.Event[proto.XXX]`
2. **ClientWorkspace.translateEvent** 把 `proto.XXX` 转为 TUI 认识的 domain 类型
3. **program.Send()** 把事件投递到 Bubble Tea 消息队列，TUI 的 `Update(msg tea.Msg)` 收到

### 5.2 同步调用 vs 事件推送

TUI 与 Workspace 的交互分两条路径：

```
同步调用（TUI 主动）                事件推送（Server 主动）
─────────────────────              ─────────────────────
TUI 调用 ws.AgentRun()             Agent 生成消息
    → ClientWorkspace                  → Server SSE 推送
        → client.SendMessage()             → client.SubscribeEvents 收到
            → POST /agent                      → translateEvent
                → server 处理后返回              → program.Send(Msg)
                                                → TUI Update() 刷新界面
```

---

## 六、两层适配器对比

| 层面 | 职责 | 文件 |
|------|------|------|
| **client.Client** | HTTP SDK：URL构造、JSON序列化、请求/响应、SSE字节流解析为 `pubsub.Payload` | `internal/client/client.go`, `proto.go` |
| **ClientWorkspace** | 接口适配：`proto` 类型 → domain 类型转换、workspace 缓存管理、事件翻译为 `tea.Msg` | `internal/workspace/client_workspace.go` |

设计意图：

```
client.Client          ← 通用 HTTP SDK，不依赖 Bubble Tea
                        （可被 TUI、CLI、测试、第三方直接使用）

ClientWorkspace        ← TUI 专用适配层
                        （知道 tea.Msg、知道 domain 类型、知道缓存策略）
```

---

## 七、完整请求链路示例

用户输入 "帮我重构这个函数" 并回车，在 Client/Server 模式下：

```
1. TUI 键盘事件 → Update() → 发送消息
   com.Workspace.AgentRun(ctx, sessionID, "帮我重构这个函数")

2. ClientWorkspace.AgentRun()
   → w.client.SendMessage(ctx, wsID, sessionID, "", prompt)
   → POST /v1/workspaces/{id}/agent  (HTTP body: JSON)
   → Server 返回 202 Accepted（fire-and-forget）

3. Server 侧 agent 开始执行
   → 调用 LLM → 返回 tool_use → 执行 bash/edit/view 等工具
   → 每个中间结果推送到 SSE 事件流

4. ClientWorkspace.Subscribe 收到 SSE 事件流
   → client.Client 解析 "data: {...}" → pubsub.Payload
   → translateEvent 转为 domain 类型
   → program.Send(msg) 投递给 TUI

5. TUI Update(msg) 收到 Message 事件
   → 追加到聊天记录
   → 返回 tea.Batch(viewport.ScrollToBottom, ...)
   → 界面实时刷新
```

---

## 八、本地模式下的同一链路

本地模式没有步骤 2、3、4 中的网络通信：

```
1. TUI → ws.AgentRun()
2. AppWorkspace → w.app.SendMessage()  (进程内调用)
3. app.App 调度 agent goroutine
4. agent → pubsub.Publish → app.Subscribe → tea.Program.Send(msg)
5. TUI Update(msg) 刷新界面
```

从 TUI 的角度看，步骤 4-5 的体验完全一致——它收到的都是同样的 `tea.Msg`。

---

## 九、设计要点总结

1. **接口隔离**：TUI 只认识 `workspace.Workspace`，底层换实现不影响一行 TUI 代码
2. **双层适配**：`client.Client`（HTTP SDK）→ `ClientWorkspace`（接口适配+类型转换），职责清晰，可独立复用
3. **双路径通信**：TUI 主动调用用同步 HTTP，Server 推送用 SSE，两者互补
4. **事件归一化**：无论本地模式还是远程模式，最终都通过 `program.Send()` 投递 `tea.Msg`，TUI 的 `Update()` 处理逻辑完全相同
5. **一行切换**：`CRUSH_CLIENT_SERVER=1` 是唯一的模式切换入口，所有上层代码无需改动
