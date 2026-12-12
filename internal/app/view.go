package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func (a *App) OpenSettings() {
	a.ensureSettingsBaseline()
	a.SettingsOpen = true
}

func (a *App) CloseSettings() {
	a.SettingsOpen = false
	a.SettingsQuery = ""
}

func (a *App) View(c *ui.Context) {
	a.configureDesign(c)
	d := design(c)
	width, _ := c.Size()

	// 全局快捷键。
	if c.Shortcut(0, ui.KeyF5) || c.Shortcut(ui.Cmd, ui.KeyR) {
		a.Refresh()
	}
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		if a.SettingsOpen {
			a.CloseSettings()
		} else {
			a.OpenSettings()
		}
		a.invalidate()
	}
	if c.Shortcut(0, ui.KeyEscape) {
		switch {
		case a.MoreDistro != "":
			a.MoreDistro = ""
		case a.Confirm != nil:
			a.Confirm = nil
		case a.ActionEditorOpen:
			a.ActionEditorOpen = false
		case a.SettingsOpen:
			a.CloseSettings()
		case a.DetailOpen && width < workbenchBreakpoint:
			a.DetailOpen = false
		case a.Query != "":
			a.Query = ""
		}
		a.invalidate()
	}

	pad := pagePadFor(width)
	blocked := a.SettingsOpen || a.Confirm != nil || a.ActionEditorOpen
	if !blocked && c.Shortcut(ui.Cmd, ui.KeyB) {
		a.SidebarCollapsed = !a.SidebarCollapsed
	}
	if !blocked && (c.Shortcut(ui.Cmd, ui.KeyK) || (!c.FocusTakesText() && c.Shortcut(0, ui.KeySlash))) {
		a.Page = "distros"
		a.SidebarCollapsed = false
		a.DetailOpen = false
		a.FocusDistroSearch = true
	}
	if a.Page == "distros" {
		a.syncDistroSelection()
	}

	ui.Column(c).Fill().Background(d.Canvas).Children(func() {
		a.viewApplicationTitleBar(c)
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			if width >= workbenchBreakpoint && !a.SidebarCollapsed {
				a.viewDistroDirectory(c, false)
			}
			ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Background(d.Canvas).Children(func() {
				switch a.Page {
				case "distros":
					a.viewDistros(c)
				case "settings":
					a.viewSettingsEmbedded(c)
				default:
					ui.Scroll(c.Key("page-scroll-" + a.Page)).Grow(1).Children(func() {
						ui.Column(c).FillWidth().Padding(18, pad, pad, pad).Gap(16).Children(func() {
							notice(c, a.Toast, false)
							switch a.Page {
							case "install":
								a.viewInstall(c)
							case "backup":
								a.viewBackup(c)
							case "actions":
								a.viewActions(c)
							case "activity":
								a.viewActivity(c)
							}
						})
					})
				}
			})
		})
		a.viewTasks(c)
	})

	if a.SettingsOpen {
		a.viewSettingsModal(c)
	}
	if a.Confirm != nil {
		a.viewConfirm(c)
	}
}

// isDangerConfirm 标识需要使用危险样式的确认操作。
func isDangerConfirm(kind string) bool {
	switch kind {
	case "unregister", "shutdown", "stop", "restart", "clearglobal", "clearconf", "actiondelete":
		return true
	}
	return false
}

