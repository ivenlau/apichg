# apichg 方案设计

## 1. 项目概述

**apichg** 是一个命令行 TUI + CLI 双模式工具，用于统一管理和维护多个 AI Coding Agent（Claude Code、Codex、Gemini、OpenCode、Hermes、OpenClaw）的 API 配置。

参考项目：[cc-switch-cli](https://github.com/SaladDay/cc-switch-cli)

### 1.1 核心场景

- 统一管理多个 AI Coding Agent（Claude Code、Codex、Gemini、OpenCode、Hermes、OpenClaw）的 API 配置
- 在不同 Agent 之间切换不同 API 配置（个人/公司/备用 key）

### 1.2 设计原则

1. **Agent 维度管理**：以 AI Coding Agent 为核心，统一管理各 Agent 的 API 配置
2. **TUI 操作**：TUI 可流畅完成操作
3. **零配置启动**：自动检测已安装的 Agent，无需手动配置
4. **原子写入**：配置文件写入采用临时文件 + rename 模式，防止写入中断导致损坏
5. **安全同步**：仅对已初始化的 Agent 应用配置，避免意外创建配置目录
6. **环境冲突检测**：切换前自动检测系统环境变量冲突并提供解决方案

### 1.3 支持的 AI Coding Agent

| Agent | 配置文件 | 模型配置方式 |
|-------|---------|-------------|
| Claude Code | `~/.claude/settings.json` | settings.json 中指定模型 |
| OpenAI Codex | `~/.codex/config.toml` | config.toml 中指定模型 |
| Gemini | `~/.gemini/.env` + `~/.gemini/settings.json` | settings.json 中指定模型 |
| OpenCode | `~/.config/opencode/opencode.json` | opencode.json 中指定模型 |
| Hermes | `~/.hermes/config.yaml` | config.yaml 中指定模型 |
| OpenClaw | `~/.openclaw/openclaw.json` | openclaw.json 中指定模型 |

---

## 2. 架构设计

### 2.1 目录结构

```
apichg/
├── cmd/
│   └── apichg/
│       └── main.go
├── internal/
│   ├── cli/
│   │   ├── root.go
│   │   ├── provider.go
│   │   └── config.go
│   ├── tui/
│   │   ├── app.go
│   │   ├── route.go
│   │   ├── nav.go
│   │   ├── theme.go
│   │   ├── data.go
│   │   ├── overlay.go
│   │   ├── ui.go
│   │   ├── ui/
│   │   │   ├── header.go
│   │   │   ├── nav.go
│   │   │   ├── footer.go
│   │   │   ├── home.go
│   │   │   ├── providers.go
│   │   │   ├── provider_detail.go
│   │   │   ├── overlay.go
│   │   │   └── shared.go
│   │   ├── form/
│   │   │   └── provider_form.go
│   │   └── handlers/
│   │       ├── key.go
│   │       ├── nav.go
│   │       └── form.go
│   ├── provider/
│   │   ├── store.go
│   │   ├── model.go
│   │   ├── resolver.go
│   │   └── duplicator.go
│   ├── agent/
│   │   ├── registry.go
│   │   ├── base.go
│   │   ├── claude.go
│   │   ├── codex.go
│   │   ├── gemini.go
│   │   ├── opencode.go
│   │   ├── hermes.go
│   │   └── openclaw.go
│   ├── model/
│   │   ├── registry.go
│   │   └── resolver.go
│   ├── detect/
│   │   └── detector.go
│   ├── config/
│   │   ├── backup.go
│   │   └── common.go
│   └── env/
│       ├── conflict.go
│       └── tools.go
├── go.mod
├── go.sum
└── README.md
```

### 2.2 核心数据模型

```go
type Provider struct {
    ID          string            `json:"id" db:"id"`
    Name        string            `json:"name" db:"name"`
    Description string            `json:"description" db:"description"`
    Agents      []AgentConfig     `json:"agents" db:"-"`
    CreatedAt   time.Time         `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
}

