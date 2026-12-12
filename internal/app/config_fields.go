package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/config"
)

func (a *App) configDrafts() map[string]string {
	if a.ConfigDrafts == nil {
		a.ConfigDrafts = map[string]string{}
	}
	return a.ConfigDrafts
}

func (a *App) configFocus() map[string]bool {
	if a.ConfigFocus == nil {
		a.ConfigFocus = map[string]bool{}
	}
	return a.ConfigFocus
}

// clearConfigDrafts 在重新读取配置时丢弃未提交的草稿，避免覆盖新内容。
func (a *App) clearConfigDrafts() {
	a.ConfigDrafts = map[string]string{}
	a.ConfigFocus = map[string]bool{}
}

func commitConfigField(text *string, errText *string, section, name, value string) bool {
	updated, e := config.UpdateField(*text, section, name, value)
	if e != nil {
		*errText = e.Error()
		return false
	}
	*text = updated
	*errText = ""
	return true
}

// configField 在输入期间只保存草稿，失焦后才校验并写回文档：
// 逐字符输入 “16GB” 的中间态不会被当作配置值写入。
func (a *App) configField(c *ui.Context, key, label, hint, section, name string, text *string, errText *string) {
	doc, e := config.Parse([]byte(*text))
	if e != nil {
		*errText = e.Error()
		return
	}
	stored, _ := doc.Get(section, name)
	draftKey := "field:" + key
	value, hasDraft := a.ConfigDrafts[draftKey]
	if !hasDraft {
		value = stored
	}
	input := field(c, key, label, hint, &value)
	if input.Changed() {
		a.configDrafts()[draftKey] = value
		hasDraft = true
	}
	focus := a.configFocus()
	if input.Focused() {
		focus[draftKey] = true
		return
	}
	if !focus[draftKey] {
		return
	}
	delete(focus, draftKey)
	if !hasDraft {
		return
	}
	if strings.TrimSpace(value) == "" {
		// 空白字段表示保留原配置；删除键仍走高级文本。
		delete(a.ConfigDrafts, draftKey)
		*errText = ""
		return
	}
	if !commitConfigField(text, errText, section, name, value) {
		// 保留草稿与错误，用户回到输入框修正后才能保存。
		return
	}
	delete(a.ConfigDrafts, draftKey)
}

var networkingModes = []string{"nat", "mirrored", "bridged", "virtioproxy", "consomme", "none"}

func (a *App) configNetworkMode(c *ui.Context) {
	d := design(c)
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	value, _ := doc.Get("wsl2", "networkingMode")
	if value == "" {
		value = "nat"
	}
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, a.t("conf.network")).FontSize(metaSize).FontWeight(500).TextColor(d.Text2)
		btn := ui.ButtonBase(c).Label(value).Height(controlHeight).Padding(0, 10).Gap(8).Radius(controlRadius).
			FontSize(bodySize).TextColor(d.Text)
		bg, bd := d.FieldBg, d.Line2
		if btn.Hovered() {
			bg, bd = d.HoverSurface, d.Line3
		}
		btn.Background(hoverColor(btn, "nm-bg", bg, btn.Hovered())).
			Border(1, hoverColor(btn, "nm-bd", bd, btn.Hovered()))
		applyPressScale(c, btn)
		btn.Children(func() {
			ui.Text(c, value).Grow(1).SingleLine()
			ui.Icon(c, icons["chevron-down"]).FontSize(iconXs).TextColor(d.Muted)
		}).PopoverMenuButton(func(m *ui.Menu) {
			for _, mode := range networkingModes {
				if m.Item(mode).Checked(mode == value).Chosen() {
					updated, e := config.UpdateField(a.WSLConfigText, "wsl2", "networkingMode", mode)
					if e != nil {
						a.WSLConfigErr = e.Error()
					} else {
						a.WSLConfigText = updated
						a.WSLConfigErr = ""
					}
				}
			}
		})
	})
}

func (a *App) viewStructuredDistro(c *ui.Context) {
	d := design(c)
	if !a.ConfLoaded {
		notice(c, a.t("conf.readFirst"), false)
		return
	}
	ui.Column(c).FillWidth().Padding(16).Gap(14).Radius(rowRadius).Background(d.SubtleFill).Children(func() {
		ui.Text(c, a.t("conf.structuredHint")).FontSize(metaSize).TextColor(d.Muted).LineHeight(1.35)
		x, ok := a.SelectedDistro()
		if ok && x.Version == 2 {
			a.configBool(c, "systemd", a.t("conf.systemdHint"), "boot", "systemd")
		}
		a.configField(c, "default-user", a.t("manage.user"), a.t("conf.userHint"), "user", "default", &a.ConfText, &a.ConfErr)
		a.configBool(c, a.t("conf.interop"), "", "interop", "enabled")
	})
}

func (a *App) viewStructuredGlobal(c *ui.Context) {
	ui.Grid(c).Columns(2).Gap(18).Children(func() {
		a.configField(c, "memory", a.t("conf.memory"), "8GB", "wsl2", "memory", &a.WSLConfigText, &a.WSLConfigErr)
		a.configField(c, "processors", a.t("conf.cpu"), "1–1024", "wsl2", "processors", &a.WSLConfigText, &a.WSLConfigErr)
		a.configField(c, "swap", a.t("conf.swap"), "0 / 4GB", "wsl2", "swap", &a.WSLConfigText, &a.WSLConfigErr)
		a.configNetworkMode(c)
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
	before := enabled
	settingRow(c, label, hint, func() {
		ternSwitch(c, "conf-"+section+"-"+key, label, &enabled)
	})
	if enabled != before {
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
}
