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
// 颜色来自内置主题，分层表面、悬停/按下、柔和选中态、Hairline 与语义浅底色均由 sRGB 混合计算。
type designTokens struct {
	Dark                                                     bool
	Canvas, Sidebar, Panel, Surface, Inset                   ui.Color
	SubtleFill, TrackBg, ControlBg                           ui.Color
	NavSelected, RowSelected, RowSelectedBorder              ui.Color
	Hover, HoverCanvas, HoverSidebar, HoverSurface           ui.Color
	Pressed, PressedSurface                                  ui.Color
	Text, Muted                                              ui.Color
	Hairline, BorderSubtle, Border, BorderStrong             ui.Color
	Accent, AccentSoft, AccentHover, AccentPressed, OnAccent ui.Color
	Selection                                                ui.Color
	Success, SuccessSoft, Warning, WarningSoft               ui.Color
	Danger, DangerSoft, DangerHover, DangerPressed, OnDanger ui.Color
	CardShadow                                               ui.Color
}

const (
	// 统一现代原生桌面排版字号（Apple / Win11 舒适尺度）。
	captionSize   float32 = 12
	metaSize      float32 = 13
	bodySize      float32 = 14
	cardTitleSize float32 = 15
	sectionSize   float32 = 16
	heroTitleSize float32 = 20
	pageTitleSize float32 = 26

	// 图标字号阶梯。
	iconXs    float32 = 12
	iconSm    float32 = 15
	iconMd    float32 = 16
	iconLg    float32 = 18
	iconHero  float32 = 20
	iconEmpty float32 = 32

	// 圆角与尺寸规范。
	chipRadius    float32 = 6
	controlRadius float32 = 8
	rowRadius     float32 = 10
	cardRadius    float32 = 12
	dialogRadius  float32 = 14
	pillRadius    float32 = 999

	titleBarHeight       float32 = 44
	navItemHeight        float32 = 38
	controlHeight        float32 = 36
	compactControlHeight float32 = 32
	largeControl         float32 = 36
	statusBarHeight      float32 = 30

	pagePadding       float32 = 28
	narrowPagePadding float32 = 20
	sidebarWidth      float32 = 216
	railWidth         float32 = 56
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

	// 保证卡片与详情面板在所有主题下都略亮于 Canvas，形成 Sidebar < Canvas < Surface 清晰层级。
	surface := rawSurface
	if dark && luminance(surface) <= luminance(page)+0.002 {
		surface = mix(page, raise, 0.45)
		if luminance(surface) <= luminance(page)+0.001 {
			surface = mix(page, ui.RGB(255, 255, 255), 0.04)
		}
	}
	panelSurface := surface

	var hairline, borderSubtle, border, borderStrong ui.Color
	if t.Border == "" {
		if dark {
			hairline = mix(surface, text, 0.06)
			borderSubtle = mix(page, text, 0.07)
			border = mix(page, text, 0.12)
			borderStrong = mix(page, text, 0.20)
		} else {
			hairline = mix(surface, text, 0.06)
			borderSubtle = mix(page, text, 0.07)
			border = mix(page, text, 0.12)
			borderStrong = mix(page, text, 0.20)
		}
	} else {
		rawBorder := ui.Hex(t.Border)
		hairline = mix(surface, rawBorder, 0.45)
		borderSubtle = mix(page, rawBorder, 0.52)
		border = mix(page, rawBorder, 0.85)
		borderStrong = mix(rawBorder, text, 0.18)
	}

	selection := ui.Hex(t.Selection)
	// 浅色主题的饱和蓝强调色（如 #3D6FFF）与纯白对比度接近 4.5:1，微调 3% 明度即可用纯白文字且满足 >= 4.5:1。
	if !dark && contrast(ui.RGB(255, 255, 255), accent) < 4.6 && contrast(ui.RGB(255, 255, 255), accent) >= 3.2 {
		for i := 0; i < 6 && contrast(ui.RGB(255, 255, 255), accent) < 4.6; i++ {
			accent = mix(accent, ui.RGB(0, 0, 0), 0.04)
		}
	}
	accentLift := mix(accent, ui.RGB(0, 0, 0), 0.10)
	accentDeep := mix(accent, ui.RGB(0, 0, 0), 0.18)
	if dark {
		accentLift = mix(accent, ui.RGB(255, 255, 255), 0.12)
		accentDeep = mix(accent, ui.RGB(0, 0, 0), 0.20)
	}
	accentSoftT := float32(0.11)
	if dark {
		accentSoftT = 0.15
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

	hoverCanvas := mix(page, text, 0.05)
	hoverSidebar := mix(sidebar, text, 0.06)
	hoverSurface := mix(surface, text, 0.06)
	pressedCanvas := mix(page, text, 0.10)
	pressedSurface := mix(surface, text, 0.11)

	// 柔和表面派生：导航选中、行选中、内嵌卡片与分段轨道均克制用色，避免大面积沉重强调底色。
	var navSelected, rowSelected, rowSelectedBorder, subtleFill, trackBg, controlBg, cardShadow ui.Color
	if dark {
		navSelected = mix(sidebar, text, 0.09)
		rowSelected = mix(surface, accent, 0.07)
		rowSelectedBorder = mix(borderSubtle, accent, 0.26)
		subtleFill = mix(surface, page, 0.50)
		trackBg = mix(page, sidebar, 0.55)
		controlBg = mix(page, surface, 0.55)
		cardShadow = ui.RGBA(0, 0, 0, 0.18)
	} else {
		navSelected = mix(sidebar, text, 0.06)
		rowSelected = mix(surface, accent, 0.05)
		rowSelectedBorder = mix(borderSubtle, accent, 0.28)
		subtleFill = mix(surface, page, 0.65)
		trackBg = mix(page, text, 0.05)
		controlBg = surface
		cardShadow = ui.RGBA(0, 0, 0, 0.05)
	}

	return designTokens{
		Dark:              dark,
		Canvas:            page,
		Sidebar:           sidebar,
		Panel:             panelSurface,
		Surface:           surface,
		Inset:             raise,
		SubtleFill:        subtleFill,
		TrackBg:           trackBg,
		ControlBg:         controlBg,
		NavSelected:       navSelected,
		RowSelected:       rowSelected,
		RowSelectedBorder: rowSelectedBorder,
		Hover:             hoverCanvas,
		HoverCanvas:       hoverCanvas,
		HoverSidebar:      hoverSidebar,
		HoverSurface:      hoverSurface,
		Pressed:           pressedCanvas,
		PressedSurface:    pressedSurface,
		Text:              text,
		Muted:             muted,
		Hairline:          hairline,
		BorderSubtle:      borderSubtle,
		Border:            border,
		BorderStrong:      borderStrong,
		Accent:            accent,
		AccentSoft:        mix(page, accent, accentSoftT),
		AccentHover:       accentLift,
		AccentPressed:     accentDeep,
		OnAccent:          readableOn(accent),
		Selection:         selection,
		Success:           success,
		SuccessSoft:       mix(page, success, 0.14),
		Warning:           warning,
		WarningSoft:       mix(page, warning, 0.14),
		Danger:            danger,
		DangerSoft:        mix(page, danger, 0.14),
		DangerHover:       dangerHover,
		DangerPressed:     dangerPressed,
		OnDanger:          readableOn(danger),
		CardShadow:        cardShadow,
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

// readableOn 按对比度自动选择文字色；纯白已达 4.5:1 时优先纯白，保持现代桌面主按钮清晰观感。
func readableOn(bg ui.Color) ui.Color {
	black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	if contrast(white, bg) >= 4.5 {
		return white
	}
	if contrast(black, bg) >= contrast(white, bg) {
		return black
	}
	return white
}

func pagePadFor(width float32) float32 {
	if width < 1000 {
		return narrowPagePadding
	}
	return pagePadding
}

// applyCardChrome 为分组面板与卡片提供一致的轻边界与克制立体感（浅色微投影、深色极细高光边）。
func applyCardChrome(e ui.Element, d designTokens) ui.Element {
	e.Radius(cardRadius).Background(d.Surface).Border(1, d.BorderSubtle)
	if !d.Dark {
		e.Shadow(0, 1, 3, 0, d.CardShadow)
	}
	return e
}

// pageHeader 提供统一的 26px 原生页面标题、次要说明与右侧主操作区。
func pageHeader(c *ui.Context, title, subtitle string, actions func()) {
	d := design(c)
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(pageTitleSize).Bold().SingleLine()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(metaSize).TextColor(d.Muted).SingleLine()
			}
		})
		if actions != nil {
			ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(actions)
		}
	})
}