type AgentConfig struct {
    AgentID     string            `json:"agent_id"`
    Enabled     bool              `json:"enabled"`
    APIKey      string            `json:"api_key"`
    BaseURL     string            `json:"base_url"`
    Models      []ModelConfig     `json:"models"`
    EnvVars     map[string]string `json:"env_vars"`
    ConfigData  map[string]any    `json:"config_data"`
}

type ModelConfig struct {
    ModelID     string  `json:"model_id"`
    Alias       string  `json:"alias"`
    Enabled     bool    `json:"enabled"`
    IsDefault   bool    `json:"is_default"`
    MaxTokens   int     `json:"max_tokens"`
    Temperature float64 `json:"temperature"`
}
```

### 2.3 存储方案

```
~/.config/apichg/
├── apichg.db
├── settings.json
└── backups/
```

数据库表结构：

```sql
CREATE TABLE providers (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE agent_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_id TEXT NOT NULL,
    agent_id TEXT NOT NULL,
    enabled BOOLEAN DEFAULT true,
    api_key TEXT,
    base_url TEXT,
    env_vars TEXT,
    config_data TEXT,
    FOREIGN KEY (provider_id) REFERENCES providers(id)
);

CREATE TABLE model_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_config_id INTEGER NOT NULL,
    model_id TEXT NOT NULL,
    alias TEXT,
    enabled BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false,
    max_tokens INTEGER,
    temperature REAL,
    FOREIGN KEY (agent_config_id) REFERENCES agent_configs(id)
);
```

---

## 3. TUI 界面设计

### 3.1 整体布局

```
┌─────────────────────────────────────────────────────────────────────┐
│ Header: [apichg]  Claude ▾  |  Provider: personal-api     [?] [q] │
├──────────┬──────────────────────────────────────────────────────────┤
│          │                                                          │
│ Nav      │  Content Area                                            │
│          │                                                          │
│ ● Home   │  (根据当前 Route 渲染不同内容)                             │
│ ○ Provider│                                                         │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
│          │                                                          │
├──────────┴──────────────────────────────────────────────────────────┤
│ Footer: Claude Code | sonnet-4 (default) | [?] Help                 │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.2 Route 定义

```go
type Route int

const (
    RouteHome Route = iota
    RouteProvider
    RouteProviderDetail
)

type NavItem int

const (
    NavHome NavItem = iota
    NavProvider
    NavExit
)
```

### 3.3 Home 视图

```
┌─────────────────────────────────────────────────────────────────────┐
│ Header: [apichg]  Claude ▾  |  Provider: personal-api     [?] [q] │
├──────────┬──────────────────────────────────────────────────────────┤
│          │                                                          │
│ ● Home   │  Claude Code - personal-api                              │
│          │                                                          │
│ ○ Provider│  ┌─ API Configuration ────────────────────────────────┐ │
│          │  │ API Key:    sk-ant-xxxx...xxxx (masked)              │ │
│          │  │ Base URL:   https://api.anthropic.com                │ │
│          │  │ Status:     ✓ Configured                             │ │
│          │  └────────────────────────────────────────────────────┘ │
│          │                                                          │
│          │  ┌─ Default Model ────────────────────────────────────┐ │
│          │  │ Model:      claude-sonnet-4                          │ │
│          │  │ Status:     ✓ Active                                │ │
│          │  └────────────────────────────────────────────────────┘ │
│          │                                                          │
│          │  [e] Edit Provider  [Tab] Switch Agent                   │
│          │                                                          │
├──────────┴──────────────────────────────────────────────────────────┤
│  [↑↓] Navigate  [Enter] Action  [Tab] Switch Agent  [?] Help       │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.4 Provider 视图

```
┌─────────────────────────────────────────────────────────────────────┐
│ Header: [apichg]  Claude ▾  |  Provider: personal-api     [?] [q] │
├──────────┬──────────────────────────────────────────────────────────┤
│          │                                                          │
│ Home     │  Claude Code - Provider Management                       │
│          │                                                          │
│ ● Provider│ ┌─ Available Providers ──────────────────────────────┐ │
│          │  │  ● personal-api  ← current                          │ │
│          │  │    API Key: sk-ant-xxxx...xxxx                      │ │
│          │  │    Base URL: https://api.anthropic.com              │ │
│          │  ├────────────────────────────────────────────────────┤ │
│          │  │  ○ work-api                                         │ │
│          │  │    API Key: sk-ant-yyyy...yyyy                      │ │
│          │  │    Base URL: https://proxy.company.com              │ │
│          │  ├────────────────────────────────────────────────────┤ │
│          │  │  ○ free-tier                                        │ │
│          │  │    API Key: sk-ant-zzzz...zzzz                      │ │
│          │  │    Base URL: https://api.anthropic.com              │ │
│          │  └────────────────────────────────────────────────────┘ │
│          │                                                          │
│          │ [Enter] Switch  [e] Edit  [n] New  [d] Delete            │
│          │ [c] Clone  [/] Search                                    │
│          │                                                          │
├──────────┴──────────────────────────────────────────────────────────┤
│  [↑↓] Navigate  [Enter] Switch Provider  [Tab] Switch Agent        │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.5 Provider Detail 视图

