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
	pad := pagePadFor(width)
	if a.DetailOpen {
		if x, ok := a.SelectedDistro(); ok && a.ConfIdentity != "" && a.ConfIdentity != identity(x) {
			a.ConfLoaded = false
		}
	}
	runningCount := 0
	for _, dist := range a.Distros {
		if dist.State == wsl.Running {
			runningCount++
		}
	}
	sideW := sidebarWidthFor(width)
	detailW := float32(416)
	if width >= 1380 {
		detailW = 452
	}
	listAvail := width - sideW
	if a.DetailOpen && !narrow {
		listAvail -= detailW + 20
	}
	showTerminalText := listAvail >= 500

	ui.Row(c).Grow(1).FillWidth().MinHeight(0).Background(d.Canvas).AlignItems(ui.Stretch).Children(func() {
		if !narrow || !a.DetailOpen {
			ui.Column(c).Grow(1).MinWidth(0).FillHeight().Background(d.Canvas).Children(func() {
				// 宽松页头与筛选工具栏。
				ui.Column(c).Padding(12, pad, 14, pad).Gap(16).Background(d.Canvas).Children(func() {
					subtitle := a.t("desc.distros")
					if len(a.Distros) > 0 {
						subtitle = a.t("status.count", len(a.Distros), runningCount)
					}
					pageHeader(c, a.t("page.distros"), subtitle, func() {
						surfaceIconButton(c, a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh(); a.invalidate() })
						actionButton(c, a.t("backup.importTab"), "backup", secondary).Label(a.t("header.import")).OnClick(func() { a.Page = "backup"; a.BackupTab = 0 })
						actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
					})

					ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
						searchBox := ui.Row(c.Key("search-box")).Grow(1).MinWidth(132).MaxWidth(240).Height(controlHeight).Padding(0, 10).Gap(7).
							Radius(controlRadius).Background(d.ControlBg).Border(1, d.Border)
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
									Size(22, 22).Center().Radius(chipRadius).TextColor(d.Muted).Shrink(0)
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
						verLabel := a.t("filter.allVersions")
						if a.VersionFilter == 1 {
							verLabel = "WSL 1"
						} else if a.VersionFilter == 2 {
							verLabel = "WSL 2"
						}
						verBtn := ui.ButtonBase(c.Key("version-filter")).Label(a.t("filter.version")).Tooltip(a.t("filter.version")).
							Height(controlHeight).Padding(0, 10).Gap(5).Radius(controlRadius).
							Background(d.Surface).TextColor(d.Text).Border(1, d.BorderSubtle).FontSize(metaSize).Shrink(0)
						if !d.Dark {
							verBtn.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.04))
						}
						if a.VersionFilter > 0 {
							verBtn.Border(1, d.Accent).Background(d.AccentSoft)
						} else if verBtn.Hovered() {
							verBtn.Background(d.HoverSurface).Border(1, d.Border)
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
						dangerIconButton(c, a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })
					})
				})

				if a.Toast != "" || a.ListErr != "" || a.ResourceNote != "" {
					ui.Column(c).Padding(0, pad, 12, pad).Gap(8).Children(func() {
						notice(c, a.Toast, false)
						notice(c, a.ListErr, true)
						notice(c, a.ResourceNote, true)
					})
				}
				if a.Loading {
					ui.Text(c, a.t("status.loading")).Padding(12, pad).FontSize(metaSize).TextColor(d.Muted)
				}
				indices := a.filteredDistros()
				if len(indices) == 0 && !a.Loading {
					// 列表为空时同步清空选择；否则详情栏会继续展示已被筛掉的发行版。
					a.clearSelection()
					a.emptyState(c, len(a.Distros) > 0)
					return
				}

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

				// 舒展圆角列表行（无老式表格表头），虚拟化保留高性能。
				// 通过局部主题让列表行外层选中底色与卡片圆角/底色完全一致，避免外层默认强调色在圆角边缘溢出。
				listTheme := *c.Theme()
				listTheme.Accent = d.RowSelected
				listTheme.InactiveAccent = d.RowSelected
				listTheme.Radius = cardRadius
				ui.Themed(c, &listTheme).Grow(1).FillWidth().MinHeight(0).Background(ui.Transparent).Children(func() {
					list := ui.List(c.Key("distribution-list"), &a.DistroList, len(indices)).Grow(1).Gap(8).Padding(4, pad, 24, pad).Label(a.t("nav.distros"))
					list.Rows(func(row ui.ListRow) {
						c := row.Context
						x := a.Distros[indices[row.Index]]
						selected := row.Selected()
						bg, border := d.Surface, d.BorderSubtle
						if selected {
							bg, border = d.RowSelected, d.RowSelectedBorder
						} else if row.Hovered() {
							bg, border = d.HoverSurface, d.Border
						}
						card := ui.Row(c).Padding(14, 16, 14, 10).Gap(12).Radius(cardRadius).Background(bg).TextColor(d.Text).
							Border(1, border).AlignItems(ui.Center)
						if !d.Dark && !selected {
							card.Shadow(0, 1, 3, 0, d.CardShadow)
						}
						card.Children(func() {
							// 柔和 Fluent 左侧选中指示条。
							indicator := ui.Transparent
							if selected {
								indicator = d.Accent
							}
							ui.Box(c).Size(3, 28).Radius(2).Background(indicator).Shrink(0)

							// 发行版状态徽章图标。
							iconBg, iconFg := d.SubtleFill, d.Muted
							switch x.State {
							case wsl.Running:
								iconBg, iconFg = d.SuccessSoft, d.Success
							case wsl.Transition:
								iconBg, iconFg = d.WarningSoft, d.Warning
							}
							ui.Box(c).Size(40, 40).Radius(rowRadius).Background(iconBg).Center().Shrink(0).Children(func() {
								ui.Icon(c, icons["terminal"]).FontSize(iconLg).TextColor(iconFg)
							})

							// 主名称 + 默认/状态胶囊 + 次要信息行。
							ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Text(c, x.Name).SingleLine().Tooltip(x.Name).FontSize(cardTitleSize).Bold().Shrink(1).MinWidth(0)
									if x.Default {
										badge(c, a.t("distro.default"), d.Accent, d.AccentSoft)
									}
									statusPill(c, x.State, a.stateLabel(string(x.State)))
								})
								meta := fmt.Sprintf("WSL %d", x.Version)
								if x.State == wsl.Running {
									_, disk, load := a.resourceValues(x)
									if disk != "" && disk != "—" {
										meta += " · " + disk
									}
									if f := strings.Fields(load); len(f) > 0 && load != "—" {
										meta += " · " + f[0]
									}
								} else if p := strings.TrimSpace(x.Path); p != "" {
									meta += " · " + p
								}
								ui.Text(c, meta).FontSize(metaSize).TextColor(d.Muted).SingleLine().FontFeatures("tnum").Tooltip(a.t("resource.explanation"))
							})

							// 快捷动作区：终端直达 + 更多菜单。
							ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
								termLabel := a.t("distro.terminal") + " " + x.Name
								if showTerminalText {
									btn := ui.ButtonBase(c).Label(termLabel).Tooltip(termLabel).Height(compactControlHeight).Padding(0, 10).Gap(6).
										Radius(controlRadius).Background(d.SubtleFill).TextColor(d.Text).FontSize(metaSize)
									if btn.Hovered() {
										btn.Background(d.HoverSurface)
									}
									if btn.Pressed() {
										btn.Background(d.PressedSurface)
									}
									btn.Children(func() {
										ui.Icon(c, icons["terminal"]).FontSize(iconSm).TextColor(d.Muted)
										ui.Text(c, a.t("distro.terminal")).SingleLine()
									}).OnClick(func() { a.Launch("terminal", x, "") })
								} else {
									iconButton(c, termLabel, "terminal").OnClick(func() { a.Launch("terminal", x, "") })
								}
								a.distroMenu(c, x)
							})
						})
					})
					if list.Changed() && a.ListIndex >= 0 && a.ListIndex < len(indices) {
						a.Select(a.Distros[indices[a.ListIndex]].Name)
						a.DetailOpen = true
					}
				})
			})
		}
		if a.DetailOpen {
			if x, ok := a.SelectedDistro(); ok {
				a.viewDetailPanel(c, x, narrow, detailW)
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

func (a *App) viewDetailPanel(c *ui.Context, x wsl.Distro, narrow bool, detailW float32) {
	d := design(c)
	renderCard := func(p ui.Element) {
		p.Children(func() {
			if narrow {
				ui.Row(c).Height(46).Padding(0, 16).Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(d.BorderSubtle).AlignItems(ui.Center).Children(func() {
					actionButton(c, a.t("detail.back"), "arrow-left", ghost).Height(compactControlHeight).OnClick(func() {
						a.DetailOpen = false
						a.invalidate()
					})
					ui.Spacer(c)
					iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false; a.invalidate() })
				})
			}

			// 醒目发行版身份头部。
			ui.Row(c).Padding(20, 22, 16, 22).Gap(14).AlignItems(ui.Center).Children(func() {
				iconBg, iconFg := d.SubtleFill, d.Muted
				switch x.State {
				case wsl.Running:
					iconBg, iconFg = d.SuccessSoft, d.Success
				case wsl.Transition:
					iconBg, iconFg = d.WarningSoft, d.Warning
				}
				ui.Box(c).Size(46, 46).Radius(cardRadius).Background(iconBg).Center().Shrink(0).Children(func() {
					ui.Icon(c, icons["terminal"]).FontSize(iconHero).TextColor(iconFg)
				})
				ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, x.Name).FontSize(heroTitleSize).Bold().SingleLine().Tooltip(x.Name).Shrink(1).MinWidth(0)
						if x.Default {
							badge(c, a.t("distro.default"), d.Accent, d.AccentSoft)
						}
					})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						statusPill(c, x.State, a.stateLabel(string(x.State)))
						ui.Text(c, fmt.Sprintf("WSL %d", x.Version)).FontSize(metaSize).TextColor(d.Muted).SingleLine()
					})
				})
				if !narrow {
					iconButton(c, a.t("common.close"), "close").OnClick(func() { a.DetailOpen = false; a.invalidate() })
				}
			})

			// 等分分段标签栏：概览 / 配置 / 管理。
			ui.Box(c).FillWidth().Padding(0, 22, 16, 22).Children(func() {
				segmentedTabsFull(c, "detail-tabs", &a.DetailTab, a.t("detail.overview"), a.t("detail.configuration"), a.t("detail.management"))
			})

			ui.Scroll(c.Key("detail-body")).Grow(1).Children(func() {
				ui.Column(c).Padding(4, 22, 22, 22).Gap(20).Children(func() {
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
				ui.Row(c).Padding(14, 22).Background(d.Panel).BorderWidth(1, 0, 0, 0).BorderColor(d.BorderSubtle).Justify(ui.End).Children(func() {
					actionButton(c, a.t("settings.saveConf"), "check", primary).
						Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != "").OnClick(func() { a.WriteConf() })
				})
			}
		})
	}
	if narrow {
		renderCard(ui.Column(c).Grow(1).FillHeight().Gap(0).Background(d.Panel))
		return
	}
	// 宽窗下将详情作为优雅浮起的右侧检查器卡片，顶部与内容画布自然留白，避免与 44px 标题栏产生硬断层。
	ui.Box(c).Width(detailW+20).Shrink(0).FillHeight().Padding(12, 20, 20, 0).Children(func() {
		p := ui.Column(c).Fill().Gap(0).Radius(cardRadius).Clip().Background(d.Panel).Border(1, d.BorderSubtle)
		if !d.Dark {
			p.Shadow(0, 2, 10, 0, d.CardShadow)
		}
		renderCard(p)
	})
}

