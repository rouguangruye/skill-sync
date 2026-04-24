# skills-cli 使用手册

跨 AI Agent 的 Skills 统一管理工具，用 Go 实现。支持 40+ AI Agent（Cursor、Claude Code、Windsurf、Codex、Trae 等），统一管理 skill 文件。

## 安装

```bash
go install github.com/rushteam/skills-cli@latest
```

或从源码构建：

```bash
git clone https://github.com/rushteam/skills-cli.git
cd skills-cli
go install .
```

验证安装：

```bash
skills-cli version
```

---

## 核心概念

### 三层架构

```
中央存储          全局目录              项目目录
~/.skills-cli/     ~/.workbuddy/         ~/obsidian-vault/
  skills/            skills/               .workbuddy/skills/
    QQ邮箱/           QQ邮箱/               QQ邮箱/
    obsidian/        obsidian/             obsidian/
    ...              ...                   ...
```

| 层级 | 路径 | 说明 |
|------|------|------|
| 中央存储 | `~/.skills-cli/skills/` | 所有 skill 的唯一源，通过 pull/push 与 agent 目录同步 |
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
| `pull` | Agent → 中央 | ❌ 不过滤 | 拉取目录中所有 skill（含非 skills-cli 管理的），便于纳入统一管理 |
| `watch` | 自动 | push 按订阅，pull 不过滤 | 监听文件变化，按指定方向自动同步 |
| `scan` | 只读 | ❌ 不过滤 | 诊断工具，显示目录实际内容 |

---

## 配置文件

配置文件位于 `~/.skills-cli/config.yaml`，由三部分组成：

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
    watch:
        direction: push      # watch 默认方向：push | pull | both
```

### 数据目录

| 路径 | 说明 |
|------|------|
| `~/.skills-cli/config.yaml` | 配置文件 |
| `~/.skills-cli/skills/` | 中央 skills 存储 |
| `~/.skills-cli/skill-lock.json` | 已安装 skill 的锁文件 |

---

## 命令总览

### 远程生态

| 命令 | 说明 |
|------|------|
| `skills-cli find [query]` | 搜索 skills.sh 上的远程 skill |
| `skills-cli add <source>` | 从 GitHub/GitLab/本地路径安装 skill |
| `skills-cli check` | 检查已安装 skill 是否有更新 |
| `skills-cli update` | 更新所有已安装 skill |
| `skills-cli init [name]` | 创建 SKILL.md 模板 |
| `skills-cli remove [skills...]` | 移除已安装 skill |

### 本地同步

| 命令 | 说明 |
|------|------|
| `skills-cli list` | 列出所有已安装 skills |
| `skills-cli scan` | 扫描 agent 目录，显示同步状态（不拉取） |
| `skills-cli pull` | 从 agent 目录拉取到中央存储（必须指定 -a 或 -p） |
| `skills-cli push` | 从中央存储推送到 agent 目录 |
| `skills-cli watch` | 监听文件变化，自动同步 |

### 配置管理

| 命令 | 说明 |
|------|------|
| `skills-cli config show` | 显示当前配置 |
| `skills-cli config init` | 初始化默认配置 |
| `skills-cli config add-agent <name> <project-path>` | 添加自定义 agent |
| `skills-cli config remove-agent <name>` | 移除 agent |
| `skills-cli config show-agent <name>` | 查看 agent 详情（路径、订阅、解析结果） |
| `skills-cli config subscribe <agent> [skills...]` | 设置 agent 全局订阅 |
| `skills-cli config unsubscribe <agent>` | 清除 agent 全局订阅 |
| `skills-cli config add-project <path>` | 注册项目目录 |
| `skills-cli config remove-project <path>` | 移除项目注册 |
| `skills-cli config list-agents` | 列出所有 agent |
| `skills-cli config list-projects` | 列出已注册项目及订阅 |
| `skills-cli config set-sync --agents a,b` | 设置默认同步 agent |
| `skills-cli config set-watch-direction <dir>` | 设置 watch 方向 |

---

## 快速开始

### 1. 安装 skill

```bash
# 从 GitHub 仓库安装
skills-cli add vercel-labs/agent-skills

# 从 GitHub URL 安装
skills-cli add https://github.com/vercel-labs/agent-skills

# 安装指定 skill
skills-cli add vercel-labs/agent-skills --skill frontend-design

# 从本地路径安装
skills-cli add ./my-local-skills
```

### 2. 配置订阅

```bash
# 给 agent 设置全局订阅
skills-cli config subscribe workbuddy QQ邮箱 obsidian-markdown daily-report-assistant

# 注册项目并设置项目级订阅
skills-cli config add-project ~/obsidian-vault \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown" \
  --subscription "trae-cn=QQ邮箱+obsidian-markdown"

