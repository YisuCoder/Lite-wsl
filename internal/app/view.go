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
	ui.Row(c).Fill().Children(func() {
		a.viewNavigation(c)
		ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
			a.viewHeader(c)
			ui.Scroll(c.Key("page-scroll-" + a.Page)).Grow(1).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(1200).Margin(0, ui.Auto).Padding(24, pagePadding, 28).Gap(20).Children(func() {
					notice(c, a.Toast, false)
					if a.ListErr != "" {
						notice(c, a.t("status.wslMissing")+"\n"+a.ListErr, true)
					}
					switch a.Page {
					case "distros":
						a.viewDistros(c)
					case "install":
						a.viewInstall(c)
					case "backup":
						a.viewBackup(c)
					case "settings":
						a.viewSettings(c)
					case "actions":
						a.viewActions(c)
					}
				})
			})
			a.viewTasks(c)
		})
	})
	if a.DetailOpen {
		a.viewDetailDialog(c)
	}
	if a.Confirm != nil {
		a.viewConfirm(c)
	}
}

func (a *App) viewNavigation(c *ui.Context) {
	d := design(c)
	ui.Column(c).Width(sidebarWidth).Shrink(0).FillHeight().Padding(24, 16, 16).Gap(6).Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.Border).Children(func() {
		ui.Row(c).Gap(10).Padding(0, 8, 30).Children(func() {
			ui.Box(c).Size(36, 36).Radius(11).Gradient(ui.Hex("#8B65E6"), ui.Hex("#6040C7"), 135).Center().Children(func() { ui.Icon(c, icons["terminal"]).FontSize(23).TextColor(ui.Hex("#FFFFFF")) })
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "Lite WSL").FontSize(19).Bold()
				ui.Text(c, "WORKSPACE MANAGER").FontSize(10).TextColor(d.Muted).LetterSpacing(0.6)
			})
		})
		ui.Text(c, a.t("nav.workspace")).FontSize(12).TextColor(d.Muted).Padding(4, 12, 8)
		for _, page := range []string{"distros", "install", "backup", "actions"} {
			a.navItem(c, page)
		}
		ui.Spacer(c)
		separator(c)
		ui.Text(c, a.t("nav.preferences")).FontSize(12).TextColor(d.Muted).Padding(14, 12, 4)
		a.navItem(c, "settings")
		ui.Row(c).Gap(8).Padding(18, 12, 4).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(d.Success)
			ui.Text(c, "Lite WSL · 0.1").FontSize(12).TextColor(d.Muted)
		})
	})
}

func (a *App) navItem(c *ui.Context, page string) {
	d := design(c)
	e := ui.ButtonBase(c.Key("nav-"+page)).Label(a.t("nav."+page)).Height(44).Gap(12).Padding(0, 12).Radius(9).TextColor(d.Muted)
	if a.Page == page {
		e.Background(d.AccentSoft).TextColor(d.Accent).AccessSelected(true)
	} else if e.Hovered() {
		e.Background(d.Hover).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.Pressed)
	}
	e.Children(func() {
		ui.Icon(c, icons[page]).FontSize(20)
		ui.Text(c, a.t("nav."+page)).FontSize(bodySize)
		ui.Spacer(c)
		if a.Page == page {
			ui.Box(c).Size(4, 16).Radius(2).Background(d.Accent)
		}
	}).
		OnClick(func() { a.Page = page; a.MoreDistro = ""; a.invalidate() })
}

func (a *App) viewHeader(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	ui.Row(c).Padding(26, pagePadding, 22).Gap(18).Background(d.Sidebar).BorderWidth(0, 0, 1, 0).BorderColor(d.Border).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, a.t("page."+a.Page)).FontSize(titleSize).Bold()
			if width >= 1000 {
				ui.Text(c, a.t("desc."+a.Page)).TextColor(d.Muted).FontSize(bodySize)
			}
		})
		if a.Page == "distros" {
			iconButton(c, a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh(); a.invalidate() })
			actionButton(c, a.t("header.import"), "backup", secondary).OnClick(func() { a.Page = "backup"; a.BackupTab = 0; a.invalidate() })
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install"; a.invalidate() })
		} else if a.Page == "install" {
			actionButton(c, a.t("install.online"), "refresh", primary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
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
				color := ui.Hex("#B83D50")
				if confirm.Hovered() {
					color = ui.Hex("#9F2F42")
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
	active, failed, running := 0, 0, 0
	for _, v := range list {
		if v.State == tasks.Running || v.State == tasks.Pending {
			active++
		}
		if v.State == tasks.Failed {
			failed++
		}
	}
	for _, v := range a.Distros {
		if v.State == wsl.Running {
			running++
		}
	}
	ui.Column(c).Background(d.Sidebar).BorderWidth(1, 0, 0, 0).BorderColor(d.Border).Children(func() {
		if len(list) > 0 && (active > 0 || failed > 0 || a.TasksExpanded) {
			ui.Column(c).Padding(16, pagePadding).Gap(9).MaxHeight(230).Children(func() {
				ui.Row(c).Children(func() {
					ui.Text(c, a.t("task.summary", len(list), active, failed)).Bold()
					ui.Spacer(c)
					actionButton(c, a.t("task.clear"), "check", ghost).OnClick(func() { a.Tasks.ClearFinished(); a.invalidate() })
				})
				ui.Scroll(c).MaxHeight(130).Children(func() {
					ui.Column(c).Gap(10).Children(func() {
						start := max(0, len(list)-4)
						for _, v := range list[start:] {
							ui.Column(c.Key(v.ID)).Gap(5).Children(func() {
								ui.Row(c).Gap(10).Children(func() {
									ui.Icon(c, icons["load"]).FontSize(17).TextColor(d.Accent)
									ui.Text(c, v.Title).Grow(1)
									ui.Text(c, a.stateText(v.State)).TextColor(d.Muted)
									if (v.State == tasks.Running || v.State == tasks.Pending) && v.Cancel != nil {
										iconButton(c, a.t("task.cancel")+" "+v.Title, "close").OnClick(func() { a.Confirm = &Confirm{Kind: "taskcancel", Input: v.ID}; a.invalidate() })
									}
								})
								if v.Err != "" {
									ui.Text(c, v.Err).FontSize(captionSize).TextColor(d.Danger)
								} else {
									ui.Text(c, v.Stage).FontSize(captionSize).TextColor(d.Muted)
								}
							})
						}
					})
				})
				if active > 0 {
					ui.Text(c, a.t("task.cancelHint")).FontSize(captionSize).TextColor(d.Muted)
				}
			})
		}
		ui.Row(c).Height(42).Padding(0, pagePadding).Gap(9).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(d.Success)
			label := a.t("status.ready")
			if a.Demo {
				label = a.t("status.demo")
			}
			ui.Text(c, label).FontSize(12).TextColor(d.Muted)
			ui.Text(c, "/  "+a.t("status.count", len(a.Distros), running)).FontSize(12).TextColor(d.Muted)
			ui.Spacer(c)
			if len(list) > 0 {
				actionButton(c, a.t("status.tasks")+fmt.Sprintf(" (%d)", len(list)), "load", ghost).Height(30).OnClick(func() { a.TasksExpanded = !a.TasksExpanded })
			}
		})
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
