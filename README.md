# skill-sync 使用手册

跨 AI Agent 的 Skills 统一管理工具，用 Go 实现。基于三层架构，只要配置了目录就能与任意 Agent 配合使用，统一管理 skill 文件。

## 安装

```bash
git clone https://github.com/rouguangruye/skill-sync.git
cd skill-sync
chmod +x install.sh
./install.sh
```

安装脚本会自动：
- 安装 skill-sync 到 `$GOPATH/bin`
- 检测你的 Shell 类型（zsh、bash、fish）
- 安装 Shell 自动补全脚本

安装完成后，重新加载 Shell 配置即可使用补全功能：

```bash
source ~/.zshrc  # zsh
source ~/.bashrc # bash
```

验证安装：

```bash
skill-sync version
```

---

## 核心概念

### 三层架构

```
┌─────────────────────────────────────────────────────────────────┐
│  中央存储  ~/.skill-sync/skills/                                 │
│    ├── skill-x/                                                 │
│    ├── skill-y/                                                 │
│    └── ...                                                      │
└──────────────┬──────────────────────────────┬───────────────────┘
               │ push (按订阅过滤)              │ push --project
               │ pull (不过滤)                 │ pull (不过滤)
               ▼                               ▼
┌──────────────────────────┐    ┌──────────────────────────────────┐
│  全局目录  ~/.agent-a/    │    │  项目目录  ~/my-project/           │
│    skills/               │    │    .agent-a/skills/              │
│      ├── skill-x/        │    │                ├── skill-x/      │
│      ├── skill-y/        │    │                ├── skill-y/      │
│      └── ...             │    │                └── ...           │
└──────────────────────────┘    └──────────────────────────────────┘
```

| 层级 | 路径 | 说明 |
|------|------|------|
| 中央存储 | `~/.skill-sync/skills/` | 所有 skill 的唯一源，通过 pull/push 与 agent 目录同步 |
| 全局目录 | `<agent全局路径>/skills/` | agent 的全局 skills 目录，所有项目共享 |
| 项目目录 | `<项目路径>/<agent项目路径>/skills/` | agent 在特定项目下的 skills 目录，仅该项目可用 |

### 订阅模型

Skills 不会自动同步到所有 agent，需要通过**订阅**指定哪些 skill 同步给哪个 agent。

- **全局订阅**：配置在 `agents.<name>.subscriptions`，决定 `push` 推到全局目录时同步哪些 skill
- **项目订阅**：配置在 `projects[].subscriptions.<agent>`，决定 `push --project <path>` 推到项目目录时同步哪些 skill
- 无订阅 = 不同步

### 同步方向与过滤策略

| 操作 | 方向 | 过滤策略 | 说明 |
|------|------|---------|------|
| `push` | 中央 → Agent | ✅ 按订阅过滤 | 只推送订阅列表中的 skill |
| `pull` | Agent → 中央 | ❌ 不过滤 | 拉取目录中所有 skill（含非 skill-sync 管理的），便于纳入统一管理 |
| `scan` | 只读 | ❌ 不过滤 | 诊断工具，显示目录实际内容 |

---

## 配置文件

配置文件位于 `~/.skill-sync/config.yaml`，由三部分组成：

```yaml
# 1. Agent 定义（路径 + 全局订阅）
agents:
    agent-a:
        path: ~/.agent-a/skills              # 全局目录
        project_path: .agent-a/skills        # 项目内相对路径
        subscriptions:                       # 全局订阅（可选）
            - skill-x
            - skill-y
            - skill-z
    agent-b:
        path: ~/.agent-b/skills
        project_path: .agent-b/skills
        subscriptions:
            - skill-x
            - skill-y
    agent-c:
        path: ~/.agent-c/skills
        project_path: .agent-c/skills
        # 无 subscriptions → push 时不同步

# 2. 项目管理（项目级订阅）
projects:
    - path: ~/my-project
      subscriptions:
        agent-a:
            - skill-x
            - skill-z
        agent-b:
            - skill-x
            - skill-z

# 3. 同步配置
sync:
    default_agents:          # scan 命令无参数时使用的 agent 列表
        - agent-a
        - agent-b
```

### 数据目录

| 路径 | 说明 |
|------|------|
| `~/.skill-sync/config.yaml` | 配置文件 |
| `~/.skill-sync/skills/` | 中央 skills 存储 |
| `~/.skill-sync/skill-lock.json` | 已安装 skill 的锁文件 |

