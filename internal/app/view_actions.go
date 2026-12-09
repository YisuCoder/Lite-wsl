package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
)

func (a *App) viewActions(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(920).FillWidth().Gap(16).Children(func() {
		notice(c, a.ActionMsg, false)
		if !a.ActionEditorOpen {
			notice(c, a.ActionErr, true)
		}
		panel(c).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				sectionHeading(c, a.t("actions.library"), a.t("actions.libraryHint"), "")
				actionButton(c, a.t("actions.add"), "plus", primary).OnClick(func() {
					a.EditingActionID = ""
					a.ActionDraft = actions.Action{Scope: "all"}
					a.ActionDistrosText = ""
					a.ActionEditorOpen = true
				})
			})
			selected, hasSelected := a.SelectedDistro()
			if hasSelected {
				ui.Row(c).Gap(6).Children(func() {
					ui.Text(c, a.t("backup.target")).FontSize(metaSize).TextColor(d.Muted)
					badge(c, selected.Name, d.Accent, d.AccentSoft)
				})
			} else {
				ui.Text(c, a.t("actions.noTarget")).FontSize(metaSize).TextColor(d.Muted)
			}
			separator(c)
			list := a.Actions.List()
			if len(list) == 0 {
				ui.Column(c).Padding(24, 12).Center().Gap(10).Children(func() {
					ui.Icon(c, icons["code"]).FontSize(iconEmpty).TextColor(d.Muted)
					ui.Text(c, a.t("actions.empty")).FontSize(bodySize).TextColor(d.Muted)
				})
			}
			shown := 0
			for _, act := range list {
				if hasSelected && !actions.Match(act, selected) {
					continue
				}
				i := shown
				shown++
				if i > 0 {
					separator(c)
				}
				ui.Row(c.Key(act.ID)).Padding(4, 0).Gap(10).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
						ui.Row(c).Gap(6).Children(func() {
							ui.Text(c, act.Name).FontSize(bodySize).Bold().SingleLine()
							badge(c, act.Scope, d.Muted, d.Inset)
						})
						ui.Text(c, act.Command).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(metaSize).TextColor(d.Muted).SingleLine()
					})
					actionButton(c, a.t("actions.run")+" "+act.Name, "play", secondary).Disabled(!hasSelected).OnClick(func() { a.RunAction(act, selected); a.invalidate() })
					iconButton(c, a.t("actions.edit")+" "+act.Name, "edit").OnClick(func() {
						a.EditingActionID = act.ID
						a.ActionDraft = act
						a.ActionDistrosText = strings.Join(act.Distros, ",")
						a.ActionEditorOpen = true
					})
					dangerIconButton(c, a.t("actions.delete")+" "+act.Name, "trash").OnClick(func() {
						a.Confirm = &Confirm{Kind: "actiondelete", Input: act.ID, Text: act.Name}
						a.invalidate()
					})
				})
			}
		})
		panel(c).Children(func() {
			sectionHeading(c, a.t("actions.transfer"), a.t("actions.transferHint"), "")
			field(c, "actions-path", a.t("actions.path"), a.t("actions.pathHint"), &a.ActionsPath)
			ui.Row(c).Gap(8).Children(func() {
				a.pathPicker(c, "actions-json-input", &a.ActionsPath, "open-json")
				a.pathPicker(c, "actions-json-output", &a.ActionsPath, "save-json")
			})
			separator(c)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				actionButton(c, a.t("actions.import"), "install", secondary).Height(largeControl).OnClick(func() {
					if a.ActionsPath != "" {
						a.ImportActions(a.ActionsPath)
					}
					a.invalidate()
				})
				actionButton(c, a.t("actions.export"), "backup", secondary).Height(largeControl).OnClick(func() { a.SaveActionsExport(a.ActionsPath); a.invalidate() })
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
		backdrop.Background(ui.RGBA(5, 8, 18, 0.58))
		p.Width(620).MaxWidthPercent(92).MaxHeight(height-56).Padding(22).Gap(14).Radius(dialogRadius).Background(d.Panel).Border(1, d.BorderStrong).Shadow(0, 16, 44, 0, ui.RGBA(0, 0, 0, 0.28))
		ui.Row(c).Children(func() {
			ui.Text(c, a.t("actions.new")).FontSize(titleSize).Bold()
			ui.Spacer(c)
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.ActionEditorOpen = false })
		})
		ui.Scroll(c).MaxHeight(height - 210).Children(func() {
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
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			actionButton(c, a.t("common.cancel"), "", secondary).Height(largeControl).OnClick(func() { a.ActionEditorOpen = false })
			actionButton(c, a.t("actions.save"), "check", primary).Height(largeControl).OnClick(func() {
				a.AddAction()
				if a.ActionErr == "" {
					a.ActionEditorOpen = false
				}
				a.invalidate()
			})
		})
	})
}
