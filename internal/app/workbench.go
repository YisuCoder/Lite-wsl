package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

const workbenchBreakpoint float32 = 1000

type directoryRow struct {
	key, label string
	index      int
	count      int
	folded     *bool
}

func (a *App) syncDistroSelection() {
	indices := a.filteredDistros()
	for i, idx := range indices {
		if a.Distros[idx].Name == a.Selected {
			a.ListIndex = i
			return
		}
	}
	if len(indices) == 0 {
		a.clearSelection()
		return
	}
	a.ListIndex = 0
	a.Select(a.Distros[indices[0]].Name)
}

func (a *App) directoryRows() []directoryRow {
	var rows []directoryRow
	for _, group := range []struct {
		key, label string
		state      wsl.State
		folded     *bool
	}{
		{"running", a.t("sidebar.running"), wsl.Running, &a.SidebarRunningFolded},
		{"stopped", a.t("sidebar.stopped"), wsl.Stopped, &a.SidebarStoppedFolded},
		{"other", a.t("sidebar.other"), "", nil},
	} {
		var indices []int
		for _, idx := range a.filteredDistros() {
			x := a.Distros[idx]
			if x.State == group.state || group.key == "other" && x.State != wsl.Running && x.State != wsl.Stopped {
				indices = append(indices, idx)
			}
		}
		if len(indices) == 0 {
			continue
		}
		rows = append(rows, directoryRow{key: "group-" + group.key, label: group.label, index: -1, count: len(indices), folded: group.folded})
		if group.folded != nil && *group.folded && a.Query == "" {
			continue
		}
		for _, idx := range indices {
			rows = append(rows, directoryRow{key: identity(a.Distros[idx]), label: a.Distros[idx].Name, index: idx})
		}
	}
	return rows
}

