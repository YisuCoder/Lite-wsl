package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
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

// viewDistros 融合「WSL UI 多列发行版卡片总览」与「Tern 黑曜石质感/微动效/毛玻璃详情窗」：
// 主画布一眼展示全部发行版卡片（磁盘/内存/负载 + 启停/终端/详情/更多/注销一键直达），
// 借助 ui.List 按行虚拟化保证 200+ 发行版同样流畅。
func (a *App) viewDistros(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	pad := pagePadFor(width)

	if a.DetailOpen {
		if x, ok := a.SelectedDistro(); ok && a.ConfIdentity != "" && a.ConfIdentity != identity(x) {
			a.ConfLoaded = false
		}
	}

	runningCount, stoppedCount, v2Count := 0, 0, 0
	for _, x := range a.Distros {
		if x.State == wsl.Running {
			runningCount++
		} else {
			stoppedCount++
		}
		if x.Version == 2 {
			v2Count++
		}
	}

	ui.Column(c).Fill().Background(d.Canvas).Children(func() {
		// 顶部精简筛选条（Tern 极简分段胶囊 + 低饱和版本选择 + 内陷搜索框）。
		ui.Row(c).Shrink(0).FillWidth().Padding(14, pad, 6, pad).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
			// 状态筛选分段组（全部 / 运行中 N / 已停止 M）。
			ui.Row(c.Key("filters")).Height(30).Gap(2).Padding(2).Radius(rowRadius).
				Background(d.Sidebar).Border(1, d.Line1).AlignItems(ui.Center).Children(func() {
				type filterOpt struct {
					label string
					dot   ui.Color
					count int
					show  bool
				}
				opts := []filterOpt{
					{a.t("filter.all"), ui.Transparent, len(a.Distros), false},
					{a.t("filter.running"), d.Success, runningCount, true},
					{a.t("filter.stopped"), d.Text4, stoppedCount, true},
				}
				for i, opt := range opts {
					selected := a.FilterIdx == i
					btn := ui.ButtonBase(c.Key(i)).Label(opt.label).Height(24).Padding(0, 10).Gap(5).Radius(controlRadius).
						FontSize(metaSize).AccessSelected(selected)
					bg, fg, bd := ui.Transparent, d.Text3, ui.Transparent
					if selected {
						bg, fg, bd = d.Inset, d.Text, d.Line2
					} else if btn.Hovered() {
						bg, fg = d.HoverSurface, d.Text2
					}
					btn.Background(hoverColor(btn, "flt-bg", bg, selected || btn.Hovered())).
						Border(1, hoverColor(btn, "flt-bd", bd, selected || btn.Hovered())).
						TextColor(hoverColor(btn, "flt-fg", fg, selected || btn.Hovered()))
					btn.Children(func() {
						if opt.show {
							ui.Box(c).Size(6, 6).Radius(3).Background(opt.dot).Shrink(0)
						}
						txt := ui.Text(c, opt.label).SingleLine()
						if selected {
							txt.FontWeight(600)
						}
						if opt.show {
							cntCol := d.Text4
							if selected {
								cntCol = d.Text2
							}
							ui.Text(c, fmt.Sprintf("%d", opt.count)).FontSize(metaSize).FontFeatures("tnum").TextColor(cntCol).SingleLine()
						}
					}).OnClick(func() {
						a.FilterIdx = i
						a.invalidate()
					})
				}
			})

			// WSL 版本筛选按钮（纯 Tern 中性发丝线，选中时轻暖琥珀）。
			verLabel := a.t("filter.allVersions")
			if a.VersionFilter == 1 {
				verLabel = "WSL 1"
			} else if a.VersionFilter == 2 {
				verLabel = "WSL 2"
			}
			verBtn := ui.ButtonBase(c.Key("version-filter")).Label(a.t("filter.version")).Tooltip(a.t("filter.version")).
				Height(30).Padding(0, 10).Gap(6).Radius(controlRadius).FontSize(metaSize).Shrink(0)
			vbg, vbd, vfg := d.Surface, d.Line1, d.Text2
			if a.VersionFilter > 0 {
				vbg, vbd, vfg = d.AccentSoft, mix(d.AccentSoft, d.Accent, 0.35), d.Accent
			} else if verBtn.Hovered() {
				vbg, vbd, vfg = d.HoverSurface, d.Line2, d.Text
			}
			verBtn.Background(hoverColor(verBtn, "vf-bg", vbg, verBtn.Hovered())).
				Border(1, hoverColor(verBtn, "vf-bd", vbd, verBtn.Hovered())).
				TextColor(hoverColor(verBtn, "vf-fg", vfg, verBtn.Hovered()))
			verBtn.Children(func() {
				ui.Text(c, verLabel).SingleLine()
				if a.VersionFilter == 0 && v2Count > 0 {
					ui.Text(c, fmt.Sprintf("V2 · %d", v2Count)).Font(monoFont).FontSize(11).TextColor(d.Text3).SingleLine()
				}
				ui.Icon(c, icons["chevron-down"]).FontSize(iconXs).TextColor(d.Text4)
			}).PopoverMenuButton(func(m *ui.Menu) {
				for i, label := range []string{a.t("filter.allVersions"), "WSL 1", "WSL 2"} {
					if m.Item(label).Checked(a.VersionFilter == i).Chosen() {
						a.VersionFilter = i
					}
				}
			})

			ui.Spacer(c)

			// Tern 内陷搜索框（聚焦时单线暖琥珀高亮）。
			searchBox := ui.Row(c.Key("search-box")).Width(220).Height(30).
				Padding(0, 8, 0, 10).Gap(7).Radius(controlRadius).Background(d.FieldBg).Border(1, d.Line1)
			if searchBox.FocusWithin() {
				searchBox.Border(1, d.Accent)
			}
			searchBox.Children(func() {
				ui.Icon(c, icons["search"]).FontSize(iconSm).TextColor(d.Text4).Shrink(0)
				input := ui.TextInputBase(c.Key("search"), &a.Query).Grow(1).MinWidth(0).FontSize(bodySize).
					Label(a.t("common.search")).Placeholder(a.t("common.search"))
				if input.Focused() {
					searchBox.Border(1, d.Accent)
				}
				if a.Query != "" {
					clr := ui.ButtonBase(c.Key("search-clear")).Label(a.t("filter.clearSearch")).Tooltip(a.t("filter.clearSearch")).
						Size(18, 18).Center().Radius(4).TextColor(d.Text3).Shrink(0)
					if clr.Hovered() {
						clr.Background(d.Line2).TextColor(d.Text)
					}
					clr.Children(func() { ui.Icon(c, icons["close"]).FontSize(iconXs) }).OnClick(func() {
						a.Query = ""
						a.invalidate()
					})
				}
			})
		})

		if a.Toast != "" || a.ListErr != "" || a.ResourceNote != "" {
			ui.Column(c).Padding(6, pad, 4, pad).Gap(6).Children(func() {
				notice(c, a.Toast, false)
				notice(c, a.ListErr, true)
				notice(c, a.ResourceNote, true)
			})
		}
		if a.Loading && len(a.Distros) == 0 {
			ui.Column(c).Grow(1).Center().Children(func() {
				ui.Text(c, a.t("status.loading")).FontSize(bodySize).TextColor(d.Text3)
			})
			return
		}

		indices := a.filteredDistros()
		if len(indices) == 0 && !a.Loading {
			a.clearSelection()
			a.emptyState(c, len(a.Distros) > 0)
			return
		}

		// 保持选中有效，但不强制弹出详情遮罩。
		visible := -1
		for i, j := range indices {
			if a.Distros[j].Name == a.Selected {
				visible = i
				break
			}
		}
		if visible >= 0 {
			a.ListIndex = visible
		} else if len(indices) > 0 {
			a.ListIndex = 0
			a.Select(a.Distros[indices[0]].Name)
		}

		// 响应列数：>=1120 3 列，>=720 2 列，<720 1 列；用 ui.List 按行虚拟化，200+ 发行版依然零卡顿。
		cols := 3
		if width < 720 {
			cols = 1
		} else if width < 1120 {
			cols = 2
		}
		rowCount := (len(indices) + cols - 1) / cols
		a.DistroList.Key = func(r int) any {
			start := r * cols
			return identity(a.Distros[indices[start]])
		}
		a.DistroList.Label = func(r int) string {
			start := r * cols
			return a.Distros[indices[start]].Name
		}
		// 多列卡片网格由全局方向键步进单个发行版选择，不让 ui.List 按整行吞掉上下键。
		a.DistroList.Selected = nil

		list := ui.List(c.Key("distribution-list"), &a.DistroList, rowCount).Grow(1).FillWidth().MinHeight(0).Gap(16).Padding(12, pad, 24, pad).Label(a.t("nav.distros"))
		list.Rows(func(row ui.ListRow) {
			rc := row.Context
			start := row.Index * cols
			ui.Row(rc).FillWidth().Gap(16).AlignItems(ui.Stretch).Children(func() {
				for col := 0; col < cols; col++ {
					idx := start + col
					if idx >= len(indices) {
						ui.Box(rc).Grow(1).MinWidth(0)
						continue
					}
					a.viewDistroCard(rc, a.Distros[indices[idx]])
				}
			})
		})
	})
}

