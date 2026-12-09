package app

import (
	"context"
	"fmt"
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
	info := a.DetailInfo
	separator(c)
	size := "—"
	if info.VHDKnown {
		size = fmt.Sprintf("%.2f GiB", float64(info.VHDBytes)/(1<<30))
	}
	detailValue(c, a.t("detail.vhd"), size)
	if info.VHDPath != "" {
		detailValue(c, a.t("detail.vhdPath"), info.VHDPath)
	}
	if info.WSLVersion != "" {
		detailValue(c, a.t("detail.systemVersion"), info.WSLVersion)
	}
	if b, ok := a.Backend.(AdvancedBackend); ok {
		actionButton(c, a.t("detail.readOS"), "refresh", secondary).Disabled(d.State != wsl.Running || a.DetailBusy).OnClick(func() {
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
	if info.LinuxOS != "" {
		detailValue(c, "/etc/os-release", info.LinuxOS)
	}
	notice(c, a.DetailErr, true)
}
func (a *App) viewManagement(c *ui.Context, d wsl.Distro) {
	if a.DetailBusy {
		ui.Text(c, a.t("status.loading"))
		return
	}
	caps := a.DetailCaps
	ui.Text(c, a.t("manage.description")).FontSize(13).TextColor(design(c).Muted)
	type option struct {
		op, label string
		enabled   bool
	}
	options := []option{{"move", a.t("manage.move"), caps.Move}, {"resize", a.t("manage.resize"), caps.Resize}, {"version", a.t("manage.version"), caps.Convert}, {"user", a.t("manage.user"), caps.DefaultUser}}
	available := false
	for i, o := range options {
		if o.enabled {
			available = true
			actionButton(c, o.label, "settings", secondary).FillWidth().OnClick(func() { a.ManageOp = i; a.ManageValue = "" })
		}
	}
	if !available {
		notice(c, a.t("manage.unsupported"), false)
		notice(c, a.DetailErr, true)
		return
	}
	op := options[a.ManageOp]
	if !op.enabled {
		return
	}
	separator(c)
	field(c, "manage-value", op.label, a.t("manage.valueHint"), &a.ManageValue)
	if op.op == "move" {
		a.pathPicker(c, "manage-directory", &a.ManageValue, "new-directory")
	}
	actionButton(c, a.t("common.confirm"), "check", secondary).Disabled(a.ManageValue == "").OnClick(func() { a.Confirm = &Confirm{Kind: "manage", Distro: d, Input: op.op, Text: a.ManageValue} })
	notice(c, a.DetailErr, true)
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