func (a *App) viewDistroDirectory(c *ui.Context, narrow bool) {
	d := design(c)
	col := ui.Column(c.Key("distro-directory")).FillHeight().MinHeight(0).Gap(8).Background(d.Sidebar)
	if narrow {
		col.FillWidth().Grow(1)
	} else {
		col.Width(sidebarWidth).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(d.Line1)
	}
	col.Children(func() {
		ui.Column(c).Padding(12, 10, 0, 10).Gap(8).Children(func() {
			ui.Row(c).Height(controlHeight).FillWidth().Padding(0, 6, 0, 9).Gap(6).Radius(controlRadius).
				Background(d.FieldBg).Border(1, d.Line2).Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconSm).TextColor(d.Text3).Shrink(0)
				search := ui.TextInputBase(c.Key("directory-search"), &a.Query).Label(a.t("common.search")).
					Placeholder(a.t("common.search")).FontSize(bodySize).Grow(1).MinWidth(0)
				if a.FocusDistroSearch {
					search.Focus()
					a.FocusDistroSearch = false
				}
				if a.Query != "" {
					iconButton(c, a.t("filter.clearSearch"), "close").Size(18, 18).OnClick(func() { a.Query = "" })
				}
			})
			ui.Row(c).FillWidth().Gap(2).Children(func() {
				for i, label := range []string{a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped")} {
					btn := ui.ButtonBase(c.Key(i)).Label(label).Height(24).Grow(1).Padding(0, 4).Radius(controlRadius).
						FontSize(metaSize).AccessSelected(a.FilterIdx == i)
					bg, fg := ui.Transparent, d.Text3
					if a.FilterIdx == i {
						bg, fg = d.NavSelected, d.Text
					} else if btn.Hovered() {
						bg, fg = d.HoverSidebar, d.Text
					}
					btn.Background(hoverColor(btn, "filter-bg", bg, btn.Hovered() || a.FilterIdx == i)).TextColor(fg).
						Children(func() { ui.Text(c, label).SingleLine() }).OnClick(func() { a.FilterIdx = i })
				}
			})
			ui.ButtonBase(c.Key("directory-version")).Label(a.t("filter.version")).Height(24).FillWidth().
				Padding(0, 6).Gap(6).FontSize(metaSize).TextColor(d.Text3).Children(func() {
				label := a.t("filter.allVersions")
				if a.VersionFilter > 0 {
					label = fmt.Sprintf("WSL %d", a.VersionFilter)
				}
				ui.Text(c, label).Grow(1).SingleLine()
				ui.Icon(c, icons["chevron-down"]).FontSize(iconXs)
			}).PopoverMenuButton(func(m *ui.Menu) {
				for i, label := range []string{a.t("filter.allVersions"), "WSL 1", "WSL 2"} {
					if m.Item(label).Checked(a.VersionFilter == i).Chosen() {
						a.VersionFilter = i
					}
				}
			})
		})

		rows := a.directoryRows()
		a.DistroList.Key = func(i int) any { return rows[i].key }
		a.DistroList.Label = func(i int) string { return rows[i].label }
		a.DistroList.Selected = nil
		if len(rows) > 0 {
			ui.List(c.Key("directory-list"), &a.DistroList, len(rows)).Grow(1).FillWidth().MinHeight(0).Padding(0, 8).Gap(2).
				Label(a.t("nav.distros")).Rows(func(row ui.ListRow) {
				rc := row.Context
				entry := rows[row.Index]
				if entry.index < 0 {
					fold := ui.ButtonBase(rc).Label(entry.label).Height(26).FillWidth().Padding(0, 6).Gap(5).
						FontSize(metaSize).TextColor(d.Text3).Radius(controlRadius)
					if fold.Hovered() {
						fold.Background(d.HoverSidebar)
					}
					fold.Children(func() {
						icon := "chevron-down"
						if entry.folded != nil && *entry.folded && a.Query == "" {
							icon = "chevron"
						}
						ui.Icon(rc, icons[icon]).FontSize(iconXs)
						ui.Text(rc, entry.label).Grow(1).SingleLine()
						ui.Text(rc, fmt.Sprint(entry.count)).FontFeatures("tnum")
					}).OnClick(func() {
						if entry.folded != nil {
							*entry.folded = !*entry.folded
						}
					})
					return
				}
				x := a.Distros[entry.index]
				selected := a.Page == "distros" && x.Name == a.Selected
				btn := ui.ButtonBase(rc).Label(x.Name).Tooltip(x.Name+" · "+a.stateLabel(string(x.State))).
					FillWidth().Height(navItemHeight).Padding(0, 8).Gap(7).Radius(controlRadius).AccessSelected(selected)
				bg, fg := ui.Transparent, d.Text2
				if selected {
					bg, fg = d.AccentSoft, d.Text
				} else if btn.Hovered() {
					bg, fg = d.HoverSidebar, d.Text
				}
				btn.Background(hoverColor(btn, "directory-bg", bg, selected || btn.Hovered())).TextColor(fg)
				btn.Children(func() {
					dot := d.Text3
					if x.State == wsl.Running {
						dot = d.Success
					} else if x.State == wsl.Transition {
						dot = d.Warning
					}
					ui.Box(rc).Size(6, 6).Radius(3).Background(dot).Shrink(0)
					ui.Text(rc, x.Name).FontSize(bodySize).Grow(1).MinWidth(0).SingleLine()
					if x.Default {
						ui.Icon(rc, icons["star"]).FontSize(iconXs).TextColor(d.Accent).Tooltip(a.t("distro.default")).Shrink(0)
					}
				}).OnClick(func() {
					a.Select(x.Name)
					a.Page = "distros"
					a.DetailOpen = narrow
				})
			})
		}
		if a.DistroList.FocusWithin(c) && !c.FocusTakesText() && !a.SettingsOpen && a.Confirm == nil && !a.ActionEditorOpen {
			if c.Shortcut(0, ui.KeyDown) {
				a.stepDistroSelection(1)
			} else if c.Shortcut(0, ui.KeyUp) {
				a.stepDistroSelection(-1)
			}
			if c.Shortcut(0, ui.KeyEnter) {
				a.DetailOpen = narrow
			}
		}
		if len(rows) == 0 {
			ui.Column(c).Grow(1).Center().Padding(12).Gap(8).Children(func() {
				label := a.t("empty.search")
				if a.Loading {
					label = a.t("status.loading")
				} else if len(a.Distros) == 0 {
					label = a.t("empty.title")
				}
				ui.Text(c, label).FontSize(metaSize).TextColor(d.Text3)
				actionButton(c, a.t("filter.clear"), "refresh", ghost).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.VersionFilter = 0 })
			})
		}
		if narrow {
			notice(c, a.ListErr, true)
			notice(c, a.ResourceNote, true)
			notice(c, a.Toast, false)
		}
		ui.Column(c).Padding(8).Gap(2).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
			for _, item := range []struct{ page, label, icon string }{
				{"install", a.t("nav.install"), "plus"}, {"backup", a.t("nav.backup"), "backup"},
				{"actions", a.t("nav.actions"), "actions"}, {"activity", a.t("nav.activity"), "load"},
			} {
				btn := actionButton(c.Key("directory-"+item.page), item.label, item.icon, ghost).FillWidth().Justify(ui.Start).
					AccessSelected(a.Page == item.page)
				if a.Page == item.page {
					btn.Background(d.NavSelected).TextColor(d.Text)
				}
				btn.OnClick(func() { a.Page = item.page; a.DetailOpen = false; a.SettingsOpen = false })
			}
			if a.Tasks != nil {
				for _, task := range a.Tasks.Snapshot() {
					if task.State == tasks.Running {
						ui.Text(c, a.t("task.running")).FontSize(captionSize).TextColor(d.Accent).Padding(0, 10)
						break
					}
				}
			}
		})
	})
}