type buttonKind int

const (
	secondary buttonKind = iota
	primary
	ghost
	destructive
	dangerSolid
)

// actionButton 使用原生 ButtonBase，常规高度 36px/r8，触达与视觉呼吸感对齐现代桌面应用。
func actionButton(c *ui.Context, label, icon string, kind buttonKind) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Gap(7).Height(controlHeight).Padding(0, 14).Radius(controlRadius).FontSize(bodySize)
	bg, fg, border := d.Surface, d.Text, d.BorderSubtle
	switch kind {
	case primary:
		bg, fg, border = d.Accent, d.OnAccent, d.Accent
	case ghost:
		bg, fg, border = ui.Transparent, d.Muted, ui.Transparent
	case destructive:
		bg, fg, border = d.DangerSoft, d.Danger, mix(d.DangerSoft, d.Danger, 0.18)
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
			bg, border = mix(d.Canvas, d.Danger, 0.22), mix(d.Canvas, d.Danger, 0.35)
		case dangerSolid:
			bg, border = d.DangerHover, d.DangerHover
		default:
			bg, border = d.HoverSurface, d.Border
		}
	}
	if e.Pressed() {
		switch kind {
		case primary:
			bg, border = d.AccentPressed, d.AccentPressed
		case ghost:
			bg, fg = d.PressedSurface, d.Text
		case destructive:
			bg, border = mix(d.Canvas, d.Danger, 0.28), mix(d.Canvas, d.Danger, 0.42)
		case dangerSolid:
			bg, border = d.DangerPressed, d.DangerPressed
		default:
			bg, border = d.PressedSurface, d.Border
		}
	}
	e.Background(bg).TextColor(fg).Border(1, border)
	if !d.Dark && kind == secondary {
		e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.04))
	}
	e.Children(func() {
		if icon != "" {
			ui.Icon(c, icons[icon]).FontSize(iconSm)
		}
		txt := ui.Text(c, label).SingleLine()
		if kind == primary || kind == dangerSolid {
			txt.FontWeight(600)
		}
	})
	return e
}

