# apichg UI 设计文档

## 1. 设计理念

### 1.1 设计目标

**专业感 × 美观性 × 高效交互**

- **专业感**：作为开发者工具，界面需要传达专业、可靠的感觉
- **美观性**：突破传统 TUI 的单调感，提供视觉愉悦的体验
- **高效交互**：减少操作步骤，快捷键覆盖所有常用操作

### 1.2 设计风格

**Neo-Brutalist Terminal**

- 结合现代设计美学与终端的原始质感
- 使用微妙的渐变和阴影创造层次感
- 保留终端的简洁，但增加视觉丰富度
- 参考：Charmbracelet 的 Soft Serve 和 Glow 项目

### 1.3 色彩哲学

每个 Agent 拥有独特的品牌色，切换 Agent 时整个界面色调随之变化，提供强烈的视觉反馈和归属感。

---

## 2. 视觉设计系统

### 2.1 调色板

#### 全局色

```go
var GlobalColors = struct {
    // 背景色
    Background    string  // #1a1b26 - 深邃的午夜蓝
    Surface       string  // #24283b - 表面色
    SurfaceHover  string  // #2f3348 - 悬停表面色
    Overlay       string  // #414868 - 遮罩色
    
    // 文字色
    Text          string  // #c0caf5 - 主文字色（柔和蓝白）
    TextDim       string  // #565f89 - 次要文字
    TextMuted     string  // #3b4261 - 更淡的文字
    
    // 功能色
    Success       string  // #9ece6a - 成功/启用
    Warning       string  // #e0af68 - 警告
    Error         string  // #f7768e - 错误/禁用
    Info          string  // #7aa2f7 - 信息/链接
    
    // 边框色
    Border        string  // #3b4261 - 默认边框
    BorderActive  string  // #7aa2f7 - 活动边框
}{
    Background:    "#1a1b26",
    Surface:       "#24283b",
    SurfaceHover:  "#2f3348",
    Overlay:       "#414868",
    Text:          "#c0caf5",
    TextDim:       "#565f89",
    TextMuted:     "#3b4261",
    Success:       "#9ece6a",
    Warning:       "#e0af68",
    Error:         "#f7768e",
    Info:          "#7aa2f7",
    Border:        "#3b4261",
    BorderActive:  "#7aa2f7",
}
```

#### Agent 品牌色

```go
var AgentBrandColors = map[string]AgentColors{
    "claude": {
        Primary:    "#d4a574",  // 暖棕色 - Claude 的温暖感
        Secondary:  "#e8c9a0",  // 浅棕
        Gradient:   []string{"#d4a574", "#b8860b"},  // 棕色渐变
        Accent:     "#ffd700",  // 金色点缀
        Icon:       "🤖",
    },
    "codex": {
        Primary:    "#00d4aa",  // 翠绿色 - Codex 的科技感
        Secondary:  "#00f5c4",  // 浅绿
        Gradient:   []string{"#00d4aa", "#00a878"},  // 绿色渐变
        Accent:     "#00ffff",  // 青色点缀
        Icon:       "⚡",
    },
    "gemini": {
        Primary:    "#4285f4",  // Google 蓝
        Secondary:  "#669df6",  // 浅蓝
        Gradient:   []string{"#4285f4", "#1a73e8"},  // 蓝色渐变
        Accent:     "#ea4335",  // Google 红点缀
        Icon:       "✨",
    },
    "opencode": {
        Primary:    "#ff6b35",  // 活力橙
        Secondary:  "#ff8c5a",  // 浅橙
        Gradient:   []string{"#ff6b35", "#e85d26"},  // 橙色渐变
        Accent:     "#ffd700",  // 金色点缀
        Icon:       "🔥",
    },
    "hermes": {
        Primary:    "#c084fc",  // 梦幻紫
        Secondary:  "#d8b4fe",  // 浅紫
        Gradient:   []string{"#c084fc", "#a855f7"},  // 紫色渐变
        Accent:     "#e879f9",  // 粉紫点缀
        Icon:       "🦋",
    },
    "openclaw": {
        Primary:    "#f472b6",  // 机械粉
        Secondary:  "#f9a8d4",  // 浅粉
        Gradient:   []string{"#f472b6", "#ec4899"},  // 粉色渐变
        Accent:     "#fbbf24",  // 黄色点缀
        Icon:       "🦾",
    },
}

type AgentColors struct {
    Primary    string
    Secondary  string
    Gradient   []string
    Accent     string
    Icon       string
}
```

