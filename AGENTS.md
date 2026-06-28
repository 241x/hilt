# AGENTS.md

## Project overview

**hilt** — a Go developer toolset exposed as a CLI (`hilt`) with an optional client-server mode. The module path is `github.com/241x/hilt`. Go version 1.26.4.

The binary provides these subcommands: `server`, `webui`, `ts`, `json`, `sql`, `data2sql`, `crontab`.

## Essential commands

```bash
# Build
go build ./cmd/hilt/

# Run all tests (only pkg/ packages have tests)
go test ./pkg/...

# Run a specific package's tests
go test ./pkg/sqlparser/...

# LSP diagnostic check (gopls is the only LSP)
go vet ./...
```

There is no Makefile, no CI config, and no linting toolchain configured. Tests exist only under `pkg/` — `internal/` has no tests.

## Architecture

### Dual-mode design

The app can run in **local (monolith) mode** or **client-server mode**. The mode is determined at startup by the env var `HILT_CLIENT_SERVER`:

```
HILT_CLIENT_SERVER=1 hilt ts           # client-server mode
hilt ts                                 # local mode (default)
```

The `Workspace` interface (`internal/workspace/workspace.go`) abstracts all tool operations. There are two implementations:

| Implementation | File | When used |
|---|---|---|
| `LocalWorkspace` | `internal/workspace/local_workspace.go` | Default — calls `internal/service` directly |
| `ClientWorkspace` | `internal/workspace/client_workspace.go` | When `HILT_CLIENT_SERVER=1` — proxies via HTTP over platform IPC |

Both share the same `Workspace` interface, so CLI subcommands are agnostic to the mode.

### Call chain (local mode)

```
CLI subcommand (internal/cmd/*.go)
  → appWorkspace.XXX()         // Workspace interface
    → LocalWorkspace.XXX()     // thin passthrough
      → service.XXX()          // internal/service/*.go
        → pkg.XXX()            // pkg/* (core logic)
```

### Call chain (client-server mode)

```
CLI subcommand (internal/cmd/*.go)
  → appWorkspace.XXX()         // Workspace interface
    → ClientWorkspace.XXX()    // JSON serialization + HTTP
      → client.Client.Get/Post → custom Transport.DialContext
        → unix/npipe/tcp      → IPC transport
          → handler.XXX()     // internal/handler/*.go
            → service.XXX()    // same internal/service as local mode
              → pkg.XXX()      // same pkg/* as local mode
```

### IPC transport abstraction

The custom HTTP transport supports three schemes:

| Scheme | Platform | Default address | Library |
|---|---|---|---|
| `unix://` | Linux/macOS | `/tmp/hilt-{uid}.sock` | stdlib `net` |
| `npipe://` | Windows | `//./pipe/hilt-{uid}` | `github.com/Microsoft/go-winio` |
| `tcp://` | All | explicit port required | stdlib `net` |

Default address is determined by `internal/addr/addr_default.go` (non-Windows) and `addr_windows.go` (Windows). Platform-specific code uses `//go:build` tags — never file names like `_linux.go`. Always use `//go:build windows` or `//go:build !windows`.

The listener creation is in `internal/net/listener.go`, dispatched to `listenUnix` or `listenPipe` stubs per platform. On Unix, a zombie socket detection dial is performed before binding.

### Directory structure

