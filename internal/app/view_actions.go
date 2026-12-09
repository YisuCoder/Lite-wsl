package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/actions"
	"strings"
)

func (a *App) viewActions(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(920).FillWidth().Gap(20).Children(func() {
		notice(c, a.ActionMsg, false)
		if !a.ActionEditorOpen {
			notice(c, a.ActionErr, true)
		}
		panel(c).Children(func() {
			ui.Row(c).Gap(18).Children(func() {
				sectionHeading(c, a.t("actions.library"), a.t("actions.libraryHint"), "actions")
				ui.Spacer(c)
				actionButton(c, a.t("actions.add"), "plus", primary).OnClick(func() {
					a.EditingActionID = ""
					a.ActionDraft = actions.Action{Scope: "all"}
					a.ActionDistrosText = ""
					a.ActionEditorOpen = true
				})
			})
			selected, hasSelected := a.SelectedDistro()
			if hasSelected {
				ui.Text(c, a.t("backup.target")+" · "+selected.Name).TextColor(d.Accent)
			} else {
				ui.Text(c, a.t("actions.noTarget")).TextColor(d.Muted)
			}
			separator(c)
			list := a.Actions.List()
			if len(list) == 0 {
				ui.Column(c).Padding(28, 12).Center().Gap(12).Children(func() {
					ui.Icon(c, icons["code"]).FontSize(32).TextColor(d.Muted)
					ui.Text(c, a.t("actions.empty")).TextColor(d.Muted)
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
				ui.Row(c.Key(act.ID)).Gap(12).Children(func() {
					ui.Column(c).Grow(1).Gap(7).Children(func() {
						ui.Text(c, act.Name).FontSize(copySize).Bold()
						ui.Text(c, act.Command).Font("Consolas, Noto Sans Mono CJK SC, monospace").TextColor(d.Muted)
						ui.Text(c, act.Scope).FontSize(captionSize).TextColor(d.Muted)
					})
					actionButton(c, a.t("actions.run")+" "+act.Name, "play", secondary).Disabled(!hasSelected).OnClick(func() { a.RunAction(act, selected); a.invalidate() })
					iconButton(c, a.t("actions.edit")+" "+act.Name, "settings").OnClick(func() {
						a.EditingActionID = act.ID
						a.ActionDraft = act
						a.ActionDistrosText = strings.Join(act.Distros, ",")
						a.ActionEditorOpen = true
					})
					iconButton(c, a.t("actions.delete")+" "+act.Name, "trash").OnClick(func() { a.DeleteAction(act.ID); a.invalidate() })
				})
			}
		})
		panel(c).Children(func() {
			sectionHeading(c, a.t("actions.transfer"), a.t("actions.transferHint"), "backup")
			field(c, "actions-path", a.t("actions.path"), a.t("actions.pathHint"), &a.ActionsPath)
			ui.Row(c).Gap(8).Children(func() {
				a.pathPicker(c, "actions-json-input", &a.ActionsPath, "open-json")
				a.pathPicker(c, "actions-json-output", &a.ActionsPath, "save-json")
			})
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
		backdrop.Background(ui.RGBA(5, 8, 18, 0.6))
		p.Width(660).MaxWidthPercent(92).MaxHeight(height-56).Padding(24).Gap(18).Radius(18).Background(d.Surface).Border(1, d.Border)
		ui.Row(c).Children(func() {
			ui.Text(c, a.t("actions.new")).FontSize(20).Bold()
			ui.Spacer(c)
			iconButton(c, a.t("common.close"), "close").OnClick(func() { a.ActionEditorOpen = false })
		})
		ui.Scroll(c).MaxHeight(height - 220).Children(func() {
			ui.Column(c).Gap(18).Children(func() {
				ui.Grid(c).Columns(2).Gap(18).Children(func() {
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
