package app

import "github.com/egoist/mygo/ui"

const applicationTitleBarHeight float32 = 36

type titleBarLayout struct {
	Height, RightPadding float32
}

// applicationTitleBarLayout 统一真实窗口与 headless 的顶栏布局，右侧严格预留原生三键安全区。
func applicationTitleBarLayout(width float32, bar ui.TitleBar) titleBarLayout {
	return titleBarLayout{
		Height:       max(applicationTitleBarHeight, bar.Height),
		RightPadding: min(max(bar.Right, 0), max(width, 0)),
	}
}

// viewApplicationTitleBar 绘制极简 36px 原生窗口标题栏（对齐 WSL UI 顶部细标题栏），
// 右侧严格避开 Windows 原生最小化/最大化/关闭三键区域，全部空白区支持拖动与双击最大化。
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())

	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().
		Padding(0, layout.RightPadding, 0, 14).Gap(8).AlignItems(ui.Center).
		Background(d.Sidebar).BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
		ui.Row(c.Key("titlebar-brand")).Gap(8).AlignItems(ui.Center).Shrink(0).DragWindow().Children(func() {
			ui.Box(c).Size(19, 19).Radius(5).Background(d.Surface).Border(1, d.Line2).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons["terminal"]).FontSize(11).TextColor(d.Accent)
			})
			ui.Text(c, "Lite WSL").FontSize(metaSize).FontWeight(600).TextColor(d.Text).SingleLine()
			ui.Text(c, "v0.1.0").Font(monoFont).FontSize(10.5).
				Padding(1, 5).Radius(4).Background(d.Surface).Border(1, d.Line1).TextColor(d.Text3).SingleLine()
		})
		ui.Box(c.Key("titlebar-drag")).Grow(1).FillHeight().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()
	})
}