// viewDistroCard 采用旗舰级 Tern 黑曜石卡片工艺：
// 柔和发行版首字母徽章 + 紧凑一体化顶栏 + 带微型弹簧进度条的内陷仪表井 + 精致 32px 操作坞。
func (a *App) viewDistroCard(c *ui.Context, x wsl.Distro) {
	d := design(c)
	selected := x.Name == a.Selected
	mem, disk, load := a.resourceMetrics(x)
	loadVal := "—"
	if f := strings.Fields(load.Value); len(f) > 0 && load.Value != "—" {
		loadVal = f[0]
	}
	emblemLetter, emblemColor := distroEmblem(x.Name, d)
	if !d.Dark {
		emblemColor = ensureContrast(emblemColor, d.Surface, false)
	}

	card := ui.Column(c.Key("card-" + identity(x))).Grow(1).MinWidth(0).Padding(18).Gap(15).Radius(14)
	bg, bd := d.Surface, d.Line1
	if selected {
		bd = mix(d.Line2, d.Accent, 0.48)
	}
	if card.Hovered() {
		bg = mix(d.Surface, d.Inset, 0.60)
		if !selected {
			bd = d.Line2
		}
	}
	card.Background(hoverColor(card, "dc-bg", bg, card.Hovered())).
		Border(1, hoverColor(card, "dc-bd", bd, card.Hovered()))
	if d.Dark {
		card.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.055)).
			Shadow(0, 8, 22, -8, ui.RGBA(0, 0, 0, 0.42))
	} else {
		card.Shadow(0, 2, 10, -2, d.CardShadow)
	}

	card.Children(func() {
		// 1. 一体化发行版头部：38×38 柔和徽章 + 名称/路径 + 右侧极简状态与标签。
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
			headBtn := ui.ButtonBase(c.Key("select-" + identity(x))).Label(x.Name).Grow(1).MinWidth(0).
				Padding(0).Gap(12).Justify(ui.Start).AlignItems(ui.Center)
			headBtn.Children(func() {
				emblemBg := mix(d.Surface, emblemColor, 0.12)
				emblemBd := mix(d.Surface, emblemColor, 0.24)
				if x.State != wsl.Running {
					emblemBg = d.Inset
					emblemBd = d.Line1
					emblemColor = d.Text3
				}
				ui.Box(c).Size(38, 38).Radius(10).Background(emblemBg).Border(1, emblemBd).Center().Shrink(0).Children(func() {
					ui.Text(c, emblemLetter).Font(monoFont).FontSize(16).Bold().TextColor(emblemColor).SingleLine()
				})
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, x.Name).FontSize(15).FontWeight(600).TextColor(d.Text).SingleLine().Tooltip(x.Name)
						if x.Default {
							ui.Text(c, a.t("distro.default")).FontSize(10.5).FontWeight(500).
								Padding(1, 6).Radius(4).Background(d.AccentSoft).TextColor(d.Accent).SingleLine().Shrink(0)
						}
					})
					sub := fmt.Sprintf("WSL %d", x.Version)
					if p := strings.TrimSpace(x.Path); p != "" {
						sub = p
					}
					ui.Text(c, sub).Font(monoFont).FontSize(11.5).TextColor(d.Text3).SingleLine().Tooltip(sub)
				})
			}).OnClick(func() {
				a.Select(x.Name)
				a.invalidate()
			})

			// 右上角：紧凑 WSL 版本微标 + 呼吸感状态胶囊。
			ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, fmt.Sprintf("V%d", x.Version)).Font(monoFont).FontSize(10.5).FontWeight(500).
					Padding(2, 6).Radius(4).Background(d.Inset).Border(1, d.Line1).TextColor(d.Text3).SingleLine()

				stDot, stFg, stBg := d.Text4, d.Text3, d.Inset
				switch x.State {
				case wsl.Running:
					stDot, stFg, stBg = d.Success, d.Success, d.SuccessSoft
				case wsl.Transition:
					stDot, stFg, stBg = d.Warning, d.Warning, d.WarningSoft
				}
				ui.Row(c).Padding(2, 7).Gap(5).Radius(pillRadius).Background(stBg).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(stDot).Shrink(0)
					ui.Text(c, a.stateLabel(string(x.State))).FontSize(11).FontWeight(500).TextColor(stFg).SingleLine()
				})
			})
		})

		// 2. 磁盘 / 内存 / 负载 三栏内陷仪表井（带极细 3px 弹簧微型进度条）。
		diskFull := disk.Value
		if diskFull == "" {
			diskFull = "—"
		}
		diskVal := compactCardMetric(diskFull)
		memFull := mem.Value
		if memFull == "" {
			memFull = "—"
		}
		memVal := compactCardMetric(memFull)
		loadTip := load.Value
		if loadTip == "" {
			loadTip = "—"
		}
		valCol := d.Text
		if x.State != wsl.Running {
			valCol = d.Text4
		}
		ui.Row(c).FillWidth().Padding(11, 6).Radius(10).Background(d.Canvas).Border(1, d.Line1).
			AlignItems(ui.Stretch).Tooltip(a.t("resource.explanation")).Children(func() {
			cardMetricCell(c, "disk-"+identity(x), a.t("resource.disk"), diskVal, diskFull, valCol, disk.Ratio, x.State == wsl.Running && disk.HasBar, false)
			cardMetricCell(c, "mem-"+identity(x), a.t("resource.memory"), memVal, memFull, valCol, mem.Ratio, x.State == wsl.Running && mem.HasBar, true)
			cardMetricCell(c, "load-"+identity(x), a.t("resource.load"), loadVal, loadTip, valCol, 0, false, true)
		})

		// 3. 底部操作坞：32px 精致中性按钮（启动/停止 + 暖琥珀终端 + 极简详情/更多 + 悬停显红注销）。
		ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
			if x.State == wsl.Running {
				cardPrimaryAction(c, "stop-"+identity(x), a.t("distro.stop"), "stop", false).
					OnClick(func() { a.AskLifecycle("stop", x) })
			} else {
				cardPrimaryAction(c, "start-"+identity(x), a.t("distro.start"), "play", true).
					OnClick(func() { a.runLifecycle("start", x) })
			}

			// 终端快捷按钮（Tern 暖琥珀点睛图标）。
			cardIconBtn(c, "term-"+identity(x), a.t("distro.terminal")+" "+x.Name, "terminal", "accent").
				OnClick(func() { a.Launch("terminal", x, "") })

			// 详情/Fastfetch 按钮（中性克制图标，点击打开毛玻璃详情窗）。
			cardIconBtn(c, "detail-"+identity(x), a.t("distro.details")+" "+x.Name, "info", "neutral").
				OnClick(func() {
					a.Select(x.Name)
					a.DetailTab = 0
					a.DetailOpen = true
					a.invalidate()
				})

			// 更多菜单按钮（资源管理器、IDE、重启、设为默认、导出、克隆）。
			moreBtn := cardIconBtn(c, "more-"+identity(x), a.t("distro.more")+" "+x.Name, "more", "neutral")
			moreBtn.PopoverMenuButton(func(m *ui.Menu) {
				a.populateDistroMenu(m, x)
			})

			// 注销按钮（静默中性，仅悬停时呈现柔和语义红）。
			cardIconBtn(c, "del-"+identity(x), a.t("distro.unregister")+" "+x.Name, "trash", "danger").
				OnClick(func() { a.AskLifecycle("unregister", x) })
		})
	})
}

