# Lite WSL

基于 Go + [MyGo](https://github.com/egoist/mygo) Native UI 的 Windows WSL 管理器，不使用 WebView2 页面。
界面与业务全部在 Go 内完成，窗口内容为 `mygo.WindowOptions.Content = ui.View(...)`。

## 功能（首版）

- 发行版列表、搜索、状态、默认标记；启动、停止、重启、设为默认、注销、全局 `wsl --shutdown`。
- 终端、Explorer、IDE 启动；终端支持 `auto`、`wt`、`cmd` 与自定义命令模板。
- 在线发行版列表与 `wsl --install -d <name> --no-launch`。
- tar 导入、导出、克隆（导出临时 tar 后导入）；路径、重名、目录占用校验。
- 任务状态、阶段、错误详情、互斥与取消（取消只停止客户端等待，不回滚 WSL 作业）。
- 运行中发行版的资源文字信息（内存、磁盘、负载），不会为监控启动已停止发行版。
- `.wslconfig` 与发行版 `/etc/wsl.conf` 编辑：保留注释、未知键与换行风格；保存前备份，写入带冲突检测与陈旧锁回收。
- 自定义动作：名称、命令、`$DISTRO_NAME`/`$DISTRO_ID` 变量、终端运行、JSON 导入导出。
- 托盘（单击显示/还原窗口、右键菜单：显示窗口、打开终端、刷新、退出）、关闭到托盘、Tern Dark 默认与浅色/深色/跟随系统 + 6 套经典主题、中英实时切换、设置持久化。
- `--demo` 仅用于界面预览，全部使用模拟数据；正式运行不会自动回退到演示数据。

## TODO

详见 [TODO.md](TODO.md)：

1. 添加在线通过镜像源安装（自动测试选择最优）
2. 前端 UI 样式还需要精调

后续范围（首版不提供入口）：OCI/Docker/Podman 层合并、LXC/远程 rootfs、物理盘/VHD 挂载、重命名、GPU/RDP、注册表安装源管理。

## 构建

要求 Go 1.27.4+。固定依赖 `github.com/egoist/mygo v0.9.2`（该发布版本真实支持 `mygo_nowebview` 标签）。

```bash
# Linux 下开发/测试
go test ./...
go run . --demo        # 需要桌面显示环境

# Windows exe（无 WebView2），默认输出到 D:/YiXiMi/lite-wsl.exe
./scripts/build-windows.sh
# 自定义输出目录：
LITE_WSL_OUT_DIR=dist ./scripts/build-windows.sh
# 等价于：
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview \
  -ldflags '-H=windowsgui' -o /mnt/d/YiXiMi/lite-wsl.exe .
```

WSL 中默认写入 `/mnt/d/YiXiMi`；该目录不可用时脚本回退到 `dist/`。

大功能更新后，在 WSL 中执行以下命令生成安装包并安装新版（需要 Windows 已安装 Inno Setup 6）：

```bash
bash scripts/build-installer.sh
```

安装包保存在 `D:\YiXiMi\LiteWSL-Setup-<版本号>.exe`，程序安装到 `D:\YiXiMi\lite-wsl.exe`。脚本检测到程序仍在运行时会停止，请先从托盘退出。安装会替换旧版程序、创建桌面和开始菜单快捷方式，并刷新图标缓存；文件哈希核对通过后才删除旧版本安装包。安装日志保存在 `D:\YiXiMi\LiteWSL-Setup.log`。可用 `ISCC` 指定编译器路径，用 `LITE_WSL_INSTALL_DIR` 指定 WSL 格式的安装及安装包输出目录。

若默认代理下载模块失败，可临时使用 `GOPROXY=https://goproxy.cn go mod download`，版本仍由 `go.mod` 固定。

## 运行

- 正式运行：在 Windows 上双击 `D:\YiXiMi\lite-wsl.exe`。应用数据位于 MyGo 用户数据目录（Windows 为 `%AppData%\Lite WSL`），设置与动作不会导入或覆盖原 Rust 应用配置。
- 演示：`lite-wsl.exe --demo`，仅模拟数据。
- 托盘不可用时窗口仍是完整入口；关闭到托盘只在托盘创建成功时生效。
- 长任务（安装、导入、导出、注销）不设客户端超时；取消只取消本应用等待。

## 测试

```bash
go test ./...
go test -race ./internal/wsl ./internal/app ./internal/tasks ./internal/config ./internal/actions ./internal/settings ./internal/i18n
go vet ./...
```

界面测试使用 MyGo 的 headless `ui.NewTester` 与模拟后端，不启动真实 WSL、不写系统配置。
详见 [docs/VERIFICATION.md](docs/VERIFICATION.md)。

## 目录

```
main.go                 应用入口、窗口、托盘、轮询与退出生命周期
internal/platform       可注入执行器、进程隐藏、注册表
internal/wsl            WSL 命令、解析/解码、能力探测、生命周期、导入导出、资源
internal/tasks          任务状态机、互斥与取消
internal/settings       应用设置原子持久化
internal/config         INI 保留式编辑、.wslconfig、wsl.conf
internal/actions        自定义动作、变量展开、导入导出
internal/i18n           中英词条
internal/app            状态、页面、确认流、轮询、托盘、演示后端
```

## 授权说明

原参考项目 `/home/suyu/wsl-ui` 的 `LICENSE` 为 GPL-3.0，而 `src-tauri/Cargo.toml` 标注 `BUSL-1.1`，二者冲突。
本仓库未复制其品牌、图标或前端资产，仅参考行为并以 Go 重写；当前附带 GPL-3.0 文本，**发布前必须核实上游授权冲突与适用义务**，见 `NOTICE` 与 `docs/MIGRATION.md`。

MyGo 及其依赖遵循各自授权。
