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
| `internal/app/theme.go` | 将设计 token 应用到 MyGo 浅深主题 |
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
| `dist/previews/distros-one-dark-pro.png` | 1440 × 1000 | 主页面，One Dark Pro（默认） |
| `dist/previews/distros-catppuccin-mocha.png` | 1440 × 1000 | 主页面，Catppuccin Mocha |
| `dist/previews/distros-nord.png` | 1440 × 1000 | 主页面，Nord |
| `dist/previews/distros-gruvbox-dark.png` | 1440 × 1000 | 主页面，Gruvbox Dark |
| `dist/previews/distros-tokyo-night.png` | 1440 × 1000 | 主页面，Tokyo Night |
| `dist/previews/distros-dracula.png` | 1440 × 1000 | 主页面，Dracula |
| `dist/previews/distros-light.png` | 1440 × 1000 | 主页面浅色 |
| `dist/previews/settings-one-dark-pro.png` | 1440 × 1180 | 设置，One Dark Pro |
| `dist/previews/settings-global.png` | 1440 × 1180 | WSL 全局配置与网络模式下拉 |
| `dist/previews/settings-light.png` | 1440 × 1180 | 设置浅色 |
| `dist/previews/distros-narrow.png` | 1000 × 900 | 主页面窄窗 |
| `dist/previews/backup-light.png` | 1440 × 1000 | 导入表单 |
| `dist/previews/install-dark.png` | 1440 × 1000 | 在线安装目录 |
| `dist/previews/actions-light.png` | 1440 × 1000 | 动作库与导入导出 |
| `dist/previews/confirm-dark.png` | 1440 × 1000 | 注销确认弹层 |

已直接查看 6 套主题主页、浅色设置、全局配置与真实 Windows 截图。主题文件 SHA-256 两两不同；真实窗口截图见下节。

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
- PNG 导出通过，生成上表 15 张实际视图图片。
- 新增测试覆盖：状态筛选、搜索空态、独立详情弹层、背景阻隔、取消后焦点恢复、主操作目标、深浅色实际图像变化、中英即时切换、页头安装/导入入口，以及 800px 窄窗操作可达性。
- 原有注销确认、全局关闭影响提示、任务失败、在线安装、设置持久化、停止态配置确认、自定义动作、任务取消测试继续通过。
- Windows 构建成功：`dist/candidate/lite-wsl.exe` 为 PE32+ Windows GUI x86-64，约 17 MiB。
- 构建文件清单选中 `webview2_env_off.go`，排除 `webview2_env.go`；固定版本前者定义 `webViewBuilt = false`。
- 本轮构建 SHA-256：`bc3aa679065542d6f8e43aa7124f1ba5fbaa47830bb12c3a081a73fc2a1c8f7b`。

## 验证边界

本轮图片是 MyGo 软件渲染器运行实际 View 的结果；Windows 的 DirectWrite、显示缩放和原生窗口装饰仍需桌面验收。本轮未重新启动 Windows 演示进程，旧进程不能代表本轮新构建。未访问真实发行版、改动用户配置或进行 git 暂存/提交/推送。


## 应用标题栏（本轮修正）

- 主窗口使用 `TitleBarStyle: mygo.TitleBarHidden`、`TitleBarHeight: 44`，保留 `Title` 供任务栏与 Alt-Tab 使用；不使用 `Frameless`，因此 Windows 阴影、圆角与四边缩放入口都在。
- `app.viewApplicationTitleBar` 在 `View` 顶层画一条贯通整窗的标题栏：高度 `max(44, c.TitleBar().Height)`；左侧宽度与侧栏一致（窄窗 56），背景用 `d.Sidebar` 并带右边框，侧栏视觉上自然延伸上去；右侧用内容区背景。
- 右侧 `Padding` 预留 `c.TitleBar().Right`（Windows 约 138），该区域不放应用控件；其余空白由 `.DragWindow()` 承担拖动与双击最大化/还原。`applicationTitleBarLayout` 会把负值或超出可用宽度的值夹到 `[0, width-sidebar]`，Linux/headless 的零值不会产生负 padding。
- 品牌只在标题栏左侧出现一次（终端图标 + `Lite WSL`），窄窗只留图标。原侧栏顶部 38px 品牌行与底部 `Lite WSL 0.1` 已删除，侧栏第一项直接是“工作空间”，左下角只保留状态/任务信息。
- 页面标题与刷新/导入/安装按钮仍在标题栏下方的原 header 内，不与标题栏重复。
- `TestApplicationTitleBarLayout` 覆盖 Windows 标准按钮、rail、更高标题栏、零占用与负值；`TestTitleBarBrandAndNativeButtonReservation` 用 `ui.Tester.SetTitleBar(ui.TitleBar{Height:44, Right:138})` 注入非零按钮占用，断言拖动区右边界不超过 `width-138`、品牌只出现一次且不与原生按钮区重叠；`TestMainWindowKeepsNativeFrameWithHiddenTitleBar` 防回归 `Frameless`/`HideWindowButtons`。

