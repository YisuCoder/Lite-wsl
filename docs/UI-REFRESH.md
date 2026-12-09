# 原生界面视觉返工记录

本轮仅调整界面呈现、界面状态、视觉词条与相关测试。WSL 服务、执行器、配置读写、任务模型、自定义动作业务及 main.go 保持本轮开始时的实现。未使用 WebView、HTML 或新图表，未复制原项目品牌和图标。

## 参考与 API 核实

只读参考原项目 `src/components/{Header,DistroList,DistroCard,StatusBar}.tsx`、`src/index.css` 和 `src/themes/themes.ts`，采用其清晰的操作层级、筛选、资源分区和紧凑状态栏思路，保留 Lite WSL 的品牌与紫色配色。

实现前读取固定版本 `github.com/egoist/mygo@v0.9.2` 的 `docs/ui/{icon,button,dialog,popover,grid,rendering,custom-widgets,text,alert-dialog,layout,styling}.md`，并检查 `ui/theme.go`、`ui/headless.go`、`ui/api_gen.go` 与 `internal/windows/webview2_env_off.go`。

采用该版本真实支持的 `ButtonBase`、`Icon/MustParseSVG`、`DialogBase`、`PopoverBase`、`Grid`、`Context.SetTheme` 和 `Tester.Image()`。

## 视觉与交互变化

- 浅深两套分层背景、表面、边框、强调色和危险色；正文 14px、说明 13px、标题 24px；统一圆角和间距。
- 所有导航、按钮和输入保留原生键盘与焦点行为，提供悬停、按下和选中态。
- 分组图标侧栏替代默认按钮堆叠；偏好进入设置页。
- 顶部显示页标题和上下文说明；安装、导入为显式主操作，刷新为次要操作。
- 发行版宽列表卡片：名称与版本/默认标记左对齐，运行状态独立徽标，内存/磁盘/负载对齐，终端和启停直接可达，其他操作进入更多菜单。
- 配置编辑进入独立详情弹层，不在默认卡片中展开。
- 搜索、运行状态筛选、无发行版与无搜索结果空态完整接线。
- 安装目录列表、备份标签页、设置分组面板、动作库与动作编辑弹层使用同一设计语言。
- 危险确认以模态弹层阻隔背景，注销仍要求输入名称；取消后恢复触发控件焦点。
- 空闲时任务区仅为 42px 状态行，运行或失败时展示详情。

## 变更文件

| 文件 | 作用 |
| --- | --- |
| `internal/app/design.go` | 设计 token、按钮、图标按钮、面板、表单、标签页、提示和徽标样式 |
| `internal/app/icons.go` | 自有 SVG 线形图标，统一视口与线宽 |
| `internal/app/theme.go` | 解析 6 套主题与深浅模式，映射到 MyGo 主题 |
| `internal/theme/` | 主题类型、内置中性主题、生成脚本与生成表 |
| `internal/app/state.go` | 筛选、详情/动作弹层、页面标签与任务展开状态 |
| `internal/app/view.go` | 主框架、侧栏、页头、确认弹层与紧凑任务栏 |
| `internal/app/view_distros.go` | 发行版卡片、搜索筛选、空态、更多菜单、详情配置弹层 |
| `internal/app/view_{install,backup,settings,actions}.go` | 各功能页面视觉与交互接线 |
| `internal/i18n/visual.go` | 新增视觉层中英词条 |
| `internal/app/app_test.go` | 适配新交互路径；点击失败立即报告 |
| `internal/app/visual_test.go` | 新增视觉流程测试与实际 View PNG 导出 |

## 实际视图预览

所有图片均由 `ui.NewTesterWith(a.View, ...)` 的 `Tester.Image()` 导出，使用临时目录和测试后端。数据是测试夹具，底栏标明“演示模式”；没有把预览数据写入正式业务路径。设置选项中的主题缩略图也是实际设置页内容。

