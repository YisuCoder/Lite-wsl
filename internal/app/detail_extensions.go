package app

import (
	"context"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func (a *App) LoadDetails() {
	d, ok := a.SelectedDistro()
	if !ok {
		return
	}
	a.DetailInfo = wsl.DetailInfo{ID: d.ID, Path: d.Path}
	a.DetailCaps = wsl.Capabilities{}
	a.DetailErr = ""
	b, ok := a.Backend.(AdvancedBackend)
	if !ok {
		return
	}
	a.DetailBusy = true
	type result struct {
		info wsl.DetailInfo
		caps wsl.Capabilities
	}
	async(a, func(ctx context.Context) (result, error) {
		caps, e := b.Capabilities(ctx)
		if e != nil {
			return result{}, e
		}
		info, e := b.Details(ctx, d)
		// 仅在发行版确实运行中时自动采集 Fastfetch 实时信息，绝不隐式启动已停止发行版。
		if e == nil && d.State == wsl.Running {
			if fb, ok := a.Backend.(FastfetchBackend); ok {
				if ff, fe := fb.FetchFastfetch(ctx, d); fe == nil {
					info.Fetch = ff
					if ff.OS != "" {
						info.LinuxOS = ff.OS
					}
				}
			}
		}
		return result{info, caps}, e
	}, func(v result, e error) {
		x, ok := a.SelectedDistro()
		if !ok || identity(x) != identity(d) {
			return
		}
		a.DetailBusy = false
		a.DetailInfo = v.info
		a.DetailCaps = v.caps
		if e != nil {
			a.DetailErr = e.Error()
		}
	})
}

func (a *App) viewSystemInfo(c *ui.Context, d wsl.Distro) {
	if b, ok := a.Backend.(AdvancedBackend); ok {
		actionButton(c, a.t("detail.readOS"), "refresh", secondary).FillWidth().Disabled(d.State != wsl.Running || a.DetailBusy).OnClick(func() {
			async(a, func(ctx context.Context) (string, error) { return b.SystemInfo(ctx, d) }, func(s string, e error) {
				x, ok := a.SelectedDistro()
				if !ok || identity(x) != identity(d) {
					return
				}
				if e != nil {
					a.DetailErr = e.Error()
				} else {
					a.DetailInfo.LinuxOS = s
				}
			})
		})
	}
	notice(c, a.DetailErr, true)
}

func (a *App) viewManagement(c *ui.Context, d wsl.Distro) {
	tok := design(c)
	if a.DetailBusy {
		ui.Text(c, a.t("status.loading")).FontSize(metaSize).TextColor(tok.Muted)
		return
	}
	caps := a.DetailCaps
	ui.Text(c, a.t("manage.description")).FontSize(metaSize).TextColor(tok.Muted).LineHeight(1.4)
	type option struct {
		op, label string
		enabled   bool
	}
	options := []option{
		{"move", a.t("manage.move"), caps.Move},
		{"resize", a.t("manage.resize"), caps.Resize},
		{"version", a.t("manage.version"), caps.Convert},
		{"user", a.t("manage.user"), caps.DefaultUser},
	}
	var enabledIndices []int
	for i, o := range options {
		if o.enabled {
			enabledIndices = append(enabledIndices, i)
		}
	}
	if len(enabledIndices) == 0 {
		notice(c, a.t("manage.unsupported"), false)
		notice(c, a.DetailErr, true)
	} else {
		cols := 2
		if len(enabledIndices) == 1 {
			cols = 1
		}
		ui.Grid(c).Columns(cols).Gap(8).Children(func() {
			for _, i := range enabledIndices {
				o := options[i]
				selected := a.ManageOp == i
				bg, border := tok.SubtleFill, tok.BorderSubtle
				if selected {
					bg, border = tok.RowSelected, tok.RowSelectedBorder
				}
				btn := ui.ButtonBase(c.Key("manage-op-"+o.op)).Label(o.label).FillWidth().Height(34).Padding(0, 10).Gap(6).
					Radius(rowRadius).TextColor(tok.Text).Justify(ui.Start).AccessSelected(selected)
				bgColor, bdColor := bg, border
				if !selected && btn.Hovered() {
					bgColor, bdColor = tok.HoverSurface, tok.Line2
				}
				btn.Background(hoverColor(btn, "mo-bg", bgColor, selected || btn.Hovered())).
					Border(1, hoverColor(btn, "mo-bd", bdColor, selected || btn.Hovered()))
				applyPressScale(c, btn)
				btn.Children(func() {
					txt := ui.Text(c, o.label).Grow(1).MinWidth(0).FontSize(metaSize).SingleLine()
					if selected {
						txt.FontWeight(600)
						ui.Icon(c, icons["check"]).FontSize(iconSm).TextColor(tok.Accent).Shrink(0)
					}
				}).OnClick(func() { a.ManageOp = i; a.ManageValue = "" })
			}
		})
		op := options[a.ManageOp]
		if op.enabled {
			ui.Column(c).FillWidth().Padding(16).Gap(12).Radius(rowRadius).Background(tok.SubtleFill).Children(func() {
				field(c, "manage-value", op.label, a.t("manage.valueHint"), &a.ManageValue)
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					if op.op == "move" {
						a.pathPicker(c, "manage-directory", &a.ManageValue, "new-directory")
					}
					actionButton(c, a.t("common.confirm"), "check", primary).Disabled(a.ManageValue == "").OnClick(func() {
						a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: op.op, Text: a.ManageValue}
					})
				})
			})
		}
		notice(c, a.DetailErr, true)
	}

	// 危险操作收敛于管理层底部，避免在概览页与常用动作混排。
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Text(c, a.t("detail.dangerZone")).FontSize(captionSize).FontWeight(600).TextColor(tok.Danger)
		ui.Column(c).FillWidth().Padding(16).Gap(12).Radius(rowRadius).Background(tok.DangerSoft).Children(func() {
			ui.Text(c, a.t("detail.dangerHint")).FontSize(metaSize).TextColor(tok.Text).LineHeight(1.4)
			ui.Row(c).Justify(ui.End).Children(func() {
				actionButton(c, a.t("distro.unregister"), "trash", dangerSolid).OnClick(func() {
					a.AskLifecycle("unregister", d)
				})
			})
		})
	})
}

func (a *App) runManagement(d wsl.Distro, op, value string) {
	b, ok := a.Backend.(AdvancedBackend)
	if !ok {
		a.DetailErr = a.t("manage.unsupported")
		return
	}
	_, e := a.Tasks.Submit(a.taskContext(), "manage:"+d.Name, "manage", a.t("detail.management")+" "+d.Name, func(ctx context.Context, stage func(string)) error { stage(op); return b.Manage(ctx, d, op, value) })
	if e != nil {
		a.DetailErr = e.Error()
	}
}