---

## 命令总览

### 远程生态

| 命令 | 说明 |
|------|------|
| `skill-sync find [query]` | 搜索 skills.sh 上的远程 skill |
| `skill-sync add <source>` | 从 GitHub/GitLab/本地路径安装 skill |
| `skill-sync check` | 检查已安装 skill 是否有更新 |
| `skill-sync update` | 更新所有已安装 skill |
| `skill-sync init [name]` | 创建 SKILL.md 模板 |
| `skill-sync remove [skills...]` | 移除已安装 skill |

### 本地同步

| 命令 | 说明 |
|------|------|
| `skill-sync list` | 列出所有已安装 skills |
| `skill-sync scan` | 扫描 agent 目录，显示同步状态（不拉取） |
| `skill-sync pull -a <agent>` | 从 agent 目录拉取到中央存储 |
| `skill-sync push [agent...]` | 从中央存储推送到 agent 目录 |

### MCP 服务

| 命令 | 说明 |
|------|------|
| `skill-sync serve` | 启动 MCP Server（stdio 传输），供 AI Agent 通过 MCP 协议调用 |

### 配置管理

| 命令 | 说明 |
|------|------|
| `skill-sync config show` | 显示当前配置 |
| `skill-sync config init` | 初始化默认配置 |
| `skill-sync config add-agent <name> <project-path>` | 添加自定义 agent |
| `skill-sync config remove-agent <name>` | 移除 agent |
| `skill-sync config show-agent <name>` | 查看 agent 详情（路径、订阅、解析结果） |
| `skill-sync config subscribe <agent> [skills...]` | 设置 agent 全局订阅 |
| `skill-sync config unsubscribe <agent>` | 清除 agent 全局订阅 |
| `skill-sync config add-project <path>` | 注册项目目录 |
| `skill-sync config remove-project <path>` | 移除项目注册 |
| `skill-sync config list-agents` | 列出所有 agent |
| `skill-sync config list-projects` | 列出已注册项目及订阅 |
| `skill-sync config set-sync --agents a,b` | 设置默认同步 agent |

---

## 快速开始

### 1. 安装 skill

```bash
skill-sync add vercel-labs/agent-skills                    # 仅安装到中央存储
skill-sync add vercel-labs/agent-skills --agent agent-a    # 安装并推送到指定 agent
skill-sync add vercel-labs/agent-skills --global           # 安装并推送到所有 agent 全局目录
skill-sync add vercel-labs/agent-skills --skill frontend-design  # 安装指定 skill
skill-sync add ./my-local-skills                           # 从本地路径安装
```

### 2. 配置订阅

```bash
skill-sync config subscribe agent-a skill-x skill-y skill-z

skill-sync config add-project ~/my-project \
  --subscription "agent-a=skill-x+skill-z" \
  --subscription "agent-b=skill-x+skill-z"
```

### 3. 同步

```bash
skill-sync push agent-a                     # 推送到指定 agent（按订阅过滤）
skill-sync push --all                       # 推送到所有 agent
skill-sync push --project ~/my-project      # 推送到项目目录
skill-sync pull -a agent-c                  # 从 agent 拉取（不过滤订阅）
skill-sync push --diff                      # 预览模式（不实际同步）
```

---

## 详细用法

### add — 安装 skill

支持多种源格式：

```bash
skill-sync add vercel-labs/agent-skills                                        # GitHub shorthand
skill-sync add https://github.com/vercel-labs/agent-skills                     # GitHub URL
skill-sync add https://github.com/vercel-labs/agent-skills/tree/main/skills/frontend-design  # GitHub URL with subpath
skill-sync add https://gitlab.com/org/repo                                     # GitLab URL
skill-sync add ./my-local-skills                                               # 本地路径
skill-sync add vercel-labs/agent-skills --all                                  # 安装并推送到所有 agent（全局 + 项目）
skill-sync add vercel-labs/agent-skills --yes                                  # 跳过确认
```

**`--agent` / `--global` / `--all` 行为说明：**

| 标志 | 安装位置 | 推送行为 |
|------|---------|---------|
| （无） | 中央存储 | 不推送，需手动 `push` |
| `--agent <name>` | 中央存储 | 安装后自动推送到指定 agent |
| `--global` | 中央存储 | 安装后自动推送到所有 agent 的全局目录 |
| `--all` | 中央存储 | 安装后自动推送到所有 agent（全局 + 项目） |