func cardPrimaryAction(c *ui.Context, key, label, icon string, isStart bool) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c.Key(key)).Label(label).Grow(1).Height(32).Padding(0, 10).Gap(6).
		Radius(7).FontSize(bodySize).Justify(ui.Center)
	bg, bd, fg, iconFg := d.Inset, d.Line2, d.Text2, d.Text3
	if isStart {
		fg, iconFg = d.Text, d.Success
	}
	if e.Hovered() {
		if isStart {
			bg, bd, fg, iconFg = d.SuccessSoft, mix(d.SuccessSoft, d.Success, 0.40), d.Success, d.Success
		} else {
			bg, bd, fg, iconFg = d.HoverSurface, d.Line3, d.Text, d.Text
		}
	}
	if e.Pressed() {
		bg = d.PressedSurface
	}
	instant := e.Hovered() || e.Pressed()
	e.Background(hoverColor(e, "cpa-bg", bg, instant)).
		Border(1, hoverColor(e, "cpa-bd", bd, instant)).
		TextColor(hoverColor(e, "cpa-fg", fg, instant))
	applyPressScale(e)
	e.Children(func() {
		ui.Icon(c, icons[icon]).FontSize(iconSm).TextColor(iconFg)
		ui.Text(c, label).FontWeight(500).SingleLine()
	})
	return e
}

