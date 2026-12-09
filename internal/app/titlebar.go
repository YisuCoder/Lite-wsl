package app

import "github.com/egoist/mygo/ui"

const applicationTitleBarHeight float32 = 36

type titleBarLayout struct {
	Height, SidebarWidth, RightPadding float32
	Rail                               bool
}

func sidebarWidthFor(width float32) float32 {
	if width < 1000 {
		return 56
	}
	return sidebarWidth
}

// applicationTitleBarLayout 统一真实窗口与 headless 的布局，右侧预留原生按钮占用宽度。
// 零或异常负值不会产生负 padding；窄窗下预留宽度最多为右侧可用空间。
func applicationTitleBarLayout(width float32, bar ui.TitleBar) titleBarLayout {
	side := min(max(width, 0), sidebarWidthFor(width))
	return titleBarLayout{Height: max(applicationTitleBarHeight, bar.Height), SidebarWidth: side, RightPadding: min(max(bar.Right, 0), max(width-side, 0)), Rail: width < 1000}
}
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())
	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().Children(func() {
		brand := ui.Row(c.Key("titlebar-brand")).Width(layout.SidebarWidth).Shrink(0).FillHeight().Gap(8).Padding(0, 16).
			Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.Border).DragWindow()
		if layout.Rail {
			brand.Padding(0).Justify(ui.Center)
		}
		brand.Children(func() {
			ui.Icon(c, icons["terminal"]).FontSize(19).TextColor(d.Accent)
			if !layout.Rail {
				ui.Text(c, "Lite WSL").FontSize(14).Bold().SingleLine()
			}
		})
		ui.Row(c.Key("titlebar-content")).Grow(1).MinWidth(0).FillHeight().Padding(0, layout.RightPadding, 0, 0).Background(d.Surface).Children(func() {
			// 仅可用空白区参与拖动，预留的原生按钮区域不放应用控件。
			ui.Box(c.Key("titlebar-drag")).Fill().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()
		})
	})
}