func (a *App) viewDetailOverview(c *ui.Context, x wsl.Distro, narrow bool) {
	d := design(c)
	// 整洁主操作条：终端为主按钮，启停/重启克制次要，资源管理器与 IDE 快捷图标。
	ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
		actionButton(c, a.t("distro.terminal"), "terminal", primary).Grow(1).OnClick(func() { a.Launch("terminal", x, "") })
		if x.State == wsl.Running {
			actionButton(c, a.t("distro.restart"), "refresh", secondary).OnClick(func() { a.AskLifecycle("restart", x) })
			actionButton(c, a.t("distro.stop"), "stop", secondary).OnClick(func() { a.AskLifecycle("stop", x) })
		} else {
			actionButton(c, a.t("distro.start"), "play", secondary).OnClick(func() { a.runLifecycle("start", x) })
		}
		surfaceIconButton(c, a.t("distro.explorer"), "folder").OnClick(func() { a.Launch("explorer", x, "") })
		surfaceIconButton(c, a.t("distro.ide"), "code").OnClick(func() { a.Launch("ide", x, "") })
	})

	// 柔和资源分组（无重边框，等宽数字对齐）。
	mem, disk, load := a.resourceMetrics(x)
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("detail.resources")).FontSize(captionSize).FontWeight(600).TextColor(d.Muted)
			ui.Icon(c, icons["info"]).FontSize(13).TextColor(d.Muted).Tooltip(a.t("resource.explanation"))
		})
		memTip := a.t("resource.vmMemory") + "\n" + a.t("resource.explanation")
		diskTip := a.t("resource.filesystem") + "\n" + a.t("resource.explanation")
		loadTip := a.t("resource.loadOnly") + "\n" + a.t("resource.explanation")
		if narrow {
			ui.Grid(c).Columns(3).Gap(10).Children(func() {
				resourceCard(c, a.t("resource.memory"), mem, memTip)
				resourceCard(c, a.t("resource.disk"), disk, diskTip)
				resourceCard(c, a.t("resource.load"), load, loadTip)
			})
		} else {
			ui.Grid(c).Columns(2).Gap(10).Children(func() {
				resourceCard(c, a.t("resource.memory"), mem, memTip)
				resourceCard(c, a.t("resource.disk"), disk, diskTip)
			})
			ui.Row(c).FillWidth().Padding(12, 16).Gap(10).Radius(rowRadius).Background(d.SubtleFill).Tooltip(loadTip).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.t("resource.load")).FontSize(metaSize).TextColor(d.Muted).Shrink(0)
				ui.Spacer(c)
				ui.Text(c, load.Value).FontSize(bodySize).Bold().FontFeatures("tnum").TextColor(d.Text).SingleLine()
			})
		}
	})

	// 柔和环境信息分组（告别属性表格感）。
	info := a.DetailInfo
	type kv struct{ label, value, tip string }
	var rows []kv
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
	if guid := strings.TrimSpace(x.ID); guid != "" {
		rows = append(rows, kv{label: "GUID", value: guid})
	}
	if len(rows) > 0 {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Text(c, a.t("detail.environment")).FontSize(captionSize).FontWeight(600).TextColor(d.Muted)
			ui.Column(c).FillWidth().Radius(rowRadius).Background(d.SubtleFill).Children(func() {
				for i, r := range rows {
					if i > 0 {
						ui.Box(c).Height(1).FillWidth().Padding(0, 16).Children(func() {
							ui.Box(c).Height(1).FillWidth().Background(d.Hairline)
						})
					}
					kvRow(c, r.label, r.value, r.tip)
				}
			})
		})
	}

	a.viewSystemInfo(c, x)
}