func (a *App) viewConfirm(c *ui.Context) {
	cf := a.Confirm
	open := true
	ui.DialogBase(c.Key("confirmation"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		danger := isDangerConfirm(cf.Kind)
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		p.Width(440).MaxWidthPercent(90).Padding(20, 22).Gap(14).Radius(dialogRadius).
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 16, 44, -6, ui.RGBA(0, 0, 0, 0.45)).Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			iconBg, iconFg, iconName := d.AccentSoft, d.Accent, "info"
			if danger {
				iconBg, iconFg, iconName = d.DangerSoft, d.Danger, "alert"
			}
			ui.Box(c).Size(36, 36).Radius(rowRadius).Background(iconBg).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons[iconName]).FontSize(iconLg).TextColor(iconFg)
			})
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				title := a.t("confirm.title")
				switch cf.Kind {
				case "unregister":
					title = a.t("confirm.unregister.title")
				case "actiondelete":
					title = a.t("actions.deleteTitle")
				}
				ui.Text(c, title).FontSize(sectionSize).FontWeight(600)
				ui.Text(c, a.t("confirm.caution")).FontSize(metaSize).TextColor(d.Text3)
			})
		})
		body := func(s string) {
			ui.Text(c, s).FontSize(bodySize).TextColor(d.Text2).LineHeight(1.5)
		}
		switch cf.Kind {
		case "unregister":
			body(a.t("confirm.unregister.body", cf.Distro.Name))
			field(c, "unregister-name", a.t("confirm.nameField"), "", &cf.Input)
		case "shutdown":
			body(a.t("confirm.shutdown.body"))
		case "stop":
			body(a.t("confirm.stop.body", cf.Distro.Name))
		case "restart":
			body(a.t("confirm.restart.body", cf.Distro.Name))
		case "readconf":
			body(a.t("settings.confirmStartRead", cf.Distro.Name))
		case "manage":
			body(a.t("manage.confirm", cf.Distro.Name, cf.Input, cf.Text))
		case "clearglobal":
			body(a.t("conf.clearGlobal"))
		case "clearconf":
			body(a.t("conf.clearConfirm"))
		case "writeconf":
			body(a.t("settings.confirmStartWrite", cf.Distro.Name))
		case "action":
			for _, x := range a.Actions.List() {
				if x.ID == cf.Input {
					body(a.t("actions.confirmRun", cf.Distro.Name, x.Name))
				}
			}
		case "actiondelete":
			body(a.t("actions.deleteBody", cf.Text))
		case "taskcancel":
			if task, ok := a.Tasks.Task(cf.Input); ok {
				body(a.t("confirm.cancelTask", task.Title))
			}
		case "quit":
			body(a.t("quit.busy"))
		}
		notice(c, cf.Err, true)
		separator(c)
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).OnClick(func() { a.Confirm = nil; a.invalidate() })
			label := a.t("common.confirm")
			if cf.Kind == "unregister" {
				label = a.t("confirm.unregister.action")
			} else if cf.Kind == "actiondelete" {
				label = a.t("actions.deleteConfirm")
			}
			kind := primary
			if danger {
				kind = dangerSolid
			}
			actionButton(c, label, "", kind).OnClick(func() { a.ConfirmRun(); a.invalidate() })
		})
	})
	if !open {
		a.Confirm = nil
	}
}

func firstActiveTask(list []tasks.Task) (tasks.Task, bool) {
	for _, t := range list {
		if t.State == tasks.Running || t.State == tasks.Pending {
			return t, true
		}
	}
	return tasks.Task{}, false
}