### 2.2 字体规范

```go
var Typography = struct {
    // 字体族
    Mono        string  // 代码/数据
    Display     string  // 标题/品牌
    
    // 字号
    TitleLg     int     // 24 - 页面标题
    TitleMd     int     // 18 - 区块标题
    TitleSm     int     // 14 - 列表项标题
    Body        int     // 12 - 正文
    Caption     int     // 10 - 辅助说明
    Tiny        int     // 8  - 标记/徽章
}{
    Mono:    "JetBrains Mono, Fira Code, Cascadia Code",
    Display: "Space Grotesk, Inter",
    TitleLg: 24,
    TitleMd: 18,
    TitleSm: 14,
    Body:    12,
    Caption: 10,
    Tiny:    8,
}
```

### 2.3 间距系统

```go
var Spacing = struct {
    XS   int  // 2
    SM   int  // 4
    MD   int  // 8
    LG   int  // 12
    XL   int  // 16
    XXL  int  // 24
    XXXL int  // 32
}{
    XS:   2,
    SM:   4,
    MD:   8,
    LG:   12,
    XL:   16,
    XXL:  24,
    XXXL: 32,
}
```

### 2.4 圆角规范

```go
var BorderRadius = struct {
    SM   int  // 2 - 小组件
    MD   int  // 4 - 按钮/输入框
    LG   int  // 6 - 卡片
    XL   int  // 8 - 大面板
}{
    SM:   2,
    MD:   4,
    LG:   6,
    XL:   8,
}
```

---

## 3. 组件设计

### 3.1 Header 组件

**设计要点：**
- 品牌标识 + Agent 切换器 + Provider 信息
- Agent 切换时有平滑的渐变过渡效果
- 当前 Agent 名称使用品牌色高亮

```
┌─────────────────────────────────────────────────────────────────────┐
│  ◆ apichg    Claude ▾    │  personal-api                [?] [q]   │
│  └─────────────────────┘    └────────────────────────────────────┘ │
│   Logo区域              Agent选择器       Provider信息    帮助/退出   │
└─────────────────────────────────────────────────────────────────────┘
```

**交互细节：**
1. 点击 Agent 名称展开下拉菜单，背景有毛玻璃效果
2. 选中新 Agent 时，整个 Header 的 accent 色有 300ms 渐变动画
3. Provider 名称支持横向滚动（当名称过长时）
4. `[?]` 和 `[q]` 始终可见，使用 dim 色

### 3.2 Navigation 组件

**设计要点：**
- 左侧固定宽度（24 字符）
- 使用圆点 + 文字表示选中状态
- 当前活动项使用品牌色高亮
- 支持滚动（当菜单项超出屏幕高度时）

```
│          │
│ ● Home   │  ← 活动项：品牌色圆点 + 品牌色文字
│ ○ Provider│  ← 非活动项：dim 色圆点 + 次要文字
│ ○ MCP    │
│ ○ Prompts│
│ ○ Skills │
│ ○ Sessions│
│ ○ Auth   │
│ ○ Proxy  │
│ ○ Env    │
│ ○ Config │
│ ○ Settings│
│          │
│ ──────── │  ← 分隔线
│ [?] Help │  ← 底部固定项
```

**交互细节：**
1. `↑↓` 键移动选择，当前项有背景色变化
2. `Enter` 或数字键 `1-9` 直接跳转
3. 活动项左侧有 2 字符宽的色条（使用品牌色）
4. 非活动项 hover 时有微妙的背景色变化

### 3.3 Content Card 组件

