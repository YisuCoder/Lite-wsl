package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
)

func (a *App) viewActions(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(900).FillWidth().Gap(20).Children(func() {
		pageHeader(c, a.t("page.actions"), a.t("desc.actions"), func() {
			actionButton(c, a.t("actions.add"), "plus", primary).OnClick(func() {
				a.EditingActionID = ""
				a.ActionDraft = actions.Action{Scope: "all"}
				a.ActionDistrosText = ""
				a.ActionEditorOpen = true
			})
		})
		notice(c, a.ActionMsg, false)
		if !a.ActionEditorOpen {
			notice(c, a.ActionErr, true)
		}
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Padding(0, 4).Children(func() {
				ui.Text(c, a.t("actions.library")).FontSize(metaSize).FontWeight(600).TextColor(d.Muted)
				ui.Spacer(c)
				selected, hasSelected := a.SelectedDistro()
				if hasSelected {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, a.t("backup.target")).FontSize(captionSize).TextColor(d.Muted)
						badge(c, selected.Name, d.Accent, d.AccentSoft)
					})
				} else {
					ui.Text(c, a.t("actions.noTarget")).FontSize(captionSize).TextColor(d.Muted)
				}
			})
			selected, hasSelected := a.SelectedDistro()
			settingGroup(c).Children(func() {
				list := a.Actions.List()
				if len(list) == 0 {
					ui.Column(c).Padding(36, 16).Center().Gap(10).Children(func() {
						ui.Box(c).Size(52, 52).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
							ui.Icon(c, icons["code"]).FontSize(24).TextColor(d.Muted)
						})
						ui.Text(c, a.t("actions.empty")).FontSize(bodySize).TextColor(d.Muted)
					})
					return
				}
				shown := 0
				for _, act := range list {
					if hasSelected && !actions.Match(act, selected) {
						continue
					}
					i := shown
					shown++
					if i > 0 {
						insetSeparator(c)
					}
					ui.Row(c.Key(act.ID)).Padding(16, 20).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, act.Name).FontSize(cardTitleSize).Bold().SingleLine()
								badge(c, act.Scope, d.Muted, d.SubtleFill)
							})
							ui.Text(c, act.Command).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(metaSize).TextColor(d.Muted).SingleLine()
						})
						actionButton(c, a.t("actions.run")+" "+act.Name, "play", secondary).Height(compactControlHeight).Disabled(!hasSelected).OnClick(func() { a.RunAction(act, selected); a.invalidate() })
						iconButton(c, a.t("actions.edit")+" "+act.Name, "edit").OnClick(func() {
							a.EditingActionID = act.ID
							a.ActionDraft = act
							a.ActionDistrosText = strings.Join(act.Distros, ",")
							a.ActionEditorOpen = true
						})
						dangerIconButton(c, a.t("actions.delete")+" "+act.Name, "trash").Size(compactControlHeight, compactControlHeight).OnClick(func() {
							a.Confirm = &Confirm{Kind: "actiondelete", Input: act.ID, Text: act.Name}
							a.invalidate()
						})
					})
				}
			})
			ui.Text(c, a.t("actions.libraryHint")).FontSize(captionSize).TextColor(d.Muted).Padding(2, 4)
		})

		panel(c).Children(func() {
			sectionHeading(c, a.t("actions.transfer"), a.t("actions.transferHint"), "")
			field(c, "actions-path", a.t("actions.path"), a.t("actions.pathHint"), &a.ActionsPath)
			ui.Row(c).Gap(10).Wrap().Children(func() {
				a.pathPicker(c, "actions-json-input", &a.ActionsPath, "open-json")
				a.pathPicker(c, "actions-json-output", &a.ActionsPath, "save-json")
			})
			separator(c)
			ui.Row(c).Gap(10).Justify(ui.End).Children(func() {
				actionButton(c, a.t("actions.import"), "install", secondary).OnClick(func() {
					if a.ActionsPath != "" {
						a.ImportActions(a.ActionsPath)
					}
					a.invalidate()
				})
				actionButton(c, a.t("actions.export"), "backup", secondary).OnClick(func() { a.SaveActionsExport(a.ActionsPath); a.invalidate() })
			})
		})
	})
	if a.ActionEditorOpen {
		a.viewActionEditor(c)
	}
}

func (a *App) viewActionEditor(c *ui.Context) {
	ui.DialogBase(c.Key("action-editor"), &a.ActionEditorOpen, func(backdrop, p ui.Element) {
		d := design(c)
		_, height := c.Size()
		backdrop.Background(ui.RGBA(5, 8, 18, 0.56))
		p.Width(620).MaxWidthPercent(92).MaxHeight(height-56).Padding(24).Gap(16).Radius(dialogRadius).Background(d.Panel).
			Border(1, d.BorderSubtle).Shadow(0, 20, 56, 0, ui.RGBA(0, 0, 0, 0.32))
		if d.Dark {
			p.InsetShadow(0, 0, 1, 0, ui.RGBA(255, 255, 255, 0.08))
		}
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("actions.new")).FontSize(18).Bold()
			ui.Spacer(c)
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.ActionEditorOpen = false })
		})
		ui.Scroll(c).MaxHeight(height - 220).Children(func() {
			ui.Column(c).Gap(14).Children(func() {
				ui.Grid(c).Columns(2).Gap(14).Children(func() {
					field(c, "act-id", a.t("actions.id"), "", &a.ActionDraft.ID)
					field(c, "act-name", a.t("actions.name"), "", &a.ActionDraft.Name)
				})
				field(c, "act-command", a.t("actions.command"), "", &a.ActionDraft.Command)
				field(c, "act-scope", a.t("actions.scope"), a.t("actions.scopeHint"), &a.ActionDraft.Scope)
				field(c, "act-distros", a.t("actions.distros"), "", &a.ActionDistrosText)
				field(c, "act-pattern", a.t("actions.pattern"), "", &a.ActionDraft.Pattern)
				separator(c)
				ui.Checkbox(c, &a.ActionDraft.RunInTerminal, a.t("actions.runInTerminal"))
				ui.Checkbox(c, &a.ActionDraft.Confirm, a.t("actions.confirm"))
				ui.Checkbox(c, &a.ActionDraft.RequiresStopped, a.t("actions.requiresStopped"))
				ui.Checkbox(c, &a.ActionDraft.RequiresSudo, a.t("actions.requiresSudo"))
				notice(c, a.ActionErr, true)
			})
		})
		separator(c)
		ui.Row(c).Justify(ui.End).Gap(10).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).OnClick(func() { a.ActionEditorOpen = false })
			actionButton(c, a.t("actions.save"), "check", primary).OnClick(func() {
				a.AddAction()
				if a.ActionErr == "" {
					a.ActionEditorOpen = false
				}
				a.invalidate()
			})
		})
	})
}