| 文件（相对项目根目录） | 尺寸 | 内容 |
| --- | --- | --- |
| `dist/previews/distros-light.png` | 1440 × 1000 | 主页面浅色 |
| `dist/previews/distros-dark.png` | 1440 × 1000 | 主页面深色 |
| `dist/previews/settings-light.png` | 1440 × 1180 | 设置浅色 |
| `dist/previews/settings-dark.png` | 1440 × 1180 | 设置深色 |
| `dist/previews/distros-narrow.png` | 1000 × 900 | 主页面窄窗 |
| `dist/previews/backup-light.png` | 1440 × 1000 | 导入表单 |
| `dist/previews/install-dark.png` | 1440 × 1000 | 在线安装目录 |
| `dist/previews/actions-light.png` | 1440 × 1000 | 动作库与导入导出 |
| `dist/previews/confirm-dark.png` | 1440 × 1000 | 注销确认弹层 |

已直接查看主页面浅深色、设置浅深色、窄窗、备份和确认弹层 PNG。发现并修正了名称居中、主题图标缺失、深色主按钮对比度和语言切换延迟。

字体：当前 Linux/WSL 环境具备 Noto Sans CJK SC，图片中文正常显示；Windows 字体顺序为 Segoe UI、Microsoft YaHei UI，再回退 Noto Sans CJK SC。所有图标均为 SVG，不依赖 emoji 字体。

## 验证命令与实际结果

```bash
gofmt -l internal/app internal/i18n
go vet ./...
go test ./... -timeout 90s
go test -race ./internal/app ./internal/i18n -timeout 90s
LITE_WSL_PREVIEW_DIR="$PWD/dist/previews" go test ./internal/app -run TestExportPreviews -count=1
./scripts/build-windows.sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -tags mygo_nowebview \
  -f '{{.GoFiles}}' github.com/egoist/mygo/internal/windows
```

- 格式检查无输出；vet、全量测试、相关包 race 均通过。
- PNG 导出通过，生成上表 9 张实际视图图片。
- 新增测试覆盖：状态筛选、搜索空态、独立详情弹层、背景阻隔、取消后焦点恢复、主操作目标、深浅色实际图像变化、中英即时切换、页头安装/导入入口，以及 800px 窄窗操作可达性。
- 原有注销确认、全局关闭影响提示、任务失败、在线安装、设置持久化、停止态配置确认、自定义动作、任务取消测试继续通过。
- Windows 构建成功：`dist/lite-wsl.exe` 为 PE32+ Windows GUI x86-64，约 17 MiB。
- 构建文件清单选中 `webview2_env_off.go`，排除 `webview2_env.go`；固定版本前者定义 `webViewBuilt = false`。
- 当前候选 SHA-256：`1628e065ba13e71a6de081288ebe73135d7158beb4a5eab72956f907d86cf10c`（`dist/candidate/lite-wsl.exe`）。

## 验证边界

本轮图片是 MyGo 软件渲染器运行实际 View 的结果；Windows 的 DirectWrite、显示缩放和原生窗口装饰仍需桌面验收。本轮未重新启动 Windows 演示进程，旧进程不能代表本轮新构建。未访问真实发行版、改动用户配置或进行 git 暂存/提交/推送。


## 应用标题栏（本轮修正）