func (a *App) viewDistroWorkspace(c *ui.Context, x wsl.Distro, narrow bool) {
	d := design(c)
	ui.Column(c.Key("workspace-" + identity(x))).Fill().MinHeight(0).Children(func() {
		ui.Column(c).Shrink(0).FillWidth().Padding(16, 20, 12, 20).Gap(12).Children(func() {
			if narrow {
				actionButton(c, a.t("detail.back"), "arrow-left", ghost).AlignSelf(ui.Start).OnClick(func() { a.DetailOpen = false })
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, x.Name).FontSize(sectionSize).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Tooltip(x.Name)
				statusPill(c, x.State, a.stateLabel(string(x.State)))
				badge(c, fmt.Sprintf("WSL %d", x.Version), d.Text2, d.Line1)
				if x.Default {
					badge(c, a.t("distro.default"), d.Accent, d.AccentSoft)
				}
			})
			ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
				actionButton(c.Key("workspace-terminal"), a.t("distro.terminal"), "terminal", primary).
					Label(a.t("distro.terminal") + " " + x.Name).OnClick(func() { a.Launch("terminal", x, "") })
				if x.State == wsl.Running {
					actionButton(c, a.t("distro.stop"), "stop", secondary).Label(a.t("distro.stop") + " " + x.Name).
						OnClick(func() { a.AskLifecycle("stop", x) })
					actionButton(c, a.t("distro.restart"), "refresh", ghost).OnClick(func() { a.AskLifecycle("restart", x) })
				} else {
					actionButton(c, a.t("distro.start"), "play", secondary).Label(a.t("distro.start") + " " + x.Name).
						Disabled(x.State != wsl.Stopped).OnClick(func() { a.runLifecycle("start", x) })
				}
				actionButton(c, a.t("distro.explorer"), "folder", ghost).OnClick(func() { a.Launch("explorer", x, "") })
				actionButton(c, a.t("distro.ide"), "code", ghost).OnClick(func() { a.Launch("ide", x, "") })
				iconButton(c.Key("workspace-more"), a.t("distro.more")+" "+x.Name, "more").PopoverMenuButton(func(m *ui.Menu) { a.populateDistroMenu(m, x) })
			})
		})
		ui.Row(c).Padding(0, 20).BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
			tabs(c, "workspace-tabs", &a.DetailTab, a.t("detail.overview"), a.t("detail.configuration"), a.t("detail.management"))
		})
		ui.Scroll(c.Key("workspace-body")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(18, 20).Gap(16).Children(func() {
				notice(c, a.ListErr, true)
				notice(c, a.ResourceNote, true)
				notice(c, a.Toast, false)
				switch a.DetailTab {
				case 0:
					a.viewWorkspaceOverview(c, x)
				case 1:
					a.viewDistroConfig(c, x)
				case 2:
					a.viewManagement(c, x)
				}
			})
		})
		if a.DetailTab == 1 {
			ui.Row(c).Shrink(0).FillWidth().Padding(10, 20).Justify(ui.End).Background(d.Sidebar).
				BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Children(func() {
				actionButton(c, a.t("settings.saveConf"), "check", primary).
					Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != "").OnClick(func() { a.WriteConf() })
			})
		}
	})
}

