package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

func (a *App) ensureSettingsBaseline() {
	if !a.SettingsBaselineReady {
		a.SettingsBaseline = a.Settings
		a.SettingsBaselinePoll = a.SettingsPoll
		a.SettingsBaselineReady = true
	}
}

func (a *App) settingsDirty() bool {
	a.ensureSettingsBaseline()
	return a.Settings.CloseToTray != a.SettingsBaseline.CloseToTray ||
		a.Settings.TerminalCommand != a.SettingsBaseline.TerminalCommand ||
		a.Settings.IDEPath != a.SettingsBaseline.IDEPath ||
		a.Lang != a.SettingsBaseline.Language ||
		a.SettingsPoll != a.SettingsBaselinePoll
}

func (a *App) viewSettings(c *ui.Context) {
	d := design(c)
	a.ensureSettingsBaseline()
	width, _ := c.Size()
	pad := pagePadFor(width)
	sideW := sidebarWidthFor(width)
	pathInputWidth := float32(320)
	if avail := width - sideW - 360; avail < pathInputWidth {
		pathInputWidth = max(190, avail)
	}

	ui.Column(c).Grow(1).FillHeight().MinHeight(0).Background(d.Canvas).Children(func() {
		ui.Scroll(c.Key("settings-scroll")).Grow(1).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(880).Padding(12, pad, pad, pad).Gap(20).Children(func() {
				pageHeader(c, a.t("page.settings"), a.t("desc.settings"), func() {
					tabs(c, "settings-tabs", &a.SettingsTab, a.t("settings.general"), a.t("settings.global"))
				})
				notice(c, a.Toast, false)

				if a.SettingsTab == 1 {
					panel(c).Children(func() {
						sectionHeading(c, a.t("settings.wslTitle"), a.t("settings.wslHint"), "")
						ui.Row(c).FillWidth().Padding(10, 14).Gap(10).Radius(rowRadius).Background(d.SubtleFill).AlignItems(ui.Center).Children(func() {
							ui.Text(c, a.WSLConfigPath).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Muted).SingleLine().Tooltip(a.WSLConfigPath)
							a.pathPicker(c, "global-config", &a.WSLConfigPath, "open-config")
						})
						separator(c)
						a.viewStructuredGlobal(c)
						ui.Row(c).Children(func() {
							actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.GlobalAdvanced = !a.GlobalAdvanced })
						})
						if a.GlobalAdvanced {
							editor(c, "wslconfig", a.t("settings.wslconfig"), &a.WSLConfigText, 220)
						}
						notice(c, a.WSLConfigErr, true)
						notice(c, a.WSLConfigMsg, false)
					})
					return
				}

				// 系统设置分组 1：外观与经典主题。
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					settingGroupLabel(c, a.t("settings.appearance"))
					settingGroup(c).Children(func() {
						settingRow(c, a.t("settings.mode"), a.t("settings.modeHint"), func() {
							ui.Row(c.Key("appearance-mode")).Height(controlHeight).Gap(2).Padding(3).Radius(controlRadius).
								Background(d.TrackBg).Border(1, d.BorderSubtle).Shrink(0).Children(func() {
								modeIcons := [3]string{"system", "sun", "moon"}
								for i, name := range []string{"system", "light", "dark"} {
									selected := a.ThemeIdx == i
									e := ui.ButtonBase(c.Key(name)).Label(a.t("theme."+name)).Height(controlHeight-6).Padding(0, 11).Gap(6).
										Radius(6).FontSize(metaSize).TextColor(d.Muted).AccessSelected(selected)
									if selected {
										pillBg := d.Surface
										if d.Dark {
											pillBg = d.Inset
										}
										e.Background(pillBg).TextColor(d.Text)
										if !d.Dark {
											e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08))
										}
									} else if e.Hovered() {
										e.Background(d.HoverSurface).TextColor(d.Text)
									}
									e.Children(func() {
										ui.Icon(c, icons[modeIcons[i]]).FontSize(iconXs)
										txt := ui.Text(c, a.t("theme."+name)).SingleLine()
										if selected {
											txt.FontWeight(600)
										}
									}).OnClick(func() {
										a.SetTheme(i)
										a.SettingsBaseline.Theme = a.Settings.Theme
										a.invalidate()
									})
								}
							})
						})

						insetSeparator(c)

						// 6 套经典主题：真实 52px 迷你桌面预览 + 精致强调描边选中。
						ui.Column(c).FillWidth().Padding(16, 20).Gap(12).Children(func() {
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Baseline).Children(func() {
								ui.Text(c, a.t("theme.classic")).FontSize(bodySize).FontWeight(600)
								ui.Text(c, a.t("theme.classicHint")).FontSize(metaSize).TextColor(d.Muted).SingleLine()
							})
							ui.Grid(c).Key("classic-themes").Columns(3).Gap(12).Children(func() {
								for _, id := range theme.Classic {
									t, ok := theme.Lookup(id)
									if !ok {
										continue
									}
									thumb := tokensFor(t, t.Appearance == "dark")
									selected := a.Settings.Theme == t.ID
									card := ui.ButtonBase(c.Key(t.ID)).Label(t.Name).Column().AlignItems(ui.Stretch).Justify(ui.Start).
										Gap(8).Padding(9).Radius(rowRadius).AccessSelected(selected)
									if selected {
										card.Border(1.5, d.Accent).Background(d.RowSelected)
									} else if card.Hovered() {
										card.Border(1, d.Border).Background(d.HoverSurface)
									} else {
										card.Border(1, d.BorderSubtle).Background(d.SubtleFill)
									}
									card.Children(func() {
										// 52px 迷你桌面窗口预览：侧栏 + 左侧强调条 + 双卡片 + 状态圆点。
										ui.Row(c).FillWidth().Height(52).Radius(chipRadius).Clip().Background(thumb.Canvas).Border(1, thumb.BorderSubtle).Children(func() {
											ui.Column(c).Width(28).FillHeight().Padding(6, 5).Gap(4).Background(thumb.Sidebar).
												BorderWidth(0, 1, 0, 0).BorderColor(thumb.BorderSubtle).Children(func() {
												ui.Box(c).Size(6, 6).Radius(2).Background(thumb.Accent)
												ui.Row(c).FillWidth().Gap(2).AlignItems(ui.Center).Children(func() {
													ui.Box(c).Size(2, 6).Radius(1).Background(thumb.Accent)
													ui.Box(c).Grow(1).Height(4).Radius(2).Background(thumb.NavSelected)
												})
												ui.Box(c).FillWidth().Height(3).Radius(2).Background(thumb.Border)
												ui.Box(c).Width(14).Height(3).Radius(2).Background(thumb.BorderSubtle)
											})
											ui.Column(c).Grow(1).FillHeight().Padding(6, 7).Gap(5).Background(thumb.Canvas).Children(func() {
												ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
													ui.Box(c).Width(28).Height(4).Radius(2).Background(thumb.Text)
													ui.Spacer(c)
													ui.Box(c).Width(16).Height(7).Radius(3).Background(thumb.Accent)
												})
												ui.Row(c).FillWidth().Padding(4, 5).Gap(5).Radius(4).Background(thumb.Surface).AlignItems(ui.Center).Children(func() {
													ui.Box(c).Size(5, 5).Radius(3).Background(thumb.Success)
													ui.Box(c).Width(36).Height(3).Radius(2).Background(thumb.Text)
												})
												ui.Row(c).FillWidth().Padding(4, 5).Gap(5).Radius(4).Background(thumb.Surface).AlignItems(ui.Center).Children(func() {
													ui.Box(c).Size(5, 5).Radius(3).Background(thumb.Muted)
													ui.Box(c).Width(24).Height(3).Radius(2).Background(thumb.Muted)
												})
											})
										})
										ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
											txt := ui.Text(c, t.Name).Grow(1).MinWidth(0).FontSize(metaSize).SingleLine()
											if selected {
												txt.FontWeight(600)
												ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(d.Accent).Shrink(0)
											}
										})
									}).OnClick(func() {
										a.SetThemeID(t.ID)
										a.SettingsBaseline.Theme = a.Settings.Theme
										a.invalidate()
									})
								}
							})
						})

						insetSeparator(c)

						settingRow(c, a.t("common.language"), a.t("settings.languageHint"), func() {
							tabsChanged(c, "language", &a.LangIdx, func(i int) { a.SetLanguage(i); a.invalidate() }, "中文", "English")
						})
					})
				})

				// 系统设置分组 2：运行偏好。
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					settingGroupLabel(c, a.t("settings.behavior"))
					settingGroup(c).Children(func() {
						settingRow(c, a.t("settings.closeToTray"), a.t("settings.trayHint"), func() {
							ui.Switch(c, &a.Settings.CloseToTray).Label(a.t("settings.closeToTray"))
						})
						insetSeparator(c)
						settingRow(c, a.t("settings.poll"), a.t("settings.pollHint"), func() {
							compactInput(c, "poll", a.t("settings.poll"), &a.SettingsPoll, 92)
							ui.Text(c, a.t("settings.secondsUnit")).FontSize(metaSize).TextColor(d.Muted)
						})
					})
				})

				// 系统设置分组 3：外部工具。
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					settingGroupLabel(c, a.t("settings.launchers"))
					settingGroup(c).Children(func() {
						settingRow(c, a.t("settings.terminalLabel"), a.t("settings.terminalHint"), func() {
							compactInput(c, "terminal", a.t("settings.terminalLabel"), &a.Settings.TerminalCommand, pathInputWidth)
						})
						insetSeparator(c)
						settingRow(c, a.t("settings.ideLabel"), a.t("settings.ideHint"), func() {
							compactInput(c, "ide", a.t("settings.ideLabel"), &a.Settings.IDEPath, pathInputWidth)
						})
					})
				})
			})
		})

		// 吸底保存 / Dirty Bar：始终在视口底部可见，不会随表单滚出视口。
		dirty := a.settingsDirty()
		ui.Row(c.Key("settings-sticky-bar")).Shrink(0).FillWidth().Padding(12, pad).Gap(10).AlignItems(ui.Center).
			Background(d.Surface).BorderWidth(1, 0, 0, 0).BorderColor(d.BorderSubtle).Children(func() {
			if a.SettingsTab == 1 {
				statusText := a.WSLConfigPath
				statusColor := d.Muted
				if a.WSLConfigErr != "" {
					statusText, statusColor = a.WSLConfigErr, d.Danger
				} else if a.WSLConfigMsg != "" {
					statusText, statusColor = a.WSLConfigMsg, d.Success
				}
				ui.Text(c, statusText).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(statusColor).SingleLine().Tooltip(statusText)
				actionButton(c, a.t("settings.loadWsl"), "refresh", secondary).OnClick(func() { a.LoadWSLConfig(); a.invalidate() })
				actionButton(c, a.t("settings.saveWsl"), "check", primary).Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
				return
			}
			ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				switch {
				case a.SettingsErr != "":
					ui.Icon(c, icons["alert"]).FontSize(iconSm).TextColor(d.Danger).Shrink(0)
					ui.Text(c, a.SettingsErr).FontSize(metaSize).TextColor(d.Danger).SingleLine().Grow(1).MinWidth(0)
				case dirty:
					ui.Box(c).Size(7, 7).Radius(4).Background(d.Warning).Shrink(0)
					ui.Text(c, a.t("settings.unsaved")).FontSize(metaSize).FontWeight(500).TextColor(d.Text).SingleLine()
				case a.SettingsMsg != "":
					ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(d.Success).Shrink(0)
					ui.Text(c, a.SettingsMsg).FontSize(metaSize).TextColor(d.Success).SingleLine()
				default:
					ui.Text(c, a.t("settings.savedStatus")).FontSize(metaSize).TextColor(d.Muted).SingleLine()
				}
			})
			if dirty {
				actionButton(c, a.t("settings.reset"), "", ghost).OnClick(func() {
					a.Settings.CloseToTray = a.SettingsBaseline.CloseToTray
					a.Settings.TerminalCommand = a.SettingsBaseline.TerminalCommand
					a.Settings.IDEPath = a.SettingsBaseline.IDEPath
					a.SettingsPoll = a.SettingsBaselinePoll
					if a.SettingsBaseline.Language == "en" {
						a.SetLanguage(1)
					} else {
						a.SetLanguage(0)
					}
					a.SettingsErr = ""
					a.invalidate()
				})
			}
			actionButton(c, a.t("settings.save"), "check", primary).OnClick(func() {
				a.SaveSettings()
				if a.SettingsErr == "" {
					a.SettingsBaseline = a.Settings
					a.SettingsBaselinePoll = a.SettingsPoll
				}
				a.invalidate()
			})
		})
	})
}
