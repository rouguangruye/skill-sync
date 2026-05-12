# skill-sync 使用手册

跨 AI Agent 的 Skills 统一管理工具，用 Go 实现。支持 40+ AI Agent（Cursor、Claude Code、Windsurf、Codex、Trae 等），统一管理 skill 文件。

## 安装

```bash
go install github.com/rouguangruye/skill-sync@latest
```

或从源码构建：

```bash
git clone https://github.com/rouguangruye/skill-sync.git
cd skill-sync
go install .
```

验证安装：

```bash
skill-sync version
```

### 启用 Shell 自动补全

安装后建议启用 Tab 补全，输入命令时自动提示子命令、flag 和动态参数（agent 名、skill 名、项目路径等）。

**Zsh（macOS 默认）：**

```bash
mkdir -p ~/.zfunc
skill-sync completion zsh > ~/.zfunc/_skill-sync
```

确保 `~/.zshrc` 中包含：

```zsh
fpath+=(~/.zfunc)
autoload -Uz compinit && compinit
```

然后执行 `source ~/.zshrc` 或重新打开终端。

**Bash：**

```bash
skill-sync completion bash > $(brew --prefix)/etc/bash_completion.d/skill-sync
source ~/.bashrc
```

**Fish：**

```bash
skill-sync completion fish > ~/.config/fish/completions/skill-sync.fish
```

---

## 核心概念

### 三层架构

```
中央存储          全局目录              项目目录
~/.skill-sync/     ~/.workbuddy/         ~/obsidian-vault/
  skills/            skills/               .workbuddy/skills/
    QQ邮箱/           QQ邮箱/               QQ邮箱/
    obsidian/        obsidian/             obsidian/
    ...              ...                   ...
```

| 层级 | 路径 | 说明 |
|------|------|------|
| 中央存储 | `~/.skill-sync/skills/` | 所有 skill 的唯一源，通过 pull/push 与 agent 目录同步 |
| 全局目录 | `~/.workbuddy/skills/` | agent 的全局 skills 目录，所有项目共享 |
| 项目目录 | `~/obsidian-vault/.workbuddy/skills/` | agent 在特定项目下的 skills 目录，仅该项目可用 |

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
    workbuddy:
        path: ~/.workbuddy/skills          # 全局目录
        project_path: .workbuddy/skills    # 项目内相对路径
        subscriptions:                     # 全局订阅（可选）
            - QQ邮箱
            - daily-report-assistant
            - obsidian-markdown
    trae-cn:
        path: ~/.trae-cn/skills
        project_path: .trae/skills
        subscriptions:
            - QQ邮箱
            - daily-report-assistant
    cursor:
        path: ~/.cursor/skills
        project_path: .cursor/skills
        # 无 subscriptions → push 时不同步

# 2. 项目管理（项目级订阅）
projects:
    - path: ~/obsidian-vault
      subscriptions:
        workbuddy:
            - QQ邮箱
            - obsidian-markdown
        trae-cn:
            - QQ邮箱
            - obsidian-markdown

# 3. 同步配置
sync:
    default_agents:          # scan 命令无参数时使用的 agent 列表
        - workbuddy
        - trae-cn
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
skill-sync add vercel-labs/agent-skills --agent workbuddy  # 安装并推送到指定 agent
skill-sync add vercel-labs/agent-skills --global           # 安装并推送到所有 agent 全局目录
skill-sync add vercel-labs/agent-skills --skill frontend-design  # 安装指定 skill
skill-sync add ./my-local-skills                           # 从本地路径安装
```

### 2. 配置订阅

```bash
skill-sync config subscribe workbuddy QQ邮箱 obsidian-markdown daily-report-assistant

skill-sync config add-project ~/obsidian-vault \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown" \
  --subscription "trae-cn=QQ邮箱+obsidian-markdown"
```

### 3. 同步

```bash
skill-sync push workbuddy                # 推送到指定 agent（按订阅过滤）
skill-sync push --all                    # 推送到所有 agent
skill-sync push --project ~/obsidian-vault  # 推送到项目目录
skill-sync pull -a cursor                # 从 agent 拉取（不过滤订阅）
skill-sync push --diff                   # 预览模式（不实际同步）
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
| `--agent workbuddy` | 中央存储 | 安装后自动推送到指定 agent |
| `--global` | 中央存储 | 安装后自动推送到所有 agent 的全局目录 |
| `--all` | 中央存储 | 安装后自动推送到所有 agent（全局 + 项目） |

> `--copy` 标志已保留用于兼容，当前默认行为即为复制文件，无需显式指定。

当 source 中存在 `SKILL.md` 但格式无效时，`add` 会给出明确诊断（例如缺少 `name/description` 或 frontmatter YAML 语法错误），并继续保持"未安装任何 skill"的安全行为。

### push — 推送到 agent 目录

必须指定目标（位置参数 `[agent...]`、`--agent`、`--project` 或 `--all`），裸 `push` 不会执行任何操作。推送时按订阅过滤，只推送订阅列表中的 skill。

`--diff` 为只读预览模式：只显示将要发生的变更，不会复制文件，也不会创建不存在的目标目录。

```bash
skill-sync push workbuddy                          # 推送到指定 agent
skill-sync push --agent cursor --agent windsurf     # 推送到多个 agent
skill-sync push --project ~/obsidian-vault          # 推送到项目目录
skill-sync push --all                               # 推送到所有（全局 + 项目）
skill-sync push workbuddy --skill QQ邮箱            # 仅推送指定 skill（覆盖订阅）
skill-sync push --diff                              # 预览模式
skill-sync push --force                             # 强制覆盖（跳过冲突提示）
```