// iconButton 32×32 轻量图标按钮，用于列表行与局部操作。
func iconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(compactControlHeight, compactControlHeight).Center().Radius(controlRadius).TextColor(d.Muted)
	if e.Hovered() {
		e.Background(d.HoverSurface).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.PressedSurface).TextColor(d.Text)
	}
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(iconMd) })
	return e
}

// surfaceIconButton 36×36 带柔和表面的图标按钮，与页头/工具栏 36px 控件高度齐平。
func surfaceIconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(controlHeight, controlHeight).Center().Radius(controlRadius).
		Background(d.Surface).Border(1, d.BorderSubtle).TextColor(d.Muted)
	if !d.Dark {
		e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.04))
	}
	if e.Hovered() {
		e.Background(d.HoverSurface).Border(1, d.Border).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.PressedSurface).Border(1, d.Border).TextColor(d.Text)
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

// statusPill 在列表与详情中复用：克制语义色 + 6px 圆点 + 12px 文字。
func statusPill(c *ui.Context, state wsl.State, label string) {
	d := design(c)
	dot, fg, bg := d.Muted, d.Muted, d.SubtleFill
	switch state {
	case wsl.Running:
		dot, fg, bg = d.Success, d.Success, d.SuccessSoft
	case wsl.Transition:
		dot, fg, bg = d.Warning, d.Warning, d.WarningSoft
	}
	ui.Row(c).Gap(6).Padding(3, 9).Radius(pillRadius).Background(bg).Shrink(0).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
		ui.Text(c, label).FontSize(captionSize).FontWeight(500).TextColor(fg).SingleLine()
	})
}

func panel(c *ui.Context) ui.Element {
	d := design(c)
	return applyCardChrome(ui.Column(c).FillWidth().Gap(16).Padding(22, 24), d)
}

func settingGroup(c *ui.Context) ui.Element {
	d := design(c)
	return applyCardChrome(ui.Column(c).FillWidth().Gap(0), d)
}

func settingGroupLabel(c *ui.Context, label string) {
	d := design(c)
	ui.Text(c, label).FontSize(metaSize).FontWeight(600).TextColor(d.Muted).Padding(0, 4)
}

