package app

// RequestQuit 在有任务进行中时先确认；确认文案明确“退出不等于停止 WSL 作业”。
func (a *App) RequestQuit() {
	if a.Tasks != nil && a.Tasks.BusyAny() {
		a.Confirm = &Confirm{Kind: "quit"}
		a.invalidate()
		return
	}
	if a.OnQuitConfirmed != nil {
		a.OnQuitConfirmed()
	}
}
