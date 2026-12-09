package app

import (
	"math"
	"sync"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
	"lite-wsl/internal/wsl"
)

// designTokens 为整套原生界面提供一致的色彩、字号、间距与圆角。
// 颜色来自内置主题，BorderSubtle/BorderStrong、各层 Hover/Pressed、AccentSoft 与 Danger 状态均由 sRGB 混合计算。
type designTokens struct {
	Dark                                                     bool
	Canvas, Sidebar, Panel, Surface, Inset                   ui.Color
	Hover, HoverCanvas, HoverSidebar, HoverSurface           ui.Color
	Pressed, PressedSurface                                  ui.Color
	Text, Muted                                              ui.Color
	BorderSubtle, Border, BorderStrong                       ui.Color
	Accent, AccentSoft, AccentHover, AccentPressed, OnAccent ui.Color
	Selection                                                ui.Color
	Success, SuccessSoft, Warning, WarningSoft               ui.Color
	Danger, DangerSoft, DangerHover, DangerPressed, OnDanger ui.Color
}

const (
	// 统一排版字号（消除散落硬编码）。
	captionSize float32 = 11
	metaSize    float32 = 12
	bodySize    float32 = 13
	copySize    float32 = 14
	titleSize   float32 = 15

	// 图标字号阶梯。
	iconXs    float32 = 12
	iconSm    float32 = 14
	iconMd    float32 = 15
	iconLg    float32 = 16
	iconEmpty float32 = 28

	// 圆角与尺寸规范。
	chipRadius    float32 = 6
	controlRadius float32 = 6
	cardRadius    float32 = 8
	dialogRadius  float32 = 12
	pillRadius    float32 = 999

	titleBarHeight    float32 = 44
	navItemHeight     float32 = 30
	tableHeaderHeight float32 = 28
	rowHeight         float32 = 44
	controlHeight     float32 = 28
	largeControl      float32 = 32
	statusBarHeight   float32 = 26

	pagePadding  float32 = 20
	sidebarWidth float32 = 172
	railWidth    float32 = 56
)

// designStore 保存当前帧的令牌；键是 View 的上下文，测试可并行渲染多个窗口。
var designStore sync.Map

func design(c *ui.Context) designTokens {
	if v, ok := designStore.Load(c); ok {
		return v.(designTokens)
	}
	return tokensFor(theme.Light, false)
}