func kvRow(c *ui.Context, label, value, tip string) {
	d := design(c)
	if tip == "" {
		tip = label
	}
	ui.Row(c).FillWidth().Padding(10, 16).Gap(12).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).Width(78).Shrink(0).FontSize(metaSize).TextColor(d.Muted).SingleLine().Tooltip(tip)
		ui.Text(c, value).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Text).LineHeight(1.35).Selectable()
	})
}

func resourceCard(c *ui.Context, title string, m resourceMetric, tip string) {
	d := design(c)
	ui.Column(c).Padding(12, 14).Gap(8).Radius(rowRadius).Background(d.SubtleFill).Tooltip(tip).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(captionSize).TextColor(d.Muted).Grow(1).SingleLine()
			if m.Percent != "" {
				ui.Text(c, m.Percent).FontSize(captionSize).FontWeight(600).FontFeatures("tnum").TextColor(d.Muted).SingleLine()
			}
		})
		// 长磁盘/内存说明允许折行；14px 保证演示值与真实长文本在 430px 详情栏中单行可读。
		ui.Text(c, m.Value).FontSize(bodySize).FontWeight(600).FontFeatures("tnum").TextColor(d.Text).LineHeight(1.25).Tooltip(m.Value)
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
			ui.Box(c).FillWidth().Height(4).Radius(2).Background(d.BorderSubtle).Clip().Children(func() {
				ui.Box(c).Height(4).WidthPercent(pct).Radius(2).Background(barColor)
			})
		}
	})
}

