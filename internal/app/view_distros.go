package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
	"strings"
)

func (a *App) viewDistros(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	narrow := width < 1100
	if a.DetailOpen {
		if d, ok := a.SelectedDistro(); ok && a.ConfIdentity != "" && a.ConfIdentity != identity(d) {
			a.ConfLoaded = false
		}
	}
	showResources := width-sidebarWidth > 740
	if a.DetailOpen && !narrow {
		showResources = width-sidebarWidth-360 > 740
	}
	ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
		if !narrow || !a.DetailOpen {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				ui.Row(c).Padding(12, 16).Gap(8).Wrap().Children(func() {
					ui.Row(c).Width(210).Height(32).Padding(0, 9).Gap(7).Radius(5).Background(d.Surface).Border(1, d.Border).Children(func() {
						ui.Icon(c, icons["search"]).FontSize(15).TextColor(d.Muted)
						ui.TextInputBase(c.Key("search"), &a.Query).Grow(1).Label(a.t("common.search")).Placeholder(a.t("common.search"))
					})
					tabs(c, "filters", &a.FilterIdx, a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped"))
					ui.Spacer(c)
					iconButton(c, a.t("filter.version"), "settings").PopoverMenuButton(func(m *ui.Menu) {
						for i, label := range []string{a.t("filter.allVersions"), "WSL 1", "WSL 2"} {
							if m.Item(label).Checked(a.VersionFilter == i).Chosen() {
								a.VersionFilter = i
							}
						}
					})
					iconButton(c, a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })
				})
				if a.Toast != "" {
					notice(c, a.Toast, false)
				}
				if a.ListErr != "" {
					notice(c, a.ListErr, true)
				}
				if a.Loading {
					ui.Text(c, a.t("status.loading")).Padding(16).TextColor(d.Muted)
				}
				indices := a.filteredDistros()
				if len(indices) == 0 && !a.Loading {
					a.emptyState(c, len(a.Distros) > 0)
					return
				}
				ui.Row(c).Height(30).Padding(0, 16).Gap(10).Background(d.Inset).BorderWidth(1, 0, 1, 0).BorderColor(d.Border).Children(func() {
					ui.Text(c, a.t("column.name")).Grow(1).FontSize(12).TextColor(d.Muted)
					ui.Text(c, a.t("column.status")).Width(84).FontSize(12).TextColor(d.Muted)
					ui.Text(c, "WSL").Width(36).FontSize(12).TextColor(d.Muted)
					if showResources {
						ui.Text(c, a.t("column.resources")).Width(180).FontSize(12).TextColor(d.Muted)
					}
					ui.Box(c).Width(76)
				})
				a.DistroList.Key = func(i int) any { return identity(a.Distros[indices[i]]) }
				a.DistroList.Label = func(i int) string { return a.Distros[indices[i]].Name }
				a.DistroList.Selected = &a.ListIndex
				// 选择索引跟随稳定身份；只构建可见行，不为每行创建卡片或编辑器。
				if a.Selected != "" {
					for i, j := range indices {
						if a.Distros[j].Name == a.Selected {
							a.ListIndex = i
							break
						}
					}
				}
				// 筛选/刷新后首行身份可能与旧选择不同；让选择与目标跟随实际行。
				if a.ListIndex >= 0 && a.ListIndex < len(indices) && a.Distros[indices[a.ListIndex]].Name != a.Selected {
					a.Select(a.Distros[indices[a.ListIndex]].Name)
					a.DetailOpen = true
				}
				list := ui.List(c.Key("distribution-list"), &a.DistroList, len(indices)).Grow(1).Label(a.t("nav.distros"))
				list.Rows(func(row ui.ListRow) {
					c := row.Context
					x := a.Distros[indices[row.Index]]
					bg := d.Surface
					if row.Selected() {
						bg = d.AccentSoft
					} else if row.Hovered() {
						bg = d.Hover
					}
					ui.Row(c).Height(60).Padding(0, 16).Gap(10).Background(bg).TextColor(d.Text).BorderWidth(0, 0, 1, 0).BorderColor(d.Border).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, x.Name).SingleLine().Tooltip(x.Name).FontSize(bodySize).Bold()
							if x.Default {
								ui.Text(c, a.t("distro.default")).FontSize(captionSize).TextColor(d.Muted)
							}
						})
						ui.Row(c).Width(84).Gap(6).Children(func() {
							color := d.Muted
							if x.State == wsl.Running {
								color = d.Success
							}
							ui.Box(c).Size(5, 5).Radius(3).Background(color)
							ui.Text(c, a.stateLabel(string(x.State))).FontSize(metaSize).TextColor(d.Muted)
						})
						ui.Text(c, fmt.Sprint(x.Version)).Width(36).FontSize(metaSize).TextColor(d.Muted)
						if showResources {
							_, disk, load := a.resourceValues(x)
							summary := "—"
							if x.State == wsl.Running {
								summary = disk
								if f := strings.Fields(load); len(f) > 0 {
									summary += " · " + f[0]
								}
							}
							ui.Text(c, summary).Width(180).FontSize(12).TextColor(d.Muted).SingleLine().Tooltip(a.t("resource.explanation"))
						}
						iconButton(c, a.t("distro.terminal")+" "+x.Name, "terminal").OnClick(func() { a.Launch("terminal", x, "") })
						a.distroMenu(c, x)
					})
				})
				if list.Changed() && a.ListIndex >= 0 && a.ListIndex < len(indices) {
					a.Select(a.Distros[indices[a.ListIndex]].Name)
					a.DetailOpen = true
				}
				ui.Text(c, a.t("filter.results", len(indices))).FontSize(12).TextColor(d.Muted).Padding(10, 16)
			})
		}
		if a.DetailOpen {
			if x, ok := a.SelectedDistro(); ok {
				a.viewDetailPanel(c, x, narrow)
			}
		}
	})
}
func (a *App) distroMenu(c *ui.Context, x wsl.Distro) {
	iconButton(c, a.t("distro.more")+" "+x.Name, "more").PopoverMenuButton(func(m *ui.Menu) {
		if m.Item(a.t("distro.details")).Chosen() {
			a.Select(x.Name)
			a.DetailOpen = true
		}
		if m.Item(a.t("distro.explorer")).Chosen() {
			a.Launch("explorer", x, "")
		}
		if m.Item(a.t("distro.ide")).Chosen() {
			a.Launch("ide", x, "")
		}
		m.Separator()
		if x.State == wsl.Running {
			if m.Item(a.t("distro.stop")).Chosen() {
				a.AskLifecycle("stop", x)
			}
			if m.Item(a.t("distro.restart")).Chosen() {
				a.AskLifecycle("restart", x)
			}
		} else {
			if m.Item(a.t("distro.start")).Chosen() {
				a.runLifecycle("start", x)
			}
		}
		if m.Item(a.t("distro.setDefault")).Chosen() {
			a.runLifecycle("default", x)
		}
		if m.Item(a.t("backup.export")).Chosen() {
			a.Select(x.Name)
			a.BackupTab = 1
			a.Page = "backup"
		}
		if m.Item(a.t("backup.clone")).Chosen() {
			a.Select(x.Name)
			a.BackupTab = 2
			a.Page = "backup"
		}
		m.Separator()
		if m.Item(a.t("distro.unregister")).Chosen() {
			a.AskLifecycle("unregister", x)
		}
	})
}
func (a *App) viewDetailPanel(c *ui.Context, x wsl.Distro, narrow bool) {
	d := design(c)
	p := ui.Column(c).FillHeight().Shrink(0).Gap(0).Background(d.Sidebar).BorderWidth(0, 0, 0, 1).BorderColor(d.Border)
	if narrow {
		p.Grow(1)
	} else {
		p.Width(360)
	}
	p.Children(func() {
		ui.Row(c).Height(54).Padding(0, 16).Gap(8).Children(func() {
			ui.Text(c, x.Name).Grow(1).SingleLine().Tooltip(x.Name).Bold()
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false })
		})
		tabs(c, "detail-tabs", &a.DetailTab, a.t("detail.overview"), a.t("detail.configuration"), a.t("detail.management"))
		ui.Scroll(c.Key("detail-body")).Grow(1).Children(func() {
			ui.Column(c).Padding(16).Gap(16).Children(func() {
				switch a.DetailTab {
				case 0:
					ui.Row(c).Gap(8).Children(func() {
						actionButton(c, a.t("distro.terminal"), "terminal", primary).OnClick(func() { a.Launch("terminal", x, "") })
						if x.State == wsl.Running {
							actionButton(c, a.t("distro.stop"), "stop", ghost).OnClick(func() { a.AskLifecycle("stop", x) })
						} else {
							actionButton(c, a.t("distro.start"), "play", secondary).OnClick(func() { a.runLifecycle("start", x) })
						}
					})
					detailValue(c, a.t("column.status"), a.stateLabel(string(x.State)))
					detailValue(c, "WSL", fmt.Sprint(x.Version))
					detailValue(c, "GUID", x.ID)
					detailValue(c, a.t("detail.path"), x.Path)
					separator(c)
					memory, disk, load := a.resourceValues(x)
					detailValue(c, a.t("resource.vmMemory"), memory)
					detailValue(c, a.t("resource.filesystem"), disk)
					detailValue(c, a.t("resource.loadOnly"), load)
					ui.Text(c, a.t("resource.explanation")).TextColor(d.Muted).FontSize(12)
					a.viewSystemInfo(c, x)
				case 1:
					a.viewDistroConfig(c, x)
				case 2:
					a.viewManagement(c, x)
				}
			})
		})
		if a.DetailTab == 1 {
			ui.Row(c).Padding(12, 16).Background(d.Sidebar).BorderWidth(1, 0, 0, 0).BorderColor(d.Border).Justify(ui.End).Children(func() {
				actionButton(c, a.t("settings.saveConf"), "check", primary).Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x)).OnClick(func() { a.WriteConf() })
			})
		}
	})
}
func detailValue(c *ui.Context, label, value string) {
	d := design(c)
	if value == "" {
		value = "—"
	}
	ui.Column(c).Gap(5).Children(func() { ui.Text(c, label).FontSize(12).TextColor(d.Muted); ui.Text(c, value).FontSize(13).Selectable() })
}
func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Text(c, a.t("detail.configHint")).FontSize(13).TextColor(d.Muted)
	actionButton(c, a.t("settings.readConf"), "refresh", secondary).Disabled(a.ConfBusy).OnClick(func() { a.ReadConf() })
	a.viewStructuredDistro(c)
	actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.ConfAdvanced = !a.ConfAdvanced })
	if a.ConfAdvanced {
		editor(c, "wslconf-"+identity(x), a.t("settings.distroConfig"), &a.ConfText, 170)
	}
	notice(c, a.ConfErr, true)
	notice(c, a.ConfMsg, false)

}
func (a *App) emptyState(c *ui.Context, search bool) {
	d := design(c)
	ui.Column(c).Grow(1).Center().Gap(12).Padding(24).Children(func() {
		title, body := a.t("empty.title"), a.t("empty.body")
		if search {
			title, body = a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Icon(c, icons["distros"]).FontSize(30).TextColor(d.Muted)
		ui.Text(c, title).FontSize(titleSize).Bold()
		ui.Text(c, body).FontSize(13).TextColor(d.Muted)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.VersionFilter = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		}
	})
}
