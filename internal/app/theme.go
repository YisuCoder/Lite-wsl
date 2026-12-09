package app

import "github.com/egoist/mygo/ui"

// ApplyTheme 通过注入的函数应用主题，避免测试环境触碰桌面 API。
func (a *App) ApplyTheme() {
	if a.ThemeApply == nil {
		return
	}
	a.ThemeApply(a.Settings.Theme)
}

func (a *App) SetTheme(idx int) {
	a.ThemeIdx = idx
	switch idx {
	case 1:
		a.Settings.Theme = "light"
	case 2:
		a.Settings.Theme = "dark"
	default:
		a.Settings.Theme = "system"
	}
	a.ApplyTheme()
}

func (a *App) configureDesign(c *ui.Context) {
	dark := c.Theme().Dark
	switch a.Settings.Theme {
	case "light":
		dark = false
	case "dark":
		dark = true
	}
	d := lightDesign
	theme := ui.LightTheme()
	if dark {
		d = darkDesign
		theme = ui.DarkTheme()
	}
	theme.Background, theme.Surface = d.Canvas, d.Surface
	theme.SurfaceHover, theme.SurfacePressed = d.Hover, d.Pressed
	theme.Text, theme.TextMuted, theme.Border = d.Text, d.Muted, d.Border
	theme.Accent, theme.AccentHover = d.Accent, d.AccentHover
	theme.AccentPressed, theme.AccentText = d.AccentHover, ui.Hex("#FFFFFF")
	theme.Success, theme.Danger, theme.Focus = d.Success, d.Danger, d.Accent
	theme.Selection = d.AccentSoft
	theme.FontSize, theme.Radius, theme.Spacing = bodySize, controlRadius, 4
	theme.Font = "Segoe UI, Microsoft YaHei UI, Noto Sans CJK SC, sans-serif"
	c.SetTheme(theme)
}
