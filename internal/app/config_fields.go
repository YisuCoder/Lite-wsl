package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

func (a *App) configField(c *ui.Context, key, label, hint, section, name string, text *string, errText *string) {
	doc, e := config.Parse([]byte(*text))
	if e != nil {
		*errText = e.Error()
		return
	}
	value, _ := doc.Get(section, name)
	input := field(c, key, label, hint, &value)
	if input.Changed() && value != "" {
		updated, e := config.UpdateField(*text, section, name, value)
		if e != nil {
			*errText = e.Error()
		} else {
			*text = updated
			*errText = ""
		}
	}
}
func (a *App) viewStructuredDistro(c *ui.Context) {
	if !a.ConfLoaded {
		notice(c, a.t("conf.readFirst"), false)
		return
	}
	ui.Text(c, a.t("conf.structuredHint")).FontSize(metaSize).TextColor(design(c).Muted)
	x, ok := a.SelectedDistro()
	if ok && x.Version == 2 {
		a.configBool(c, "systemd", a.t("conf.systemdHint"), "boot", "systemd")
	}
	a.configField(c, "default-user", a.t("manage.user"), a.t("conf.userHint"), "user", "default", &a.ConfText, &a.ConfErr)
	a.configBool(c, a.t("conf.interop"), "", "interop", "enabled")
}
func (a *App) viewStructuredGlobal(c *ui.Context) {
	ui.Grid(c).Columns(2).Gap(16).Children(func() {
		a.configField(c, "memory", a.t("conf.memory"), "8GB", "wsl2", "memory", &a.WSLConfigText, &a.WSLConfigErr)
		a.configField(c, "processors", a.t("conf.cpu"), "1–1024", "wsl2", "processors", &a.WSLConfigText, &a.WSLConfigErr)
		a.configField(c, "swap", a.t("conf.swap"), "0 / 4GB", "wsl2", "swap", &a.WSLConfigText, &a.WSLConfigErr)
		a.configField(c, "networking", a.t("conf.network"), "nat / mirrored / virtioproxy / consomme / none", "wsl2", "networkingMode", &a.WSLConfigText, &a.WSLConfigErr)
	})
	notice(c, a.t("conf.networkHint"), false)
}

func (a *App) configBool(c *ui.Context, label, hint, section, key string) {
	doc, e := config.Parse([]byte(a.ConfText))
	if e != nil {
		return
	}
	value, _ := doc.Get(section, key)
	enabled := value == "true"
	if ui.Checkbox(c, &enabled, label).Changed() {
		next := "false"
		if enabled {
			next = "true"
		}
		text, e := config.UpdateField(a.ConfText, section, key, next)
		if e != nil {
			a.ConfErr = e.Error()
		} else {
			a.ConfText = text
		}
	}
	if hint != "" {
		ui.Text(c, hint).FontSize(captionSize).TextColor(design(c).Muted)
	}
}