> `--copy` 标志已保留用于兼容，当前默认行为即为复制文件，无需显式指定。

当 source 中存在 `SKILL.md` 但格式无效时，`add` 会给出明确诊断（例如缺少 `name/description` 或 frontmatter YAML 语法错误），并继续保持"未安装任何 skill"的安全行为。

### push — 推送到 agent 目录

必须指定目标（位置参数 `[agent...]`、`--agent`、`--project` 或 `--all`），裸 `push` 不会执行任何操作。推送时按订阅过滤，只推送订阅列表中的 skill。

`--diff` 为只读预览模式：只显示将要发生的变更，不会复制文件，也不会创建不存在的目标目录。

```bash
skill-sync push agent-a                             # 推送到指定 agent
skill-sync push agent-a agent-b                     # 推送到多个 agent（位置参数）
skill-sync push --agent agent-b --agent agent-c     # 推送到多个 agent（flag）
skill-sync push --project ~/my-project              # 推送到项目目录
skill-sync push -p ~/proj1 -p ~/proj2               # 推送到多个项目
skill-sync push --all                               # 推送到所有（全局 + 项目）
skill-sync push agent-a --skill skill-x             # 仅推送指定 skill（覆盖订阅）
skill-sync push agent-a -s skill-x -s skill-y       # 推送多个 skill（多次 -s）
skill-sync push agent-a -s skill-x,skill-y          # 推送多个 skill（逗号分隔）
skill-sync push --diff                              # 预览模式
skill-sync push --force                             # 强制覆盖（跳过冲突提示）
```

> `--skill` / `-s` 支持多个值，可多次使用或逗号分隔。指定 `--skill` 时会覆盖订阅列表，只推送指定的 skill。

### pull — 从 agent 目录拉取

必须指定目标（`--agent` 或 `--project`），裸 `pull` 不会执行任何操作。pull 不按订阅过滤，会拉取目录中的所有 skill（包括非 skill-sync 管理的），便于将手动创建的 skill 纳入统一管理。

```bash
skill-sync pull -a agent-a                          # 从指定 agent 拉取所有 skill
skill-sync pull -a agent-a -a agent-b               # 从多个 agent 拉取
skill-sync pull --project ~/my-project              # 从项目拉取所有 skill
skill-sync pull -p ~/proj1 -p ~/proj2               # 从多个项目拉取
skill-sync pull -a agent-a --skill skill-x          # 拉取指定 skill
skill-sync pull -a agent-a -s skill-x -s skill-y    # 拉取多个 skill（多次 -s）
skill-sync pull -a agent-a -s skill-x,skill-y       # 拉取多个 skill（逗号分隔）
skill-sync pull --diff                              # 预览模式
skill-sync pull --force                             # 强制覆盖（跳过冲突提示）
```

> `--skill` / `-s` 支持多个值，可多次使用或逗号分隔。不指定时拉取目录中所有 skill。

### scan — 扫描同步状态

```bash
skill-sync scan                                     # 扫描所有默认 agent
skill-sync scan --agent agent-a                     # 扫描指定 agent
skill-sync scan --project ~/my-project              # 扫描项目
skill-sync scan --all                               # 扫描所有（全局 + 项目）
skill-sync scan --diff                              # 显示详细 diff
```

### Agent 管理

```bash
skill-sync config add-agent my-agent .my-agent/skills                           # 添加 agent
skill-sync config add-agent my-agent .my-agent/skills --path ~/.config/my-agent/skills  # 指定全局路径
skill-sync config show-agent agent-a                                             # 查看 agent 详情
skill-sync config subscribe agent-a skill-x skill-y                              # 设置全局订阅
skill-sync config subscribe agent-a --skill skill-x --skill skill-y              # 通过 flag 设置
skill-sync config unsubscribe agent-a                                            # 清除全局订阅
skill-sync config list-agents                                                    # 列出所有 agent
skill-sync config remove-agent my-agent                                          # 移除 agent
```

> ⚠️ subscribe 是**覆盖**操作，会替换已有的订阅列表。

**show-agent 输出示例：**

```
  agent-a
    path:          ~/.agent-a/skills
    project_path:  .agent-a/skills
    subscriptions: skill-x, skill-y, skill-z
    resolved:      3 skills (subscriptions + project fallback)
```