func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Text(c, a.t("detail.configHint")).FontSize(metaSize).TextColor(d.Muted).LineHeight(1.4)
	ui.Row(c).Children(func() {
		actionButton(c, a.t("settings.readConf"), "refresh", secondary).Disabled(a.ConfBusy).OnClick(func() { a.ReadConf() })
	})
	a.viewStructuredDistro(c)
	ui.Row(c).Children(func() {
		actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.ConfAdvanced = !a.ConfAdvanced })
	})
	if a.ConfAdvanced {
		editor(c, "wslconf-"+identity(x), a.t("settings.distroConfig"), &a.ConfText, 180)
	}
	notice(c, a.ConfErr, true)
	notice(c, a.ConfMsg, false)
}

func (a *App) emptyState(c *ui.Context, search bool) {
	d := design(c)
	ui.Column(c).Grow(1).Center().Gap(12).Padding(32).Children(func() {
		title, body := a.t("empty.title"), a.t("empty.body")
		if search {
			title, body = a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Box(c).Size(56, 56).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
			ui.Icon(c, icons["distros"]).FontSize(26).TextColor(d.Muted)
		})
		ui.Text(c, title).FontSize(sectionSize).Bold()
		ui.Text(c, body).FontSize(bodySize).TextColor(d.Muted)
		ui.Box(c).Height(4)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.VersionFilter = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		}
	})
}
