package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

// clearSelection 释放选择与详情状态，供筛选结果为空时同步界面。
func (a *App) clearSelection() {
	a.ListIndex = -1
	if a.Selected == "" {
		a.DetailOpen = false
		return
	}
	a.Selected = ""
	a.ConfTarget = ""
	a.ConfLoaded = false
	a.ConfBusy = false
	a.ConfGeneration++
	a.ConfOriginal = ""
	a.ConfIdentity = ""
	a.ConfText = ""
	a.ConfMsg = ""
	a.ConfErr = ""
	a.DetailOpen = false
	a.DetailInfo = wsl.DetailInfo{}
	a.DetailCaps = wsl.Capabilities{}
	a.DetailErr = ""
	a.DetailBusy = false
}

func (a *App) viewDistros(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	narrow := width < 1100
	if a.DetailOpen {
		if x, ok := a.SelectedDistro(); ok && a.ConfIdentity != "" && a.ConfIdentity != identity(x) {
			a.ConfLoaded = false
		}
	}
	sideW := sidebarWidthFor(width)
	showResources := width-sideW > 680
	if a.DetailOpen && !narrow {
		showResources = width-sideW-380 > 680
	}
	ui.Row(c).Grow(1).FillWidth().Background(d.Canvas).AlignItems(ui.Stretch).Children(func() {
		if !narrow || !a.DetailOpen {
			ui.Column(c).Grow(1).MinWidth(0).Background(d.Canvas).Children(func() {
				// 统一 28px/r6 工具栏：搜索框聚焦高亮+清空、状态分段、文字版版本筛选、竖分隔、危险悬停全局关闭。
				ui.Row(c).Padding(10, 16).Gap(8).Wrap().Background(d.Canvas).Children(func() {
					searchBox := ui.Row(c.Key("search-box")).Width(216).Height(controlHeight).Padding(0, 8).Gap(6).
						Radius(controlRadius).Background(d.Surface).Border(1, d.Border)
					if searchBox.FocusWithin() {
						searchBox.Border(1, d.Accent)
					}
					searchBox.Children(func() {
						ui.Icon(c, icons["search"]).FontSize(iconSm).TextColor(d.Muted).Shrink(0)
						input := ui.TextInputBase(c.Key("search"), &a.Query).Grow(1).MinWidth(0).FontSize(bodySize).
							Label(a.t("common.search")).Placeholder(a.t("common.search"))
						if input.Focused() {
							searchBox.Border(1, d.Accent)
						}
						if a.Query != "" {
							clr := ui.ButtonBase(c.Key("search-clear")).Label(a.t("filter.clearSearch")).Tooltip(a.t("filter.clearSearch")).
								Size(18, 18).Center().Radius(4).TextColor(d.Muted).Shrink(0)
							if clr.Hovered() {
								clr.Background(d.HoverSurface).TextColor(d.Text)
							}
							clr.Children(func() { ui.Icon(c, icons["close"]).FontSize(iconXs) }).OnClick(func() {
								a.Query = ""
								a.invalidate()
							})
						}
					})
					tabs(c, "filters", &a.FilterIdx, a.t("filter.all"), a.t("filter.running"), a.t("filter.stopped"))
					ui.Spacer(c)
					verLabel := a.t("filter.allVersions")
					if a.VersionFilter == 1 {
						verLabel = "WSL 1"
					} else if a.VersionFilter == 2 {
						verLabel = "WSL 2"
					}
					verBtn := ui.ButtonBase(c.Key("version-filter")).Label(a.t("filter.version")).Tooltip(a.t("filter.version")).
						Height(controlHeight).Padding(0, 9).Gap(5).Radius(controlRadius).
						Background(d.Surface).TextColor(d.Text).Border(1, d.Border).FontSize(metaSize)
					if a.VersionFilter > 0 {
						verBtn.Border(1, d.Accent).Background(d.AccentSoft)
					} else if verBtn.Hovered() {
						verBtn.Background(d.HoverSurface).Border(1, d.BorderStrong)
					}
					verBtn.Children(func() {
						ui.Text(c, verLabel).SingleLine()
						ui.Icon(c, icons["chevron-down"]).FontSize(iconXs).TextColor(d.Muted)
					}).PopoverMenuButton(func(m *ui.Menu) {
						for i, label := range []string{a.t("filter.allVersions"), "WSL 1", "WSL 2"} {
							if m.Item(label).Checked(a.VersionFilter == i).Chosen() {
								a.VersionFilter = i
							}
						}
					})
					ui.Box(c).Width(1).Height(16).Background(d.Border).Shrink(0)
					dangerIconButton(c, a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })
				})
				if a.Toast != "" || a.ListErr != "" || a.ResourceNote != "" {
					ui.Column(c).Padding(0, 16, 8, 16).Gap(6).Children(func() {
						notice(c, a.Toast, false)
						notice(c, a.ListErr, true)
						notice(c, a.ResourceNote, true)
					})
				}
				if a.Loading {
					ui.Text(c, a.t("status.loading")).Padding(16).FontSize(metaSize).TextColor(d.Muted)
				}
				indices := a.filteredDistros()
				if len(indices) == 0 && !a.Loading {
					// 列表为空时同步清空选择；否则详情栏会继续展示已被筛掉的发行版。
					a.clearSelection()
					a.emptyState(c, len(a.Distros) > 0)
					return
				}
				// 表头 28px，操作列精确 66px，与数据行操作列严格对齐。
				ui.Row(c).Height(tableHeaderHeight).Padding(0, 16).Gap(10).
					Background(mix(d.Canvas, d.Sidebar, 0.35)).BorderWidth(1, 0, 1, 0).BorderColor(d.BorderSubtle).Children(func() {
					ui.Text(c, a.t("column.name")).Grow(1).FontSize(metaSize).TextColor(d.Muted)
					ui.Text(c, a.t("column.status")).Width(88).FontSize(metaSize).TextColor(d.Muted)
					ui.Text(c, "WSL").Width(40).FontSize(metaSize).TextColor(d.Muted)
					if showResources {
						ui.Text(c, a.t("column.resources")).Width(180).FontSize(metaSize).TextColor(d.Muted)
					}
					ui.Box(c).Width(66)
				})
				a.DistroList.Key = func(i int) any { return identity(a.Distros[indices[i]]) }
				a.DistroList.Label = func(i int) string { return a.Distros[indices[i]].Name }
				a.DistroList.Selected = &a.ListIndex
				// 选择索引跟随稳定身份；筛选隐藏当前项时切到第一条可见行，避免详情显示列表外发行版。
				visible := -1
				for i, j := range indices {
					if a.Distros[j].Name == a.Selected {
						visible = i
						break
					}
				}
				switch {
				case visible >= 0:
					a.ListIndex = visible
				case len(indices) > 0:
					a.ListIndex = 0
					a.Select(a.Distros[indices[0]].Name)
					if !narrow {
						a.DetailOpen = true
					}
				default:
					a.clearSelection()
				}
				list := ui.List(c.Key("distribution-list"), &a.DistroList, len(indices)).Grow(1).Label(a.t("nav.distros"))
				list.Rows(func(row ui.ListRow) {
					c := row.Context
					x := a.Distros[indices[row.Index]]
					bg := d.Canvas
					if row.Selected() {
						bg = d.AccentSoft
					} else if row.Hovered() {
						bg = d.HoverCanvas
					}
					ui.Row(c).Height(rowHeight).Padding(0, 16).Gap(10).Background(bg).TextColor(d.Text).
						BorderWidth(0, 0, 1, 0).BorderColor(d.BorderSubtle).Children(func() {
						ui.Row(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
							ui.Text(c, x.Name).SingleLine().Tooltip(x.Name).FontSize(bodySize).Bold().Shrink(1).MinWidth(0)
							if x.Default {
								ui.Text(c, a.t("distro.default")).SingleLine().FontSize(captionSize).Padding(1, 6).Radius(chipRadius).
									TextColor(d.Accent).Background(d.AccentSoft).Border(1, mix(d.Canvas, d.Accent, 0.35)).Shrink(0)
							}
						})
						ui.Row(c).Width(88).Children(func() {
							statusPill(c, x.State, a.stateLabel(string(x.State)))
						})
						ui.Text(c, fmt.Sprint(x.Version)).Width(40).FontSize(metaSize).TextColor(d.Muted)
						if showResources {
							_, disk, load := a.resourceValues(x)
							summary := "—"
							if x.State == wsl.Running {
								summary = disk
								if f := strings.Fields(load); len(f) > 0 {
									summary += " · " + f[0]
								}
							}
							ui.Text(c, summary).Width(180).FontSize(metaSize).TextColor(d.Muted).SingleLine().Tooltip(a.t("resource.explanation"))
						}
						ui.Row(c).Width(66).Gap(6).Justify(ui.End).Shrink(0).Children(func() {
							iconButton(c, a.t("distro.terminal")+" "+x.Name, "terminal").OnClick(func() { a.Launch("terminal", x, "") })
							a.distroMenu(c, x)
						})
					})
				})
				if list.Changed() && a.ListIndex >= 0 && a.ListIndex < len(indices) {
					a.Select(a.Distros[indices[a.ListIndex]].Name)
					a.DetailOpen = true
				}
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
	p := ui.Column(c).FillHeight().Shrink(0).Gap(0).Background(d.Panel).BorderWidth(0, 0, 0, 1).BorderColor(d.BorderSubtle)
	if narrow {
		p.Grow(1).BorderWidth(0)
	} else {
		p.Width(380)
	}
	p.Children(func() {
		if narrow {
			ui.Row(c).Height(38).Padding(0, 12).Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(d.BorderSubtle).Children(func() {
				actionButton(c, a.t("detail.back"), "arrow-left", ghost).OnClick(func() {
					a.DetailOpen = false
					a.invalidate()
				})
				ui.Spacer(c)
				iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false; a.invalidate() })
			})
		}
		// 标题 + 状态胶囊（复用 statusPill）
		ui.Row(c).Padding(12, 16, 8, 16).Gap(8).Children(func() {
			ui.Row(c).Grow(1).MinWidth(0).Gap(8).Children(func() {
				ui.Text(c, x.Name).FontSize(titleSize).Bold().SingleLine().Tooltip(x.Name).Shrink(1).MinWidth(0)
				statusPill(c, x.State, a.stateLabel(string(x.State)))
			})
			if !narrow {
				iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false; a.invalidate() })
			}
		})
		// 底线式 tabs：Padding(0, 16)、1px BorderSubtle 底线、选中 2px Accent 下划线。
		underlineTabs(c, "detail-tabs", &a.DetailTab, a.t("detail.overview"), a.t("detail.configuration"), a.t("detail.management"))
		ui.Scroll(c.Key("detail-body")).Grow(1).Children(func() {
			ui.Column(c).Padding(14, 16).Gap(14).Children(func() {
				switch a.DetailTab {
				case 0:
					a.viewDetailOverview(c, x, narrow)
				case 1:
					a.viewDistroConfig(c, x)
				case 2:
					a.viewManagement(c, x)
				}
			})
		})
		if a.DetailTab == 1 {
			ui.Row(c).Padding(10, 16).Background(d.Panel).BorderWidth(1, 0, 0, 0).BorderColor(d.BorderSubtle).Justify(ui.End).Children(func() {
				actionButton(c, a.t("settings.saveConf"), "check", primary).Height(largeControl).
					Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != "").OnClick(func() { a.WriteConf() })
			})
		}
	})
}