// viewTasks 对标 WSL UI 底部 28px 总览状态栏：
// 左侧状态灯 + WSL 版本 + 实例/活动计数 + 默认发行版；右侧任务进度与运行态提示。
func (a *App) viewTasks(c *ui.Context) {
	if a.Tasks == nil {
		return
	}
	d := design(c)
	width, _ := c.Size()
	list := a.Tasks.Snapshot()
	active, failed := 0, 0
	for _, t := range list {
		if t.State == tasks.Running || t.State == tasks.Pending {
			active++
		}
		if t.State == tasks.Failed {
			failed++
		}
	}
	runningCount := 0
	defaultName := ""
	for _, x := range a.Distros {
		if x.State == wsl.Running {
			runningCount++
		}
		if x.Default {
			defaultName = x.Name
		}
	}
	wslVer, _, _ := parseWSLVersionSummary(a.DetailInfo.WSLVersion)

	ui.Row(c).Height(statusBarHeight).Shrink(0).Padding(0, 16).Gap(12).AlignItems(ui.Center).
		Background(d.Sidebar).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
		dotColor := d.Success
		statusTxt := a.t("status.ready")
		if a.Loading {
			dotColor = d.Accent
			statusTxt = a.t("status.loading")
		}
		if a.Demo {
			dotColor = d.Accent
			statusTxt = a.t("status.demo")
		}
		if a.ListErr != "" {
			dotColor = d.Danger
			statusTxt = a.t("status.wslMissing")
		}
		ui.Box(c).Size(7, 7).Radius(4).Background(dotColor).Shrink(0)
		if wslVer != "" && !a.Demo {
			ui.Text(c, "WSL "+wslVer).Font(monoFont).FontSize(metaSize).TextColor(d.Text2).SingleLine().Shrink(0)
		} else {
			ui.Text(c, statusTxt).FontSize(metaSize).TextColor(d.Text2).SingleLine().Shrink(0)
		}
		ui.Box(c).Size(1, 11).Background(d.Line1).Shrink(0)
		ui.Text(c, a.t("status.count", len(a.Distros), runningCount)).FontSize(metaSize).FontFeatures("tnum").TextColor(d.Text3).SingleLine().Shrink(0)
		filtering := a.Query != "" || a.FilterIdx != 0 || a.VersionFilter != 0
		if defaultName != "" && !filtering && width >= workbenchBreakpoint {
			ui.Box(c).Size(1, 11).Background(d.Line1).Shrink(0)
			ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("distro.default")).FontSize(metaSize).TextColor(d.Text4).SingleLine()
				ui.Text(c, defaultName).MaxWidth(160).Tooltip(defaultName).FontSize(metaSize).FontWeight(500).TextColor(d.Accent).SingleLine()
			})
		}

		if len(list) > 0 {
			ui.Box(c).Size(1, 11).Background(d.Line2).Shrink(0)
			last := list[len(list)-1]
			value := last.Title + " · " + a.stateText(last.State)
			if last.Stage != "" {
				value += " · " + last.Stage
			}
			if last.Err != "" {
				value += " · " + last.Err
			}
			ui.Text(c, value).FontSize(metaSize).TextColor(d.Text3).Grow(1).MinWidth(0).SingleLine().Tooltip(value)
			if active > 0 {
				cancelTarget, ok := firstActiveTask(list)
				if !ok {
					cancelTarget = last
				}
				cancelBtn := ui.ButtonBase(c).Label(a.t("task.cancel")+" "+cancelTarget.Title).Tooltip(a.t("task.cancel")+" "+cancelTarget.Title).
					Size(20, 20).Center().Radius(4)
				cbg, cfg := ui.Transparent, d.Text3
				if cancelBtn.Hovered() {
					cbg, cfg = d.DangerSoft, d.Danger
				}
				cancelBtn.Background(hoverColor(cancelBtn, "tc-bg", cbg, cancelBtn.Hovered())).
					TextColor(hoverColor(cancelBtn, "tc-fg", cfg, cancelBtn.Hovered()))
				cancelBtn.Children(func() { ui.Icon(c, icons["close"]).FontSize(iconXs) }).OnClick(func() {
					a.Confirm = &Confirm{Kind: "taskcancel", Input: cancelTarget.ID}
				})
			}
		} else {
			ui.Spacer(c)
		}

		taskBtn := ui.ButtonBase(c).Label(a.t("status.tasks")+fmt.Sprintf("  %d / %d", active, failed)).
			Height(22).Padding(0, 8).Gap(5).Radius(4).FontSize(metaSize)
		tbg, tfg := ui.Transparent, d.Text3
		if taskBtn.Hovered() {
			tbg, tfg = d.HoverSidebar, d.Text
		}
		taskBtn.Background(hoverColor(taskBtn, "tb-bg", tbg, taskBtn.Hovered())).
			TextColor(hoverColor(taskBtn, "tb-fg", tfg, taskBtn.Hovered()))
		taskBtn.Children(func() {
			ui.Icon(c, icons["load"]).FontSize(iconXs)
			ui.Text(c, a.t("status.tasks")+fmt.Sprintf(" %d / %d", active, failed)).SingleLine().FontFeatures("tnum")
		}).OnClick(func() { a.SettingsOpen = false; a.Page = "activity" })

		shortcut := a.t("status.shortcuts")
		if width < workbenchBreakpoint {
			shortcut = "F5 · Ctrl+,"
		}
		ui.Text(c, shortcut).FontSize(captionSize).TextColor(d.Text3).SingleLine().Shrink(0)

	})
}

