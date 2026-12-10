package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

// themeOption 是设置页的一个主题条目：内置模式或经典主题。
type themeOption struct{ ID, Name string }

// themeOptions 固定顺序：跟随系统、浅色、深色，然后是 6 套经典主题。
func themeOptions() []themeOption {
	opts := []themeOption{{"system", "跟随系统"}, {"light", "浅色"}, {"dark", "深色"}}
	for _, id := range theme.Classic {
		if t, ok := theme.Lookup(id); ok {
			opts = append(opts, themeOption{ID: t.ID, Name: t.Name})
		}
	}
	return opts
}

func themeIndex(id string) int {
	for i, o := range themeOptions() {
		if o.ID == id {
			return i
		}
	}
	return 0
}

// systemDark 返回系统外观；真实应用注入 mygo 的读数，测试沿用 tester 的 Dark。
func (a *App) systemDark(c *ui.Context) bool {
	if a.SystemDark != nil {
		return a.SystemDark()
	}
	return c.Theme().Dark
}

// currentTheme 解析当前主题；system 跟随系统，经典主题固定外观。
func (a *App) currentTheme(c *ui.Context) theme.Theme {
	return theme.Resolve(a.Settings.Theme, a.systemDark(c))
}

// ApplyTheme 通过注入的函数应用主题，避免测试环境触碰桌面 API。
func (a *App) ApplyTheme() {
	if a.ThemeApply == nil {
		return
	}
	a.ThemeApply(theme.Normalize(a.Settings.Theme))
}

// SetTheme 选择设置页第 idx 个条目，立即生效并持久化。
func (a *App) SetTheme(idx int) {
	opts := themeOptions()
	if idx < 0 || idx >= len(opts) {
		idx = 0
	}
	a.ThemeIdx = idx
	a.Settings.Theme = opts[idx].ID
	a.ApplyTheme()
	a.persistTheme()
}

// SetThemeID 按 ID 选择主题；未知 ID 回退默认主题。
func (a *App) SetThemeID(id string) {
	id = theme.Normalize(id)
	a.Settings.Theme = id
	a.ThemeIdx = themeIndex(id)
	a.ApplyTheme()
	a.persistTheme()
}

// persistTheme 在切换后立即写入设置；失败时保留内存选择并提示。
func (a *App) persistTheme() {
	if a.Store == nil {
		return
	}
	v := a.Settings
	v.Theme = theme.Normalize(v.Theme)
	if e := a.Store.Save(v); e != nil {
		a.SettingsErr = e.Error()
		return
	}
	a.SettingsErr = ""
}

func (a *App) configureDesign(c *ui.Context) {
	t := a.currentTheme(c)
	d := tokensFor(t, t.Appearance == "dark")
	designStore.Store(c, d)
	base := ui.LightTheme()
	if d.Dark {
		base = ui.DarkTheme()
	}
	base.Dark = d.Dark
	base.Background, base.Surface = d.Canvas, d.Surface
	base.SurfaceHover, base.SurfacePressed = d.HoverSurface, d.PressedSurface
	base.Text, base.TextMuted, base.Border = d.Text, d.Muted, d.Border
	base.Accent, base.AccentHover = d.Accent, d.AccentHover
	base.AccentPressed, base.AccentText = d.AccentPressed, d.OnAccent
	base.Success, base.Danger, base.Warning, base.Focus = d.Success, d.Danger, d.Warning, d.Accent
	base.Selection = d.Selection
	base.FontSize, base.Radius, base.Spacing = bodySize, controlRadius, 4
	base.Font = "Segoe UI Variable Text, Segoe UI, Microsoft YaHei UI, Noto Sans CJK SC, sans-serif"
	c.SetTheme(base)
}
