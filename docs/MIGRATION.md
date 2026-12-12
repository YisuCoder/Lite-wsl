# 迁移说明：Rust + Tauri → Go + MyGo

## 结构对照

| 原项目（只读参考） | 本项目 | 说明 |
| --- | --- | --- |
| `src-tauri/src/wsl/executor/wsl_command/real.rs` | `internal/wsl/client.go`、`capabilities.go` | 参数逐项传入，`WSL_UTF8=1`，能力探测后回退 `-d` |
| `crates/wsl-core/src/parser.rs` | `internal/wsl/decode.go`、`parse.go` | UTF-8/BOM/UTF-16LE 解码；名称含空格；本地化状态用 `--running --quiet` 校正 |
| `wsl/import_export.rs` | `internal/wsl/backup.go` | 导入/导出/克隆；导出使用 `O_EXCL`，克隆只用本次临时目录 |
| `wsl/install.rs` | `internal/wsl/install.go` | 在线列表 + `--install -d ... --no-launch` |
| `wsl/executor/terminal/real.rs` | `internal/wsl/lifecycle.go` | 终端 auto/wt/cmd/自定义模板、Explorer、IDE |
| `wsl/resources.rs` | `internal/wsl/resources.go`、`internal/app/poller.go` | 只查询运行中发行版，资源以文字展示 |
| `settings.rs` | `internal/settings/store.go` | 独立数据目录、原子保存、损坏文件备份回退 |
| `actions.rs` | `internal/actions/service.go` | 动作范围、变量、终端执行、JSON 导入导出；不保存口令 |
| 前端 React 页面 | `internal/app/view_*.go` | Native UI，无 HTML/React/IPC |
| Tauri commands | `internal/app/backend.go` | 单一 `Backend` 接口，UI 不拼命令 |

## 有意差异

- 单进程单二进制，无 WebView2、无前端构建链。
- 启动器参数构造集中在 `internal/wsl/lifecycle.go`，未单独建立 `internal/platform/launch_windows.go`；进程创建仍统一走 `platform.Runner`（Windows 隐藏控制台）。
- 未移植原项目的品牌、图标、主题包与前端资产。
- 首版不暴露 OCI/LXC/VHD/重命名/GPU/RDP/注册表安装源等后续功能，避免空壳入口。
- 原项目 `settings.rs` 的配置不自动导入，避免覆盖用户既有状态。

## 行为兼容点

- 目标发行版名称含空格时按列尾解析，不使用简单 `strings.Fields` 取首列。
- 本地化输出可能包含 UTF-16LE；解码后再解析。
- 停止的发行版读取 `wsl.conf` 前必须经界面确认，轮询不得隐式启动发行版。
- 长任务不设置客户端超时；取消仅取消客户端等待，不回滚、不停止 WSL 作业。

## 授权冲突

对记录提交 `b9b45e235829931a0edec50045d47b59c86646d9` 的原始文件重新核实：`LICENSE` 为 GPL-3.0、`package.json` 为 GPL-3.0-only、`src-tauri/Cargo.toml` 为 BUSL-1.1。上游的元数据不一致仍未解决，不能据此声称上游许可已澄清。

Lite WSL v0.1.0 使用本仓库的 GPL v3 文本与对应源码标签发布。当前 Windows 构建只使用 `go.mod` 中声明的 Go 模块，不打包参考项目的 Rust/TypeScript 源码、品牌、图标或资产；MyGo、Go 模块、着色器与 NSIS 运行时的授权全文见根目录 `THIRD_PARTY_NOTICES.txt`，随二进制一起分发。将来若引入上游代码或资产，仍需针对该内容单独核实授权。