```
┌─────────────────────────────────────────────────────────────────────┐
│ Header: [apichg]  Claude ▾  |  Provider: personal-api     [?] [q] │
├──────────┬──────────────────────────────────────────────────────────┤
│          │                                                          │
│ Home     │  Edit Provider: personal-api                    [Save]   │
│          │                                                          │
│ ● Provider│ Name:        [personal-api                   ]          │
│          │ Description: [Personal API keys              ]          │
│          │                                                          │
│          │ API Key:     [sk-ant-api03-xxxxx           ] [Show]    │
│          │ Base URL:    [https://api.anthropic.com     ]           │
│          │                                                          │
│          │ ┌─ Available Models ──────────────────────────────────┐ │
│          │ │  ✓ claude-sonnet-4            (default)              │ │
│          │ │  ✓ claude-haiku-3.5                                   │ │
│          │ │  ○ claude-opus-4                                      │ │
│          │ └────────────────────────────────────────────────────┘ │
│          │                                                          │
│          │ [↑↓] Navigate  [Space] Toggle  [Tab] Field              │
│          │ [Enter] Set Default  [Esc] Back                         │
│          │                                                          │
├──────────┴──────────────────────────────────────────────────────────┤
│  [Tab] Field  [↑↓] Navigate  [Space] Toggle  [Enter] Set Default   │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.6 Overlay - 确认对话框

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                     │
│          ┌─────────────────────────────────────────┐                │
│          │  Switch Provider                        │                │
│          │                                         │                │
│          │  Current: personal-api                  │                │
│          │  Target:  work-api                      │                │
│          │                                         │                │
│          │  This will update Claude Code config:   │                │
│          │  ✓ ~/.claude/settings.json              │                │
│          │                                         │                │
│          │  [Confirm]  [Cancel]                    │                │
│          └─────────────────────────────────────────┘                │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.7 Toast 通知

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
│                                                                     │
├─────────────────────────────────────────────────────────────────────┤
│ ✓ Provider switched: work-api → personal-api (Claude Code)          │
└─────────────────────────────────────────────────────────────────────┘
```

### 3.8 Theme 系统

```go
type Theme struct {
    Accent  Color
    OK      Color
    Warn    Color
    Err     Color
    Dim     Color
    Comment Color
    Cyan    Color
    Surface Color
}

var AgentThemes = map[string]Theme{
    "claude":   {Accent: Cyan},    // #8be9fd
    "codex":    {Accent: Green},   // #50fa7b
    "gemini":   {Accent: Pink},    // #ff79c6
    "opencode": {Accent: Orange},  // #ffb86c
    "hermes":   {Accent: Yellow},  // #f1fa8c
    "openclaw": {Accent: Purple},  // #bd93f9
}
```

