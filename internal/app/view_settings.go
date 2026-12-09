package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

func (a *App) viewSettings(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(880).FillWidth().Gap(20).Children(func() {
		tabs(c, "settings-tabs", &a.SettingsTab, a.t("settings.general"), a.t("settings.global"))
		if a.SettingsTab == 1 {
			panel(c).Children(func() {
				sectionHeading(c, a.t("settings.wslTitle"), a.t("settings.wslHint"), "code")
				ui.Text(c, a.WSLConfigPath).FontSize(12).TextColor(d.Muted)
				a.pathPicker(c, "global-config", &a.WSLConfigPath, "open-config")
				a.viewStructuredGlobal(c)
				actionButton(c, a.t("conf.advanced"), "code", ghost).OnClick(func() { a.GlobalAdvanced = !a.GlobalAdvanced })
				if a.GlobalAdvanced {
					editor(c, "wslconfig", a.t("settings.wslconfig"), &a.WSLConfigText, 240)
				}
				notice(c, a.WSLConfigErr, true)
				notice(c, a.WSLConfigMsg, false)
				ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
					actionButton(c, a.t("settings.loadWsl"), "refresh", secondary).OnClick(func() { a.LoadWSLConfig(); a.invalidate() })
					actionButton(c, a.t("settings.saveWsl"), "check", primary).Disabled(a.WSLConfig == nil).OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
				})
			})
			return
		}
		panel(c).Children(func() {
			sectionHeading(c, a.t("settings.appearance"), a.t("settings.appearanceHint"), "sun")
			ui.Grid(c).Columns(3).Gap(10).Children(func() {
				for i, name := range []string{"system", "light", "dark"} {
					e := ui.ButtonBase(c.Key(name)).Label(a.t("theme."+name)).Column().Gap(7).Padding(9, 10).Radius(controlRadius).Border(1, d.Border)
					if a.ThemeIdx == i {
						e.Border(2, d.Accent).Background(d.AccentSoft).AccessSelected(true)
					} else if e.Hovered() {
						e.Background(d.Hover)
					}
					e.Children(func() {
						systemDark := a.systemDark(c)
						t := theme.Resolve("light", false)
						if name == "dark" || (name == "system" && systemDark) {
							t = theme.Resolve("dark", true)
						}
						thumb := tokensFor(t, t.Appearance == "dark")
						ui.Row(c).FillWidth().Height(34).Radius(chipRadius).Clip().Background(thumb.Canvas).Border(1, thumb.Border).Children(func() {
							ui.Column(c).Width(24).FillHeight().Padding(5).Gap(4).Background(thumb.Sidebar).Children(func() {
								for range 3 {
									ui.Box(c).Height(2.5).Radius(2).Background(thumb.Border)
								}
							})
							ui.Column(c).Grow(1).Padding(6).Gap(4).Children(func() {
								ui.Box(c).Width(20).Height(2.5).Radius(2).Background(thumb.Accent)
								ui.Box(c).Height(14).Radius(2).Background(thumb.AccentSoft)
							})
						})
						ui.Row(c).Gap(6).Children(func() {
							ui.Icon(c, icons[map[string]string{"light": "sun", "dark": "moon", "system": "system"}[name]]).FontSize(15).TextColor(d.Muted)
							ui.Text(c, a.t("theme."+name)).Grow(1).FontSize(bodySize)
							if a.ThemeIdx == i {
								ui.Icon(c, icons["check"]).FontSize(15).TextColor(d.Accent)
							}
						})
					}).OnClick(func() { a.SetTheme(i); a.invalidate() })
				}
			})
			separator(c)
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, a.t("theme.classic")).FontSize(metaSize).Bold()
				ui.Text(c, a.t("theme.classicHint")).Grow(1).FontSize(captionSize).TextColor(d.Muted)
			})
			ui.Grid(c).Key("classic-themes").Columns(3).Gap(10).Children(func() {
				for _, id := range theme.Classic {
					t, ok := theme.Lookup(id)
					if !ok {
						continue
					}
					thumb := tokensFor(t, t.Appearance == "dark")
					selected := a.Settings.Theme == t.ID
					card := ui.ButtonBase(c.Key(t.ID)).Label(t.Name).Column().Gap(7).Padding(9, 10).Radius(controlRadius).Border(1, d.Border).AccessSelected(selected)
					if selected {
						card.Border(2, d.Accent).Background(d.AccentSoft)
					} else if card.Hovered() {
						card.Background(d.Hover)
					}
					card.Children(func() {
						ui.Row(c).Gap(4).Children(func() {
							for _, c2 := range []ui.Color{thumb.Canvas, thumb.Surface, thumb.Accent, thumb.Text} {
								ui.Box(c).Width(14).Height(14).Radius(3).Background(c2).Border(1, thumb.Border)
							}
						})
						ui.Row(c).Gap(6).Children(func() {
							ui.Text(c, t.Name).Grow(1).FontSize(bodySize).SingleLine()
							badge(c, a.t("theme."+t.Appearance), d.Muted, d.Inset)
							if selected {
								ui.Icon(c, icons["check"]).FontSize(14).TextColor(d.Accent)
							}
						})
					}).OnClick(func() { a.SetThemeID(t.ID); a.invalidate() })
				}
			})
			separator(c)
			ui.Row(c).Children(func() {
				ui.Text(c, a.t("common.language")).Grow(1)
				tabsChanged(c, "language", &a.LangIdx, func(i int) { a.SetLanguage(i); a.invalidate() }, "中文", "English")
			})
		})
		panel(c).Children(func() {
			sectionHeading(c, a.t("settings.behavior"), a.t("settings.behaviorHint"), "settings")
			ui.Checkbox(c, &a.Settings.CloseToTray, a.t("settings.closeToTray"))
			ui.Text(c, a.t("settings.trayHint")).FontSize(captionSize).TextColor(d.Muted)
			field(c, "poll", a.t("settings.poll"), a.t("settings.pollHint"), &a.SettingsPoll)
		})
		panel(c).Children(func() {
			sectionHeading(c, a.t("settings.launchers"), a.t("settings.launchersHint"), "terminal")
			ui.Grid(c).Columns(2).Gap(20).Children(func() {
				field(c, "terminal", a.t("settings.terminalLabel"), a.t("settings.terminalHint"), &a.Settings.TerminalCommand)
				field(c, "ide", a.t("settings.ideLabel"), a.t("settings.ideHint"), &a.Settings.IDEPath)
			})
		})
		notice(c, a.SettingsErr, true)
		notice(c, a.SettingsMsg, false)
		ui.Row(c).Justify(ui.End).Children(func() {
			actionButton(c, a.t("settings.save"), "check", primary).OnClick(func() { a.SaveSettings(); a.invalidate() })
		})
	})
}