func (a *App) viewWorkspaceOverview(c *ui.Context, x wsl.Distro) {
	d := design(c)
	mem, disk, load := a.resourceMetrics(x)
	loadValue := "—"
	if values := strings.Fields(load.Value); len(values) > 0 {
		loadValue = values[0]
	}
	ui.Row(c).FillWidth().Padding(14, 0).Radius(cardRadius).Background(d.Surface).Border(1, d.Line1).
		Children(func() {
			for i, metric := range []struct {
				label, value, hint string
				ratio              float32
				bar                bool
			}{
				{a.t("resource.memory"), compactCardMetric(mem.Value), a.t("resource.vmMemory"), mem.Ratio, mem.HasBar},
				{a.t("resource.disk"), compactCardMetric(disk.Value), a.t("resource.filesystem"), disk.Ratio, disk.HasBar},
				{a.t("resource.load"), loadValue, a.t("resource.loadOnly") + " · " + load.Value, 0, false},
				{"WSL", fmt.Sprint(x.Version), "WSL", 0, false},
			} {
				cell := ui.Column(c.Key(i)).Grow(1).MinWidth(0).Padding(0, 18).Gap(6).Tooltip(metric.hint)
				if i > 0 {
					cell.BorderWidth(0, 0, 0, 1).BorderColor(d.Line1)
				}
				cell.Children(func() {
					ui.Text(c, metric.label).FontSize(metaSize).TextColor(d.Text3).SingleLine()
					ui.Text(c, metric.value).Font(monoFont).FontSize(20).FontWeight(600).FontFeatures("tnum").TextColor(d.Text).SingleLine()
					if metric.bar {
						color := d.Accent
						if metric.ratio > 0.85 {
							color = d.Danger
						} else if metric.ratio > 0.7 {
							color = d.Warning
						}
						ternMeter(c, fmt.Sprintf("workspace-meter-%d", i), metric.ratio, color)
					} else {
						ui.Box(c).Height(4)
					}
				})
			}
		})
	ui.Text(c, a.t("resource.explanation")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, a.t("detail.environment")).FontSize(bodySize).FontWeight(600).TextColor(d.Text2)
		for _, item := range []struct{ label, value string }{
			{a.t("detail.path"), x.Path}, {"GUID", x.ID}, {"IP", a.DetailInfo.Fetch.LocalIP},
		} {
			if item.value == "" {
				continue
			}
			ui.Row(c).FillWidth().Padding(8, 0).Gap(12).BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
				ui.Text(c, item.label).Width(100).Shrink(0).FontSize(metaSize).TextColor(d.Text3)
				ui.Text(c, item.value).Grow(1).MinWidth(0).Font(monoFont).FontSize(metaSize).TextColor(d.Text2).Selectable()
			})
		}
	})
	if a.Actions != nil {
		ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
			for _, action := range a.Actions.List() {
				if actions.Match(action, x) {
					actionButton(c, action.Name, "play", secondary).OnClick(func() { a.RunAction(action, x) })
				}
			}
		})
	}
	actionButton(c.Key("workspace-system-info"), a.t("detail.systemInfo"), "chevron", ghost).AlignSelf(ui.Start).Justify(ui.Start).
		OnClick(func() { a.SystemInfoOpen = !a.SystemInfoOpen })
	if a.SystemInfoOpen {
		width, _ := c.Size()
		a.viewFastfetchShowcase(c, x, width >= 1100)
	}
	notice(c, a.DetailErr, true)
}
