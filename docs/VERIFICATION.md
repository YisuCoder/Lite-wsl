# 验证记录

环境：Linux/WSL，Go 1.27.4，MyGo `v0.9.2`（`go.mod` 固定）。参考项目 `/home/suyu/wsl-ui` 只读。

## 自动化命令与结果

| 命令 | 结果 |
| --- | --- |
| `gofmt -l .` | 无输出 |
| `go vet ./...` | 通过 |
| `go test ./...` | 全部通过（actions/app/config/i18n/settings/tasks/wsl） |
| `go test -race ./internal/wsl ./internal/app ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n` | 全部通过 |
| `./scripts/build-windows.sh` | 生成 `dist/lite-wsl.exe`，`file` 报告 `PE32+ executable ... (GUI), x86-64` |

## 覆盖的关键行为

- 解码：UTF-16LE + BOM 中文、UTF-8 BOM、空输出。
- 解析：名称含空格、默认标记、本地化/过渡状态、在线列表。
- 列表合并：注册表 GUID/路径、`--running --quiet` 状态校正、空列表。
- 错误：权限、功能未启用、未安装、查询超时。
- 参数边界：换行/短横线开头名称拒绝、`--distribution-id` 能力回退、2 MiB 输出。
- 生命周期确认：注销必须输入精确名称，取消不执行；全局关闭列出影响；停止/重启确认。
- 任务：互斥、阶段、失败详情、取消语义、完成清理。
- 配置：CRLF/注释/未知键往返、换行与键注入拒绝、损坏设置备份、`.wslconfig` 原子保存与备份、`wsl.conf` 以 root 写入。
- 动作：变量展开与 shell 引号、scope 匹配、JSON 往返、sudo 必须终端、重复 id 拒绝。
- UI（`ui.NewTester` + 模拟后端）：列表/搜索、中英切换、注销确认、关闭确认、任务失败展示、在线安装、设置持久化、`wsl.conf` 停止态确认、动作增删运行、忙碌退出确认、任务取消。
- 轮询：只为运行中发行版查询、不重入、停止后不再查询、错误说明经 Apply 暴露。
- 托盘、系统主题通知、IDE 等桌面集成仍需 Windows 验证；视觉返工已增加主题实际渲染切换与中英即时切换的 headless 测试，见 [UI-REFRESH.md](UI-REFRESH.md)。

## WebView2 排除证据

1. 构建使用 `-tags mygo_nowebview`。
2. `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -tags mygo_nowebview -f '{{.GoFiles}}' github.com/egoist/mygo/internal/windows` 的输出包含 `webview2_env_off.go`，不包含 `webview2_env.go`。
3. 该发布版本 `webview2_env_off.go` 将 `webViewBuilt` 定义为 `false`，并让页面相关环境启动返回 `errBuiltWithoutWebView`；`mygo.WebViewAvailable()` 返回 false。
4. 应用所有窗口均使用 `Content: ui.View(...)`，没有 `URL`/`Page` 窗口。

以上证明构建标签生效；除 Windows 运行外，未以二进制存在本身判定“无 WebView2”。

## Windows 运行验证

见下方“Windows GUI 尝试”记录。GUI 无法在 headless 代理环境中观察，因此界面交互、托盘、真实 WSL 启停/安装/导入导出**未在本环境完成人工验收**，需按 README 在 Windows 桌面手动执行。

### Windows GUI 尝试

（执行后补充实际命令、进程状态与阻碍。）

## 未验证/风险

- 真实 `wsl.exe` 的启动、停止、注销、安装、导入导出未自动执行；自动化测试全部使用模拟执行器与临时目录。
- Windows 托盘图标、关闭到托盘、主题跟随、窗口缩放未人工观察。
- 在线安装依赖 `--install -d ... --no-launch` 的版本行为；旧版 WSL 可能不支持 `--no-launch`。
- 自定义终端模板按空白切分参数，不支持带空格的模板路径；可在文档中说明或后续增强。
- 授权冲突尚未解决（GPL-3.0 vs BUSL-1.1）。