func settingRow(c *ui.Context, title, description string, control func()) {
	d := design(c)
	ui.Row(c).FillWidth().Padding(16, 20).Gap(20).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).Gap(3).Children(func() {
			ui.Text(c, title).FontSize(bodySize).FontWeight(600)
			if description != "" {
				ui.Text(c, description).FontSize(metaSize).TextColor(d.Muted).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// sectionHeading 干净的分组标题与辅助说明。
func sectionHeading(c *ui.Context, title, description, _ string) {
	d := design(c)
	ui.Column(c).Grow(1).Gap(4).Children(func() {
		ui.Text(c, title).FontSize(sectionSize).Bold()
		if description != "" {
			ui.Text(c, description).FontSize(metaSize).TextColor(d.Muted).LineHeight(1.35)
		}
	})
}

func field(c *ui.Context, key, label, hint string, value *string) ui.Element {
	var result ui.Element
	d := design(c)
	ui.Column(c).Gap(6).Children(func() {
		ui.Text(c, label).FontSize(metaSize).FontWeight(500).TextColor(d.Text)
		input := ui.TextInput(c.Key(key), value).Label(label).Height(controlHeight).Padding(0, 12).Radius(controlRadius).
			Background(d.ControlBg).Border(1, d.Border).FontSize(bodySize)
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
	input := ui.TextInput(c.Key(key), value).Label(label).Width(width).Height(controlHeight).Padding(0, 12).Radius(controlRadius).
		Background(d.ControlBg).Border(1, d.Border).FontSize(bodySize)
	if input.Focused() {
		input.Border(1, d.Accent)
	}
	return input
}

func editor(c *ui.Context, key, label string, value *string, height float32) {
	d := design(c)
	ed := ui.TextArea(c.Key(key), value).Label(label).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(metaSize).
		Height(height).Padding(12).Radius(rowRadius).Background(d.ControlBg).Border(1, d.Border)
	if ed.Focused() {
		ed.Border(1, d.Accent)
	}
}

func separator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Background(design(c).Hairline)
}

func insetSeparator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Padding(0, 20).Children(func() {
		ui.Box(c).Height(1).FillWidth().Background(design(c).Hairline)
	})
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
	ui.Row(c).Gap(10).Padding(10, 14).Radius(rowRadius).Background(bg).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icons[icon]).FontSize(iconSm).TextColor(fg).Shrink(0)
		ui.Text(c, truncateNotice(text)).Grow(1).FontSize(metaSize).TextColor(fg).LineHeight(1.4)
	})
}

func badge(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Text(c, text).SingleLine().FontSize(captionSize).FontWeight(500).Padding(2, 8).Radius(pillRadius).TextColor(fg).Background(bg).Shrink(0)
}

func tabs(c *ui.Context, key string, index *int, labels ...string) {
	tabsChanged(c, key, index, nil, labels...)
}

// tabsChanged 现代系统风格分段控件（36px 轨道 + 柔和浮起选中胶囊）。
func tabsChanged(c *ui.Context, key string, index *int, changed func(int), labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).Height(controlHeight).Gap(2).Padding(3).Radius(controlRadius).
		Background(d.TrackBg).Border(1, d.BorderSubtle).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			selected := *index == i
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(controlHeight-6).Padding(0, 10).Radius(6).
				TextColor(d.Muted).FontSize(metaSize).AccessSelected(selected)
			if selected {
				pillBg := d.Surface
				if d.Dark {
					pillBg = d.Inset
				}
				e.Background(pillBg).TextColor(d.Text)
				if !d.Dark {
					e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08))
				}
			} else if e.Hovered() {
				e.Background(d.HoverSurface).TextColor(d.Text)
			}
			e.Children(func() {
				t := ui.Text(c, label).SingleLine()
				if selected {
					t.FontWeight(600)
				}
			}).OnClick(func() {
				*index = i
				if changed != nil {
					changed(i)
				}
			})
		}
	})
}

// segmentedTabsFull 宽撑满等分分段栏，用于详情检查器顶部的概览 / 配置 / 管理切换。
func segmentedTabsFull(c *ui.Context, key string, index *int, labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).FillWidth().Height(36).Gap(2).Padding(3).Radius(controlRadius).
		Background(d.TrackBg).Border(1, d.BorderSubtle).Children(func() {
		for i, label := range labels {
			selected := *index == i
			e := ui.ButtonBase(c.Key(i)).Label(label).Grow(1).MinWidth(0).Height(30).Justify(ui.Center).
				Padding(0, 8).Radius(6).FontSize(metaSize).TextColor(d.Muted).AccessSelected(selected)
			if selected {
				pillBg := d.Surface
				if d.Dark {
					pillBg = d.Inset
				}
				e.Background(pillBg).TextColor(d.Text)
				if !d.Dark {
					e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08))
				}
			} else if e.Hovered() {
				e.TextColor(d.Text)
			}
			e.Children(func() {
				t := ui.Text(c, label).SingleLine()
				if selected {
					t.FontWeight(600)
				}
			}).OnClick(func() {
				*index = i
			})
		}
	})
}