**设计要点：**
- 使用圆角边框
- 标题栏有微妙的渐变背景
- 内容区有内边距
- 支持多种状态样式

```
┌─────────────────────────────────────────────────────────────────────┐
│  ┌─ Claude Code ─────────────────────────────────────────────────┐  │
│  │  ═══════════════════════════════════════════════════════════  │  │
│  │                                                                │  │
│  │  API Key:    sk-ant-xxxx...xxxx (masked)                       │  │
│  │  Base URL:   https://api.anthropic.com                         │  │
│  │  Status:     ✓ Configured                                      │  │
│  │                                                                │  │
│  └────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

**状态变体：**

```go
// 卡片状态
type CardState int

const (
    CardDefault  CardState = iota  // 默认：Border 色边框
    CardActive                      // 活动：品牌色边框 + 浅色背景
    CardSuccess                     // 成功：Success 色边框
    CardWarning                     // 警告：Warning 色边框
    CardError                       // 错误：Error 色边框
    CardDisabled                    // 禁用：Muted 色文字
)
```

### 3.4 Table 组件

**设计要点：**
- 表头使用加粗文字 + 底部边框
- 行悬停时有背景色变化
- 选中行使用品牌色左边框
- 支持排序（列头可点击）

```
┌─────────────────────────────────────────────────────────────────────┐
│  Name                    │  Type     │  Status  │  Actions         │
│  ════════════════════════│═══════════│══════════│══════════════════│
│ ● personal-api           │  Primary  │  ✓ Active│  [e] [d] [c]     │
│ ○ work-api               │  Proxy    │  ○ Inactive│ [e] [d] [c]   │
│ ○ free-tier              │  Free     │  ○ Inactive│ [e] [d] [c]   │
│                                                                      │
│  ─────────────────────────────────────────────────────────────────  │
│  3 providers  │  1 active  │  [n] New  │  [/] Search                │
└─────────────────────────────────────────────────────────────────────┘
```

**交互细节：**
1. 选中行左侧有 1 字符宽的品牌色竖线
2. 行悬停时背景色从 `Surface` 变为 `SurfaceHover`
3. 列头使用 `TextDim` 色，加粗
4. 分页器显示在底部

### 3.5 Form Input 组件

**设计要点：**
- 使用方括号包裹输入区域
- 标签在左侧，右对齐
- 输入时有光标闪烁动画
- 错误状态有红色边框 + 错误提示

```
  Name:        [personal-api                  ]
  Description: [Personal API keys             ]
  API Key:     [sk-ant-xxxxx                  ] [Show]
  Base URL:    [https://api.anthropic.com     ]
```

**状态变体：**

```go
// 输入框状态
type InputState int

const (
    InputDefault  InputState = iota  // 默认
    InputFocus                        // 聚焦：品牌色边框 + 光标闪烁
    InputError                        // 错误：Error 色边框 + 错误提示
    InputDisabled                     // 禁用：Muted 色背景
)
```

### 3.6 Button 组件

**设计要点：**
- 使用方括号包裹
- 主要按钮使用品牌色背景
- 次要按钮使用透明背景 + 边框
- 悬停时有背景色变化

```
  [Save]    ← 主要按钮：品牌色背景
  [Cancel]  ← 次要按钮：透明背景
  [Delete]  ← 危险按钮：Error 色背景
```

**交互细节：**
1. 悬停时背景色加深 10%
2. 点击时有短暂的缩放动画（0.95 → 1.0）
3. 禁用时背景色变为 `Surface`，文字变为 `TextMuted`

### 3.7 Status Badge 组件

**设计要点：**
- 使用圆角矩形
- 不同状态使用不同颜色
- 内置图标

```
  ✓ Active    ← Success 色
  ○ Inactive  ← Dim 色
  ⚠ Warning   ← Warning 色
  ✗ Error     ← Error 色
  ● Default   ← Info 色
```

### 3.8 Toast 通知组件

**设计要点：**
- 从底部滑入
- 使用半透明背景
- 支持多种类型（success, error, warning, info）
- 3 秒后自动消失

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

**动画细节：**
1. 入场：从底部滑入 + 淡入（300ms）
2. 退场：淡出 + 向上滑动（200ms）
3. 背景使用 `Background` 色 + 80% 不透明度

### 3.9 Modal 对话框组件

**设计要点：**
- 居中显示
- 使用半透明遮罩
- 圆角边框
- 标题 + 内容 + 按钮区

```
┌─────────────────────────────────────────────────────────────────────┐
│  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
│  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
│  ░░░                                                            ░░░ │
│  ░░░  ┌──────────────────────────────────────────────────────┐  ░░░ │
│  ░░░  │  Switch Provider                                      │  ░░░ │
│  ░░░  │  ══════════════════════════════════════════════════   │  ░░░ │
│  ░░░  │                                                       │  ░░░ │
│  ░░░  │  Current:  personal-api                               │  ░░░ │
│  ░░░  │  Target:   work-api                                   │  ░░░ │
│  ░░░  │                                                       │  ░░░ │
│  ░░░  │  This will update:                                    │  ░░░ │
│  ░░░  │  ✓ ~/.claude/settings.json                            │  ░░░ │
│  ░░░  │  ✓ ~/.codex/config.toml                               │  ░░░ │
│  ░░░  │                                                       │  ░░░ │
│  ░░░  │  [Confirm]                    [Cancel]                │  ░░░ │
│  ░░░  └──────────────────────────────────────────────────────┘  ░░░ │
│  ░░░                                                            ░░░ │
│  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
│  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
└─────────────────────────────────────────────────────────────────────┘
```

**动画细节：**
1. 遮罩：淡入（200ms）
2. 对话框：从中心缩放 + 淡入（300ms）
3. 退场：反向动画

### 3.10 Search Bar 组件

**设计要点：**
- 按 `/` 激活
- 使用放大镜图标
- 实时过滤内容
- 支持 ESC 关闭

```
┌─────────────────────────────────────────────────────────────────────┐
│  🔍 [sonnet_____________________________]              [ESC]        │
├─────────────────────────────────────────────────────────────────────┤
│  (内容根据搜索词实时过滤)                                              │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 4. 动画设计

### 4.1 过渡动画规范

```go
var Animation = struct {
    DurationFast    time.Duration  // 100ms - 微交互
    DurationNormal  time.Duration  // 200ms - 普通过渡
    DurationSlow    time.Duration  // 300ms - 复杂动画
    DurationSlower  time.Duration  // 500ms - 页面切换
    
    // 缓动函数
    EasingDefault   string  // ease-out
    EasingBounce    string  // cubic-bezier(0.68, -0.55, 0.265, 1.55)
    EasingSmooth    string  // cubic-bezier(0.4, 0, 0.2, 1)
}{
    DurationFast:    100 * time.Millisecond,
    DurationNormal:  200 * time.Millisecond,
    DurationSlow:    300 * time.Millisecond,
    DurationSlower:  500 * time.Millisecond,
    EasingDefault:   "ease-out",
    EasingBounce:    "cubic-bezier(0.68, -0.55, 0.265, 1.55)",
    EasingSmooth:    "cubic-bezier(0.4, 0, 0.2, 1)",
}
```

### 4.2 具体动画效果

#### Agent 切换动画

```
1. Header 背景色渐变（300ms）
2. Nav 菜单项颜色渐变（200ms）
3. Content 区域淡入淡出（200ms）
4. Footer 状态更新（即时）
```

#### 页面切换动画

```
1. 当前页面淡出 + 向左滑动（200ms）
2. 新页面淡入 + 从右滑入（200ms）
3. Nav 指示器移动（100ms）
```

#### 列表项选中动画

```
1. 背景色变化（100ms）
2. 左侧色条出现（100ms）
3. 文字颜色变化（100ms）
```

#### 按钮点击动画

```
1. 背景色加深（50ms）
2. 缩放到 0.95（50ms）
3. 恢复原始大小（100ms）
```

#### Toast 通知动画

```
入场：
1. 从底部滑入 + 淡入（300ms）

退场：
1. 淡出 + 向上滑动（200ms）
```

### 4.3 加载状态动画

```go
// 加载指示器
var LoadingSpinner = []string{
    "⠋",
    "⠙",
    "⠹",
    "⠸",
    "⠼",
    "⠴",
    "⠦",
    "⠧",
    "⠇",
    "⠏",
}

// 骨架屏效果
var SkeletonChars = struct {
    Line    string  // ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
    Circle  string  // ●●●●●●●●
    Block   string  // ▓▓▓▓▓▓▓▓▓▓▓▓
}{
    Line:    "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━",
    Circle:  "●●●●●●●●",
    Block:   "▓▓▓▓▓▓▓▓▓▓▓▓",
}
```

---

## 5. 交互设计

### 5.1 快捷键映射

#### 全局快捷键

| 按键 | 功能 | 描述 |
|------|------|------|
| `1-9` | 切换 Nav | 直接跳转到对应菜单项 |
| `Tab` | 切换 Agent | 在 Agent 之间循环切换 |
| `Shift+Tab` | 反向切换 Agent | 反向循环 |
| `/` | 搜索 | 激活搜索栏 |
| `Esc` | 返回/关闭 | 返回上一级或关闭弹窗 |
| `?` | 帮助 | 显示快捷键帮助 |
| `q` | 退出 | 退出应用 |
| `Ctrl+c` | 强制退出 | 强制退出应用 |

#### Nav 快捷键

| 按键 | 功能 |
|------|------|
| `↑/k` | 上移 |
| `↓/j` | 下移 |
| `Enter` | 进入选中项 |
| `g` | 跳转到顶部 |
| `G` | 跳转到底部 |

#### Provider 视图快捷键

| 按键 | 功能 |
|------|------|
| `Enter` | 切换到选中 Provider |
| `e` | 编辑 Provider |
| `n` | 新建 Provider |
| `d` | 删除 Provider |
| `c` | 复制 Provider |
| `t` | 延迟测试 |
| `S` | 流式健康检查 |
| `E` | 导出 Provider |
| `/` | 搜索 Provider |

#### MCP 视图快捷键

| 按键 | 功能 |
|------|------|
| `Space` | 启用/禁用 MCP 服务器 |
| `Enter` | 编辑 MCP 服务器 |
| `n` | 新建 MCP 服务器 |
| `d` | 删除 MCP 服务器 |
| `S` | 同步到实时配置 |
| `I` | 从实时配置导入 |
| `/` | 搜索 MCP 服务器 |

#### Prompts 视图快捷键

| 按键 | 功能 |
|------|------|
| `Space` | 激活/停用 Prompt |
| `Enter` | 编辑 Prompt |
| `n` | 新建 Prompt |
| `d` | 删除 Prompt |
| `/` | 搜索 Prompt |

#### Skills 视图快捷键

| 按键 | 功能 |
|------|------|
| `Enter` | 查看 Skill 详情 |
| `i` | 安装 Skill |
| `u` | 卸载 Skill |
| `d` | 发现 Skills |
| `m` | 搜索市场 |
| `r` | 管理仓库 |
| `/` | 搜索 Skills |

#### Sessions 视图快捷键

| 按键 | 功能 |
|------|------|
| `Enter` | 查看会话详情 |
| `r` | 恢复会话 |
| `d` | 删除会话 |
| `S` | 同步用量统计 |
| `/` | 搜索会话 |

### 5.2 鼠标交互

```go
// 支持的鼠标事件
type MouseEvent int

const (
    MouseClick     MouseEvent = iota  // 单击
    MouseDoubleClick                   // 双击
    MouseHover                         // 悬停
    MouseScrollUp                      // 向上滚动
    MouseScrollDown                    // 向下滚动
)

// 鼠标交互区域
var MouseRegions = map[string]Region{
    "header_agent":    {X: 12, Y: 0, Width: 20, Height: 1},  // Agent 选择器
    "header_provider": {X: 40, Y: 0, Width: 30, Height: 1},  // Provider 信息
    "nav_items":       {X: 0, Y: 2, Width: 20, Height: 12},  // Nav 菜单项
    "content":         {X: 22, Y: 2, Width: 60, Height: 18}, // 内容区域
    "footer":          {X: 0, Y: 21, Width: 80, Height: 1},  // Footer
}
```

### 5.3 焦点管理

```go
// 焦点区域
type FocusArea int

const (
    FocusNav     FocusArea = iota  // Nav 菜单
    FocusContent                    // 内容区域
    FocusInput                      // 输入框
    FocusModal                      // 模态框
    FocusSearch                     // 搜索栏
)

// 焦点切换规则
var FocusRules = map[FocusArea][]FocusArea{
    FocusNav:     {FocusContent},
    FocusContent: {FocusNav, FocusInput},
    FocusInput:   {FocusContent},
    FocusModal:   {FocusContent},
    FocusSearch:  {FocusContent},
}
```

---

## 6. 布局设计

### 6.1 响应式断点

```go
var Breakpoints = struct {
    Compact   int  // < 80 字符 - 紧凑模式
    Normal    int  // 80-120 字符 - 正常模式
    Wide      int  // > 120 字符 - 宽屏模式
}{
    Compact: 80,
    Normal:  120,
    Wide:    120,
}
```

### 6.2 布局模式

#### 紧凑模式（< 80 字符）

```
┌─────────────────────────────────────┐
│ [apichg] Claude ▾  │ [?] [q]       │
├─────────┬───────────────────────────┤
│ ● Home  │  Claude Code              │
│ ○ Prov  │  personal-api             │
│ ○ Mod   │                           │
│ ○ MCP   │  API Key: sk-ant-...      │
│ ○ Pro   │  Status: ✓                │
│ ○ Skl   │                           │
│ ○ Ssn   │  [e] Edit  [m] MCP        │
│ ○ Cfg   │                           │
│ ○ Set   │                           │
├─────────┴───────────────────────────┤
│ sonnet-4 │ MCP: 3 │ [↑↓] [Enter]   │
└─────────────────────────────────────┘
```

#### 正常模式（80-120 字符）

```
┌─────────────────────────────────────────────────────────────────────┐
│  ◆ apichg    Claude ▾    │  personal-api                [?] [q]   │
├──────────┬──────────────────────────────────────────────────────────┤
│          │                                                          │
│ ● Home   │  Claude Code - personal-api                              │
│ ○ Provider│  ┌─ API Configuration ──────────────────────────────┐  │
│ ○ MCP    │  │ API Key:    sk-ant-xxxx...xxxx                     │  │
│ ○ Prompts│  │ Status:     ✓ Configured                           │  │
│ ○ Skills │  └────────────────────────────────────────────────────┘  │
│ ○ Sessions│                                                         │
│ ○ Auth   │  [e] Edit Provider  [m] MCP  [p] Prompts                │
│ ○ Proxy  │                                                          │
│ ○ Env    │                                                          │
│ ○ Config │                                                          │
│ ○ Settings│                                                         │
├──────────┴──────────────────────────────────────────────────────────┤
│  Claude Code │ sonnet-4 │ MCP: 3 │ [↑↓] Navigate  [Enter] Action   │
└─────────────────────────────────────────────────────────────────────┘
```

#### 宽屏模式（> 120 字符）

```
┌──────────────────────────────────────────────────────────────────────────────────────────────────┐
│  ◆ apichg                          Claude ▾              │  personal-api               [?] [q]  │
├──────────────┬───────────────────────────────────────────┬───────────────────────────────────────┤
│              │                                           │                                       │
│ ● Home       │  Claude Code - personal-api               │  Quick Actions                        │
│ ○ Provider   │                                           │  ┌──────────────────────────────────┐  │
│ ○ MCP        │  │ API Key:    sk-ant-xxxx...xxxx       │  │  │ [m] MCP Servers (3 active)       │  │
│ ○ Prompts    │  │ Base URL:   https://api.anthropic.com│  │  │ [p] Prompts (2 presets)          │  │
│ ○ Skills     │  │ Status:     ✓ Configured             │  │  │ [s] Skills (5 installed)         │  │
│ ○ Sessions   │  └─────────────────────────────────────┘  │  │ [h] Sessions (12 saved)          │  │
│ ○ Auth       │                                           │  └──────────────────────────────────┘  │
│ ○ Proxy      │  ┌─ Default Model ─────────────────────┐  │                                       │
│ ○ Env        │  │ Model:      claude-sonnet-4          │  │  Status                              │
│ ○ Config     │  │ Status:     ✓ Active                 │  │  ┌──────────────────────────────────┐  │
│ ○ Settings   │  └─────────────────────────────────────┘  │  │ Claude: ✓ Active                  │  │
│              │                                           │  │ Codex:  ✓ Active                  │  │
│              │                                           │  │ Gemini: ○ Not configured          │  │
│              │                                           │  └──────────────────────────────────┘  │
├──────────────┴───────────────────────────────────────────┴───────────────────────────────────────┤
│  Claude Code │ personal-api │ sonnet-4 │ MCP: 3 │ [↑↓] Navigate  [Enter] Action  [Tab] Agent    │
└──────────────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 7. 主题系统

### 7.1 主题定义

```go
type Theme struct {
    Name        string
    Background  string
    Surface     string
    Text        string
    TextDim     string
    Accent      string
    AccentLight string
    Success     string
    Warning     string
    Error       string
    Border      string
}

// 内置主题
var Themes = map[string]Theme{
    "tokyonight": {
        Name:        "Tokyo Night",
        Background:  "#1a1b26",
        Surface:     "#24283b",
        Text:        "#c0caf5",
        TextDim:     "#565f89",
        Accent:      "#7aa2f7",
        AccentLight: "#89b4fa",
        Success:     "#9ece6a",
        Warning:     "#e0af68",
        Error:       "#f7768e",
        Border:      "#3b4261",
    },
    "catppuccin": {
        Name:        "Catppuccin Mocha",
        Background:  "#1e1e2e",
        Surface:     "#313244",
        Text:        "#cdd6f4",
        TextDim:     "#6c7086",
        Accent:      "#89b4fa",
        AccentLight: "#b4befe",
        Success:     "#a6e3a1",
        Warning:     "#f9e2af",
        Error:       "#f38ba8",
        Border:      "#45475a",
    },
    "dracula": {
        Name:        "Dracula",
        Background:  "#282a36",
        Surface:     "#44475a",
        Text:        "#f8f8f2",
        TextDim:     "#6272a4",
        Accent:      "#bd93f9",
        AccentLight: "#ff79c6",
        Success:     "#50fa7b",
        Warning:     "#f1fa8c",
        Error:       "#ff5555",
        Border:      "#6272a4",
    },
    "gruvbox": {
        Name:        "Gruvbox",
        Background:  "#282828",
        Surface:     "#3c3836",
        Text:        "#ebdbb2",
        TextDim:     "#928374",
        Accent:      "#d65d0e",
        AccentLight: "#fe8019",
        Success:     "#b8bb26",
        Warning:     "#fabd2f",
        Error:       "#fb4934",
        Border:      "#504945",
    },
}
```

### 7.2 Agent 主题与全局主题的融合

```go
// 合并主题
func MergeTheme(global Theme, agent AgentColors) Theme {
    return Theme{
        Name:        global.Name,
        Background:  global.Background,
        Surface:     global.Surface,
        Text:        global.Text,
        TextDim:     global.TextDim,
        Accent:      agent.Primary,      // 使用 Agent 的品牌色作为 Accent
        AccentLight: agent.Secondary,    // 使用 Agent 的浅色作为 AccentLight
        Success:     global.Success,
        Warning:     global.Warning,
        Error:       global.Error,
        Border:      global.Border,
    }
}
```

---

## 8. 可访问性

### 8.1 颜色对比度

所有文字颜色与背景色的对比度需满足 WCAG AA 标准（4.5:1）。

```go
// 对比度计算
func ContrastRatio(foreground, background string) float64 {
    // 实现对比度计算
    // 返回值 >= 4.5 表示满足 AA 标准
}
```

### 8.2 屏幕阅读器支持

```go
// 屏幕阅读器描述
type ScreenReaderDescription struct {
    Role        string  // 组件角色
    Label       string  // 组件标签
    Description string  // 组件描述
    State       string  // 组件状态
}

// 示例
var ScreenReaderDescriptions = map[string]ScreenReaderDescription{
    "provider_list": {
        Role:        "listbox",
        Label:       "Provider List",
        Description: "List of available API providers",
        State:       "3 items, 1 selected",
    },
}
```

### 8.3 键盘导航

所有交互元素都可通过键盘访问，Tab 键在焦点区域之间移动，方向键在列表项之间移动。

---

## 9. 实现指南

### 9.1 Bubble Tea 组件结构

```go
// 根组件
type RootModel struct {
    // 状态
    currentAgent  string
    currentRoute  Route
    currentTheme  Theme
    
    // 子组件
    header        HeaderModel
    nav           NavModel
    content       ContentModel
    footer        FooterModel
    overlay       OverlayModel
    
    // 全局状态
    width         int
    height        int
    focused       FocusArea
}

// 组件接口
type Component interface {
    Update(msg tea.Msg) (tea.Model, tea.Cmd)
    View() string
}
```

### 9.2 样式定义（lipgloss）

```go
// 基础样式
var baseStyle = lipgloss.NewStyle().
    BorderForeground(lipgloss.Color("62")).
    Padding(0, 1)

// 卡片样式
var cardStyle = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(lipgloss.Color("62")).
    Padding(1, 2).
    MarginBottom(1)

// 活动项样式
var activeStyle = lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("74"))  // 品牌色