func (a *App) viewActivity(c *ui.Context) {
	d := design(c)
	list := a.Tasks.Snapshot()
	pageHeader(c, a.t("nav.activity"), a.t("task.cancelHint"), func() {
		actionButton(c, a.t("task.clear"), "check", secondary).OnClick(func() { a.Tasks.ClearFinished() })
	})
	if len(list) == 0 {
		panel(c).Children(func() {
			ui.Column(c).Padding(28, 16).Center().Gap(8).Children(func() {
				ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
					ui.Icon(c, icons["load"]).FontSize(20).TextColor(d.Text3)
				})
				ui.Text(c, a.t("task.none")).FontSize(bodySize).FontWeight(500).TextColor(d.Text2)
			})
		})
		return
	}
	settingGroup(c).Children(func() {
		for idx, i := 0, len(list)-1; i >= 0; i-- {
			t := list[i]
			if idx > 0 {
				insetSeparator(c)
			}
			idx++
			fg, bg := d.Text3, d.SubtleFill
			switch t.State {
			case tasks.Running:
				fg, bg = d.Accent, d.AccentSoft
			case tasks.Succeeded:
				fg, bg = d.Success, d.SuccessSoft
			case tasks.Failed:
				fg, bg = d.Danger, d.DangerSoft
			case tasks.Pending:
				fg, bg = d.Warning, d.WarningSoft
			}
			ui.Column(c.Key(t.ID)).Padding(12, 16).Gap(6).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t.Title).FontSize(bodySize).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Tooltip(t.Title)
					badge(c, a.stateText(t.State), fg, bg)
					if t.Cancel != nil {
						actionButton(c, a.t("task.cancel"), "close", destructive).Label(a.t("task.cancel") + " " + t.Title).Height(compactControlHeight).OnClick(func() {
							a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID}
						})
					}
				})
				if t.Stage != "" {
					ui.Text(c, t.Stage).FontSize(metaSize).TextColor(d.Text3)
				}
				if t.Kind == "mirror-install" && t.BytesDone > 0 {
					text := a.t("mirror.downloadBytes") + fmt.Sprintf(" · %.1f MiB", float64(t.BytesDone)/(1<<20))
					if t.BytesTotal > 0 {
						text += fmt.Sprintf(" / %.1f MiB", float64(t.BytesTotal)/(1<<20))
						ternMeter(c, "task-download-"+t.ID, float32(t.BytesDone)/float32(t.BytesTotal), d.Accent)
					}
					ui.Text(c, text).FontSize(metaSize).TextColor(d.Text3)
				}
				if t.Err != "" {
					notice(c, t.Err, true)
				}
			})
		}
	})
}

func (a *App) stateText(s tasks.State) string {
	switch s {
	case tasks.Succeeded:
		return a.t("task.succeeded")
	case tasks.Failed:
		return a.t("task.failed")
	case tasks.Canceled:
		return a.t("task.canceled")
	case tasks.Pending:
		return a.t("task.pending")
	}
	return a.t("task.running")
}

func (a *App) stateLabel(s string) string {
	switch s {
	case "running":
		return a.t("distro.running")
	case "stopped":
		return a.t("distro.stopped")
	case "transition":
		return a.t("distro.transition")
	}
	return a.t("distro.unknown")
}

func (a *App) stepDistroSelection(delta int) {
	rows := a.directoryRows()
	var positions []int
	current := -1
	for i, row := range rows {
		if row.index < 0 {
			continue
		}
		if a.Distros[row.index].Name == a.Selected {
			current = len(positions)
		}
		positions = append(positions, i)
	}
	if len(positions) == 0 {
		return
	}
	next := min(max(current+delta, 0), len(positions)-1)
	rowIndex := positions[next]
	a.Select(a.Distros[rows[rowIndex].index].Name)
	a.DistroList.ScrollIntoView(rowIndex)
	a.invalidate()
}

func (a *App) filteredDistros() []int {
	q := strings.ToLower(strings.TrimSpace(a.Query))
	var out []int
	for i, d := range a.Distros {
		if a.VersionFilter > 0 && d.Version != a.VersionFilter {
			continue
		}
		if a.FilterIdx == 1 && d.State != wsl.Running {
			continue
		}
		if a.FilterIdx == 2 && d.State != wsl.Stopped {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(d.Name), q) {
			out = append(out, i)
		}
	}
	return out
}