func tokensFor(t theme.Theme, dark bool) designTokens {
	if theme.Builtin(t.ID) {
		dark = t.ID == "dark" || (t.ID == "system" && dark) || t.ID == ""
	}
	page, sidebar := ui.Hex(t.Page), ui.Hex(t.Sidebar)
	rawSurface, raise := ui.Hex(t.Surface), ui.Hex(t.Raise)
	text, accent := ui.Hex(t.Text), ui.Hex(t.Accent)

	// 保证卡片与详情面板在所有主题下都略亮于 Canvas，形成 Sidebar < Canvas < Panel/Surface 清晰层级。
	surface := rawSurface
	if dark && luminance(surface) <= luminance(page)+0.002 {
		surface = mix(page, raise, 0.45)
		if luminance(surface) <= luminance(page)+0.001 {
			surface = mix(page, ui.RGB(255, 255, 255), 0.04)
		}
	}
	panelSurface := surface

	var border, borderSubtle, borderStrong ui.Color
	if t.Border == "" {
		if dark {
			borderSubtle = mix(page, text, 0.07)
			border = mix(page, text, 0.11)
			borderStrong = mix(page, text, 0.18)
		} else {
			borderSubtle = mix(page, text, 0.06)
			border = mix(page, text, 0.10)
			borderStrong = mix(page, text, 0.16)
		}
	} else {
		border = ui.Hex(t.Border)
		borderSubtle = mix(page, border, 0.55)
		borderStrong = mix(border, text, 0.16)
	}

	selection := ui.Hex(t.Selection)
	accentLift := mix(accent, ui.RGB(0, 0, 0), 0.12)
	accentDeep := mix(accent, ui.RGB(0, 0, 0), 0.20)
	if dark {
		accentLift = mix(accent, ui.RGB(255, 255, 255), 0.14)
		accentDeep = mix(accent, ui.RGB(0, 0, 0), 0.22)
	}
	selected := float32(0.12)
	if dark {
		selected = 0.18
	}

	// 小字号前景色在画布、表面与面板上都要达到 4.5:1；不足时向主文字方向混合，保留原色相。
	bg := page
	if contrast(text, surface) < contrast(text, bg) {
		bg = surface
	}
	muted := ensureContrast(ui.Hex(t.Muted), bg, dark)
	success := ensureContrast(ui.Hex(t.Success), bg, dark)
	warning := ensureContrast(ui.Hex(t.Warning), bg, dark)
	danger := ensureContrast(ui.Hex(t.Danger), bg, dark)

	dangerHover := mix(danger, ui.RGB(0, 0, 0), 0.12)
	dangerPressed := mix(danger, ui.RGB(0, 0, 0), 0.22)
	if dark {
		dangerHover = mix(danger, ui.RGB(255, 255, 255), 0.12)
		dangerPressed = mix(danger, ui.RGB(0, 0, 0), 0.18)
	}

	hoverCanvas := mix(page, text, 0.06)
	hoverSidebar := mix(sidebar, text, 0.07)
	hoverSurface := mix(surface, text, 0.07)
	pressedCanvas := mix(page, text, 0.12)
	pressedSurface := mix(surface, text, 0.13)

	return designTokens{
		Dark:           dark,
		Canvas:         page,
		Sidebar:        sidebar,
		Panel:          panelSurface,
		Surface:        surface,
		Inset:          raise,
		Hover:          hoverCanvas,
		HoverCanvas:    hoverCanvas,
		HoverSidebar:   hoverSidebar,
		HoverSurface:   hoverSurface,
		Pressed:        pressedCanvas,
		PressedSurface: pressedSurface,
		Text:           text,
		Muted:          muted,
		BorderSubtle:   borderSubtle,
		Border:         border,
		BorderStrong:   borderStrong,
		Accent:         accent,
		AccentSoft:     mix(page, accent, selected),
		AccentHover:    accentLift,
		AccentPressed:  accentDeep,
		OnAccent:       readableOn(accent),
		Selection:      selection,
		Success:        success,
		SuccessSoft:    mix(page, success, 0.14),
		Warning:        warning,
		WarningSoft:    mix(page, warning, 0.14),
		Danger:         danger,
		DangerSoft:     mix(page, danger, 0.14),
		DangerHover:    dangerHover,
		DangerPressed:  dangerPressed,
		OnDanger:       readableOn(danger),
	}
}

// mix 在 sRGB 空间按 t 混合 b 到 a。
func mix(a, b ui.Color, t float32) ui.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ch := func(x, y uint8) uint8 { return uint8(float32(x)*(1-t) + float32(y)*t + 0.5) }
	return ui.RGB(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B))
}