func (a *App) viewDetailOverview(c *ui.Context, x wsl.Distro, narrow bool) {
	d := design(c)
	// 紧凑动作行
	ui.Row(c).Gap(6).Wrap().Children(func() {
		actionButton(c, a.t("distro.terminal"), "terminal", primary).OnClick(func() { a.Launch("terminal", x, "") })
		if x.State == wsl.Running {
			actionButton(c, a.t("distro.stop"), "stop", destructive).OnClick(func() { a.AskLifecycle("stop", x) })
			actionButton(c, a.t("distro.restart"), "refresh", secondary).OnClick(func() { a.AskLifecycle("restart", x) })
		} else {
			actionButton(c, a.t("distro.start"), "play", secondary).OnClick(func() { a.runLifecycle("start", x) })
		}
		ui.Spacer(c)
		iconButton(c, a.t("distro.explorer"), "folder").OnClick(func() { a.Launch("explorer", x, "") })
		iconButton(c, a.t("distro.ide"), "code").OnClick(func() { a.Launch("ide", x, "") })
	})

	// 横向键值表，空值自动折叠压缩，避免大段留白。
	info := a.DetailInfo
	type kv struct{ label, value, tip string }
	verVal := fmt.Sprintf("WSL %d", x.Version)
	if x.Default {
		verVal += " · " + a.t("distro.default")
	}
	rows := []kv{{label: "WSL", value: verVal}}
	if guid := strings.TrimSpace(x.ID); guid != "" {
		rows = append(rows, kv{label: "GUID", value: guid})
	}
	if path := strings.TrimSpace(x.Path); path != "" {
		rows = append(rows, kv{label: a.t("detail.path"), value: path})
	}
	if info.VHDKnown {
		rows = append(rows, kv{label: a.t("detail.vhdShort"), value: fmt.Sprintf("%.2f GiB", float64(info.VHDBytes)/(1<<30)), tip: a.t("detail.vhd")})
	}
	if info.VHDCapacityKnown {
		rows = append(rows, kv{label: a.t("detail.vhdCapacity"), value: fmt.Sprintf("%.2f GiB", float64(info.VHDCapacity)/(1<<30)), tip: a.t("detail.vhd")})
	}
	if strings.TrimSpace(info.VHDPath) != "" {
		rows = append(rows, kv{label: a.t("detail.vhdPath"), value: info.VHDPath})
	}
	if strings.TrimSpace(info.WSLVersion) != "" {
		rows = append(rows, kv{label: a.t("detail.versionShort"), value: info.WSLVersion, tip: a.t("detail.systemVersion")})
	}
	if strings.TrimSpace(info.LinuxOS) != "" {
		rows = append(rows, kv{label: "Linux OS", value: info.LinuxOS, tip: "/etc/os-release"})
	}
	ui.Column(c).FillWidth().Radius(cardRadius).Background(d.Canvas).Border(1, d.BorderSubtle).Children(func() {
		for i, r := range rows {
			if i > 0 {
				separator(c)
			}
			kvRow(c, r.label, r.value, r.tip)
		}
	})

	// 2/3 格资源卡：微进度条 + Tooltip 解释（移除大段正文占高）。
	mem, disk, load := a.resourceMetrics(x)
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Row(c).Gap(6).Children(func() {
			ui.Text(c, a.t("column.resources")).FontSize(metaSize).Bold().TextColor(d.Muted)
			ui.Icon(c, icons["info"]).FontSize(iconSm).TextColor(d.Muted).Tooltip(a.t("resource.explanation"))
		})
		memTip := a.t("resource.vmMemory") + "\n" + a.t("resource.explanation")
		diskTip := a.t("resource.filesystem") + "\n" + a.t("resource.explanation")
		loadTip := a.t("resource.loadOnly") + "\n" + a.t("resource.explanation")
		if narrow {
			ui.Grid(c).Columns(3).Gap(8).Children(func() {
				resourceCard(c, a.t("resource.memory"), mem, memTip)
				resourceCard(c, a.t("resource.disk"), disk, diskTip)
				resourceCard(c, a.t("resource.load"), load, loadTip)
			})
		} else {
			ui.Grid(c).Columns(2).Gap(8).Children(func() {
				resourceCard(c, a.t("resource.memory"), mem, memTip)
				resourceCard(c, a.t("resource.disk"), disk, diskTip)
			})
			ui.Row(c).FillWidth().Padding(8, 10).Gap(8).Radius(cardRadius).Background(d.Canvas).Border(1, d.BorderSubtle).Tooltip(loadTip).Children(func() {
				ui.Text(c, a.t("resource.load")).FontSize(captionSize).TextColor(d.Muted).Shrink(0)
				ui.Spacer(c)
				ui.Text(c, load.Value).FontSize(metaSize).Bold().TextColor(d.Text).SingleLine()
			})
		}
	})

	a.viewSystemInfo(c, x)
}