### 项目管理

```bash
skill-sync config add-project ~/my-project \
  --subscription "agent-a=skill-x+skill-z" \
  --subscription "agent-b=skill-x+skill-z"    # 注册项目并设置订阅
skill-sync config list-projects               # 列出已注册项目
skill-sync config remove-project ~/my-project # 移除项目
```

`--subscription` 格式为 `agent=skill1+skill2`，可多次使用。

### 同步配置

```bash
skill-sync config set-sync --agents agent-a,agent-b,agent-c
```

无参数执行 `scan` 时，使用此列表决定扫描哪些 agent。`push` 和 `pull` 不再使用此配置，必须显式指定目标。

### serve — MCP Server

启动 MCP Server，将 skill-sync 的核心功能暴露为 MCP Tools，AI Agent 可通过 MCP 协议直接调用。

```bash
skill-sync serve    # 启动 MCP Server（stdio 传输）
```

**MCP 客户端配置示例：**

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

**可用的 MCP Tools：**

| Tool | 说明 |
|------|------|
| `skill_sync_list` | 列出已安装的 skills |
| `skill_sync_find` | 搜索 skills.sh 上的远程 skill |
| `skill_sync_add` | 从 GitHub/GitLab/本地路径安装 skill |
| `skill_sync_remove` | 移除已安装的 skill |
| `skill_sync_push` | 从中央存储推送到 agent 目录 |
| `skill_sync_pull` | 从 agent 目录拉取到中央存储 |
| `skill_sync_scan` | 扫描 agent 目录同步状态 |
| `skill_sync_check` | 检查 skill 更新 |
| `skill_sync_update` | 更新所有已安装 skill |
| `skill_sync_config_show` | 显示当前配置 |
| `skill_sync_config_list_agents` | 列出所有配置的 agent |
| `skill_sync_config_subscribe` | 设置 agent 的 skill 订阅 |

> MCP Tools 使用非交互模式，所有输入通过参数传递，输出为结构化 JSON。push/pull 遇到冲突时返回冲突信息，可设置 `force: true` 强制覆盖。

---

## 典型工作流

### 场景 1：单用户多 Agent

你有多个 AI agent，想给它们统一管理同一套 skill：

```bash
# 安装 skill 并推送到所有 agent
skill-sync add vercel-labs/agent-skills --skill frontend-design --global

# 或者先安装，再配置订阅后手动推送
skill-sync add vercel-labs/agent-skills --skill frontend-design
skill-sync config subscribe agent-a frontend-design skill-x
skill-sync config subscribe agent-b frontend-design skill-x
skill-sync config subscribe agent-c frontend-design skill-x
skill-sync push --all

# 后续更新 skill 时
skill-sync update
skill-sync push --all
```

### 场景 2：项目级差异化订阅

不同项目需要不同的 skill 组合：

```bash
skill-sync config add-project ~/project-a \
  --subscription "agent-a=skill-x+skill-y+skill-z" \
  --subscription "agent-b=skill-x+skill-y"

skill-sync config add-project ~/project-b \
  --subscription "agent-a=frontend-design+code-review" \
  --subscription "agent-c=frontend-design"

skill-sync push --project ~/project-a
skill-sync push --project ~/project-b
skill-sync push --all
```

### 场景 3：从 Agent 目录收集手动创建的 Skill

在 agent 目录中手动创建了 skill，想纳入中央仓库统一管理：

```bash
skill-sync pull -a agent-a                  # 从 agent 目录拉取所有 skill（不过滤订阅）
skill-sync pull -a agent-a -s my-skill      # 拉取指定 skill
skill-sync scan                             # 查看目录中的 skill 状态
```

### 场景 4：通过 MCP 协议让 AI Agent 直接管理 Skills

在 AI Agent 的 MCP 配置中添加 skill-sync，Agent 即可直接调用 skill-sync 的能力：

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

配置后，AI Agent 可以：
- 通过 `skill_sync_find` 搜索远程 skill
- 通过 `skill_sync_add` 安装 skill
- 通过 `skill_sync_push` / `skill_sync_pull` 同步 skill
- 通过 `skill_sync_scan` 查看同步状态

---

## 致谢

本项目基于 [any-skills/skill-sync](https://github.com/any-skills/skill-sync) 开发，感谢原作者 mlboy 的贡献。

## License

MIT
