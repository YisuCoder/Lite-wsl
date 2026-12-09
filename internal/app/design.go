package app

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/theme"
)

// designTokens 为整套原生界面提供一致的色彩、字号、间距与圆角。
// 颜色来自内置主题，Hover/Pressed/AccentSoft 等由 sRGB 混合计算，避免硬编码。
type designTokens struct {
	Dark                                                 bool
	Canvas, Sidebar, Surface, Inset, Hover, Pressed      ui.Color
	Text, Muted, Border, Accent, AccentSoft, AccentHover ui.Color
	AccentPressed, OnAccent, Selection                   ui.Color
	Success, SuccessSoft, Warning, WarningSoft           ui.Color
	Danger, DangerSoft                                   ui.Color
}

const (
	// Tern 令牌：chrome 13、meta 12、caption 11、正文 14。
	bodySize    float32 = 13
	metaSize    float32 = 12
	captionSize float32 = 11
	copySize    float32 = 14
	titleSize   float32 = 16

	chipRadius    float32 = 6
	controlRadius float32 = 8
	cardRadius    float32 = 12
	controlHeight float32 = 28
	largeControl  float32 = 32
	pagePadding   float32 = 20
	sidebarWidth  float32 = 172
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
	text, accent := ui.Hex(t.Text), ui.Hex(t.Accent)
	var border ui.Color
	if t.Border == "" {
		border = mix(page, text, 0.12)
	} else {
		border = ui.Hex(t.Border)
	}
	selection := ui.Hex(t.Selection)
	accentLift, accentDeep := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
	if dark {
		accentLift = mix(accent, ui.RGB(255, 255, 255), 0.16)
	} else {
		accentLift = mix(accent, ui.RGB(0, 0, 0), 0.12)
	}
	accentDeep = mix(accent, ui.RGB(0, 0, 0), 0.10)
	if dark {
		accentDeep = mix(accent, ui.RGB(0, 0, 0), 0.22)
	}
	selected := float32(0.12)
	if dark {
		selected = 0.18
	}
	// 小字号前景色在页面与卡片上都要达到 4.5:1；不足时向主文字混合，保留原色相。
	// 取与前景对比最差的背景：浅色主题用较暗的页面，深色主题用较亮的卡片。
	bg := page
	surface := ui.Hex(t.Surface)
	if contrast(text, surface) < contrast(text, bg) {
		bg = surface
	}
	muted := ensureContrast(ui.Hex(t.Muted), bg, dark)
	success := ensureContrast(ui.Hex(t.Success), bg, dark)
	warning := ensureContrast(ui.Hex(t.Warning), bg, dark)
	danger := ensureContrast(ui.Hex(t.Danger), bg, dark)
	return designTokens{
		Dark: dark, Canvas: page, Sidebar: sidebar, Surface: ui.Hex(t.Surface), Inset: ui.Hex(t.Raise),
		Hover: mix(page, text, 0.06), Pressed: mix(page, text, 0.12),
		Text: text, Muted: muted, Border: border,
		Accent: accent, AccentSoft: mix(page, accent, selected), AccentHover: accentLift, AccentPressed: accentDeep,
		OnAccent: readableOn(accent), Selection: selection,
		Success: success, SuccessSoft: mix(page, success, 0.14),
		Warning: warning, WarningSoft: mix(page, warning, 0.14),
		Danger: danger, DangerSoft: mix(page, danger, 0.14),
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

// readableOn 按对比度自动选择黑或白文字，主按钮不再固定白字。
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
)

// actionButton 使用原生 ButtonBase，保留键盘、焦点环与无障碍行为。
func actionButton(c *ui.Context, label, icon string, kind buttonKind) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Gap(7).Height(largeControl).Padding(0, 11).Radius(controlRadius).FontSize(bodySize)
	bg, fg, border := d.Surface, d.Text, d.Border
	if kind == primary {
		bg, fg, border = d.Accent, d.OnAccent, d.Accent
	}
	if kind == ghost {
		bg, fg, border = ui.Transparent, d.Muted, ui.Transparent
	}
	if kind == destructive {
		bg, fg, border = ui.Transparent, d.Danger, ui.Transparent
	}
	if e.Hovered() {
		bg = d.Hover
		if kind == primary {
			bg = d.AccentHover
		}
		if kind == destructive {
			bg = d.DangerSoft
		}
	}
	if e.Pressed() {
		bg = d.Pressed
		if kind == primary {
			bg = d.AccentPressed
		}
	}
	e.Background(bg).TextColor(fg).Border(1, border).Children(func() {
		if icon != "" {
			ui.Icon(c, icons[icon]).FontSize(16)
		}
		ui.Text(c, label).SingleLine()
	})
	return e
}

func iconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius).TextColor(d.Muted)
	if e.Hovered() {
		e.Background(d.Hover).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.Pressed)
	}
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(17) })
	return e
}

func panel(c *ui.Context) ui.Element {
	d := design(c)
	return ui.Column(c).FillWidth().Gap(16).Padding(20).Radius(cardRadius).Background(d.Surface).Border(1, d.Border)
}

func sectionHeading(c *ui.Context, title, description, icon string) {
	d := design(c)
	ui.Row(c).Gap(11).AlignItems(ui.Start).Children(func() {
		if icon != "" {
			ui.Box(c).Size(30, 30).Radius(controlRadius).Background(d.AccentSoft).Center().Children(func() { ui.Icon(c, icons[icon]).FontSize(17).TextColor(d.Accent) })
		}
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(copySize).Bold()
			if description != "" {
				ui.Text(c, description).FontSize(metaSize).TextColor(d.Muted)
			}
		})
	})
}

func field(c *ui.Context, key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design(c)
	ui.Column(c).Gap(6).Children(func() {
		ui.Text(c, label).FontSize(metaSize).TextColor(d.Muted)
		input := ui.TextInput(c.Key(key), value).Label(label).Height(largeControl).Padding(7, 10).Radius(controlRadius).Background(d.Inset).Border(1, d.Border).FontSize(bodySize)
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

func editor(c *ui.Context, key, label string, value *string, height float32) {
	d := design(c)
	ui.TextArea(c.Key(key), value).Label(label).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(metaSize).
		Height(height).Padding(12).Radius(controlRadius).Background(d.Inset).Border(1, d.Border)
}

func separator(c *ui.Context) { ui.Box(c).Height(1).FillWidth().Background(design(c).Border) }

func notice(c *ui.Context, text string, failure bool) {
	if text == "" {
		return
	}
	d := design(c)
	bg, fg, icon := d.AccentSoft, d.Accent, "info"
	if failure {
		bg, fg, icon = d.DangerSoft, d.Danger, "alert"
	}
	ui.Row(c).Gap(8).Padding(10, 12).Radius(controlRadius).Background(bg).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icons[icon]).FontSize(16).TextColor(fg)
		ui.Text(c, text).Grow(1).FontSize(metaSize).TextColor(fg)
	})
}

func badge(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Text(c, text).SingleLine().FontSize(captionSize).Padding(2, 6).Radius(chipRadius).TextColor(fg).Background(bg)
}

func tabs(c *ui.Context, key string, index *int, labels ...string) {
	tabsChanged(c, key, index, nil, labels...)
}

func tabsChanged(c *ui.Context, key string, index *int, changed func(int), labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).Gap(3).Padding(3).Radius(controlRadius).Background(d.Inset).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(controlHeight).Padding(0, 12).Radius(chipRadius).TextColor(d.Muted).FontSize(bodySize)
			if *index == i {
				e.Background(d.Surface).TextColor(d.Text).Border(1, d.Border)
			} else if e.Hovered() {
				e.Background(d.Hover)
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