- 主窗口使用 `TitleBarStyle: mygo.TitleBarHidden`、`TitleBarHeight: 36`，保留 `Title` 供任务栏与 Alt-Tab 使用；不使用 `Frameless`，因此 Windows 阴影、圆角与四边缩放入口都在。
- `app.viewApplicationTitleBar` 在 `View` 顶层画一条贯通整窗的标题栏：高度 `max(36, c.TitleBar().Height)`；左侧宽度与侧栏一致（窄窗 56），背景用 `d.Sidebar` 并带右边框，侧栏视觉上自然延伸上去；右侧用内容区背景。
- 右侧 `Padding` 预留 `c.TitleBar().Right`（Windows 约 138），该区域不放应用控件；其余空白由 `.DragWindow()` 承担拖动与双击最大化/还原。`applicationTitleBarLayout` 会把负值或超出可用宽度的值夹到 `[0, width-sidebar]`，Linux/headless 的零值不会产生负 padding。
- 品牌只在标题栏左侧出现一次（终端图标 + `Lite WSL`），窄窗只留图标。原侧栏顶部 38px 品牌行与底部 `Lite WSL 0.1` 已删除，侧栏第一项直接是“工作空间”，左下角只保留状态/任务信息。
- 页面标题与刷新/导入/安装按钮仍在标题栏下方的原 header 内，不与标题栏重复。
- `TestApplicationTitleBarLayout` 覆盖 Windows 标准按钮、rail、更高标题栏、零占用与负值；`TestTitleBarBrandAndNativeButtonReservation` 用 `ui.Tester.SetTitleBar(ui.TitleBar{Height:36, Right:138})` 注入非零按钮占用，断言拖动区右边界不超过 `width-138`、品牌只出现一次且不与原生按钮区重叠；`TestMainWindowKeepsNativeFrameWithHiddenTitleBar` 防回归 `Frameless`/`HideWindowButtons`。


## 主题系统（当前检查点）

- `Settings.Theme` 支持 `system`、`light`、`dark` 和 6 个固定 ID：`one-dark-pro`（默认）、`catppuccin-mocha`、`nord`、`gruvbox-dark`、`tokyo-night`、`dracula`；未知 ID 回退 `one-dark-pro`。
- 色值来自 `docs/classic-themes.json`，由 `go run ./internal/theme/gen` 生成 `internal/theme/themes_gen.go`，运行时不解析 JSON。One Dark Pro 的强调色保持经典蓝 `#61afef`，不使用 Tern 提取表中的黄色。
- `docs/tern-themes.json` 仅作研究资料保留，不参与构建或运行时。`NOTICE` 已注明配色参考来源，未复制代码、字体、图标或 CSS。
- 设计令牌：chrome 13px、meta 12px、caption 11px、正文 14px；控件 28/32；圆角 6/8/12；边框为发丝线。`Hover` 为文字色 6% 叠加，`Pressed` 12%，`AccentSoft` 为强调色 12%（浅）/18%（深）叠加，全部由 sRGB 混合计算；主按钮文字按强调色对比度自动取黑或白；次要文字与状态色在页面和卡片背景上不足 4.5:1 时向主文字混合。
- 设置页只展示 3 个模式卡片 + 6 张经典主题卡片，四色色板、深浅徽标、选中描边，一屏可比较；切换立即生效并写入设置文件。
- 测试：`TestOneDarkProIsDefaultAndSystemFollowsAppearance`、`TestThemeSwitchPersistsAndReloads`、`TestInvalidThemeFallsBackToDefault`、`TestClassicThemeContrast`、`TestThemePickerShowsSixCardsAndSwitches`、`TestThemePickerFitsNarrowWindow`、`TestThemeSourceBeforeAppReady`，以及主题数据与 JSON 一致性测试。

### 主题截图

| 文件（`dist/previews-v2/`） | 尺寸 | 内容 |
| --- | --- | --- |
| `theme-one-dark-pro-1200x840.png` | 1200 × 840 | 默认主题主页 |
| `theme-catppuccin-mocha-1200x840.png` | 1200 × 840 | Catppuccin Mocha |
| `theme-nord-1200x840.png` | 1200 × 840 | Nord |
| `theme-gruvbox-dark-1200x840.png` | 1200 × 840 | Gruvbox Dark |
| `theme-tokyo-night-1200x840.png` | 1200 × 840 | Tokyo Night |
| `theme-dracula-1200x840.png` | 1200 × 840 | Dracula |
| `theme-one-dark-pro-800x600.png` | 800 × 600 | 默认主题窄窗 |
| `settings-themes-1200x1000.png` | 1200 × 1000 | 主题选择器 |

以上均为 `ui.NewTesterWith(a.View, ...).Image()`；真实 Windows 截图见 `dist/verification/titlebar-windows.png`（One Dark Pro + 原生窗口按钮）。
