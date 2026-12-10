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
		case a.DetailOpen:
			a.DetailOpen = false
		case a.Query != "":
			a.Query = ""
		}
		a.invalidate()
	}
	if a.Page == "distros" && !a.SettingsOpen && !a.DetailOpen && a.Confirm == nil && !a.ActionEditorOpen {
		if c.Shortcut(0, ui.KeyDown) {
			a.stepDistroSelection(1)
		} else if c.Shortcut(0, ui.KeyUp) {
			a.stepDistroSelection(-1)
		}
	}

	width, _ := c.Size()
	pad := pagePadFor(width)

	// 无侧边栏的 WSL 控制中心布局：
	// 36px 原生标题栏 + 60px 命令控制顶栏 + 全宽主画布（发行版卡片网格或功能页）+ 28px 总览状态栏。
	ui.Column(c).Fill().Background(d.Canvas).Children(func() {
		a.viewApplicationTitleBar(c)
		a.viewCommandDeck(c)

		ui.Column(c).Grow(1).FillWidth().MinHeight(0).Background(d.Canvas).Children(func() {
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

		a.viewTasks(c)
	})

	if a.DetailOpen && a.Page == "distros" {
		if x, ok := a.SelectedDistro(); ok {
			a.viewDetailModal(c, x)
		}
	}
	if a.SettingsOpen {
		a.viewSettingsModal(c)
	}
	if a.Confirm != nil {
		a.viewConfirm(c)
	}
}

// ternDeckButton 严格遵循 Tern 色彩克制与动效规范：
// 日常按钮统一使用黑曜石中性发丝线表面（0ms 移入 / 150ms 移出 + 0.97 微按压），
// 仅危险按钮在悬停时浮现柔和语义红，杜绝霓虹彩色框轰炸。
func ternDeckButton(c *ui.Context, key, label, icon string, dangerHover bool) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c.Key(key)).Label(label).Height(30).Padding(0, 12).Gap(6).Radius(7).FontSize(bodySize)
	bg, bd, fg := d.Surface, d.Line2, d.Text2
	if dangerHover {
		if e.Hovered() {
			bg, bd, fg = d.DangerSoft, mix(d.DangerSoft, d.Danger, 0.45), d.Danger
		}
		if e.Pressed() {
			bg, bd, fg = mix(d.DangerSoft, d.Danger, 0.16), d.Danger, d.Danger
		}
	} else {
		if e.Hovered() {
			bg, bd, fg = d.HoverSurface, d.Line3, d.Text
		}
		if e.Pressed() {
			bg, bd, fg = d.PressedSurface, d.Line3, d.Text
		}
	}
	instant := e.Hovered() || e.Pressed()
	e.Background(hoverColor(e, "tdb-bg", bg, instant)).
		Border(1, hoverColor(e, "tdb-bd", bd, instant)).
		TextColor(hoverColor(e, "tdb-fg", fg, instant))
	applyPressScale(e)
	e.Children(func() {
		if icon != "" {
			ico := ui.Icon(c, icons[icon]).FontSize(iconSm)
			if dangerHover && !e.Hovered() && !e.Pressed() {
				ico.TextColor(d.Text3)
			}
		}
		ui.Text(c, label).FontWeight(500).SingleLine()
	})
	return e
}

