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
	sideW := sidebarWidthFor(width)
	pathInputWidth := float32(320)
	if avail := width - sideW - 340; avail < pathInputWidth {
		pathInputWidth = max(200, avail)
	}

	ui.Column(c).Grow(1).FillHeight().MinHeight(0).Background(d.Canvas).Children(func() {
		underlineTabs(c, "settings-tabs", &a.SettingsTab, a.t("settings.general"), a.t("settings.global"))
		ui.Scroll(c.Key("settings-scroll")).Grow(1).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(880).Padding(pagePadding).Gap(18).Children(func() {
				notice(c, a.Toast, false)
				if a.SettingsTab == 1 {
					panel(c).Children(func() {
						sectionHeading(c, a.t("settings.wslTitle"), a.t("settings.wslHint"), "")
						ui.Row(c).FillWidth().Gap(8).Children(func() {
							ui.Text(c, a.WSLConfigPath).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Muted).SingleLine().Tooltip(a.WSLConfigPath)
							a.pathPicker(c, "global-config", &a.WSLConfigPath, "open-config")
						})
						separator(c)
						a.viewStructuredGlobal(c)
						actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.GlobalAdvanced = !a.GlobalAdvanced })
						if a.GlobalAdvanced {
							editor(c, "wslconfig", a.t("settings.wslconfig"), &a.WSLConfigText, 220)
						}
						notice(c, a.WSLConfigErr, true)
						notice(c, a.WSLConfigMsg, false)
					})
					return
				}

				// 外观与 6 套经典主题：右上角紧凑模式分段条 + 左对齐 1px Accent 选中 + 真实 46px 迷你窗口预览。
				panel(c).Gap(14).Children(func() {
					ui.Row(c).FillWidth().Gap(12).Wrap().Children(func() {
						sectionHeading(c, a.t("settings.appearance"), a.t("settings.appearanceHint"), "")
						ui.Row(c.Key("appearance-mode")).Height(controlHeight).Gap(2).Padding(2).Radius(controlRadius).
							Background(d.Canvas).Border(1, d.BorderSubtle).Shrink(0).Children(func() {
							modeIcons := [3]string{"system", "sun", "moon"}
							for i, name := range []string{"system", "light", "dark"} {
								selected := a.ThemeIdx == i
								e := ui.ButtonBase(c.Key(name)).Label(a.t("theme."+name)).Height(controlHeight-4).Padding(0, 9).Gap(5).
									Radius(4).FontSize(metaSize).TextColor(d.Muted).AccessSelected(selected)
								if selected {
									e.Background(d.Inset).TextColor(d.Text)
								} else if e.Hovered() {
									e.Background(d.HoverSurface).TextColor(d.Text)
								}
								e.Children(func() {
									ui.Icon(c, icons[modeIcons[i]]).FontSize(iconXs)
									ui.Text(c, a.t("theme."+name)).SingleLine()
								}).OnClick(func() {
									a.SetTheme(i)
									a.SettingsBaseline.Theme = a.Settings.Theme
									a.invalidate()
								})
							}
						})
					})

					ui.Grid(c).Key("classic-themes").Columns(3).Gap(10).Children(func() {
						for _, id := range theme.Classic {
							t, ok := theme.Lookup(id)
							if !ok {
								continue
							}
							thumb := tokensFor(t, t.Appearance == "dark")
							selected := a.Settings.Theme == t.ID
							card := ui.ButtonBase(c.Key(t.ID)).Label(t.Name).Column().AlignItems(ui.Stretch).Justify(ui.Start).
								Gap(8).Padding(8).Radius(cardRadius).AccessSelected(selected)
							if selected {
								card.Border(1, d.Accent).Background(d.AccentSoft)
							} else if card.Hovered() {
								card.Border(1, d.BorderStrong).Background(d.HoverSurface)
							} else {
								card.Border(1, d.BorderSubtle).Background(d.Canvas)
							}
							card.Children(func() {
								// 真实 46px 迷你窗口预览：侧栏 + 画布 + 卡片 + accent 按钮/状态点。
								ui.Row(c).FillWidth().Height(46).Radius(chipRadius).Clip().Background(thumb.Canvas).Border(1, thumb.BorderSubtle).Children(func() {
									ui.Column(c).Width(26).FillHeight().Padding(5, 4).Gap(3).Background(thumb.Sidebar).
										BorderWidth(0, 1, 0, 0).BorderColor(thumb.BorderSubtle).Children(func() {
										ui.Box(c).Size(5, 5).Radius(3).Background(thumb.Accent)
										ui.Box(c).FillWidth().Height(3).Radius(2).Background(thumb.AccentSoft)
										ui.Box(c).FillWidth().Height(3).Radius(2).Background(thumb.Border)
										ui.Box(c).Width(12).Height(3).Radius(2).Background(thumb.BorderSubtle)
									})
									ui.Column(c).Grow(1).FillHeight().Padding(5, 6).Gap(4).Background(thumb.Canvas).Children(func() {
										ui.Row(c).FillWidth().Gap(4).Children(func() {
											ui.Box(c).Width(26).Height(3).Radius(2).Background(thumb.Text)
											ui.Spacer(c)
											ui.Box(c).Width(16).Height(7).Radius(2).Background(thumb.Accent)
										})
										ui.Column(c).Grow(1).FillWidth().Padding(4, 5).Gap(4).Radius(3).
											Background(thumb.Surface).Border(1, thumb.BorderSubtle).Children(func() {
											ui.Row(c).FillWidth().Gap(4).Children(func() {
												ui.Box(c).Size(4, 4).Radius(2).Background(thumb.Success)
												ui.Box(c).Width(36).Height(3).Radius(2).Background(thumb.Text)
											})
											ui.Row(c).FillWidth().Gap(4).Children(func() {
												ui.Box(c).Size(4, 4).Radius(2).Background(thumb.Muted)
												ui.Box(c).Width(24).Height(3).Radius(2).Background(thumb.Muted)
											})
										})
									})
								})
								ui.Row(c).FillWidth().Gap(6).Children(func() {
									ui.Text(c, t.Name).Grow(1).MinWidth(0).FontSize(metaSize).Bold().SingleLine()
									if selected {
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

				// Linear 风格 settingRow 分组：左侧标题+说明紧邻，右侧定宽控件。
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, a.t("settings.behavior")).FontSize(metaSize).Bold().TextColor(d.Muted)
					settingGroup(c).Children(func() {
						settingRow(c, a.t("common.language"), a.t("settings.languageHint"), func() {
							tabsChanged(c, "language", &a.LangIdx, func(i int) { a.SetLanguage(i); a.invalidate() }, "中文", "English")
						})
						separator(c)
						settingRow(c, a.t("settings.closeToTray"), a.t("settings.trayHint"), func() {
							ui.Switch(c, &a.Settings.CloseToTray).Label(a.t("settings.closeToTray"))
						})
						separator(c)
						settingRow(c, a.t("settings.poll"), a.t("settings.pollHint"), func() {
							compactInput(c, "poll", a.t("settings.poll"), &a.SettingsPoll, 88)
							ui.Text(c, a.t("settings.secondsUnit")).FontSize(metaSize).TextColor(d.Muted)
						})
					})
				})

				ui.Column(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, a.t("settings.launchers")).FontSize(metaSize).Bold().TextColor(d.Muted)
					settingGroup(c).Children(func() {
						settingRow(c, a.t("settings.terminalLabel"), a.t("settings.terminalHint"), func() {
							compactInput(c, "terminal", a.t("settings.terminalLabel"), &a.Settings.TerminalCommand, pathInputWidth)
						})
						separator(c)
						settingRow(c, a.t("settings.ideLabel"), a.t("settings.ideHint"), func() {
							compactInput(c, "ide", a.t("settings.ideLabel"), &a.Settings.IDEPath, pathInputWidth)
						})
					})
				})
			})
		})

		// 吸底保存 / Dirty Bar：始终在视口底部可见，不会随表单滚出视口。
		dirty := a.settingsDirty()
		ui.Row(c.Key("settings-sticky-bar")).Shrink(0).FillWidth().Padding(10, 20).Gap(10).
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
				actionButton(c, a.t("settings.loadWsl"), "refresh", secondary).Height(largeControl).OnClick(func() { a.LoadWSLConfig(); a.invalidate() })
				actionButton(c, a.t("settings.saveWsl"), "check", primary).Height(largeControl).Disabled(a.WSLConfig == nil || a.WSLConfigErr != "").OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
				return
			}
			ui.Row(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				switch {
				case a.SettingsErr != "":
					ui.Icon(c, icons["alert"]).FontSize(iconSm).TextColor(d.Danger).Shrink(0)
					ui.Text(c, a.SettingsErr).FontSize(metaSize).TextColor(d.Danger).SingleLine().Grow(1).MinWidth(0)
				case dirty:
					ui.Box(c).Size(6, 6).Radius(3).Background(d.Warning).Shrink(0)
					ui.Text(c, a.t("settings.unsaved")).FontSize(metaSize).TextColor(d.Text).SingleLine()
				case a.SettingsMsg != "":
					ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(d.Success).Shrink(0)
					ui.Text(c, a.SettingsMsg).FontSize(metaSize).TextColor(d.Success).SingleLine()
				default:
					ui.Text(c, a.t("settings.savedStatus")).FontSize(metaSize).TextColor(d.Muted).SingleLine()
				}
			})
			if dirty {
				actionButton(c, a.t("settings.reset"), "", ghost).Height(largeControl).OnClick(func() {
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
			actionButton(c, a.t("settings.save"), "check", primary).Height(largeControl).OnClick(func() {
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
