package app

import (
	"fmt"
	"net/url"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/mirror"
)

func (a *App) viewMirrorInstall(c *ui.Context) {
	d := design(c)
	state := a.mirrorSnapshot()
	panel(c).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Text(c, a.MirrorConfig.Image).FontSize(sectionSize).FontWeight(600).Grow(1).MinWidth(0)
			badge(c, "SHA-256 "+a.MirrorConfig.SHA256[:8]+"…", d.Text3, d.Line1)
		})
		ui.Text(c, a.t("mirror.integrity")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
		ui.Column(c).FillWidth().Gap(10).Disabled(state.Busy).Children(func() {
			field(c, "mirror-name", a.t("backup.name"), "", &a.MirrorName)
			a.pathField(c, "mirror-dir", "mirror-directory", a.t("backup.dir"), a.t("mirror.directoryHint"), &a.MirrorDir, "new-directory")
			ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
				actionButton(c, a.t("mirror.install"), "install", primary).OnClick(func() { a.InstallFromMirrors() })
				if state.Progress.Phase == "failed" || state.Progress.Phase == "canceled" {
					actionButton(c, a.t("mirror.retry"), "refresh", secondary).OnClick(func() { a.InstallFromMirrors() })
				} else {
					actionButton(c, a.t("mirror.probe"), "load", secondary).OnClick(func() { a.ProbeMirrors() })
				}
			})
		})
		notice(c, a.MirrorErr, true)
		notice(c, a.MirrorMsg, false)
		if state.Progress.Phase != "" {
			separator(c)
			ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.t("mirror.phase."+state.Progress.Phase)).FontSize(bodySize).FontWeight(500).Grow(1)
				if state.Progress.Source != "" {
					badge(c, state.Progress.Source, d.Text2, d.Line1)
				}
				if state.Busy && state.TaskID != "" {
					actionButton(c, a.t("task.cancel"), "close", secondary).OnClick(func() {
						a.Confirm = &Confirm{Kind: "taskcancel", Input: state.TaskID}
					})
				}
			})
			if state.Progress.Phase == "downloading" {
				value := fmt.Sprintf("%.1f MiB", float64(state.Progress.Done)/(1<<20))
				if state.Progress.Total > 0 {
					value += fmt.Sprintf(" / %.1f MiB · %.0f%%", float64(state.Progress.Total)/(1<<20), 100*float64(state.Progress.Done)/float64(state.Progress.Total))
					ternMeter(c, "mirror-download-progress", float32(state.Progress.Done)/float32(state.Progress.Total), d.Accent)
				}
				ui.Text(c, value).Font(monoFont).FontSize(metaSize).TextColor(d.Text2).FontFeatures("tnum")
			}
			for _, failure := range state.Failures {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Start).Children(func() {
					ui.Icon(c, icons["alert"]).FontSize(iconXs).TextColor(d.Warning).Shrink(0)
					ui.Text(c, a.t("mirror.fallbackNotice")+" · "+failure).Grow(1).MinWidth(0).FontSize(metaSize).TextColor(d.Warning).LineHeight(1.4)
				})
			}
			notice(c, state.Error, true)
			if state.Busy {
				ui.Text(c, a.t("mirror.cancelHint")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
			} else if state.Progress.Phase == "done" {
				ui.Text(c, fmt.Sprintf("%s %.1f MiB", a.t("mirror.written"), float64(state.Progress.Total)/(1<<20))).Font(monoFont).FontSize(metaSize).TextColor(d.Text3).FontFeatures("tnum")
			}
		}
	})

	ui.Column(c).FillWidth().Gap(6).Children(func() {
		settingGroupLabel(c, a.t("mirror.results"))
		settingGroup(c).Children(func() {
			best := ""
			if ranked := mirror.Rank(state.Results); len(ranked) > 0 {
				best = ranked[0].Source.ID
			}
			for i, source := range a.MirrorConfig.Sources {
				if i > 0 {
					insetSeparator(c)
				}
				index := i
				ui.Row(c.Key(source.ID)).FillWidth().Padding(9, 14).Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).MinWidth(160).Gap(3).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Text(c, source.Name).FontSize(bodySize).FontWeight(500).SingleLine().TextColor(d.Text)
							if source.ID == best && source.Enabled {
								badge(c, a.t("mirror.recommended"), d.Accent, d.AccentSoft)
							}
						})
						label, color := a.t("mirror.notTested"), d.Text3
						if !source.Enabled {
							label, color = a.t("mirror.disabled"), d.Text4
						} else {
							for _, result := range state.Results {
								if result.Source.ID != source.ID {
									continue
								}
								if result.Error != "" {
									label, color = result.Error, d.Danger
								} else {
									label, color = fmt.Sprintf("%d ms · %.2f MiB/s", result.Latency.Milliseconds(), result.BytesPerSecond/(1<<20)), d.Text2
								}
							}
						}
						u, _ := url.Parse(source.URL)
						host := ""
						if u != nil {
							host = u.Host
						}
						ui.Text(c, host+" · "+label).FontSize(metaSize).TextColor(color).LineHeight(1.35)
					})
					enabled := source.Enabled
					ternSwitch(c, "mirror-source-"+source.ID, source.Name, &enabled, func(v bool) {
						a.MirrorConfig.Sources[index].Enabled = v
						a.MirrorConfigText = a.MirrorConfig.JSON()
					})
				})
			}
		})
		if len(state.Results) == 0 {
			ui.Text(c, a.t("mirror.probeHint")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.35)
		}
	})

	actionButton(c, a.t("mirror.configure"), "settings", ghost).AlignSelf(ui.Start).OnClick(func() {
		a.MirrorConfigOpen = !a.MirrorConfigOpen
		a.MirrorCaretTop = true
	})
	if a.MirrorConfigOpen {
		panel(c).Children(func() {
			ui.Text(c, a.t("mirror.configHint")).FontSize(metaSize).TextColor(d.Text3).LineHeight(1.4)
			ui.Column(c).FillWidth().Disabled(state.Busy).Children(func() {
				editor(c, "mirror-config-json", a.t("mirror.configure"), &a.MirrorConfigText, 260, a.MirrorCaretTop)
				a.MirrorCaretTop = false
				ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
					actionButton(c, a.t("mirror.saveConfig"), "check", primary).OnClick(func() { a.SaveMirrorConfig() })
					actionButton(c, a.t("mirror.resetConfig"), "refresh", secondary).OnClick(func() {
						config := mirror.Defaults()
						config.InstallRoot = a.MirrorConfig.InstallRoot
						a.MirrorConfigText = config.JSON()
						a.MirrorCaretTop = true
						a.MirrorMsg = a.t("mirror.resetNotice")
					})
				})
			})
			ui.Text(c, a.MirrorConfigPath).Font(monoFont).FontSize(metaSize).TextColor(d.Text3).SingleLine().Tooltip(a.MirrorConfigPath)
		})
	}
}
