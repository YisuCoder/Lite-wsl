package i18n

func init() {
	for key, value := range map[string][2]string{
		"mirror.downloadBytes":     {"镜像下载", "Image download"},
		"mirror.written":           {"已写入", "Written"},
		"mirror.tab":               {"镜像源安装", "Install from mirrors"},
		"mirror.official":          {"WSL 官方目录", "WSL catalog"},
		"mirror.description":       {"自动测速、校验镜像，再导入新的 WSL 2 环境。", "Probe sources, verify the image, then import a new WSL 2 environment."},
		"mirror.integrity":         {"所有候选源必须提供同一 SHA-256 镜像。校验通过后只导入一次，导入失败不重复尝试。", "All sources must match the same SHA-256. Import runs once after verification; an import failure is not retried."},
		"mirror.install":           {"测速并安装", "Find best source & install"},
		"mirror.recommended":       {"推荐", "Best"},
		"mirror.retry":             {"重试安装", "Retry install"},
		"mirror.probe":             {"测试镜像源", "Test sources"},
		"mirror.directoryHint":     {"选择尚不存在的安装目录；默认位置可在镜像源配置中修改。", "Choose a directory that does not exist. Change the default root in source settings."},
		"mirror.rootRequired":      {"请填写绝对安装路径。", "Enter an absolute installation path."},
		"mirror.noEnabled":         {"请先启用至少一个镜像源。", "Enable at least one source first."},
		"mirror.unreachable":       {"没有可用镜像源，请查看测速结果或使用 WSL 官方目录。", "No reachable source. Inspect probe results or use the WSL catalog."},
		"mirror.results":           {"镜像源与测速结果", "Sources & probe results"},
		"mirror.notTested":         {"尚未测试", "Not tested"},
		"mirror.disabled":          {"已禁用", "Disabled"},
		"mirror.probeHint":         {"每源最多取样 256 KiB，最多并发 4 个。按延迟和实测吞吐估算传输耗时，结果仅代表当前网络。", "Samples up to 256 KiB per source, four at a time. Ranks estimated transfer time using latency and sampled throughput; results reflect the current connection."},
		"mirror.fallbackNotice":    {"该源下载失败，已尝试后续源", "Download failed; tried the next source"},
		"mirror.cancelHint":        {"取消可停止测速与下载；进入导入阶段后只取消客户端等待，可能保留临时归档供 WSL 继续读取。", "Cancel stops probing and downloading. During import it only stops the client from waiting; the archive may be kept so WSL can finish reading it."},
		"mirror.configure":         {"镜像源配置", "Configure sources"},
		"mirror.configHint":        {"编辑镜像名称、SHA-256、默认安装目录与 sources 列表。每源可修改 URL 或 enabled；不同镜像必须同时更新 SHA-256。保存前会备份原配置。", "Edit the image name, SHA-256, default installRoot and sources list. Change each URL or enabled flag; a different image requires its matching SHA-256. Saving backs up the previous configuration."},
		"mirror.resetNotice":       {"已填入内置配置，保存后生效。", "Built-in sources filled in; save to apply."},
		"mirror.saveConfig":        {"保存镜像源", "Save sources"},
		"mirror.resetConfig":       {"填入内置配置", "Use built-in sources"},
		"mirror.phase.probing":     {"正在并发测速", "Testing sources"},
		"mirror.phase.probed":      {"测速完成，推荐源", "Test complete; recommended source"},
		"mirror.phase.downloading": {"正在下载镜像", "Downloading image"},
		"mirror.phase.fallback":    {"下载失败，切换镜像源", "Download failed; switching source"},
		"mirror.phase.verified":    {"SHA-256 校验通过", "SHA-256 verified"},
		"mirror.phase.importing":   {"正在导入 WSL 2", "Importing into WSL 2"},
		"mirror.phase.done":        {"镜像安装完成", "Mirror installation complete"},
		"mirror.phase.failed":      {"操作失败", "Operation failed"},
		"mirror.phase.canceled":    {"已取消", "Canceled"},
	} {
		messages[key] = value
	}
}
