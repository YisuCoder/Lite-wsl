package app

import "github.com/egoist/mygo/ui"

// designTokens 为整套原生界面提供一致的色彩、字号、间距与圆角。
// 系统字体优先，中文回退到微软雅黑或 Noto Sans CJK SC。
type designTokens struct {
	Canvas, Sidebar, Surface, Inset, Hover, Pressed      ui.Color
	Text, Muted, Border, Accent, AccentSoft, AccentHover ui.Color
	Success, SuccessSoft, Danger, DangerSoft             ui.Color
}

const (
	bodySize      float32 = 14
	captionSize   float32 = 13
	titleSize     float32 = 24
	controlRadius float32 = 8
	panelRadius   float32 = 14
	pagePadding   float32 = 28
	sidebarWidth  float32 = 216
)

var lightDesign = designTokens{
	Canvas: ui.Hex("#F5F6FA"), Sidebar: ui.Hex("#FFFFFF"), Surface: ui.Hex("#FFFFFF"),
	Inset: ui.Hex("#F7F8FB"), Hover: ui.Hex("#EFF0F6"), Pressed: ui.Hex("#E4E5EF"),
	Text: ui.Hex("#202234"), Muted: ui.Hex("#666B81"), Border: ui.Hex("#E3E5EE"),
	Accent: ui.Hex("#6D4ADB"), AccentSoft: ui.Hex("#EEE9FC"), AccentHover: ui.Hex("#5F3BCC"),
	Success: ui.Hex("#187759"), SuccessSoft: ui.Hex("#E5F5EE"), Danger: ui.Hex("#BD3D50"), DangerSoft: ui.Hex("#FCECEF"),
}
var darkDesign = designTokens{
	Canvas: ui.Hex("#10121C"), Sidebar: ui.Hex("#151823"), Surface: ui.Hex("#1B1E2C"),
	Inset: ui.Hex("#161925"), Hover: ui.Hex("#272B3D"), Pressed: ui.Hex("#33384D"),
	Text: ui.Hex("#F0F1F7"), Muted: ui.Hex("#A1A7BD"), Border: ui.Hex("#303449"),
	Accent: ui.Hex("#AD94FF"), AccentSoft: ui.Hex("#302744"), AccentHover: ui.Hex("#8A68EC"),
	Success: ui.Hex("#71D3AD"), SuccessSoft: ui.Hex("#20382F"), Danger: ui.Hex("#F398A5"), DangerSoft: ui.Hex("#402833"),
}

func design(c *ui.Context) designTokens {
	if c.Theme().Dark {
		return darkDesign
	}
	return lightDesign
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
	e := ui.ButtonBase(c).Label(label).Gap(7).Height(36).Padding(0, 13).Radius(controlRadius).FontSize(bodySize)
	bg, fg, border := d.Surface, d.Text, d.Border
	if kind == primary {
		bg, fg, border = ui.Hex("#6D4ADB"), ui.Hex("#FFFFFF"), ui.Hex("#6D4ADB")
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
			bg = ui.Hex("#5F3BCC")
		}
		if kind == destructive {
			bg = d.DangerSoft
		}
	}
	if e.Pressed() {
		bg = d.Pressed
		if kind == primary {
			bg = ui.Hex("#5F3BCC")
		}
	}
	e.Background(bg).TextColor(fg).Border(1, border).Children(func() {
		if icon != "" {
			ui.Icon(c, icons[icon]).FontSize(17)
		}
		ui.Text(c, label).SingleLine()
	})
	return e
}

func iconButton(c *ui.Context, label, icon string) ui.Element {
	d := design(c)
	e := ui.ButtonBase(c).Label(label).Tooltip(label).Size(34, 34).Center().Radius(controlRadius).TextColor(d.Muted)
	if e.Hovered() {
		e.Background(d.Hover).TextColor(d.Text)
	}
	if e.Pressed() {
		e.Background(d.Pressed)
	}
	e.Children(func() { ui.Icon(c, icons[icon]).FontSize(19) })
	return e
}

func panel(c *ui.Context) ui.Element {
	d := design(c)
	return ui.Column(c).FillWidth().Gap(18).Padding(24).Radius(panelRadius).Background(d.Surface).Border(1, d.Border)
}

func sectionHeading(c *ui.Context, title, description, icon string) {
	d := design(c)
	ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
		if icon != "" {
			ui.Box(c).Size(36, 36).Radius(10).Background(d.AccentSoft).Center().Children(func() { ui.Icon(c, icons[icon]).FontSize(19).TextColor(d.Accent) })
		}
		ui.Column(c).Grow(1).Gap(5).Children(func() {
			ui.Text(c, title).FontSize(17).Bold()
			if description != "" {
				ui.Text(c, description).FontSize(captionSize).TextColor(d.Muted)
			}
		})
	})
}

func field(c *ui.Context, key, label, hint string, value *string) {
	d := design(c)
	ui.Column(c).Gap(7).Children(func() {
		ui.Text(c, label).FontSize(bodySize)
		input := ui.TextInput(c.Key(key), value).Label(label).Height(39).Padding(9, 12).Radius(controlRadius).Background(d.Inset).Border(1, d.Border)
		if input.Focused() {
			input.Border(1, d.Accent)
		}
		if hint != "" {
			ui.Text(c, hint).FontSize(captionSize).TextColor(d.Muted)
		}
	})
}

func editor(c *ui.Context, key, label string, value *string, height float32) {
	d := design(c)
	ui.TextArea(c.Key(key), value).Label(label).Font("Consolas, Noto Sans Mono CJK SC, monospace").FontSize(bodySize).
		Height(height).Padding(16).Radius(controlRadius).Background(d.Inset).Border(1, d.Border)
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
	ui.Row(c).Gap(9).Padding(12, 14).Radius(controlRadius).Background(bg).AlignItems(ui.Start).Children(func() {
		ui.Icon(c, icons[icon]).FontSize(18).TextColor(fg)
		ui.Text(c, text).Grow(1).FontSize(captionSize).TextColor(fg)
	})
}

func badge(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Text(c, text).SingleLine().FontSize(12).Padding(4, 8).Radius(6).TextColor(fg).Background(bg)
}

func tabs(c *ui.Context, key string, index *int, labels ...string) {
	tabsChanged(c, key, index, nil, labels...)
}

func tabsChanged(c *ui.Context, key string, index *int, changed func(int), labels ...string) {
	d := design(c)
	ui.Row(c.Key(key)).Gap(4).Padding(4).Radius(10).Background(d.Inset).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			e := ui.ButtonBase(c.Key(i)).Label(label).Height(34).Padding(0, 14).Radius(7).TextColor(d.Muted)
			if *index == i {
				e.Background(d.Surface).TextColor(d.Accent).Border(1, d.Border)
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
