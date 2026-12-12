package i18n

func init() {
	for k, v := range map[string][2]string{
		"sidebar.other":     {"其他状态", "OTHER"},
		"detail.systemInfo": {"系统信息 · fastfetch", "System information · fastfetch"},
		"titlebar.drag":     {"应用标题栏拖动区域", "Application title bar drag area"},
		"file.selectConfig": {"选择配置文件…", "Choose configuration file…"},
		"conf.clearGlobal":  {"确认清空 .wslconfig？保存前会备份，且不会自动重启 WSL。", "Clear .wslconfig? A backup will be created; WSL will not restart automatically."},
		"conf.advanced":     {"高级文本编辑", "Advanced text editor"},
		"file.selectFile":   {"选择归档文件…", "Choose archive…"}, "file.selectParent": {"选择父目录…", "Choose parent folder…"}, "file.selectOutput": {"选择输出位置…", "Choose output…"},
		"actions.terminalResult": {"终端已启动；命令执行结果请在终端中查看。", "Terminal launched; inspect the command result in the terminal."},
		"actions.edit":           {"编辑", "Edit"},
		"conf.readFirst":         {"请先读取配置；读取成功前不会允许保存。", "Read configuration before editing or saving."}, "conf.structuredHint": {"空白字段保留原配置；删除键请用下方高级文本。", "Empty fields preserve existing settings. Use advanced text to delete keys."}, "conf.systemdHint": {"true / false；仅 WSL 2，需支持 systemd 的新版 Store WSL（0.67.6+）。", "true / false; WSL 2 with systemd-capable Store WSL (0.67.6+)."}, "conf.userHint": {"用户必须已存在；重启发行版后生效。", "User must already exist. Applies after restarting the distribution."}, "conf.interop": {"Windows 互操作", "Windows interoperability"}, "conf.memory": {"内存上限", "Memory limit"}, "conf.cpu": {"CPU 核心上限", "Processor limit"}, "conf.swap": {"Swap 大小", "Swap size"}, "conf.network": {"网络模式", "Networking mode"}, "conf.networkHint": {"mirrored/bridged 等选项需要对应 Windows 版本与 Store WSL 支持；bridged 在新版 WSL 中已弃用。高级文本保留未知选项。更改后需由用户明确重启 WSL。", "mirrored/bridged require matching Windows and Store WSL support; bridged is deprecated in newer WSL. Advanced text preserves unknown options. Restart WSL explicitly to apply."},

		"detail.vhd": {"VHD 文件大小（非虚拟容量）", "VHD file size (not virtual capacity)"}, "detail.vhdCapacity": {"虚拟容量", "Virtual capacity"}, "detail.vhdPath": {"VHD 路径", "VHD path"}, "detail.systemVersion": {"WSL / Windows 版本", "WSL / Windows versions"}, "detail.readOS": {"读取 Linux 系统信息", "Read Linux OS information"},
		"manage.move": {"移动安装目录", "Move installation"}, "manage.resize": {"扩容磁盘", "Expand disk"}, "manage.version": {"转换 WSL 1 / 2", "Convert WSL 1 / 2"}, "manage.user": {"设置默认用户", "Set default user"}, "manage.description": {"仅显示当前 WSL 支持的操作。移动或转换前需停止目标；扩容前需明确关闭所有 WSL。建议先备份。", "Only supported operations appear. Stop the target before moving or converting; shut down all WSL before expanding. Back up first."}, "manage.valueHint": {"移动：新绝对路径；扩容：256GB；版本：1 或 2；用户：已有 Linux 用户名。", "Move: new absolute path; size: 256GB; version: 1 or 2; user: existing Linux user."}, "manage.unsupported": {"尚未检测到可用管理能力，请刷新详情或使用支持这些选项的 Store WSL。", "Management capabilities are unavailable. Refresh details or use Store WSL supporting these options."}, "manage.confirm": {"确认对 %s 执行 %s，目标值为 %s？操作可能耗时，失败时不会自动注销或回滚；请先备份。", "Run %s / %s with value %s? This may take time. Failures do not unregister or roll back. Back up first."}, "file.browse": {"浏览…", "Browse…"},
		"nav.activity": {"任务活动", "Activity"}, "page.activity": {"任务活动", "Activity"}, "conf.clearConfirm": {"确认清空 wsl.conf？此操作会移除全部配置，保存前仍会备份。", "Clear all of wsl.conf? A backup will be made before saving."},
		"filter.version": {"筛选 WSL 版本", "Filter WSL version"}, "filter.allVersions": {"全部版本", "All versions"}, "column.name": {"名称 / 身份", "Name / identity"}, "column.status": {"状态", "Status"}, "column.resources": {"文件系统 / 负载", "Filesystem / load"},
		"detail.overview": {"概览", "Overview"}, "detail.configuration": {"配置", "Configuration"}, "detail.management": {"管理", "Manage"}, "detail.path": {"安装路径", "Install path"},
		"resource.vmMemory": {"WSL 虚拟机内存（共享）", "WSL VM memory (shared)"}, "resource.filesystem": {"根文件系统用量（df）", "Root filesystem usage (df)"}, "resource.loadOnly": {"系统平均负载（非 CPU 使用率）", "Load average (not CPU utilization)"}, "resource.explanation": {"内存为 WSL 共享虚拟机视角，df 不是 VHD 大小，load 不是 CPU 百分比；未运行或不可用时显示 —。", "Memory is shared VM memory. df is not VHD size; load is not CPU percentage. Unavailable values show —."},
		"detail.back":           {"返回发行版", "Back to distributions"},
		"filter.clearSearch":    {"清空搜索", "Clear search"},
		"settings.secondsUnit":  {"秒", "sec"},
		"settings.languageHint": {"切换界面显示语言，立即生效。", "Switch interface display language immediately."},
		"settings.reset":        {"还原", "Reset"},
		"settings.savedStatus":  {"所有更改已保存", "All changes saved"},
		"detail.noExtraMeta":    {"暂无额外注册信息", "No additional registration metadata"},
		"detail.vhdShort":       {"VHD 大小", "VHD size"},
		"detail.versionShort":   {"系统版本", "Versions"},
	} {
		messages[k] = v
	}
}