```
cmd/hilt/main.go              Entry point — calls cmd.Execute()
internal/
  cmd/                        Cobra CLI command definitions
    root.go                   Root command, workspace setup, --host flag
    server.go                 `hilt server` — starts HTTP server on IPC/TCP
    webui.go                  `hilt webui` — serves web UI on :9490
    ts.go                     `hilt ts` — timestamp conversion
    json.go                   `hilt json [pretty|minify|validate|escape|unescape]`
    sql.go → sqlparser.go     `hilt sql [parse|yii2|gorm]`
    data2sql.go               `hilt data2sql [table|insert|update]`
    crontab.go                `hilt crontab analyze`
    input.go                  stdin/file input helpers (--input/-i flag)
    connect.go                Client server probe (waitForServer)
    util.go                   splitCSV helper
  handler/                    HTTP route handlers for client-server mode
    timestamp.go, json.go, sqlparser.go, data2sql.go, crontab.go
  service/                    Business logic (thin wrappers over pkg)
    timestamp.go, json.go, sqlparser.go, data2sql.go, crontab.go
  server/                     HTTP server
    server.go                 Server struct, route registration, SSE /events
    backend.go                Backend + eventBus (pub/sub for SSE)
  client/                     HTTP client with custom dialer
    client.go                 Client struct, SSE subscribe reader
    dialer_windows.go         winio.DialPipeContext
    dialer_other.go           Stub returning EAFNOSUPPORT
  workspace/                  Workspace interface + local/client impls
    workspace.go              Interface definition
    local_workspace.go        Direct service calls
    client_workspace.go       HTTP proxy to server
  addr/                       Address parsing and defaults
    addr.go                   ParseHostURL
    addr_default.go           DefaultHost for !windows
    addr_windows.go           DefaultHost for windows
  net/                        Platform-specific listener creation
    listener.go               Dispatch to listenUnix / listenPipe
    listener_unix.go          Unix socket (with zombie detection)
    listener_windows.go       Named pipe via winio
    listener_unix_stub.go     Stub for windows
    listener_pipe_stub.go     Stub for !windows
  log/
    log.go                    zerolog console writer to stderr
web/
  *.html                      Static web UI pages
  static/                     JS/CSS assets
  embed.go                    embed.FS for the web UI
pkg/                          Reusable core packages (with tests)
  jsonfmt/                    JSON pretty-print, minify, validate, escape, unescape
  sqlparser/                  CREATE TABLE SQL parser + code generators (Yii2, GORM)
  crontab/                    Crontab expression parser and schedule analyzer
  tableparser/                Pipe-delimited table data parser
  sqlgen/                     SQL INSERT/UPDATE statement generator
  codebuf/                    Code buffer utility
  timestamp/                  Unix timestamp ↔ formatted time conversion
  rsa/                        RSA utilities
```

## CLI patterns

### Input handling

Commands that read text input all use `readInput(cmd)` from `internal/cmd/input.go`. It checks `--input`/`-i` flag first, then falls back to stdin. If stdin is a terminal (not piped), it returns empty string.

**Every command that reads data must include `addInputFlag(cmd)` in its `init()` to get the `--input` flag.**

### Subcommand registration