## V3 前端视觉与交互重构（P0–P2）

- **P0 令牌与骨架**：`designTokens` 扩展 `BorderSubtle/Border/BorderStrong`、`HoverCanvas/HoverSidebar/HoverSurface`、`PressedSurface`、`Panel`、`DangerHover/DangerPressed/OnDanger`，所有悬停/按下/强调与语义浅底色均由 sRGB 混合生成，深色 Surface 悬停不再变暗；危险确认按钮改为 `dangerSolid`，修复悬停变蓝。尺寸收敛为 44px 单层集成顶栏、30px/r6 侧栏项、44px 单行列表、28px 表头（操作列 66px）、28px 常规按钮（弹窗/主表单 32px）、28px/r6 搜索框、26px 状态栏、r12 确认框。三层表面显式分离：`Sidebar` < `Canvas` < `Panel/Surface`。
- **P1 工作台与详情**：移除底部“显示 N 个发行版”双底栏，计数移至顶栏标题旁；默认标识内联至名称右侧；运行/停止复用 `statusPill`（语义色 + 6px 圆点 + 11px 文字）；工具栏搜索框支持聚焦高亮与清空按钮，版本筛选改为文字下拉，全局关闭前加竖分隔线与危险悬停；详情改为底线式 tabs（`Padding(0,16)` + 2px Accent 下划线）、标题+状态胶囊+紧凑动作行+横向键值表（折叠空值）+2/3 格资源卡（微进度条 + Tooltip 解释）；窄窗 `<1100` 默认不自动打开详情，打开后左上角提供“← 返回发行版”，`<1000` rail 图标居中。
- **P2 设置与主题**：外观模式改为右上角紧凑分段条；6 套经典主题卡片左对齐、1px Accent 选中、真实 46px 迷你窗口预览，移除重复“深色”标签；设置项改为 Linear 风格 `settingRow`（左侧标题+说明紧邻，右侧定宽：轮询 88px+“秒”、路径 320px），去掉 30×30 装饰图标盒，底部新增吸底保存/Dirty Bar 保证在 800×600 与 1200×840 下始终可见。
- **V3 真实视图预览**：通过 `LITE_WSL_PREVIEW_DIR=dist/previews-v3 go test ./internal/app -run TestExportPreviewsV3 -count=1` 导出全部 6 套主题主页/设置、800×600 窄窗列表/详情/设置、危险确认、空态、任务态与浅色参考 PNG。

## V4 原生桌面视觉与信息架构重构（Apple / Windows 11 Fluent 风格）

- **标题栏与页头解耦**：保留 44px 单品牌窗口标题栏（左侧 216px 侧栏宽 / 56px 窄窗 rail 承载唯一图标+品牌，右侧纯粹用于拖动与双击最大化，并严格避开 `c.TitleBar().Right` 原生按钮安全区）；页面主标题（26px Bold）与主操作按钮（36px）移至内容区页头，彻底消除 44px 顶栏拥挤堆叠。
- **排版、尺度与克制表面层级**：侧栏 216px、38px 导航项（Fluent 左侧 3px 强调竖条 + 柔和中性选中底色）；正文 14px、辅助说明 13px、卡片标题 15px、页标题 26px；常规控件统一 36px/r8、卡片 r12、确认弹层 r14；收敛边框（极细低对比度分割线 + 浅色微投影），浅色主按钮强调色微调确保纯白文字 ≥4.5:1 对比度；列表外层通过 `ui.Themed` 对齐卡片圆角与柔和选中底色，消除默认外层高亮边缘溢出。
- **发行版工作台与浮起检查器**：彻底移除旧式灰色表格表头，改为 72px 舒展圆角列表行（状态图标徽章 + 名称/默认标记/状态胶囊 + WSL 版本与磁盘/负载摘要 + 终端快捷按钮与更多菜单）；宽窗右侧改为浮起圆角详情检查器卡片（416–452px），具备醒目发行版身份头、等分分段标签（概览/配置/管理）、主操作条、无框柔和资源指标卡（`tnum` 等宽数字）和柔和分组环境信息；危险注销操作归入管理页底部“危险操作”卡片（并保留菜单快捷入口）。
- **系统设置与全页统一**：设置页采用顶部页头+分段切换、分组小标题+圆角分组卡（外观模式、52px 迷你桌面主题预览、语言、运行偏好、外部工具）、内缩分隔线与吸底保存栏；安装目录、迁移备份、自定义动作、任务活动、确认弹层、空态和 800×600 窄窗全部统一设计语言。
- **V4 真实视图预览**：通过 `LITE_WSL_PREVIEW_DIR=dist/previews-v4 go test ./internal/app -run 'TestExportPreviews$|TestExportPreviewsV3$' -count=1` 导出全部 34 张实际 `App.View` PNG（覆盖 6 套经典主题主页/设置、浅色主页/设置、全局配置、安装/备份/动作、详情配置与管理页、800×600 窄窗列表/详情/设置脏状态、危险确认、空态、运行任务态）。