// 按钮样式
var buttonStyle = lipgloss.NewStyle().
    Background(lipgloss.Color("74")).
    Foreground(lipgloss.Color("230")).
    Padding(0, 2).
    Bold(true)
```

### 9.3 动画实现

```go
// 渐变动画
func AnimateColor(from, to string, duration time.Duration) tea.Cmd {
    return tea.Tick(duration, func(t time.Time) tea.Msg {
        progress := float64(t.Sub(start)) / float64(duration)
        current := lerpColor(from, to, progress)
        return ColorUpdateMsg{Color: current}
    })
}

// 滑动动画
func AnimateSlide(from, to int, duration time.Duration) tea.Cmd {
    return tea.Tick(duration, func(t time.Time) tea.Msg {
        progress := float64(t.Sub(start)) / float64(duration)
        current := int(float64(from) + float64(to-from)*easeOutCubic(progress))
        return SlideUpdateMsg{Position: current}
    })
}
```

---

## 10. 参考资源

### 10.1 Charmbracelet 官方项目

- [Soft Serve](https://github.com/charmbracelet/soft-serve) - Git 服务器 TUI
- [Glow](https://github.com/charmbracelet/glow) - Markdown 终端渲染器
- [Mods](https://github.com/charmbracelet/mods) - AI 命令行工具
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - 样式库
- [Bubbles](https://github.com/charmbracelet/bubbles) - 组件库

### 10.2 设计灵感

- [Terminal UI Design](https://github.com/rothgar/awesome-tuis) - TUI 设计资源
- [Catppuccin](https://catppuccin.com/) - 柔和的主题色彩
- [Tokyo Night](https://github.com/enkia/tokyo-night-vscode-theme) - 深邃的夜色主题
- [Dracula](https://draculatheme.com/) - 经典暗色主题

### 10.3 工具

- [lipgloss Border Generator](https://github.com/charmbracelet/lipgloss) - 边框生成器
- [Charm.sh](https://charm.sh/) - Charmbracelet 官方文档
