package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) viewDistros(c *ui.Context) {
	d := design(c)
	ui.Row(c).Gap(12).Wrap().Children(func() {
		ui.Row(c).Width(280).Height(40).Padding(0, 12).Gap(9).Radius(controlRadius).Background(d.Surface).Border(1, d.Border).Children(func() {
			ui.Icon(c, icons["search"]).FontSize(18).TextColor(d.Muted)
			ui.TextInputBase(c.Key("search"), &a.Query).Grow(1).Height(36).Label(a.t("common.search")).Placeholder(a.t("common.search"))
		})
		tabs(c, "filters", &a.FilterIdx, a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped"))
		ui.Spacer(c)
		iconButton(c, a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}); a.invalidate() })
	})
	indices := a.filteredDistros()
	if len(a.Distros) == 0 {
		a.emptyState(c, false)
		return
	}
	if len(indices) == 0 {
		a.emptyState(c, true)
		return
	}
	ui.Text(c, a.t("filter.results", len(indices))).FontSize(captionSize).TextColor(d.Muted)
	for _, i := range indices {
		a.viewDistroCard(c, a.Distros[i])
	}
}

func (a *App) emptyState(c *ui.Context, search bool) {
	d := design(c)
	panel(c).MinHeight(300).Center().Gap(14).Children(func() {
		icon, title, body := "distros", a.t("empty.title"), a.t("empty.body")
		if search {
			icon, title, body = "search", a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Box(c).Size(60, 60).Radius(18).Background(d.AccentSoft).Center().Children(func() { ui.Icon(c, icons[icon]).FontSize(30).TextColor(d.Accent) })
		ui.Text(c, title).FontSize(20).Bold()
		ui.Text(c, body).TextColor(d.Muted)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		}
	})
}

func (a *App) viewDistroCard(c *ui.Context, x wsl.Distro) {
	d := design(c)
	card := ui.Column(c.Key("distro-"+x.Name)).FillWidth().Gap(18).Padding(20).Radius(panelRadius).Background(d.Surface).Border(1, d.Border)
	if a.Selected == x.Name {
		card.Border(1, d.Accent.Mix(d.Border, 0.6))
	}
	card.Children(func() {
		ui.Row(c).Gap(14).Children(func() {
			// 图标为自有发行版通用图形，不复制上游品牌资产。
			ui.Box(c).Size(46, 46).Radius(13).Background(d.AccentSoft).Center().Children(func() { ui.Icon(c, icons["terminal"]).FontSize(27).TextColor(d.Accent) })
			ui.Column(c).Grow(1).Gap(7).Children(func() {
				name := ui.ButtonBase(c.Key("select-" + x.Name)).Label(x.Name).AlignSelf(ui.Start).Radius(4).TextColor(d.Text)
				if name.Hovered() {
					name.TextColor(d.Accent)
				}
				name.Children(func() { ui.Text(c, x.Name).FontSize(18).Bold().SingleLine() }).OnClick(func() { a.Select(x.Name); a.invalidate() })
				ui.Row(c).Gap(7).Children(func() {
					badge(c, fmt.Sprintf("WSL %d", x.Version), d.Muted, d.Inset)
					if x.Default {
						ui.Row(c).Gap(4).Children(func() {
							ui.Icon(c, icons["star"]).FontSize(12).TextColor(d.Accent)
							ui.Text(c, a.t("distro.default")).FontSize(12).TextColor(d.Accent)
						})
					}
				})
			})
			fg, bg := d.Muted, d.Inset
			if x.State == wsl.Running {
				fg, bg = d.Success, d.SuccessSoft
			}
			badge(c, a.stateLabel(string(x.State)), fg, bg)
			more := iconButton(c, a.t("distro.more")+" "+x.Name, "more").OnClick(func() {
				if a.MoreDistro == x.Name {
					a.MoreDistro = ""
				} else {
					a.MoreDistro = x.Name
				}
			})
			open := a.MoreDistro == x.Name
			ui.PopoverBase(c, more, &open, func(p ui.Element) {
				p.Width(220).Padding(6).Gap(3).Radius(12).Background(d.Surface).Border(1, d.Border).Shadow(0, 8, 25, 0, ui.RGBA(0, 0, 0, 0.18))
				menuItem := func(label, icon string, kind buttonKind, run func()) {
					actionButton(c, label, icon, kind).FillWidth().OnClick(func() { a.MoreDistro = ""; run(); a.invalidate() })
				}
				menuItem(a.t("distro.details"), "settings", ghost, func() { a.Select(x.Name); a.DetailOpen = true })
				menuItem(a.t("distro.explorer"), "folder", ghost, func() { a.Launch("explorer", x, "") })
				menuItem(a.t("distro.ide"), "code", ghost, func() { a.Launch("ide", x, "") })
				menuItem(a.t("distro.setDefault"), "star", ghost, func() { a.runLifecycle("default", x) })
				if x.State == wsl.Running {
					menuItem(a.t("distro.restart"), "refresh", ghost, func() { a.AskLifecycle("restart", x) })
				}
				separator(c)
				menuItem(a.t("distro.unregister"), "trash", destructive, func() { a.AskLifecycle("unregister", x) })
			})
			if !open && a.MoreDistro == x.Name {
				a.MoreDistro = ""
			}
		})
		separator(c)
		ui.Row(c).Gap(16).Wrap().Children(func() {
			ui.Grid(c).Columns(3).Gap(20).Grow(1).MinWidth(300).Children(func() {
				memory, disk, load := a.resourceValues(x)
				resourceCell(c, a.t("resource.memory"), memory, "memory")
				resourceCell(c, a.t("resource.disk"), disk, "disk")
				resourceCell(c, a.t("resource.load"), load, "load")
			})
			ui.Row(c).Gap(8).Children(func() {
				if x.State == wsl.Running {
					actionButton(c, a.t("distro.stop"), "stop", secondary).OnClick(func() { a.AskLifecycle("stop", x); a.invalidate() })
				} else {
					actionButton(c, a.t("distro.start"), "play", secondary).OnClick(func() { a.runLifecycle("start", x); a.invalidate() })
				}
				actionButton(c, a.t("distro.terminal"), "terminal", primary).OnClick(func() { a.Launch("terminal", x, ""); a.invalidate() })
			})
		})
	})
}