func linear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func luminance(c ui.Color) float64 {
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrast(a, b ui.Color) float64 {
	x, y := luminance(a), luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// ensureContrast 把前景色向主文字方向混合，直到与背景达到 4.5:1。
func ensureContrast(fg, bg ui.Color, dark bool) ui.Color {
	target := ui.RGB(0, 0, 0)
	if dark {
		target = ui.RGB(255, 255, 255)
	}
	for i := 1; i <= 12 && contrast(fg, bg) < 4.5; i++ {
		fg = mix(fg, target, 0.05)
	}
	return fg
}

// readableOn 按对比度自动选择黑或白文字，主按钮与危险按钮均保证可读性。
func readableOn(bg ui.Color) ui.Color {
	black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	if contrast(black, bg) >= contrast(white, bg) {
		return black
	}
	return white
}

type buttonKind int

const (
	secondary buttonKind = iota
	primary
	ghost
	destructive
	dangerSolid
)

// actionButton 使用原生 ButtonBase，常规高度 28px/r6；弹窗与主表单可链式 .Height(largeControl)。
func actionButton(c *ui.Context, label, icon string, kind buttonKind) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Gap(6).Height(controlHeight).Padding(0, 10).Radius(controlRadius).FontSize(bodySize)
	bg, fg, border := d.Surface, d.Text, d.Border
	switch kind {
	case primary:
		bg, fg, border = d.Accent, d.OnAccent, d.Accent
	case ghost:
		bg, fg, border = ui.Transparent, d.Muted, ui.Transparent
	case destructive:
		bg, fg, border = ui.Transparent, d.Danger, ui.Transparent
	case dangerSolid:
		bg, fg, border = d.Danger, d.OnDanger, d.Danger
	}
	if e.Hovered() {
		switch kind {
		case primary:
			bg, border = d.AccentHover, d.AccentHover
		case ghost:
			bg, fg = d.HoverSurface, d.Text
		case destructive:
			bg = d.DangerSoft
		case dangerSolid:
			bg, border = d.DangerHover, d.DangerHover
		default:
			bg, border = d.HoverSurface, d.BorderStrong
		}
	}
	if e.Pressed() {
		switch kind {
		case primary:
			bg, border = d.AccentPressed, d.AccentPressed
		case ghost:
			bg, fg = d.PressedSurface, d.Text
		case destructive:
			bg = mix(d.Canvas, d.Danger, 0.22)
		case dangerSolid:
			bg, border = d.DangerPressed, d.DangerPressed
		default:
			bg = d.PressedSurface
		}
	}
	e.Background(bg).TextColor(fg).Border(1, border).Children(func() {
		if icon != "" {
			ui.Icon(c, icons[icon]).FontSize(iconSm)
		}
		ui.Text(c, label).SingleLine()
	})
	return e
}

func iconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius).TextColor(d.Muted)
	if e.Hovered() {
		e.Background(d.HoverSurface).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.PressedSurface).TextColor(d.Text)
	}
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

func dangerIconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius).TextColor(d.Muted)
	if e.Hovered() {
		e.Background(d.DangerSoft).TextColor(d.Danger)
	}
	if e.Pressed() {
		e.Background(mix(d.Canvas, d.Danger, 0.22)).TextColor(d.Danger)
	}
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

// statusPill 在列表与详情中复用：语义色 + 6px 圆点 + 11px 文字。
func statusPill(c *ui.Context, state wsl.State, label string) {
	d := design(c)
	dot, fg, bg := d.Muted, d.Muted, mix(d.Canvas, d.Text, 0.06)
	switch state {
	case wsl.Running:
		dot, fg, bg = d.Success, d.Success, d.SuccessSoft
	case wsl.Transition:
		dot, fg, bg = d.Warning, d.Warning, d.WarningSoft
	}
	ui.Row(c).Gap(5).Padding(2, 8).Radius(pillRadius).Background(bg).Shrink(0).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
		ui.Text(c, label).FontSize(captionSize).TextColor(fg).SingleLine()
	})
}

func panel(c *ui.Context) ui.Element {
	d := design(c)
	return ui.Column(c).FillWidth().Gap(14).Padding(16).Radius(cardRadius).Background(d.Surface).Border(1, d.BorderSubtle)
}

func settingGroup(c *ui.Context) ui.Element {
	d := design(c)
	return ui.Column(c).FillWidth().Gap(0).Radius(cardRadius).Background(d.Surface).Border(1, d.BorderSubtle)
}

func settingRow(c *ui.Context, title, description string, control func()) {
	d := design(c)
	ui.Row(c).FillWidth().Padding(12, 16).Gap(16).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(bodySize).Bold()
			if description != "" {
				ui.Text(c, description).FontSize(metaSize).TextColor(d.Muted)
			}
		})
		ui.Row(c).Shrink(0).Gap(6).Children(control)
	})
}

// sectionHeading 去掉装饰图标盒，保持 Linear 风格清晰层级。
func sectionHeading(c *ui.Context, title, description, _ string) {
	d := design(c)
	ui.Column(c).Grow(1).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(copySize).Bold()
		if description != "" {
			ui.Text(c, description).FontSize(metaSize).TextColor(d.Muted)
		}
	})
}

