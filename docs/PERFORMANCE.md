# 性能记录

环境：Linux/WSL 上的 Go 1.27.4 交叉候选与 Windows 宿主 demo。数据不是性能承诺，也不代表完整负载。

## 可重复 benchmark（Linux/WSL）

命令：

```bash
go test ./internal/wsl ./internal/app -run '^$' -bench . -benchmem -benchtime=300ms -count=1
```

原始输出：[dist/performance/benchmarks-final.txt](../dist/performance/benchmarks-final.txt)

| 场景 | ns/op | 分配/op |
| --- | ---: | ---: |
| 200 行 `--list --verbose` 解析 | 61,867 | 73,113 B / 613 |
| 200 段 UTF-16LE 中文解码 | 57,345 | 63,616 B / 10 |
| 实际 View：10 行 | 291,539 | 4,706 B / 105 |
| 实际 View：50 行 | 325,472 | 5,959 B / 119 |
| 实际 View：200 行 | 324,099 | 9,027 B / 121 |
| 无变化资源快照应用 | 223.3 | 48 B / 2 |

UI 使用 `ui.List` 只构建可见行；测试 `TestLargeListBuildsOnlyVisibleRows` 校验 200 行数据下可见区域不超过 20 行且末行不会被构建。上述 View 数据是 MyGo headless 帧重建，不是 Windows 交互延迟或 GPU 呈现时间。

CPU profile：[dist/performance/ui-cpu.pprof](../dist/performance/ui-cpu.pprof)、[ui-cpu-top.txt](../dist/performance/ui-cpu-top.txt)；内存 profile：[ui-memory.pprof](../dist/performance/ui-memory.pprof)。

## Windows 只读采样

脚本：[scripts/measure-demo.ps1](../scripts/measure-demo.ps1)。它只选择自己 `Start-Process` 捕获的 demo PID，使用独立临时数据目录，结束后按 PID 和开始时间核对并结束自有进程，不按程序名终止用户实例。

启动耗时端点：PowerShell 调用 `Start-Process` 前到 `MainWindowHandle` 首次非零。**不是**首个可交互帧，也不是完整冷启动到首帧；其中包含 WSL 互操作与 Windows 进程启动开销。

### 候选 SHA-256 `368b9daf...`，本地临时目录（旧候选，保留原始记录）

原始数据：[dist/performance/windows-demo-final-368b9daf6c28.json](../dist/performance/windows-demo-final-368b9daf6c28.json)（该候选随后做过界面修正，最终候选以文末数据为准）

| 阶段 | 样本 | CPU 单核均值 | working set 末值 | private 末值 | threads | handles |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| initial | 15 | 0% | 53.82 MiB | 81.67 MiB | 28 | 1160 |
| steady | 16 | 2.59% | 54.11 MiB | 81.82 MiB | 29 | 1164 |
| hidden | 16 | 0.37% | 54.11 MiB | 81.82 MiB | 29 | 1164 |
| refresh（F5） | 16 | 1.12% | 55.07 MiB | 82.77 MiB | 30 | 1174 |
| toggle（同窗口隐藏/显示） | 15 | 0.40% | 55.13 MiB | 83.04 MiB | 30 | 1176 |

启动端点：**6,536 ms**。

### 候选 SHA-256 `368b9daf...`，UNC 路径启动

原始数据：[dist/performance/windows-demo-unc.json](../dist/performance/windows-demo-unc.json)

启动端点：**13,278 ms**；稳态 working set 57.10 MiB、private 88.21 MiB、threads 33、handles 1193，隐藏/刷新阶段 CPU 采样均值为 0%。UNC 启动明显更慢，符合从 `\\wsl.localhost` 加载 exe 的额外开销；不能当作正常安装路径性能。

## 解释与限制

- 采样间隔 250ms、每阶段约 4 秒，CPU 为 `TotalProcessorTime` 差分的“单核百分比”，短时采样噪声大；0% 只表示该窗口内未观察到 CPU 时间增长，不证明无后台工作。
- 每阶段 15–16 个样本、总时长约 20 秒，不能证明无内存泄漏；只记录本次候选在该时长内的观测。
- `initial/steady` 为同一进程连续阶段，后阶段包含此前缓存；`refresh` 通过向自有窗口发送 F5 键消息触发，`toggle` 是同一窗口反复隐藏/显示，不是多实例开关。
- 宿主已有 Ubuntu 与 archlinux 运行中；demo 模式不查询它们，也不启停它们。真实只读列表和宿主注册表数据见 `dist/verification`。
- 未测量真实 50 个运行发行版的资源轮询、真实安装/导入长任务、GPU 呈现、冷启动磁盘缓存、或 Windows 高 DPI 交互延迟。

## 生命周期回归

- `Poller.Stop` 只取消上下文，不等待 Fetch 或 UI 回调；`Done` 仅测试／事件循环结束使用。
- 停止后的结果因代际或 `Active()` 失效被丢弃；UI 回调前检查窗口存活。
- 隐藏/失焦使用至少 30 秒间隔；显示/聚焦恢复设置间隔；配置不变的唤醒不会重置计时器。
- 资源快照串行采样，每次只读运行列表一次；不为停止态发行版执行 Linux 命令。
- 任务完成刷新只发送合并信号，由主线程读取任务快照并通知轮询器。


## 最终候选（交付时）

最终候选 SHA-256：`1628e065ba13e71a6de081288ebe73135d7158beb4a5eab72956f907d86cf10c`（`dist/candidate/lite-wsl.exe`）。该版本在旧候选之后修正了配置保存按钮位置、筛选选择同步、任务历史上限与列表选择行为，把系统标题栏替换为隐藏标题栏 + 应用自绘标题栏（保留原生按钮、阴影与边缘缩放），并接入 6 套经典主题与 Tern 令牌，重新通过全量测试与 race。benchmark 为同一台机器本轮重跑；主题渲染增加少量令牌计算，10 行 View 约 291µs。

本轮最后一次 Windows demo 采样使用 `51d520d1…` 哈希的临时构建，早于最终的筛选选择修正，未发现监测差异。最终候选尚未重新采样，旧数据不能冒充最终二进制数据。每条记录的 JSON 均含 `SourceExecutable`、`OwnedPID`、`CapturedAt` 与阶段汇总；临时文件清理在脚本退出时等待进程退出后重试，独立残留目录的清理也仅限自有 `lite-wsl-probe-<32 hex>` 路径。

### 本轮额外观测

- 一次本地临时目录的采样（`51d520d1…`）：启动端点 6,367ms；稳态 working set 53.95MiB、private 81.61MiB、threads 29、handles 1163；隐藏与刷新阶段该 4 秒窗口 CPU 采样均值 0%。原始数据见 `dist/performance/windows-demo-final-51d520d11e33.json`。
- 没有观察到持续增长趋势的结论：这些阶段每段仅约 4 秒，既不能证明泄漏，也不能证明无泄漏。
- 同一窗口的隐藏/显示前后，working set 与 threads 基本稳定，但这只是短窗口观测；未做 GC 强制、句柄类型分解、首帧耗时或长时间循环测试。


## 当前候选的真实 Windows 证据

`dist/verification/titlebar-windows.png` 由 `scripts/capture-demo-window.ps1` 对本轮候选的 `--demo` 实例截取：1200×840、One Dark Pro、原生最小化/最大化/关闭按钮与标题栏品牌同屏且不重叠。该图来自真实 Windows 进程，但只覆盖默认主题静态首屏；主题切换、托盘、显示缩放与长时间资源占用仍未人工验收。