// compactCardMetric 将如 "3.0 / 16.0 GiB" 精简为卡片三栏零截断的 "3.0 GiB"，完整数值保留在 Tooltip 与 Fastfetch 详情中。
func compactCardMetric(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "—" {
		return "—"
	}
	if left, right, ok := strings.Cut(s, " / "); ok {
		left = strings.TrimSpace(left)
		rightFields := strings.Fields(strings.TrimSpace(right))
		if len(rightFields) >= 2 && !strings.ContainsAny(left, "GMKTiB% ") {
			return left + " " + rightFields[len(rightFields)-1]
		}
		if len(s) > 11 && left != "" {
			return left
		}
	}
	return s
}

func cardMetricCell(c *ui.Context, key, label, value, tooltip string, valColor ui.Color, ratio float32, showBar, leftBorder bool) {
	d := design(c)
	col := ui.Column(c).Grow(1).MinWidth(0).Padding(0, 8).Gap(4).AlignItems(ui.Center)
	if leftBorder {
		col.BorderWidth(0, 0, 0, 1).BorderColor(d.Line1)
	}
	col.Children(func() {
		ui.Text(c, label).FontSize(11.5).TextColor(d.Text4).SingleLine()
		ui.Text(c, value).Font(monoFont).FontSize(13.5).FontWeight(600).
			FontFeatures("tnum").TextColor(valColor).SingleLine().Tooltip(tooltip)
		if showBar {
			barCol := d.Accent
			if ratio > 0.85 {
				barCol = d.Danger
			} else if ratio > 0.70 {
				barCol = d.Warning
			}
			ui.Box(c).Width(48).Margin(2, 0, 0, 0).Children(func() {
				ternMeter(c, key, ratio, barCol)
			})
		} else {
			ui.Box(c).Height(5)
		}
	})
}