# 设置默认同步 agent（无参数 push/pull 时使用）
skills-cli config set-sync --agents workbuddy,trae-cn
```

### 3. 同步

```bash
# 推送到指定 agent（按订阅过滤，只推送订阅的 skill）
skills-cli push workbuddy

# 推送到所有 agent
skills-cli push --all

# 推送到项目目录
skills-cli push --project ~/obsidian-vault

# 从 agent 拉取所有 skill 到中央仓库（不过滤订阅，包含非管理的 skill）
skills-cli pull -a cursor

# 预览模式（不实际同步）
skills-cli push --diff
```

---

## 详细用法

### 远程 Skill 管理

#### find — 搜索远程 skill

```bash
# 按关键词搜索
skills-cli find typescript

# 交互式搜索
skills-cli find
```

#### add — 安装 skill

支持多种源格式：

```bash
# GitHub shorthand
skills-cli add vercel-labs/agent-skills

# GitHub URL
skills-cli add https://github.com/vercel-labs/agent-skills

# GitHub URL with subpath
skills-cli add https://github.com/vercel-labs/agent-skills/tree/main/skills/frontend-design

# GitLab URL
skills-cli add https://gitlab.com/org/repo

# 本地路径
skills-cli add ./my-local-skills

# 指定 skill
skills-cli add vercel-labs/agent-skills --skill frontend-design

# 安装到全局目录
skills-cli add vercel-labs/agent-skills --global

# 跳过确认
skills-cli add vercel-labs/agent-skills --yes
```

#### check / update — 检查和更新

```bash
# 检查是否有更新
skills-cli check

# 更新所有已安装 skill
skills-cli update
```

#### remove — 移除 skill

```bash
skills-cli remove frontend-design
```

### 本地同步

#### list — 列出已安装 skill

```bash
skills-cli list
```

#### scan — 扫描同步状态

```bash
# 扫描所有默认 agent
skills-cli scan

# 扫描指定 agent
skills-cli scan --agent cursor

# 扫描项目
skills-cli scan --project ~/my-app

# 扫描所有（全局 + 项目）
skills-cli scan --all

# 显示详细 diff
skills-cli scan --diff
```

#### push — 推送到 agent 目录

必须指定目标（`--agent`、`--project` 或 `--all`），裸 `push` 不会执行任何操作。推送时按订阅过滤，只推送订阅列表中的 skill。

```bash
# 推送到指定 agent（使用该 agent 的 subscriptions）
skills-cli push workbuddy
skills-cli push --agent cursor --agent windsurf

# 推送到项目目录
skills-cli push --project ~/obsidian-vault

# 推送到所有（全局 + 项目）
skills-cli push --all

# 仅推送指定 skill（覆盖订阅）
skills-cli push workbuddy --skill QQ邮箱

# 预览模式
skills-cli push --diff

# 强制覆盖（跳过冲突提示）
skills-cli push --force
```

#### pull — 从 agent 目录拉取

必须指定目标（`--agent` 或 `--project`），裸 `pull` 不会执行任何操作。pull 不按订阅过滤，会拉取目录中的所有 skill（包括非 skills-cli 管理的），便于将手动创建的 skill 纳入统一管理。

```bash
# 从指定 agent 拉取所有 skill
skills-cli pull --agent cursor
skills-cli pull -a cursor -a trae-cn

# 从项目拉取所有 skill
skills-cli pull --project ~/obsidian-vault

# 拉取指定 skill（过滤）
skills-cli pull -a cursor --skill QQ邮箱
skills-cli pull -p ~/myproject -s QQ邮箱

# 预览模式
skills-cli pull --diff

# 强制覆盖（跳过冲突提示）
skills-cli pull --force
```

#### watch — 自动同步

```bash
# 默认：监听中央目录，自动推送到 agent
skills-cli watch

# 监听 agent 目录，自动拉取到中央
skills-cli watch --direction pull

# 双向监听
skills-cli watch --direction both
```

### Agent 管理

#### add-agent — 添加自定义 agent

```bash
# 名称 + 项目内路径（path 默认为 ~/<project-path>）
skills-cli config add-agent my-tool .my-tool/skills

# 显式指定全局路径
skills-cli config add-agent my-tool .my-tool/skills --path ~/.config/my-tool/skills

# 使用 flag
skills-cli config add-agent --name my-tool --project-path .my-tool/skills
```

#### show-agent — 查看 agent 详情

```bash
skills-cli config show-agent workbuddy
```

输出示例：

```
  workbuddy
    path:          ~/.workbuddy/skills
    project_path:  .workbuddy/skills
    subscriptions: QQ邮箱, daily-report-assistant, obsidian-markdown
    resolved:      3 skills (subscriptions + project fallback)