func resourceCell(c *ui.Context, label, value, icon string) {
	d := design(c)
	ui.Column(c).Gap(7).Children(func() {
		ui.Row(c).Gap(6).Children(func() {
			ui.Icon(c, icons[icon]).FontSize(15).TextColor(d.Muted)
			ui.Text(c, label).FontSize(captionSize).TextColor(d.Muted)
		})
		ui.Text(c, value).FontSize(bodySize).SingleLine().Tooltip(value)
	})
}

// resourceValues 仅格式化现有后端数据；不存在的数据明确显示不可用。
func (a *App) resourceValues(x wsl.Distro) (string, string, string) {
	missing := a.t("resource.unavailable")
	if x.State != wsl.Running {
		missing = a.t("resource.stopped")
		return missing, missing, missing
	}
	r, ok := a.Resources[x.Name]
	if !ok {
		return missing, missing, missing
	}
	memory, disk, load := strings.TrimSpace(r.Memory), strings.TrimSpace(r.Disk), strings.TrimSpace(r.Load)
	// /proc/meminfo 的值为虚拟机视角，这里只显示可用与总量，不声称是发行版独占。
	var total, available uint64
	for _, line := range strings.Split(memory, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		n, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			total = n
		case "MemAvailable:":
			available = n
		}
	}
	if total > 0 {
		memory = fmt.Sprintf("%.1f / %.1f GiB", float64(total-min(available, total))/(1024*1024), float64(total)/(1024*1024))
	}
	lines := strings.Split(disk, "\n")
	if len(lines) > 1 {
		f := strings.Fields(lines[len(lines)-1])
		if len(f) >= 6 {
			disk = f[2] + " / " + f[1] + " · " + f[4]
		}
	}
	if f := strings.Fields(load); len(f) >= 3 {
		load = strings.Join(f[:3], " / ")
	}
	if memory == "" {
		memory = missing
	}
	if disk == "" {
		disk = missing
	}
	if load == "" {
		load = missing
	}
	return memory, disk, load
}

func (a *App) viewDetailDialog(c *ui.Context) {
	x, ok := a.SelectedDistro()
	if !ok {
		a.DetailOpen = false
		return
	}
	ui.DialogBase(c.Key("distro-detail"), &a.DetailOpen, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(ui.RGBA(5, 8, 18, 0.55))
		p.Width(680).MaxWidthPercent(92).MaxHeight(height-64).Padding(24).Gap(18).Radius(18).Background(d.Surface).Border(1, d.Border)
		ui.Row(c).Children(func() {
			sectionHeading(c, x.Name, a.t("detail.subtitle"), "terminal")
			ui.Spacer(c)
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false })
		})
		ui.Text(c, a.t("detail.configHint")).TextColor(d.Muted)
		if x.Path != "" {
			ui.Text(c, x.Path).FontSize(captionSize).TextColor(d.Muted)
		}
		editor(c, "wslconf-"+x.Name, a.t("settings.distroConfig"), &a.ConfText, min(260, height-380))
		notice(c, a.ConfErr, true)
		notice(c, a.ConfMsg, false)
		ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
			actionButton(c, a.t("settings.readConf"), "refresh", secondary).OnClick(func() { a.ReadConf(); a.invalidate() })
			actionButton(c, a.t("settings.saveConf"), "check", primary).OnClick(func() { a.WriteConf(); a.invalidate() })
		})
	})
}