func cardIconBtn(c *ui.Context, key, label, icon, variant string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c.Key(key)).Label(label).Tooltip(label).Size(32, 32).Center().Radius(7).Shrink(0)
	bg, bd, fg := d.Inset, d.Line1, d.Text3
	switch variant {
	case "accent":
		fg, bd = d.Accent, d.Line2
		if e.Hovered() {
			bg, bd, fg = d.AccentSoft, mix(d.AccentSoft, d.Accent, 0.45), d.Accent
		}
		if e.Pressed() {
			bg, bd = mix(d.AccentSoft, d.Accent, 0.20), d.Accent
		}
	case "danger":
		if e.Hovered() {
			bg, bd, fg = d.DangerSoft, mix(d.DangerSoft, d.Danger, 0.45), d.Danger
		}
		if e.Pressed() {
			bg, bd, fg = mix(d.DangerSoft, d.Danger, 0.18), d.Danger, d.Danger
		}
	default:
		fg = d.Text2
		if e.Hovered() {
			bg, bd, fg = d.HoverSurface, d.Line2, d.Text
		}
		if e.Pressed() {
			bg, bd, fg = d.PressedSurface, d.Line3, d.Text
		}
	}
	instant := e.Hovered() || e.Pressed()
	e.Background(hoverColor(e, "cib-bg", bg, instant)).
		Border(1, hoverColor(e, "cib-bd", bd, instant)).
		TextColor(hoverColor(e, "cib-fg", fg, instant))
	applyPressScale(e)
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconSm) })
	return e
}

