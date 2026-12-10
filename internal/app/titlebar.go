package app

import "github.com/egoist/mygo/ui"

const applicationTitleBarHeight float32 = titleBarHeight

type titleBarLayout struct {
	Height, SidebarWidth, RightPadding float32
	Rail                               bool
}

func sidebarWidthFor(width float32) float32 {
	if width < 1000 {
		return railWidth
	}
	return sidebarWidth
}

// applicationTitleBarLayout 统一真实窗口与 headless 的布局，右侧预留原生按钮占用宽度。
// 零或异常负值不会产生负 padding；窄窗下预留宽度最多为右侧可用空间。
func applicationTitleBarLayout(width float32, bar ui.TitleBar) titleBarLayout {
	side := min(max(width, 0), sidebarWidthFor(width))
	return titleBarLayout{
		Height:       max(applicationTitleBarHeight, bar.Height),
		SidebarWidth: side,
		RightPadding: min(max(bar.Right, 0), max(width-side, 0)),
		Rail:         width < 1000,
	}
}

// viewApplicationTitleBar 绘制克制的 44px 窗口标题栏：
// 左侧与侧栏同宽承载唯一品牌标识，右侧为纯粹窗口拖动区并严格避开 Windows 原生按钮安全区；
// 页面主标题与操作按钮留给下方内容区页头，避免在 44px 顶栏内拥挤堆叠。
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())
	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().Background(d.Canvas).Children(func() {
		brand := ui.Row(c.Key("titlebar-brand")).Width(layout.SidebarWidth).Shrink(0).FillHeight().Gap(10).Padding(0, 18).
			Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.BorderSubtle).DragWindow()
		if layout.Rail {
			brand.Padding(0).Justify(ui.Center)
		}
		brand.Children(func() {
			ui.Box(c).Size(24, 24).Radius(chipRadius).Background(d.AccentSoft).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons["terminal"]).FontSize(14).TextColor(d.Accent)
			})
			if !layout.Rail {
				ui.Text(c, "Lite WSL").FontSize(cardTitleSize).Bold().SingleLine()
			}
		})
		ui.Row(c.Key("titlebar-content")).Grow(1).MinWidth(0).FillHeight().Padding(0, layout.RightPadding, 0, 0).
			Background(d.Canvas).Children(func() {
			ui.Box(c.Key("titlebar-drag")).Grow(1).FillHeight().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()
		})
	})
}
