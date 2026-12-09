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
- 本轮构建 SHA-256：`66485df52748fe209f1bba9fbd034ea6e1278488dba067f31caa1939eddcedb8`。

## 验证边界

本轮图片是 MyGo 软件渲染器运行实际 View 的结果；Windows 的 DirectWrite、显示缩放和原生窗口装饰仍需桌面验收。本轮未重新启动 Windows 演示进程，旧进程不能代表本轮新构建。未访问真实发行版、改动用户配置或进行 git 暂存/提交/推送。
