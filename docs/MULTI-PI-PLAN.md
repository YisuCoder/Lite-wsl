# 多 Pi 并行计划（快速迭代）

日期：2026年12月09日。用户要求分配多个 Pi 并行推进，同时监督、避免重复和文件冲突。当前主 Pi 仍在 `/home/suyu/lite-wsl` 做 UI/主题/功能返工，工作树有大量未提交改动；在它结束并提交检查点之前，**不允许第二个 Pi 写同一目录**。

## 当前并行

| 成员 | 工作区 | 分支 | 任务 | 写入范围 |
| --- | --- | --- | --- | --- |
| 主 Pi | `/home/suyu/lite-wsl` | `pi/team` | 完成 UI/主题/标题栏/已核实功能缺陷 | 所有业务代码；结束前独占 |
| 审计 Pi | `/home/suyu/lite-wsl-audit` | 无（快照副本） | 独立功能矩阵、验证审计、缺陷清单 | 仅 `docs/FEATURE-MATRIX.md`、`docs/VERIFICATION-AUDIT.md`、`docs/REVIEW-FINDINGS.md` |

审计工作区是当前工作树的快照，只读核查，不接触真实发行版写操作，不修改主工作区。

## 检查点之后（C0）

主 Pi 完成后，主助手必须：

1. 读取 `.pi-events.jsonl` 的最后 `delegate_done`，确认 `completed`。
2. 亲读 diff、构建、测试、截图；核心问题交主 Pi 返工，不直接放行。
3. 在 `pi/team` 本地提交检查点（不 push），记录提交号作为所有 worktree 的基线。

## 并行工作树与归属

从 C0 创建：

| 成员 | 工作区 | 分支 | 任务 | 独占文件 |
| --- | --- | --- | --- | --- |
| 后端 Pi | `/home/suyu/lite-wsl-backend` | `pi/backend` | 移动/扩容/WSL1-2 转换/默认用户/详情/VHD；配置与动作语义；对应测试 | `internal/wsl/**`（除 `resources.go`）、`internal/config/**`、`internal/actions/**`、其测试 |
| 性能 Pi | `/home/suyu/lite-wsl-perf` | `pi/perf` | 轮询生命周期、退出死锁、任务锁、资源采样、benchmark、Windows 性能脚本 | `internal/app/poller.go`、`internal/app/poller_test.go`、`internal/tasks/**`、`internal/wsl/resources.go`、`internal/wsl/benchmark_test.go`、`internal/app/benchmark_test.go`、`scripts/measure-demo.ps1`、`docs/PERFORMANCE.md` |
| 发布 Pi | `/home/suyu/lite-wsl-release` | `pi/release` | 构建/候选/校验/打包文档；不碰 UI 业务 | `scripts/build-windows.sh`、`scripts/check-output.ps1`、`docs/BUILD.md`、`docs/VERIFICATION.md` |

主助手保留：

- `internal/app/**`（除 `poller.go`、benchmark 测试）
- `internal/i18n/**`
- `main.go`、`main_test.go`
- UI 截图与视觉验收
- 合并、提交、最终候选构建

## 冲突规则

- 每个文件只有一个写者；跨范围需要改接口时，先在 `.pi-events.jsonl` 或汇报中提出，由主助手协调，不直接修改对方文件。
- 后端 Pi 不新增 UI 入口；它提供后端 API + 测试，UI 接线由主助手在合并后完成，或另开 UI 轮次。
- 性能 Pi 不改 UI 视觉；发布 Pi 不改业务逻辑。
- 所有成员禁止 `git add`、`git commit`、`git push`；主助手统一提交。
- 所有真实发行版写操作仍需单独授权；测试只用 fakeRunner/临时目录。

## 合并顺序

1. `pi/backend`
2. `pi/perf`
3. `pi/release`
4. 审计文档（手工合并到 `docs/`）
5. 主助手做 UI 接线、全量测试、截图、Windows 候选构建

每次合并后立即跑 `gofmt`、`go test ./...`、`go vet ./...`；冲突超过 3 个文件或涉及共享 `state.go`/`backend.go` 时停止自动合并，改由主助手手工整合。