func (a *App) populateDistroMenu(m *ui.Menu, x wsl.Distro) {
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
	if m.Item(a.t("distro.unregister")).Danger().Chosen() {
		a.AskLifecycle("unregister", x)
	}
}

// viewDetailModal 以 Tern 毛玻璃居中模态窗展示单发行版详情（Fastfetch 展示 / wsl.conf 配置 / 管理），
// 不破坏外层多列发行版总览卡片网格。
func (a *App) viewDetailModal(c *ui.Context, x wsl.Distro) {
	open := a.DetailOpen
	ui.DialogBase(c.Key("distro-detail-modal"), &open, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(d.ModalBackdrop).Transition(backdropTransition())
		modalH := min(float32(620), max(float32(440), height-56))
		p.Width(820).MaxWidthPercent(94).Height(modalH).MaxHeightPercent(88).
			Radius(dialogRadius).Clip().
			Material(glass.Blur{Radius: 24}).Background(modalGlassBg(d)).
			Border(1, d.Line2).Shadow(0, 20, 52, -8, ui.RGBA(0, 0, 0, 0.50)).
			Transition(modalTransition())
		if d.Dark {
			p.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.06))
		}

		ui.Column(c).Fill().Background(modalGlassBg(d)).Children(func() {
			// 顶部发行版身份 + 快捷动作 + 关闭按钮。
			ui.Row(c).Height(52).Shrink(0).FillWidth().Padding(0, 18).Gap(10).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
				dot := d.Text4
				if x.State == wsl.Running {
					dot = d.Success
				} else if x.State == wsl.Transition {
					dot = d.Warning
				}
				ui.Box(c).Size(10, 10).Radius(5).Background(dot).Shrink(0)
				ui.Text(c, x.Name).FontSize(16).Bold().SingleLine().Tooltip(x.Name)
				if x.Default {
					badge(c, a.t("distro.default"), d.Accent, d.AccentSoft)
				}
				statusPill(c, x.State, a.stateLabel(string(x.State)))
				ui.Spacer(c)
				actionButton(c, a.t("distro.terminal"), "terminal", ghost).TextColor(d.Accent).OnClick(func() { a.Launch("terminal", x, "") })
				iconButton(c, a.t("distro.explorer"), "folder").OnClick(func() { a.Launch("explorer", x, "") })
				iconButton(c, a.t("distro.ide"), "code").OnClick(func() { a.Launch("ide", x, "") })
				iconButton(c.Key("detail-close"), a.t("common.close"), "close").OnClick(func() {
					a.DetailOpen = false
					a.invalidate()
				})
			})

			// 底线 Tab 栏：概览（Fastfetch）/ 配置（wsl.conf）/ 管理。
			ui.Row(c.Key("detail-tabs")).Height(38).Shrink(0).FillWidth().Padding(0, 18).Gap(20).AlignItems(ui.Stretch).
				BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
				for i, label := range []string{a.t("detail.overview"), a.t("detail.configuration"), a.t("detail.management")} {
					selected := a.DetailTab == i
					btn := ui.ButtonBase(c.Key(i)).Label(label).FillHeight().Padding(0, 2).
						Column().Justify(ui.SpaceBetween).AlignItems(ui.Center).AccessSelected(selected)
					fg := d.Text3
					if selected {
						fg = d.Text
					} else if btn.Hovered() {
						fg = d.Text2
					}
					btn.TextColor(hoverColor(btn, "dtab-fg", fg, selected || btn.Hovered()))
					btn.Children(func() {
						ui.Box(c).Height(2)
						txt := ui.Text(c, label).FontSize(bodySize).SingleLine()
						if selected {
							txt.FontWeight(600)
						} else {
							txt.FontWeight(500)
						}
						barCol := ui.Transparent
						if selected {
							barCol = d.Accent
						}
						ui.Box(c).FillWidth().Height(2).Radius(1).Background(barCol)
					}).OnClick(func() {
						a.DetailTab = i
						a.invalidate()
					})
				}
			})

			ui.Scroll(c.Key("detail-body")).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Padding(18, 22, 22, 22).Gap(16).Children(func() {
					switch a.DetailTab {
					case 0:
						a.viewDetailOverview(c, x, true)
					case 1:
						a.viewDistroConfig(c, x)
					case 2:
						a.viewManagement(c, x)
					}
				})
			})

			if a.DetailTab == 1 {
				ui.Row(c).Padding(10, 20).Background(modalSidebarBg(d)).BorderWidth(1, 0, 0, 0).BorderColor(d.Line1).Justify(ui.End).Children(func() {
					actionButton(c, a.t("settings.saveConf"), "check", primary).
						Disabled(!a.ConfLoaded || a.ConfBusy || a.ConfIdentity != identity(x) || a.ConfErr != "").OnClick(func() { a.WriteConf() })
				})
			}
		})
	})
	if !open {
		a.DetailOpen = false
	}
}