```

- `path`：全局目录路径
- `project_path`：项目内相对路径
- `subscriptions`：该 agent 的全局订阅列表
- `resolved`：全局 push 时实际生效的 skill 数量

#### subscribe — 设置全局订阅

```bash
# 通过参数
skills-cli config subscribe workbuddy QQ邮箱 obsidian-markdown daily-report-assistant

# 通过 --skill flag
skills-cli config subscribe workbuddy --skill QQ邮箱 --skill obsidian-markdown
```

> ⚠️ subscribe 是**覆盖**操作，会替换已有的订阅列表。

#### unsubscribe — 清除全局订阅

```bash
skills-cli config unsubscribe workbuddy
```

清除后，该 agent 在全局 push 时将不同步任何 skill（除非有项目订阅）。

#### list-agents — 列出所有 agent

```bash
skills-cli config list-agents
```

#### remove-agent — 移除 agent

```bash
skills-cli config remove-agent my-tool
```

### 项目管理

#### add-project — 注册项目

```bash
# 注册项目并设置每个 agent 的订阅
skills-cli config add-project ~/my-app \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown" \
  --subscription "cursor=frontend-design"
```

`--subscription` 格式为 `agent=skill1+skill2`，可多次使用。

#### list-projects — 列出已注册项目

```bash
skills-cli config list-projects
```

#### remove-project — 移除项目

```bash
skills-cli config remove-project ~/my-app
```

### 同步配置

#### set-sync — 设置默认同步 agent

```bash
skills-cli config set-sync --agents workbuddy,trae-cn,opencode
```

无参数执行 `scan` 时，使用此列表决定扫描哪些 agent。`push` 和 `pull` 不再使用此配置，必须显式指定目标。

#### set-watch-direction — 设置 watch 方向

```bash
skills-cli config set-watch-direction push    # 中央 → Agent
skills-cli config set-watch-direction pull    # Agent → 中央
skills-cli config set-watch-direction both    # 双向
```

---

## 典型工作流

### 场景 1：单用户多 Agent

你有多个 AI agent（WorkBuddy、Trae、OpenCode），想给它们统一管理同一套 skill：

```bash
# 1. 安装 skill 到中央存储
skills-cli add vercel-labs/agent-skills --skill frontend-design

# 2. 给每个 agent 设置全局订阅
skills-cli config subscribe workbuddy frontend-design QQ邮箱
skills-cli config subscribe trae-cn frontend-design QQ邮箱
skills-cli config subscribe opencode frontend-design QQ邮箱

# 3. 推送到指定 agent
skills-cli push workbuddy
skills-cli push trae-cn
skills-cli push opencode

# 或者一次推送到所有
skills-cli push --all

# 4. 后续更新 skill 时
skills-cli update
skills-cli push --all
```

### 场景 2：项目级差异化订阅

不同项目需要不同的 skill 组合：

```bash
# 1. 注册项目
skills-cli config add-project ~/obsidian-vault \
  --subscription "workbuddy=QQ邮箱+obsidian-markdown+weekly-review" \
  --subscription "trae-cn=QQ邮箱+obsidian-markdown"

skills-cli config add-project ~/my-app \
  --subscription "workbuddy=frontend-design+code-review" \
  --subscription "cursor=frontend-design"

# 2. 推送到指定项目
skills-cli push --project ~/obsidian-vault
skills-cli push --project ~/my-app

# 3. 推送到所有（全局 + 项目）
skills-cli push --all
```

### 场景 3：从 Agent 目录收集手动创建的 Skill

在 agent 目录中手动创建了 skill，想纳入中央仓库统一管理：

```bash
# 从 agent 目录拉取所有 skill（不过滤订阅）
skills-cli pull -a cursor

# 拉取指定 skill
skills-cli pull -a cursor -s my-custom-skill

# 查看目录中的 skill 状态
skills-cli scan
```

### 场景 4：开发新 Skill 并实时同步

```bash
# 1. 创建 skill 模板
skills-cli init my-new-skill

# 2. 开启 watch 模式
skills-cli watch

# 3. 在另一个终端编辑 skill 文件
#    ~/.skills-cli/skills/my-new-skill/SKILL.md

# 4. 文件保存后自动推送到 agent 目录
```

---

## 支持的 Agent

Amp, Antigravity, Augment, Claude Code, OpenClaw, Cline, CodeBuddy, Codex, Command Code, Continue, Cortex, Crush, Cursor, Deep Agents, Droid, Firebender, Gemini CLI, GitHub Copilot, Goose, Junie, iFlow CLI, Kilo Code, Kimi CLI, Kiro CLI, Kode, MCPJam, Mistral Vibe, Mux, OpenCode, OpenHands, Pi, Qoder, Qwen Code, Replit, Roo Code, Trae, Trae CN, Warp, Windsurf, Zencoder, Neovate, Pochi, AdaL

---

## License

MIT