### 3.9 Filter Bar

按 `/` 激活搜索栏，支持过滤当前 Agent 的 Provider。

---

## 4. CLI 接口

```bash
apichg [command]

# Provider 管理
apichg provider list                    # 列出所有 provider
apichg provider list --app claude       # 列出指定 agent 的 provider
apichg provider current                 # 显示当前 provider
apichg provider current --app claude    # 显示指定 agent 的当前 provider
apichg provider status                  # 显示所有 agent 的 provider 状态
apichg provider switch <id>             # 切换 provider（应用到所有 agent）
apichg provider switch <id> --app claude # 仅切换指定 agent 的 provider
apichg provider add                     # 添加 provider（交互式）
apichg provider edit <id>               # 编辑 provider（交互式）
apichg provider duplicate <id>          # 复制 provider
apichg provider delete <id>             # 删除 provider
apichg provider export <id>             # 导出 provider 配置
apichg provider import <path>           # 导入 provider
apichg provider sync                    # 同步配置到所有 agent 的实时文件
apichg provider sync --app claude       # 仅同步到指定 agent 的实时文件

# 快捷操作
apichg use <provider-id>                # 快捷切换
apichg use <provider-id> --app claude   # 仅切换指定 agent

# 配置管理
apichg config show                      # 显示配置
apichg config path                      # 显示配置文件路径
apichg config backup                    # 备份配置
apichg config restore                   # 交互式恢复

# 环境检测
apichg env check                        # 检查环境冲突
apichg env check --app claude           # 检查指定 agent 的冲突
apichg env tools                        # 检查本地 CLI 工具

# 全局 flags
--app <agent>                           # 指定 agent
--project, -p                           # 指定项目目录
--quiet, -q                             # 静默输出
--json                                  # JSON 输出
```

---

## 5. 工作流程

### 5.1 首次使用

```bash
$ apichg
# 1. 检测当前系统已安装的 AI Coding Agent
# 2. 检查环境变量冲突
# 3. 引导创建第一个 Provider
# 4. 显示 TUI 首页
```

### 5.2 切换 Provider

```bash
# TUI 模式
$ apichg
# 首页 → 选择 provider → Enter → 确认 → 应用

# CLI 模式
$ apichg use work-api
✓ Switched to provider: work-api
  Claude Code: sonnet-4 (default)
  Codex: o3 (default)
  Gemini: gemini-2.5-pro (default)

# 仅切换指定 Agent
$ apichg use work-api --app claude
✓ Switched to provider: work-api (Claude Code only)
```

### 5.3 配置应用机制

1. **读取**当前 provider 的配置
2. **备份**各 Agent 的原配置文件
3. **原子写入**新配置
4. **仅对已初始化的 Agent 应用配置**
5. **显示** Toast 通知

---

## 6. 技术选型

### 6.1 语言：Go

- 编译为单个二进制
- 跨平台（Windows/macOS/Linux）
- TUI 生态成熟（Bubble Tea）
- 性能好，启动快

### 6.2 依赖库

| 库 | 用途 |
|---|------|
| bubbletea | TUI 核心框架 |
| lipgloss | 样式定义 |
| bubbles | UI 组件 |
| cobra | CLI 命令框架 |
| go-sqlite3 | SQLite 存储 |

---

## 7. 安全考虑

### 7.1 API Key 保护

- 数据库文件权限设置为 `0600`
- TUI 中默认隐藏 API Key
- 不在日志中输出完整 API Key
- 提供 `.gitignore` 模板

### 7.2 备份机制

- 修改配置前自动备份
- 备份保留最近 10 个，自动轮转
- 支持手动备份和恢复

### 7.3 原子写入

```go
// 写入流程
1. 创建临时文件
2. 写入新内容
3. fsync
4. rename 到目标文件
```