func (a *App) viewDetailOverview(c *ui.Context, x wsl.Distro, wide bool) {
	d := design(c)
	// 详情弹窗首屏展示真 Fastfetch 终端画布。
	a.viewFastfetchShowcase(c, x, wide)

	var matched []actions.Action
	if a.Actions != nil {
		for _, act := range a.Actions.List() {
			if actions.Match(act, x) {
				matched = append(matched, act)
			}
		}
	}
	if len(matched) > 0 {
		ui.Box(c).Height(1).FillWidth().Background(d.Line1)
		ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("page.actions")).FontSize(metaSize).TextColor(d.Text3)
			for _, act := range matched {
				actionButton(c, act.Name, "play", secondary).OnClick(func() {
					a.RunAction(act, x)
					a.invalidate()
				})
			}
		})
	}
	notice(c, a.DetailErr, true)
}

func (a *App) viewDistroConfig(c *ui.Context, x wsl.Distro) {
	d := design(c)
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.t("detail.configHint")).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
		actionButton(c, a.t("settings.readConf"), "refresh", secondary).Disabled(a.ConfBusy).OnClick(func() { a.ReadConf() })
	})
	a.viewStructuredDistro(c)
	ui.Row(c).Children(func() {
		actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.ConfAdvanced = !a.ConfAdvanced })
	})
	if a.ConfAdvanced {
		editor(c, "wslconf-"+identity(x), a.t("settings.distroConfig"), &a.ConfText, 200)
	}
	notice(c, a.ConfErr, true)
	notice(c, a.ConfMsg, false)
}

func (a *App) emptyState(c *ui.Context, search bool) {
	d := design(c)
	ui.Column(c).Grow(1).Center().Gap(10).Padding(28).Children(func() {
		title, body := a.t("empty.title"), a.t("empty.body")
		if search {
			title, body = a.t("empty.search"), a.t("empty.searchBody")
		}
		ui.Box(c).Size(44, 44).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
			ui.Icon(c, icons["distros"]).FontSize(22).TextColor(d.Text3)
		})
		ui.Text(c, title).FontSize(sectionSize).FontWeight(600)
		ui.Text(c, body).FontSize(bodySize).TextColor(d.Text3)
		ui.Box(c).Height(2)
		if search {
			actionButton(c, a.t("filter.clear"), "refresh", secondary).OnClick(func() { a.Query = ""; a.FilterIdx = 0; a.VersionFilter = 0 })
		} else {
			actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
		}
	})
}