Each tool follows this pattern:
1. Define cobra commands in `internal/cmd/<tool>.go`
2. In `init()`, add flags via `addInputFlag(cmd)` for data-reading commands, then call `rootCmd.AddCommand(topLevelCmd)`
3. Commands use `appWorkspace` (the global `Workspace` set by `root.go`'s `PersistentPreRunE`)
4. Error messages are in Chinese (e.g., `"建表SQL解析失败"`, `"# 失败"`)

### The workspace global

`root.go` defines `var appWorkspace workspace.Workspace`. It's set in `PersistentPreRunE` via `setupWorkspace()` for all subcommands except `server`, `webui`, `help`, and `completion`.

### End-to-end wiring for a new tool

To add a new tool "foo":
1. `pkg/foo/foo.go` — core logic + `pkg/foo/foo_test.go`
2. `internal/service/foo.go` — thin wrappers calling pkg
3. `internal/handler/foo.go` — HTTP handlers with `readTextBody` + `writeJSON`
4. `internal/cmd/foo.go` — cobra commands calling `appWorkspace.XXX()`
5. Add methods to the `Workspace` interface in `workspace.go`
6. Implement in `LocalWorkspace` and `ClientWorkspace`
7. Register routes in `server.go`'s `registerRoutes()`
8. Register routes in `webui.go`'s mux (if web UI needs it)

## HTTP routes (client-server mode)

All routes are under `/v1/`:

```
GET  /v1/health                    → {"status":"ok"}
GET  /v1/events                    → SSE stream
POST /v1/json/pretty-print         → plain text result
POST /v1/json/minify
POST /v1/json/validate             → {"valid":bool}
POST /v1/json/escape
POST /v1/json/unescape
GET  /v1/timestamp/now             → {"unix":int64,"formatted":string}
POST /v1/timestamp/to-formatted    → {"formatted":string}
POST /v1/timestamp/to-timestamp    → {"timestamp":int64}
POST /v1/sql/parse                 → JSON array of Table
POST /v1/sql/yii2                  → plain text (Go code)
POST /v1/sql/gorm                  → plain text (Go code)
POST /v1/data2sql/to-table         → JSON array of string arrays
POST /v1/data2sql/to-insert        → plain text (SQL)
POST /v1/data2sql/to-update        → plain text (SQL)
POST /v1/crontab/analyze           → {"head":[],"body":[]}
```

All POST handlers that receive text use a JSON body: `{"text": "..."}`. Additional fields vary per endpoint.

## Key patterns and conventions

### Build tags

Platform-specific files use Go build tags with the exact format:
```go
//go:build windows     (for Windows-only code)
//go:build !windows    (for Unix-only code)
```
There is no use of `_linux.go` / `_darwin.go` filename suffixes. Always create separate files with build tags.

### Stub pattern for unsupported platforms

When a function exists on one platform but not another, create a stub that returns a descriptive error:
- `listener_unix_stub.go` → `//go:build windows` → returns error "unix socket not supported on Windows"
- `listener_pipe_stub.go` → `//go:build !windows` → returns error "named pipe not supported on this platform"
- `dialer_other.go` → `//go:build !windows` → returns `syscall.EAFNOSUPPORT`

### Logging

Uses `github.com/rs/zerolog`. Loggers are created via `internal/log/log.go` which configures a console writer to stderr with RFC3339 timestamps. Loggers are passed explicitly, never stored in package-level variables.

### JSON handler pattern

All HTTP handlers:
- Read body with `readTextBody(r)` which expects `{"text": "..."}` (in `handler/data2sql.go`)
- Write errors as `{"error": "message"}` via `writeJSON` (in `handler/timestamp.go`)
- Write success as `{"key": value}` or raw text with `Content-Type: text/plain; charset=utf-8`

### Workspace interface

The `Workspace` interface in `internal/workspace/workspace.go` is the central abstraction. All methods take `context.Context` as the first parameter. Methods that can fail return `error`. Methods that should not fail (like `JSONValidate`, `JSONEscape`) don't return errors — they silently handle failures.

### Testing

Tests use the standard `testing` package with pointer semantics on test types. Tests exist only in `pkg/` packages. Test files follow `*_test.go` convention, same package as the code under test (not `_test` external package). Tests use `reflect` for deep equality checks.

### No context propagation to service/pkg

The `internal/service` layer does **not** take `context.Context` — it's purely functional. `ctx` is consumed at the `workspace` and `handler` levels only (for HTTP request lifecycle).

## Gotchas

1. **The docs-dev/ folder describes a different project** ("crush" AI assistant). The actual codebase is "hilt", a developer toolset. Do not be misled by the architecture docs — the real structure is simpler than what they describe.

2. **`LocalWorkspace` construct ignores errors from services.** For example, `JSONEscape` in `LocalWorkspace` returns `service.JSONEscape(s)` directly (string), while `ClientWorkspace` returns `w.postText(...)` with error handling.

3. **The `hilt sql` default command runs `Parse` only** — no subcommand needed for basic parsing. The `sql` parent command (`sqlCmd`) has no `--input` flag, but child commands reference it. Actually, looking at the code, `addInputFlag(sqlCmd)` adds `--input` to the parent, and child commands access `cmd.Flags().GetString("input")` which inherits from parent.

4. **The `webui` subcommand duplicates route registration** from `server.go`. If you add a new handler, you must register it in both `server.go:registerRoutes()` and `webui.go`'s `mux`.

5. **SSE `/v1/events` is implemented but not consumed by `ClientWorkspace`**. The SSE event bus exists in `internal/server/backend.go` but `ClientWorkspace` does not subscribe to it — it makes direct request-response calls for each operation.

6. **`Data2SQLUpdate` where columns** — if no `--where` flag is provided, defaults to `["id"]`. Empty string for `--where` means no WHERE columns.

7. **The `--host` flag on `rootCmd`** is only used when `HILT_CLIENT_SERVER=1`. In local mode it's ignored.