### 7.4 安全同步

```go
if !agent.IsInitialized() {
    log.Warn("Skipping sync for uninitialized app: " + agent.Name)
    continue
}
```

### 7.5 环境冲突检测

```bash
$ apichg env check --app claude
⚠️  Environment variable conflict detected:
  ANTHROPIC_API_KEY is set in ~/.zshrc
  This may override apichg's configuration.
```

---

## 8. 实现计划

### Phase 1：核心功能（MVP）
- [ ] SQLite 存储层
- [ ] Provider CRUD
- [ ] 基础 TUI 框架
- [ ] Home 视图
- [ ] Provider 视图
- [ ] Provider Detail 视图
- [ ] Claude Code 适配器
- [ ] CLI 模式
- [ ] 原子写入
- [ ] 安全同步
- [ ] 配置备份与恢复
- [ ] 环境冲突检测

### Phase 2：多 Agent 支持
- [ ] Codex 适配器
- [ ] OpenCode 适配器
- [ ] Gemini 适配器
- [ ] Hermes 适配器
- [ ] OpenClaw 适配器
- [ ] Agent 自动检测

### Phase 3：增强功能
- [ ] Toast 通知
- [ ] Filter Bar 搜索
- [ ] Provider 复制
- [ ] Provider 导入/导出
- [ ] 主题系统

### Phase 4：发布准备
- [ ] 跨平台构建
- [ ] 安装脚本
- [ ] 文档完善
- [ ] CI/CD 流水线

---

## 9. 示例配置

### 9.1 Provider 配置示例

```json
{
  "id": "personal",
  "name": "personal-api",
  "description": "Personal API keys",
  "agents": [
    {
      "agent_id": "claude",
      "enabled": true,
      "api_key": "sk-ant-api03-xxxxx",
      "base_url": "https://api.anthropic.com",
      "models": [
        {
          "model_id": "claude-sonnet-4",
          "alias": "sonnet",
          "enabled": true,
          "is_default": true
        }
      ]
    },
    {
      "agent_id": "codex",
      "enabled": true,
      "api_key": "sk-proj-xxxxx",
      "models": [
        {
          "model_id": "o3",
          "enabled": true,
          "is_default": true
        }
      ]
    }
  ]
}
```

---

## 10. 与 cc-switch-cli 对比

| 特性 | apichg | cc-switch-cli |
|------|--------|---------------|
| **基础功能** | | |
| 语言 | Go | Rust |
| TUI 框架 | Bubble Tea | ratatui |
| 存储 | SQLite | SQLite |
| Model 级配置 | ✓ | ✓ |
| 原子写入 | ✓ | ✓ |
| 安全同步 | ✓ | ✓ |
| **支持的 Agent** | | |
| Claude Code | ✓ | ✓ |
| OpenAI Codex | ✓ | ✓ |
| Gemini | ✓ | ✓ |
| OpenCode | ✓ | ✓ |
| Hermes | ✓ | ✓ |
| OpenClaw | ✓ | ✓ |
| **Provider 管理** | | |
| 基础 CRUD | ✓ | ✓ |
| Provider 复制 | ✓ | ✓ |
| 配置导出/导入 | ✓ | ✓ |
| **配置管理** | | |
| 备份与恢复 | ✓ | ✓ |
| **环境检测** | ✓ | ✓ |

### 10.1 apichg 的差异化优势

1. **Go 语言生态**：更好的跨平台支持
2. **Bubble Tea TUI**：更现代的 TUI 框架
3. **Cobra CLI**：更强大的 CLI 命令框架
4. **模块化设计**：便于扩展

### 10.2 参考 cc-switch-cli 的设计

1. **SQLite 存储**：核心数据存储方案
2. **原子写入**：临时文件 + rename 模式
3. **安全同步**：跳过未初始化的 Agent
4. **环境冲突检测**：检测系统环境变量冲突
