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
	if c.Shortcut(0, ui.KeyF5) {
		a.Refresh()
	}
	ui.Column(c).Fill().Children(func() {
		a.viewApplicationTitleBar(c)
		ui.Row(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
			a.viewNavigation(c)
			ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
				a.viewHeader(c)
				if a.Page == "distros" {
					a.viewDistros(c)
				} else {
					ui.Scroll(c.Key("page-scroll-" + a.Page)).Grow(1).Children(func() {
						ui.Column(c).FillWidth().MaxWidth(1100).Padding(20).Gap(16).Children(func() {
							notice(c, a.Toast, false)
							switch a.Page {
							case "install":
								a.viewInstall(c)
							case "backup":
								a.viewBackup(c)
							case "settings":
								a.viewSettings(c)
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
	ui.Column(c).Width(navWidth).Shrink(0).FillHeight().Padding(8, 8).Gap(3).Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.Border).Children(func() {

		if !rail {
			ui.Text(c, a.t("nav.workspace")).FontSize(12).TextColor(d.Muted).Padding(6, 8, 7)
		}
		for _, page := range []string{"distros", "install", "backup", "actions", "activity"} {
			a.navItem(c, page)
		}
		ui.Spacer(c)
		separator(c)
		a.navItem(c, "settings")

	})
}
func (a *App) navItem(c *ui.Context, page string) {
	d := design(c)
	w, _ := c.Size()
	icon := page
	if page == "activity" {
		icon = "load"
	}
	e := ui.ButtonBase(c.Key("nav-"+page)).Label(a.t("nav."+page)).Tooltip(a.t("nav."+page)).Height(36).Justify(ui.Start).Gap(9).Padding(0, 9).Radius(5).TextColor(d.Muted)
	if a.Page == page {
		e.Background(d.AccentSoft).TextColor(d.Text).AccessSelected(true)
	} else if e.Hovered() {
		e.Background(d.Hover).TextColor(d.Text)
	}
	e.Children(func() {
		ui.Icon(c, icons[icon]).FontSize(17)
		if w >= 1000 {
			ui.Text(c, a.t("nav."+page)).FontSize(13)
		}
	}).OnClick(func() { a.Page = page; a.MoreDistro = ""; a.invalidate() })
}
func (a *App) viewHeader(c *ui.Context) {
	d := design(c)
	ui.Row(c).Height(56).Padding(0, 20).Gap(10).Background(d.Surface).BorderWidth(0, 0, 1, 0).BorderColor(d.Border).Children(func() {
		ui.Text(c, a.t("page."+a.Page)).FontSize(titleSize).Bold()
		ui.Spacer(c)
		if a.Page == "distros" {
			iconButton(c, a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh(); a.invalidate() })
			actionButton(c, a.t("backup.importTab"), "backup", secondary).Label(a.t("header.import")).OnClick(func() { a.Page = "backup"; a.BackupTab = 0 })
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		} else if a.Page == "install" {
			actionButton(c, a.t("install.online"), "refresh", secondary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
		}
	})
}

func (a *App) viewConfirm(c *ui.Context) {
	cf := a.Confirm
	open := true
	ui.DialogBase(c.Key("confirmation"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		backdrop.Background(ui.RGBA(5, 8, 18, 0.62))
		p.Width(500).MaxWidthPercent(90).Padding(28).Gap(18).Radius(18).Background(d.Surface).Border(1, d.Border).Shadow(0, 18, 50, 0, ui.RGBA(0, 0, 0, 0.25))
		ui.Row(c).Gap(14).Children(func() {
			ui.Box(c).Size(42, 42).Radius(12).Background(d.DangerSoft).Center().Children(func() { ui.Icon(c, icons["alert"]).FontSize(23).TextColor(d.Danger) })
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				title := a.t("confirm.title")
				if cf.Kind == "unregister" {
					title = a.t("confirm.unregister.title")
				}
				ui.Text(c, title).FontSize(20).Bold()
				ui.Text(c, a.t("confirm.caution")).FontSize(captionSize).TextColor(d.Muted)
			})
		})
		switch cf.Kind {
		case "unregister":
			ui.Text(c, a.t("confirm.unregister.body", cf.Distro.Name))
			field(c, "unregister-name", a.t("confirm.nameField"), "", &cf.Input)
		case "shutdown":
			ui.Text(c, a.t("confirm.shutdown.body"))
		case "stop":
			ui.Text(c, a.t("confirm.stop.body", cf.Distro.Name))
		case "restart":
			ui.Text(c, a.t("confirm.restart.body", cf.Distro.Name))
		case "readconf":
			ui.Text(c, a.t("settings.confirmStartRead", cf.Distro.Name))
		case "manage":
			ui.Text(c, a.t("manage.confirm", cf.Distro.Name, cf.Input, cf.Text))
		case "clearglobal":
			ui.Text(c, a.t("conf.clearGlobal"))
		case "clearconf":
			ui.Text(c, a.t("conf.clearConfirm"))
		case "writeconf":
			ui.Text(c, a.t("settings.confirmStartWrite", cf.Distro.Name))
		case "action":
			for _, x := range a.Actions.List() {
				if x.ID == cf.Input {
					ui.Text(c, a.t("actions.confirmRun", cf.Distro.Name, x.Name))
				}
			}
		case "taskcancel":
			if task, ok := a.Tasks.Task(cf.Input); ok {
				ui.Text(c, a.t("confirm.cancelTask", task.Title))
			}
		case "quit":
			ui.Text(c, a.t("quit.busy"))
		}
		notice(c, cf.Err, true)
		separator(c)
		ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).OnClick(func() { a.Confirm = nil; a.invalidate() })
			label := a.t("common.confirm")
			if cf.Kind == "unregister" {
				label = a.t("confirm.unregister.action")
			}
			confirm := actionButton(c, label, "", primary)
			if cf.Kind == "unregister" || cf.Kind == "shutdown" || cf.Kind == "stop" || cf.Kind == "restart" {
				color := d.Danger
				if confirm.Hovered() {
					color = d.AccentPressed
				}
				confirm.Background(color).Border(1, color)
			}
			confirm.OnClick(func() { a.ConfirmRun(); a.invalidate() })
		})
	})
	if !open {
		a.Confirm = nil
	}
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
	ui.Row(c).Height(34).Padding(0, 16).Gap(8).Background(d.Sidebar).BorderWidth(1, 0, 0, 0).BorderColor(d.Border).Children(func() {
		text := a.t("status.ready")
		if a.Loading {
			text = a.t("status.loading")
		}
		if a.Demo {
			text = a.t("status.demo")
		}
		if a.ListErr != "" {
			text = a.t("status.wslMissing")
		}
		ui.Text(c, text).FontSize(12).TextColor(d.Muted)
		if len(list) > 0 {
			last := list[len(list)-1]
			value := last.Title + " · " + a.stateText(last.State)
			if last.Err != "" {
				value += " · " + last.Err
			}
			ui.Text(c, value).FontSize(12).TextColor(d.Muted).Grow(1).SingleLine().Tooltip(value)
			if active > 0 {
				iconButton(c, a.t("task.cancel")+" "+last.Title, "close").OnClick(func() { a.Confirm = &Confirm{Kind: "taskcancel", Input: last.ID} })
			}
		} else {
			ui.Spacer(c)
		}
		actionButton(c, a.t("status.tasks")+fmt.Sprintf("  %d / %d", active, failed), "load", ghost).Height(28).OnClick(func() { a.Page = "activity" })
	})
}
func (a *App) viewActivity(c *ui.Context) {
	d := design(c)
	list := a.Tasks.Snapshot()
	sectionHeading(c, a.t("nav.activity"), a.t("task.cancelHint"), "load")
	actionButton(c, a.t("task.clear"), "check", secondary).OnClick(func() { a.Tasks.ClearFinished() })
	if len(list) == 0 {
		ui.Text(c, a.t("task.none")).TextColor(d.Muted)
	}
	for i := len(list) - 1; i >= 0; i-- {
		t := list[i]
		panel(c).Children(func() {
			ui.Text(c, t.Title).Bold()
			ui.Text(c, a.stateText(t.State)+" · "+t.Stage)
			if t.Err != "" {
				notice(c, t.Err, true)
			}
			if t.Cancel != nil {
				actionButton(c, a.t("task.cancel")+" "+t.Title, "close", secondary).OnClick(func() { a.Confirm = &Confirm{Kind: "taskcancel", Input: t.ID} })
			}
		})
	}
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