// viewCommandDeck 采用无重复品牌标题的极简控制顶栏：
// 左侧清晰页面标题（与子页返回入口）+ 低饱和 WSL/内核版本读数；右侧唯一暖琥珀主 CTA + 中性操作与扁平图标。
func (a *App) viewCommandDeck(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	compact := width < 960
	pad := pagePadFor(width)
	wslVer, kernelVer, _ := parseWSLVersionSummary(a.DetailInfo.WSLVersion)

	ui.Row(c.Key("command-deck")).Shrink(0).FillWidth().Padding(12, pad).Gap(12).Wrap().
		Justify(ui.SpaceBetween).AlignItems(ui.Center).
		Background(d.Canvas).BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
		// 左侧：页面主标题（点击返回发行版总览）+ 低饱和 WSL/内核版本胶囊。
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			brandBtn := ui.ButtonBase(c.Key("nav-distros")).Label(a.t("nav.distros")).Gap(8).Padding(3, 6).Radius(7).AlignItems(ui.Center)
			if brandBtn.Hovered() {
				brandBtn.Background(d.HoverSurface)
			}
			brandBtn.Children(func() {
				if a.Page != "distros" {
					ui.Icon(c, icons["arrow-left"]).FontSize(iconSm).TextColor(d.Text3)
				}
				title := a.t("page.distros")
				switch a.Page {
				case "install":
					title = a.t("page.install")
				case "backup":
					title = a.t("page.backup")
				case "actions":
					title = a.t("page.actions")
				case "activity":
					title = a.t("page.activity")
				case "settings":
					title = a.t("page.settings")
				}
				ui.Text(c, title).FontSize(17).FontWeight(600).TextColor(d.Text).SingleLine()
				if a.Page == "distros" {
					ui.Text(c, fmt.Sprintf("%d", len(a.Distros))).Font(monoFont).FontSize(11.5).FontWeight(500).
						FontFeatures("tnum").Padding(1, 7).Radius(pillRadius).
						Background(d.Surface).Border(1, d.Line1).TextColor(d.Text3).SingleLine()
				}
			}).OnClick(func() {
				a.SettingsOpen = false
				a.Page = "distros"
				a.invalidate()
			})

			// WSL 版本/内核信息胶囊（Tern 极简内陷发丝线样式）。
			if !compact && (wslVer != "" || kernelVer != "") {
				ui.Row(c).Padding(5, 11).Gap(10).Radius(pillRadius).Background(d.Sidebar).Border(1, d.Line1).AlignItems(ui.Center).Shrink(0).Children(func() {
					if wslVer != "" {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(6, 6).Radius(3).Background(d.Success).Shrink(0)
							ui.Text(c, "WSL").Font(monoFont).FontSize(11).TextColor(d.Text4).SingleLine()
							ui.Text(c, wslVer).Font(monoFont).FontSize(11.5).FontWeight(500).TextColor(d.Text2).SingleLine()
						})
					}
					if wslVer != "" && kernelVer != "" {
						ui.Box(c).Size(1, 10).Background(d.Line1).Shrink(0)
					}
					if kernelVer != "" {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							ui.Text(c, "KER").Font(monoFont).FontSize(11).TextColor(d.Text4).SingleLine()
							ui.Text(c, kernelVer).Font(monoFont).FontSize(11.5).TextColor(d.Text3).SingleLine()
						})
					}
				})
			}
		})

		// 右侧动作区：唯一暖琥珀主 CTA（安装发行版）+ Tern 中性发丝线按钮（导入/刷新/关闭 WSL）+ 扁平图标按钮。
		ui.Row(c).Gap(7).Wrap().AlignItems(ui.Center).Children(func() {
			actionButton(c.Key("nav-install"), a.t("header.install"), "plus", primary).Height(30).Padding(0, 12).Radius(7).
				OnClick(func() { a.SettingsOpen = false; a.Page = "install"; a.invalidate() })

			ternDeckButton(c, "nav-backup", a.t("header.import"), "backup", false).
				OnClick(func() { a.SettingsOpen = false; a.Page = "backup"; a.BackupTab = 0; a.invalidate() })

			ternDeckButton(c, "deck-refresh", a.t("common.refresh"), "refresh", false).
				OnClick(func() { a.Refresh(); a.invalidate() })

			ternDeckButton(c, "deck-shutdown", a.t("distro.shutdown"), "power", true).
				OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })

			ui.Box(c).Size(1, 16).Margin(0, 2).Background(d.Line1).Shrink(0)

			// 扁平无边框 Tern 工具图标：自定义动作、任务活动、毛玻璃设置。
			actBtn := iconButton(c.Key("nav-actions"), a.t("nav.actions"), "actions").Size(30, 30).Radius(7)
			if a.Page == "actions" {
				actBtn.Background(d.AccentSoft).TextColor(d.Accent)
			}
			actBtn.OnClick(func() { a.SettingsOpen = false; a.Page = "actions"; a.invalidate() })

			taskNav := iconButton(c.Key("nav-activity"), a.t("nav.activity"), "load").Size(30, 30).Radius(7)
			if a.Page == "activity" {
				taskNav.Background(d.AccentSoft).TextColor(d.Accent)
			}
			taskNav.OnClick(func() { a.SettingsOpen = false; a.Page = "activity"; a.invalidate() })

			gearBtn := iconButton(c.Key("nav-settings"), a.t("nav.settings"), "settings").Size(30, 30).Radius(7)
			if a.SettingsOpen || a.Page == "settings" {
				gearBtn.Background(d.AccentSoft).TextColor(d.Accent)
			}
			gearBtn.OnClick(func() { a.OpenSettings(); a.invalidate() })
		})
	})
}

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
		if wslVer != "" {
			ui.Text(c, "WSL "+wslVer).Font(monoFont).FontSize(metaSize).TextColor(d.Text2).SingleLine().Shrink(0)
		} else {
			ui.Text(c, statusTxt).FontSize(metaSize).TextColor(d.Text2).SingleLine().Shrink(0)
		}
		ui.Box(c).Size(1, 11).Background(d.Line1).Shrink(0)
		ui.Text(c, a.t("status.count", len(a.Distros), runningCount)).FontSize(metaSize).FontFeatures("tnum").TextColor(d.Text3).SingleLine().Shrink(0)
		filtering := a.Query != "" || a.FilterIdx != 0 || a.VersionFilter != 0
		if defaultName != "" && !filtering {
			ui.Box(c).Size(1, 11).Background(d.Line1).Shrink(0)
			ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("distro.default")).FontSize(metaSize).TextColor(d.Text4).SingleLine()
				ui.Text(c, defaultName).FontSize(metaSize).FontWeight(500).TextColor(d.Accent).SingleLine()
			})
		}

		if len(list) > 0 {
			ui.Box(c).Size(1, 11).Background(d.Line2).Shrink(0)
			last := list[len(list)-1]
			value := last.Title + " · " + a.stateText(last.State)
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

		stateDot, stateTxt := d.Text4, a.t("distro.stopped")
		if runningCount > 0 {
			stateDot, stateTxt = d.Success, a.t("distro.running")
		}
		ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(stateDot).Shrink(0)
			ui.Text(c, stateTxt).FontSize(metaSize).TextColor(stateDot).SingleLine()
		})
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
					ui.Text(c, t.Title).FontSize(bodySize).FontWeight(500).Grow(1).SingleLine()
					badge(c, a.stateText(t.State), fg, bg)
					if t.Cancel != nil {
						actionButton(c, a.t("task.cancel")+" "+t.Title, "close", destructive).Height(compactControlHeight).OnClick(func() {
							a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID}
						})
					}
				})
				if t.Stage != "" {
					ui.Text(c, t.Stage).FontSize(metaSize).TextColor(d.Text3)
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
	indices := a.filteredDistros()
	if len(indices) == 0 {
		return
	}
	cur := 0
	for i, idx := range indices {
		if a.Distros[idx].Name == a.Selected {
			cur = i
			break
		}
	}
	next := cur + delta
	if next < 0 {
		next = 0
	}
	if next >= len(indices) {
		next = len(indices) - 1
	}
	a.ListIndex = next
	a.Select(a.Distros[indices[next]].Name)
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