### pull — 从 agent 目录拉取

必须指定目标（`--agent` 或 `--project`），裸 `pull` 不会执行任何操作。pull 不按订阅过滤，会拉取目录中的所有 skill（包括非 skill-sync 管理的），便于将手动创建的 skill 纳入统一管理。

```bash
skill-sync pull -a cursor                           # 从指定 agent 拉取所有 skill
skill-sync pull -a cursor -a trae-cn                # 从多个 agent 拉取
skill-sync pull --project ~/obsidian-vault          # 从项目拉取所有 skill
skill-sync pull -a cursor --skill QQ邮箱            # 拉取指定 skill
skill-sync pull --diff                              # 预览模式
skill-sync pull --force                             # 强制覆盖（跳过冲突提示）
```

### scan — 扫描同步状态

```bash
skill-sync scan                                     # 扫描所有默认 agent
skill-sync scan --agent cursor                      # 扫描指定 agent
skill-sync scan --project ~/my-app                  # 扫描项目
skill-sync scan --all                               # 扫描所有（全局 + 项目）
skill-sync scan --diff                              # 显示详细 diff
```

### Agent 管理

```bash
skill-sync config add-agent my-tool .my-tool/skills                           # 添加 agent
skill-sync config add-agent my-tool .my-tool/skills --path ~/.config/my-tool/skills  # 指定全局路径
skill-sync config show-agent workbuddy                                         # 查看 agent 详情
skill-sync config subscribe workbuddy QQ邮箱 obsidian-markdown                  # 设置全局订阅
skill-sync config subscribe workbuddy --skill QQ邮箱 --skill obsidian-markdown  # 通过 flag 设置
skill-sync config unsubscribe workbuddy                                        # 清除全局订阅
skill-sync config list-agents                                                  # 列出所有 agent
skill-sync config remove-agent my-tool                                         # 移除 agent
```

> ⚠️ subscribe 是**覆盖**操作，会替换已有的订阅列表。

**show-agent 输出示例：**

```
  workbuddy
    path:          ~/.workbuddy/skills
    project_path:  .workbuddy/skills
    subscriptions: QQ邮箱, daily-report-assistant, obsidian-markdown
    resolved:      3 skills (subscriptions + project fallback)
```

### 项目管理

```bash
skill-sync config add-project ~/my-app \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown" \
  --subscription "cursor=frontend-design"    # 注册项目并设置订阅
skill-sync config list-projects              # 列出已注册项目
skill-sync config remove-project ~/my-app    # 移除项目
```

`--subscription` 格式为 `agent=skill1+skill2`，可多次使用。

### 同步配置

```bash
skill-sync config set-sync --agents workbuddy,trae-cn,opencode
```

无参数执行 `scan` 时，使用此列表决定扫描哪些 agent。`push` 和 `pull` 不再使用此配置，必须显式指定目标。

---

## 典型工作流

### 场景 1：单用户多 Agent

你有多个 AI agent（WorkBuddy、Trae、OpenCode），想给它们统一管理同一套 skill：

```bash
# 安装 skill 并推送到所有 agent
skill-sync add vercel-labs/agent-skills --skill frontend-design --global

# 或者先安装，再配置订阅后手动推送
skill-sync add vercel-labs/agent-skills --skill frontend-design
skill-sync config subscribe workbuddy frontend-design QQ邮箱
skill-sync config subscribe trae-cn frontend-design QQ邮箱
skill-sync config subscribe opencode frontend-design QQ邮箱
skill-sync push --all

# 后续更新 skill 时
skill-sync update
skill-sync push --all
```

### 场景 2：项目级差异化订阅

不同项目需要不同的 skill 组合：

```bash
skill-sync config add-project ~/obsidian-vault \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown+weekly-review" \
  --subscription "trae-cn=QQ邮箱+obsidian-markdown"

skill-sync config add-project ~/my-app \
  --subscription "workbuddy=frontend-design+code-review" \
  --subscription "cursor=frontend-design"

skill-sync push --project ~/obsidian-vault
skill-sync push --project ~/my-app
skill-sync push --all
```

### 场景 3：从 Agent 目录收集手动创建的 Skill

在 agent 目录中手动创建了 skill，想纳入中央仓库统一管理：

```bash
skill-sync pull -a cursor                  # 从 agent 目录拉取所有 skill（不过滤订阅）
skill-sync pull -a cursor -s my-custom-skill  # 拉取指定 skill
skill-sync scan                            # 查看目录中的 skill 状态
```

---

## 支持的 Agent

Amp, Antigravity, Augment, Claude Code, OpenClaw, Cline, CodeBuddy, Codex, Command Code, Continue, Cortex, Crush, Cursor, Deep Agents, Droid, Firebender, Gemini CLI, GitHub Copilot, Goose, Junie, iFlow CLI, Kilo Code, Kimi CLI, Kiro CLI, Kode, MCPJam, Mistral Vibe, Mux, OpenCode, OpenHands, Pi, Qoder, Qwen Code, Replit, Roo Code, Trae, Trae CN, Warp, Windsurf, Zencoder, Neovate, Pochi, AdaL

---

## 致谢

本项目基于 [any-skills/skill-sync](https://github.com/any-skills/skill-sync) 开发，感谢原作者 mlboy 的贡献。

## License

MIT
