package app

import "github.com/egoist/mygo/ui"

func (a *App) viewSettings(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(880).FillWidth().Gap(20).Children(func() {
		tabs(c, "settings-tabs", &a.SettingsTab, a.t("settings.general"), a.t("settings.global"))
		if a.SettingsTab == 1 {
			panel(c).Children(func() {
				sectionHeading(c, a.t("settings.wslTitle"), a.t("settings.wslHint"), "code")
				editor(c, "wslconfig", a.t("settings.wslconfig"), &a.WSLConfigText, 300)
				notice(c, a.WSLConfigErr, true)
				notice(c, a.WSLConfigMsg, false)
				ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
					actionButton(c, a.t("settings.loadWsl"), "refresh", secondary).OnClick(func() { a.LoadWSLConfig(); a.invalidate() })
					actionButton(c, a.t("settings.saveWsl"), "check", primary).OnClick(func() { a.SaveWSLConfig(); a.invalidate() })
				})
			})
			return
		}
		panel(c).Children(func() {
			sectionHeading(c, a.t("settings.appearance"), a.t("settings.appearanceHint"), "sun")
			ui.Grid(c).Columns(3).Gap(12).Children(func() {
				for i, name := range []string{"system", "light", "dark"} {
					e := ui.ButtonBase(c.Key(name)).Column().Gap(10).Padding(12).Radius(10).Border(1, d.Border).Label(a.t("theme." + name))
					if a.ThemeIdx == i {
						e.Border(2, d.Accent).Background(d.AccentSoft)
					} else if e.Hovered() {
						e.Background(d.Hover)
					}
					e.Children(func() {
						theme := lightDesign
						if name == "dark" || (name == "system" && c.Theme().Dark) {
							theme = darkDesign
						}
						ui.Row(c).FillWidth().Height(48).Radius(5).Clip().Background(theme.Canvas).Border(1, theme.Border).Children(func() {
							ui.Column(c).Width(28).FillHeight().Padding(6).Gap(5).Background(theme.Sidebar).Children(func() {
								for range 3 {
									ui.Box(c).Height(3).Radius(2).Background(theme.Border)
								}
							})
							ui.Column(c).Grow(1).Padding(7).Gap(5).Children(func() {
								ui.Box(c).Width(24).Height(3).Radius(2).Background(theme.Accent)
								ui.Box(c).Height(20).Radius(3).Background(theme.Surface).Border(1, theme.Border)
							})
						})
						ui.Row(c).Gap(7).Children(func() {
							ui.Icon(c, icons[map[string]string{"light": "sun", "dark": "moon", "system": "system"}[name]]).FontSize(17)
							ui.Text(c, a.t("theme."+name)).Grow(1)
							if a.ThemeIdx == i {
								ui.Icon(c, icons["check"]).FontSize(17).TextColor(d.Accent)
							}
						})
					}).OnClick(func() { a.SetTheme(i); a.invalidate() })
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
