# 为 skill-sync 添加 MCP Server 能力

## 目标

将 skill-sync 的核心功能暴露为 MCP Tools，让 AI Agent 通过 MCP 协议（stdio 传输）直接调用 skill-sync 的能力，无需依赖 CLI 交互。

## 技术选型

- **MCP SDK**: `github.com/modelcontextprotocol/go-sdk/mcp` v1.2.0+（官方 SDK）
- **传输方式**: StdioTransport（MCP 标准模式，AI Agent 通过 stdin/stdout 通信）
- **入口**: 新增 `skill-sync serve` 子命令

## 暴露的 MCP Tools

| Tool 名称 | 对应 CLI 命令 | 说明 |
|-----------|-------------|------|
| `skill_sync_list` | `list` | 列出已安装的 skills |
| `skill_sync_find` | `find` | 搜索 skills.sh 上的远程 skill |
| `skill_sync_add` | `add` | 从 GitHub/GitLab/本地路径安装 skill |
| `skill_sync_remove` | `remove` | 移除已安装的 skill |
| `skill_sync_push` | `push` | 从中央存储推送到 agent 目录 |
| `skill_sync_pull` | `pull` | 从 agent 目录拉取到中央存储 |
| `skill_sync_scan` | `scan` | 扫描 agent 目录同步状态 |
| `skill_sync_check` | `check` | 检查 skill 更新 |
| `skill_sync_update` | `update` | 更新所有已安装 skill |
| `skill_sync_config_show` | `config show` | 显示当前配置 |
| `skill_sync_config_list_agents` | `config list-agents` | 列出所有配置的 agent |
| `skill_sync_config_subscribe` | `config subscribe` | 设置 agent 的 skill 订阅 |

## 目录结构变更

```
skill-sync/
  cmd/
    serve.go          ← 新增：`skill-sync serve` 子命令
  internal/
    mcp/
      server.go       ← 新增：MCP server 初始化与 tool 注册
      tools.go        ← 新增：各 tool handler 实现
      types.go        ← 新增：MCP tool 的 Input/Output 类型定义
```

## 实现步骤

### 步骤 1：添加 MCP SDK 依赖

```bash
go get github.com/modelcontextprotocol/go-sdk/mcp@latest
```

### 步骤 2：创建 `internal/mcp/types.go`

定义每个 MCP Tool 的输入/输出结构体，使用 jsonschema 标签：

- `ListInput` / `ListOutput`
- `FindInput` / `FindOutput`
- `AddInput` / `AddOutput`
- `RemoveInput` / `RemoveOutput`
- `PushInput` / `PushOutput`
- `PullInput` / `PullOutput`
- `ScanInput` / `ScanOutput`
- `CheckInput` / `CheckOutput`
- `UpdateInput` / `UpdateOutput`
- `ConfigShowInput` / `ConfigShowOutput`
- `ConfigListAgentsInput` / `ConfigListAgentsOutput`
- `ConfigSubscribeInput` / `ConfigSubscribeOutput`

### 步骤 3：创建 `internal/mcp/tools.go`

实现每个 tool handler 函数，核心要点：

- **复用现有 internal 包**：直接调用 `config`、`agent`、`skill`、`sync`、`source`、`registry` 包
- **非交互模式**：所有操作跳过 `huh` 交互提示，使用参数驱动
- **结构化输出**：返回 JSON 结构化数据而非 lipgloss 格式化文本
- **错误处理**：通过 MCP 协议的 `CallToolResult.IsError` 返回错误

关键实现细节：

1. **`add` handler**：需要非交互版本，跳过 `huh.NewMultiSelect` 选择，直接安装指定 skill 或全部
2. **`push`/`pull` handler**：需要非交互版本的冲突处理，使用 `Force: true` 或返回冲突信息让 LLM 决策
3. **`scan` handler**：返回结构化的同步状态信息（skill 名称、状态、差异）
4. **`remove` handler**：跳过确认提示，直接执行

### 步骤 4：创建 `internal/mcp/server.go`

```go
func NewServer() *mcp.Server {
    server := mcp.NewServer(&mcp.Implementation{
        Name:    "skill-sync",
        Version: Version,
    }, nil)

    // 注册所有 tools
    mcp.AddTool(server, &mcp.Tool{Name: "skill_sync_list", Description: "..."}, handleList)
    mcp.AddTool(server, &mcp.Tool{Name: "skill_sync_find", Description: "..."}, handleFind)
    // ... 其他 tools

    return server
}
```

### 步骤 5：创建 `cmd/serve.go`

```go
var serveCmd = &cobra.Command{
    Use:   "serve",
    Short: "Start MCP server (stdio transport)",
    RunE: func(cmd *cobra.Command, args []string) error {
        srv := mcpserver.NewServer()
        return srv.Run(context.Background(), &mcp.StdioTransport{})
    },
}
```

在 `root.go` 的 `init()` 中注册：`rootCmd.AddCommand(serveCmd)`

### 步骤 6：更新 `go.mod` 并验证编译

```bash
go mod tidy
go build ./...
```

## 关键设计决策

1. **非交互模式**：MCP tool handler 不使用 `huh` 交互组件，所有输入通过 MCP tool 参数传递
2. **结构化输出**：返回 JSON 格式的结果，而非终端友好的 lipgloss 文本
3. **冲突处理**：push/pull 遇到冲突时返回冲突信息，由 LLM 决策是否强制覆盖
4. **复用内部包**：直接调用 `internal/` 下的包函数，不通过 shell 调用 CLI
5. **stdio 传输**：使用 MCP 标准的 StdioTransport，兼容所有 MCP 客户端

## 使用方式

AI Agent 配置 MCP server：

```json
{
  "mcpServers": {
    "skill-sync": {
      "command": "skill-sync",
      "args": ["serve"]
    }
  }
}
```
