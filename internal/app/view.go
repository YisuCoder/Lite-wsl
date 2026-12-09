package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func (a *App) View(c *ui.Context) {
	a.configureDesign(c)
	d := design(c)
	if c.Shortcut(0, ui.KeyF5) {
		a.Refresh()
	}
	ui.Column(c).Fill().Background(d.Canvas).Children(func() {
		a.viewApplicationTitleBar(c)
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).Background(d.Canvas).Children(func() {
			a.viewNavigation(c)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Background(d.Canvas).Children(func() {
				switch a.Page {
				case "distros":
					a.viewDistros(c)
				case "settings":
					a.viewSettings(c)
				default:
					ui.Scroll(c.Key("page-scroll-" + a.Page)).Grow(1).Children(func() {
						ui.Column(c).FillWidth().MaxWidth(1040).Padding(pagePadding).Gap(16).Children(func() {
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
	if a.Confirm != nil {
		a.viewConfirm(c)
	}
}

func (a *App) viewNavigation(c *ui.Context) {
	d := design(c)
	w, _ := c.Size()
	rail := w < 1000
	navWidth := sidebarWidthFor(w)
	ui.Column(c).Width(navWidth).Shrink(0).FillHeight().Padding(8, 8).Gap(2).Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.BorderSubtle).Children(func() {
		if !rail {
			ui.Text(c, a.t("nav.workspace")).FontSize(captionSize).TextColor(d.Muted).Padding(4, 8, 6)
		}
		for _, page := range []string{"distros", "install", "backup", "actions", "activity"} {
			a.navItem(c, page)
		}
		ui.Spacer(c)
		ui.Box(c).Height(1).FillWidth().Margin(4, 0).Background(d.BorderSubtle)
		a.navItem(c, "settings")
	})
}

func (a *App) navItem(c *ui.Context, page string) {
	d := design(c)
	w, _ := c.Size()
	rail := w < 1000
	icon := page
	if page == "activity" {
		icon = "load"
	}
	e := ui.ButtonBase(c.Key("nav-" + page)).Label(a.t("nav." + page)).Tooltip(a.t("nav." + page)).
		Height(navItemHeight).FillWidth().Radius(controlRadius).TextColor(d.Muted)
	if rail {
		e.Justify(ui.Center).Padding(0)
	} else {
		e.Justify(ui.Start).Gap(8).Padding(0, 8)
	}
	if a.Page == page {
		e.Background(d.AccentSoft).TextColor(d.Text).AccessSelected(true)
	} else if e.Hovered() {
		e.Background(d.HoverSidebar).TextColor(d.Text)
	}
	e.Children(func() {
		ic := ui.Icon(c, icons[icon]).FontSize(iconMd)
		if a.Page == page {
			ic.TextColor(d.Accent)
		}
		if !rail {
			ui.Text(c, a.t("nav."+page)).FontSize(bodySize).SingleLine()
		}
	}).OnClick(func() { a.Page = page; a.MoreDistro = ""; a.invalidate() })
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
		backdrop.Background(ui.RGBA(5, 8, 18, 0.58))
		p.Width(460).MaxWidthPercent(90).Padding(22).Gap(14).Radius(dialogRadius).Background(d.Panel).Border(1, d.BorderStrong).Shadow(0, 16, 44, 0, ui.RGBA(0, 0, 0, 0.28))
		ui.Row(c).Gap(12).Children(func() {
			ui.Box(c).Size(32, 32).Radius(cardRadius).Background(d.DangerSoft).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons["alert"]).FontSize(iconLg).TextColor(d.Danger)
			})
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				title := a.t("confirm.title")
				switch cf.Kind {
				case "unregister":
					title = a.t("confirm.unregister.title")
				case "actiondelete":
					title = a.t("actions.deleteTitle")
				}
				ui.Text(c, title).FontSize(titleSize).Bold()
				ui.Text(c, a.t("confirm.caution")).FontSize(captionSize).TextColor(d.Muted)
			})
		})
		body := func(s string) {
			ui.Text(c, s).FontSize(bodySize).TextColor(d.Text)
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
			actionButton(c, a.t("common.cancel"), "", secondary).Height(largeControl).OnClick(func() { a.Confirm = nil; a.invalidate() })
			label := a.t("common.confirm")
			if cf.Kind == "unregister" {
				label = a.t("confirm.unregister.action")
			} else if cf.Kind == "actiondelete" {
				label = a.t("actions.deleteConfirm")
			}
			kind := primary
			if isDangerConfirm(cf.Kind) {
				kind = dangerSolid
			}
			actionButton(c, label, "", kind).Height(largeControl).OnClick(func() { a.ConfirmRun(); a.invalidate() })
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
	ui.Row(c).Height(statusBarHeight).Shrink(0).Padding(0, 14).Gap(8).Background(d.Sidebar).BorderWidth(1, 0, 0, 0).BorderColor(d.BorderSubtle).Children(func() {
		dotColor := d.Success
		text := a.t("status.ready")
		if a.Loading {
			dotColor = d.Accent
			text = a.t("status.loading")
		}
		if a.Demo {
			dotColor = d.Accent
			text = a.t("status.demo")
		}
		if a.ListErr != "" {
			dotColor = d.Danger
			text = a.t("status.wslMissing")
		}
		ui.Box(c).Size(6, 6).Radius(3).Background(dotColor).Shrink(0)
		ui.Text(c, text).FontSize(captionSize).TextColor(d.Muted).SingleLine().Shrink(0)
		if len(list) > 0 {
			last := list[len(list)-1]
			value := last.Title + " · " + a.stateText(last.State)
			if last.Err != "" {
				value += " · " + last.Err
			}
			ui.Text(c, value).FontSize(captionSize).TextColor(d.Muted).Grow(1).SingleLine().Tooltip(value)
			if active > 0 {
				cancelTarget, ok := firstActiveTask(list)
				if !ok {
					cancelTarget = last
				}
				cancelBtn := ui.ButtonBase(c).Label(a.t("task.cancel")+" "+cancelTarget.Title).Tooltip(a.t("task.cancel")+" "+cancelTarget.Title).
					Size(20, 20).Center().Radius(4).TextColor(d.Muted)
				if cancelBtn.Hovered() {
					cancelBtn.Background(d.DangerSoft).TextColor(d.Danger)
				}
				cancelBtn.Children(func() { ui.Icon(c, icons["close"]).FontSize(iconXs) }).OnClick(func() {
					a.Confirm = &Confirm{Kind: "taskcancel", Input: cancelTarget.ID}
				})
			}
		} else {
			ui.Spacer(c)
		}
		taskBtn := ui.ButtonBase(c).Label(a.t("status.tasks")+fmt.Sprintf("  %d / %d", active, failed)).
			Height(20).Padding(0, 6).Gap(5).Radius(4).FontSize(captionSize).TextColor(d.Muted)
		if taskBtn.Hovered() {
			taskBtn.Background(d.HoverSidebar).TextColor(d.Text)
		}
		taskBtn.Children(func() {
			ui.Icon(c, icons["load"]).FontSize(iconXs)
			ui.Text(c, a.t("status.tasks")+fmt.Sprintf(" %d / %d", active, failed)).SingleLine()
		}).OnClick(func() { a.Page = "activity" })
	})
}

func (a *App) viewActivity(c *ui.Context) {
	d := design(c)
	list := a.Tasks.Snapshot()
	ui.Row(c).Gap(12).Children(func() {
		sectionHeading(c, a.t("nav.activity"), a.t("task.cancelHint"), "")
		actionButton(c, a.t("task.clear"), "check", secondary).OnClick(func() { a.Tasks.ClearFinished() })
	})
	if len(list) == 0 {
		panel(c).Children(func() {
			ui.Column(c).Padding(24, 12).Center().Gap(8).Children(func() {
				ui.Icon(c, icons["load"]).FontSize(iconEmpty).TextColor(d.Muted)
				ui.Text(c, a.t("task.none")).FontSize(bodySize).TextColor(d.Muted)
			})
		})
		return
	}
	settingGroup(c).Children(func() {
		for idx, i := 0, len(list)-1; i >= 0; i-- {
			t := list[i]
			if idx > 0 {
				separator(c)
			}
			idx++
			fg, bg := d.Muted, mix(d.Canvas, d.Text, 0.06)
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
			ui.Column(c.Key(t.ID)).Padding(12, 16).Gap(8).Children(func() {
				ui.Row(c).Gap(8).Children(func() {
					ui.Text(c, t.Title).FontSize(bodySize).Bold().Grow(1).SingleLine()
					badge(c, a.stateText(t.State), fg, bg)
					if t.Cancel != nil {
						actionButton(c, a.t("task.cancel")+" "+t.Title, "close", destructive).OnClick(func() {
							a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID}
						})
					}
				})
				if t.Stage != "" {
					ui.Text(c, t.Stage).FontSize(metaSize).TextColor(d.Muted)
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