func field(c *ui.Context, key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design(c)
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(metaSize).TextColor(d.Muted)
		input := ui.TextInput(c.Key(key), value).Label(label).Height(largeControl).Padding(6, 10).Radius(controlRadius).Background(d.Canvas).Border(1, d.Border).FontSize(bodySize)
		result = input
		if input.Focused() {
			input.Border(1, d.Accent)
		}
		if hint != "" {
			ui.Text(c, hint).FontSize(captionSize).TextColor(d.Muted)
		}
	})
	return result
}

func compactInput(c *ui.Context, key, label string, value *string, width float32) ui.Element {
	d := design(c)
	input := ui.TextInput(c.Key(key), value).Label(label).Width(width).Height(controlHeight).Padding(0, 9).Radius(controlRadius).Background(d.Canvas).Border(1, d.Border).FontSize(bodySize)
	if input.Focused() {
		input.Border(1, d.Accent)
	}
	return input
}

func editor(c *ui.Context, key, label string, value *string, height float32) {
	d := design(c)
	ed := ui.TextArea(c.Key(key), value).Label(label).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(metaSize).
		Height(height).Padding(10).Radius(controlRadius).Background(d.Canvas).Border(1, d.Border)
	if ed.Focused() {
		ed.Border(1, d.Accent)
	}
}

func separator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Background(design(c).BorderSubtle)
}

const noticeDisplayLimit = 8 << 10

// truncateNotice 只限制界面展示长度；完整输出仍保留在状态中，避免超长文本拖垮布局。
func truncateNotice(text string) string {
	if len(text) <= noticeDisplayLimit {
		return text
	}
	cut := noticeDisplayLimit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…（内容过长，仅显示前 8 KiB）"
}

func notice(c *ui.Context, text string, failure bool) {
	if text == "" {
		return
	}
	d := design(c)
	bg, fg, icon := d.AccentSoft, d.Accent, "info"
	if failure {
		bg, fg, icon = d.DangerSoft, d.Danger, "alert"
	}
	ui.Row(c).Gap(8).Padding(8, 12).Radius(controlRadius).Background(bg).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icons[icon]).FontSize(iconSm).TextColor(fg)
		ui.Text(c, truncateNotice(text)).Grow(1).FontSize(metaSize).TextColor(fg)
	})
}

func badge(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Text(c, text).SingleLine().FontSize(captionSize).Padding(2, 6).Radius(chipRadius).TextColor(fg).Background(bg).Shrink(0)
}

func tabs(c *ui.Context, key string, index *int, labels ...string) {
	tabsChanged(c, key, index, nil, labels...)
}

// tabsChanged 统一 28px/r6 分段控件，与工具栏搜索框、按钮视觉高度齐平。
func tabsChanged(c *ui.Context, key string, index *int, changed func(int), labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).Height(controlHeight).Gap(2).Padding(2).Radius(controlRadius).Background(d.Surface).Border(1, d.BorderSubtle).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(controlHeight-4).Padding(0, 10).Radius(4).TextColor(d.Muted).FontSize(metaSize)
			if *index == i {
				e.Background(d.Inset).TextColor(d.Text).AccessSelected(true)
			} else if e.Hovered() {
				e.Background(d.HoverSurface).TextColor(d.Text)
			}
			e.Children(func() { ui.Text(c, label).SingleLine() }).OnClick(func() {
				*index = i
				if changed != nil {
					changed(i)
				}
			})
		}
	})
}

// underlineTabs 用于详情面板与设置页顶部的底线式标签栏。
func underlineTabs(c *ui.Context, key string, index *int, labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).FillWidth().Padding(0, 16).Gap(18).BorderWidth(0, 0, 1, 0).BorderColor(d.BorderSubtle).Children(func() {
		for i, label := range labels {
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(34).Padding(0, 2).Radius(0).Background(ui.Transparent).FontSize(metaSize).TextColor(d.Muted)
			if *index == i {
				e.TextColor(d.Text).Bold().BorderWidth(0, 0, 2, 0).BorderColor(d.Accent).AccessSelected(true)
			} else if e.Hovered() {
				e.TextColor(d.Text)
			}
			e.Children(func() { ui.Text(c, label).SingleLine() }).OnClick(func() {
				*index = i
			})
		}
	})
}
