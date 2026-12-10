# 参考 Tern 的主题与界面设计

> **最新主规范**：完整的 Tern 视觉、布局、动效与组件定稿规范已升级并固定至 [TERN-DESIGN-SYSTEM.md](./TERN-DESIGN-SYSTEM.md)（后续迭代以此文档为准）。本文件保留为早期主题研究与 6 套经典主题色值说明。

> 最终范围（当前检查点）：只接入 6 套经典主题（One Dark Pro 默认、Catppuccin Mocha、Nord、Gruvbox Dark、Tokyo Night、Dracula），色值以 `docs/classic-themes.json` 为准。下文关于 84 套 omp 主题的描述是研究记录，不参与运行时；`docs/tern-themes.json` 仅作资料保留。

日期：2026年12月09日。用户喜欢 Tern 的主题系统与界面质感，希望 Lite WSL 内置大量可参考主题，并模仿 Tern 的设计语言，而不是继续使用单薄的浅/深两套配色。

## 来源与边界

- 从本机 Tern 构建（`/home/suyu/.local/share/tern/build/tern`）的主题选择器数据中提取到 **84 套 omp 主题**，同时包含深色与浅色；这是研究样本，不全部接入。
- 最终只保留 **6 套经典主题**：One Dark Pro（默认）、Catppuccin Mocha、Nord、Gruvbox Dark、Tokyo Night、Dracula。最终色值见 `docs/classic-themes.json`。
- 颜色值仅作为配色参考；没有复制 Tern 的代码、字体、图标或界面资源。
- 主题名称与配色属于其各自来源；若后续公开发布，需要在 NOTICE 中保留参考说明，并复核再分发条件。
- Tern 使用 omp 的主题；其中许多是公开配色方案的再实现（Catppuccin、Nord、Gruvbox、Tokyo Night、Rose Pine、Dracula、Solarized、GitHub、One、Monokai、Poimandres 等）。

## 从 Tern 界面提取的设计令牌

Tern 的默认界面不是“每个区块一张大圆角卡片”，而是分层很轻的中性表面、发丝线、紧凑字号和少量强调色。

### 表面与文字

| 令牌 | 浅色 | 深色 | 用途 |
| --- | --- | --- | --- |
| page | `#efefec` | `#08080a` | 窗口底色 |
| panel | `#fbfbfa` | `#0f0f12` | 侧栏/面板 |
| card | `#ffffff` | `#161619` | 卡片、输入框 |
| raise | `#f4f4f2` | `#1d1d21` | 菜单、悬浮层 |
| line-1 | 黑 6% | 白 7% | 行悬停、最轻分隔 |
| line-2 | 黑 9% | 白 10% | 常规边框 |
| line-3 | 黑 14% | 白 15% | 强调边框 |
| t1 | `#1b1c20` | `#ededed` | 主文字 |
| t2 | `#55575f` | `#a1a1a1` | 次文字 |
| t3 | `#6a6c74` | `#8a8a92` | 说明文字 |
| t4 | `#b3b5bb` | `#55555c` | 占位/禁用 |
| accent | `#3d6fff` | `#5a8cff` | 主要动作、选中 |
| ok / warn / bad | `#2fae74` / `#d98a0b` / `#e5484d` | `#3ecf8e` / `#f5a524` / `#ff6166` | 状态 |

### 排版与尺寸

- 正文字体 Geist；Windows 原生版用 `Segoe UI Variable Text, Segoe UI, Microsoft YaHei UI`，不强行打包字体。
- chrome 13px / 16px 行高；meta 12px；copy 14px / 20px；caption 11px。
- 控件高度：小 24px、常规 28px、大 32px。
- 圆角：chip 6px、控件 8px、卡片 12px、面板 16px；按钮常为胶囊形，但桌面工具里常规按钮用 8px 更稳。
- 行高：列表行与菜单行紧凑，菜单行 24px。
- 悬停：只加 6% 文字色叠加；选中：强调色 12%（浅）/18%（深）透明叠加，不用整块高饱和填充。
- 边框以 0.5–1px 发丝线为主；阴影只用于菜单、弹层和确认框。
- 强调色只出现在选中、主操作、焦点环、状态点，不大面积铺色。

## 在 Lite WSL 中的落地方式

### 主题模型

`Settings.Theme` 支持：

- `system`：跟随系统，浅色用 `light`，深色用 `dark`。
- `light` / `dark`：内置中性主题。
- 经典主题 ID：`one-dark-pro`（默认）、`catppuccin-mocha`、`nord`、`gruvbox-dark`、`tokyo-night`、`dracula`。选择后固定外观，不随系统切换。

每套主题从 `docs/classic-themes.json` 生成以下 UI 令牌：

- `Canvas = page`
- `Sidebar = sidebar`
- `Surface = surface`
- `Inset = raise`
- `Border = border`
- `Text = text`
- `Muted = muted`
- `Accent = accent`
- `Success / Warning / Danger = success / warning / danger`
- `Hover`、`Pressed`、`AccentSoft`、`AccentHover`、状态浅底：用 sRGB 混合计算，不硬编码。
- 主按钮文字色按强调色亮度自动选黑/白，保证对比度。

### 主题选择器

- 设置页新增“外观 / 主题”区：跟随系统、浅色、深色，以及 6 套经典主题。
- 6 套主题以紧凑卡片展示：名称、深色标识、4 色色板（page、surface、accent、text）、选中描边。
- One Dark Pro 必须在列，并作为首次启动默认主题；选中后立即生效并持久化。
- 不要做成几十项长列表；6 套应在一屏内可比较。
- 预览不得靠伪造 HTML 截图；主题缩略图由真实 `ui.View` 渲染。

### 界面语言

- 保持已经确定的紧凑工作台：侧栏 + 紧凑发行版列表 + 右侧详情。
- 把现有中性色换成主题令牌；状态颜色来自主题，而不是固定紫/绿。
- 行悬停 6% 叠加，选中行用 accent 12–18% 叠加；主按钮使用主题 accent。
- 标题栏、侧栏、内容区共用同一套 page/panel/card 层级，避免“上一条空白带 + 下面另一套颜色”。
- 字体层级按 13/12/11 收紧；控件高度优先 28/32，避免大按钮堆叠。
- 不加入 Tern 的终端、聊天、文件管理器等与 WSL 管理无关的界面。

## 验收

- 主题切换后：侧栏、列表、详情、按钮、状态色、标题栏全部使用新令牌，没有残留硬编码颜色。
- 验证 6 套主题的主页、详情、设置页可读性，重点检查 One Dark Pro 与 Dracula 的对比度。
- 生成真实 View 截图：`one-dark-pro`、`catppuccin-mocha`、`nord`、`gruvbox-dark`、`tokyo-night`、`dracula` 的 1200×840，以及 `one-dark-pro` 的 800×600 窄窗。
- 主题选择、持久化、跟随系统、非法主题回退都要有测试；首次启动默认 `one-dark-pro`。
