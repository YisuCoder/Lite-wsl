# 验证记录

环境：Linux/WSL，Go 1.27.4，MyGo `v0.9.2`（`go.mod` 固定）。参考项目 `/home/suyu/wsl-ui` 只读。

## 自动化命令与结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./...` | 全部通过（actions/app/config/i18n/settings/tasks/wsl） |
| `go test -race ./internal/wsl ./internal/app ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` | 全部通过 |
| `./scripts/build-windows.sh` | 生成 `dist/candidate/lite-wsl.exe`，`file` 报告 `PE32+ executable ... (GUI), x86-64` |

## 覆盖的关键行为

- 解码：UTF-16LE + BOM 中文、UTF-8 BOM、空输出。
- 解析：名称含空格、默认标记、本地化/过渡状态、在线列表。
- 列表合并：注册表 GUID/路径、`--running --quiet` 状态校正、空列表。
- 错误：权限、功能未启用、未安装、查询超时。
- 参数边界：换行/短横线开头名称拒绝、`--distribution-id` 能力回退、stdout/stderr 各 8 MiB 输出上限与截断标记。
- 生命周期确认：注销必须输入精确名称，取消不执行；全局关闭列出影响；停止/重启确认。
- 任务：互斥、阶段、失败详情、取消语义、完成清理。
- 配置：CRLF/注释/未知键往返、换行与键注入拒绝、损坏设置备份、`.wslconfig` 落盘前二次冲突校验、`wsl.conf` 以 root 写入、PID+时间戳目录锁与陈旧锁回收、结构化字段失焦提交与网络模式下拉。
- 动作：变量展开与 shell 引号、scope 匹配、JSON 往返、sudo 必须终端、重复 id 拒绝、删除确认、导出路径（`D:/`、UNC）校验、导入大小上限。
- UI（`ui.NewTester` + 模拟后端）：列表/搜索、中英切换、注销确认、关闭确认、任务失败展示、在线安装、设置持久化、`wsl.conf` 停止态确认、动作增删运行、忙碌退出确认、任务取消。
- 轮询：只为运行中发行版查询、不重入、停止后不再查询、错误说明经 Apply 暴露。
- 主题：6 套固定主题与 system/light/dark 解析、One Dark Pro 默认、非法 ID 回退、切换后立即持久化、system 跟随 tester 深浅、6 套文字/状态/主按钮对比度、设置页 6 张卡片与窄窗横向边界。
- 标题栏：`applicationTitleBarLayout` 覆盖原生按钮预留、更高的标题栏、Linux/headless 零占用和负值；`ui.Tester.SetTitleBar` 注入 `Right:138`，断言拖动区不进入原生按钮区、品牌只出现一次。
- 截图：`TestExportPreviews`/`TestExportPreviewsV3` 从真实 View 导出 34 张到 `dist/previews`，覆盖 6 套主题主页、浅色设置、全局配置下拉、800×600 窄窗、空态、危险确认与备份/安装/动作页面；`TestExportThemePreviews`/`TestWorkbenchV2Previews` 另导出各主题与窄窗组合。
- 托盘、系统主题通知、IDE 等桌面集成仍需 Windows 验证；视觉返工已增加主题实际渲染切换与中英即时切换的 headless 测试，见 [UI-REFRESH.md](UI-REFRESH.md)。

## WebView2 排除证据

1. 构建使用 `-tags mygo_nowebview`。
2. `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -tags mygo_nowebview -f '{{.GoFiles}}' github.com/egoist/mygo/internal/windows` 的输出包含 `webview2_env_off.go`，不包含 `webview2_env.go`。
3. 该发布版本 `webview2_env_off.go` 将 `webViewBuilt` 定义为 `false`，并让页面相关环境启动返回 `errBuiltWithoutWebView`；`mygo.WebViewAvailable()` 返回 false。
4. 应用所有窗口均使用 `Content: ui.View(...)`，没有 `URL`/`Page` 窗口。

以上证明构建标签生效；除 Windows 运行外，未以二进制存在本身判定“无 WebView2”。

## Windows 运行验证

`--demo` 实例已在真实 Windows 桌面启动并截图；托盘交互、真实 WSL 启停/安装/导入导出**未在本环境完成人工验收**，需按 README 在 Windows 桌面手动执行。

### Windows GUI 尝试

- 使用 `dist/capture-print.ps1` 从 Windows 本地临时目录启动自有的 `--demo` 临时实例，等待 `MainWindowHandle` 后用 `PrintWindow` 截取窗口，最后按 PID 与启动时间结束自有进程。窗口与数据目录均使用临时路径。
- 结果：`dist/verification/final-one-dark-pro.png`，1200 × 840，One Dark Pro，标题栏品牌、原生最小化/最大化/关闭按钮、侧栏延伸与页面头部均可见且未重叠。该截图是真实 Windows 渲染，不是 headless 预览。
- 未点击真实主题卡片、未做 Alt-Tab/任务栏/托盘/显示缩放人工验收；这些仍属未验证项。

## 未验证/风险

- 真实 `wsl.exe` 仅做只读核对（`--version`、`-l -v`、注册表、VHDX 元数据、`--exec env`）；启动、停止、注销、安装、导入导出、配置写入未自动执行。自动化测试使用模拟执行器与临时目录。
- Windows 托盘图标、关闭到托盘、主题跟随、窗口缩放未人工观察；仅验证了默认主题的一次真实窗口截图。IDE 启动脚本在临时目录验证了含空格路径的 `wslpath` 转换，但未从应用实际拉起 IDE。
- 在线安装依赖 `--install -d ... --no-launch` 的版本行为；旧版 WSL 可能不支持 `--no-launch`。
- 自定义终端模板支持单/双引号包裹含空格路径；未用真实 `wt.exe` 模板做端到端启动。
- 授权冲突尚未解决（GPL-3.0 vs BUSL-1.1）。