func kvRow(c *ui.Context, label, value, tip string) {
	d := design(c)
	if tip == "" {
		tip = label
	}
	ui.Row(c).FillWidth().Padding(7, 10).Gap(10).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).Width(72).Shrink(0).FontSize(metaSize).TextColor(d.Muted).SingleLine().Tooltip(tip)
		ui.Text(c, value).Grow(1).MinWidth(0).FontSize(bodySize).TextColor(d.Text).Selectable()
	})
}

func resourceCard(c *ui.Context, title string, m resourceMetric, tip string) {
	d := design(c)
	ui.Column(c).Padding(9, 10).Gap(6).Radius(cardRadius).Background(d.Canvas).Border(1, d.BorderSubtle).Tooltip(tip).Children(func() {
		ui.Row(c).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(captionSize).TextColor(d.Muted).Grow(1).SingleLine()
			if m.Percent != "" {
				ui.Text(c, m.Percent).FontSize(captionSize).TextColor(d.Muted).SingleLine()
			}
		})
		ui.Text(c, m.Value).FontSize(metaSize).Bold().TextColor(d.Text).SingleLine().Tooltip(m.Value)
		if m.HasBar {
			barColor := d.Accent
			if m.Ratio >= 0.9 {
				barColor = d.Danger
			} else if m.Ratio >= 0.75 {
				barColor = d.Warning
			}
			pct := m.Ratio * 100
			if pct > 0 && pct < 4 {
				pct = 4
			}
			ui.Box(c).FillWidth().Height(3).Radius(2).Background(d.BorderSubtle).Clip().Children(func() {
				ui.Box(c).Height(3).WidthPercent(pct).Radius(2).Background(barColor)
			})
		}
	})
}

func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Text(c, a.t("detail.configHint")).FontSize(metaSize).TextColor(d.Muted)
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
	ui.Column(c).Grow(1).Center().Gap(10).Padding(24).Children(func() {
		title, body := a.t("empty.title"), a.t("empty.body")
		if search {
			title, body = a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Icon(c, icons["distros"]).FontSize(iconEmpty).TextColor(d.Muted)
		ui.Text(c, title).FontSize(titleSize).Bold()
		ui.Text(c, body).FontSize(bodySize).TextColor(d.Muted)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).Height(largeControl).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.VersionFilter = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).Height(largeControl).OnClick(func() { a.Page = "install" })
		}
	})
}
