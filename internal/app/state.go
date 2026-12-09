package app

import (
	"sync"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/config"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

type Confirm struct {
	Kind   string
	Distro wsl.Distro
	Input  string
	Err    string
}

type App struct {
	Backend  Backend
	Store    *settings.Store
	Settings settings.Settings
	Tasks    *tasks.Manager
	Actions  *actions.Service
	// Dispatch 把后台结果送回 UI 主线程；为 nil 时同步执行（仅测试与 demo）。
	Dispatch   func(func())
	Invalidate func()
	mu         sync.Mutex

	Lang, ThemeSetting string
	LangIdx, ThemeIdx  int
	Page               string

	// 下列状态仅控制视觉呈现，不改变业务任务与执行语义。
	FilterIdx, BackupTab, SettingsTab           int
	DetailOpen, ActionEditorOpen, TasksExpanded bool
	MoreDistro                                  string

	Distros                []wsl.Distro
	Query, Selected        string
	ListErr, Status, Toast string

	Online    []wsl.Online
	OnlineErr string

	Resources    map[string]wsl.Resources
	ResourceNote string

	ImportName, ImportDir, ImportArchive string
	ExportPath, CloneName, CloneDir      string
	BackupMsg, BackupErr                 string

	WSLConfig                    *config.Document
	WSLConfigText, WSLConfigPath string
	WSLConfigMsg, WSLConfigErr   string

	ConfTarget, ConfText, ConfMsg, ConfErr string
	DistroConf                             map[string]string

	Confirm                                *Confirm
	ActionsPath, ActionMsg, ActionErr      string
	ActionDistrosText                      string
	OnQuitConfirmed                        func()
	OnQuitPrompt                           func()
	ThemeApply                             func(string)
	RuntimeApply                           func(settings.Settings)
	Demo                                   bool
	ActionDraft                            actions.Action
	SettingsPoll, SettingsMsg, SettingsErr string
}
