package app

import (
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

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

// viewApplicationTitleBar 将全局入口集成到标题栏，右侧保留原生窗口按钮安全区。
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())
	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().
		Padding(0, layout.RightPadding+8, 0, 8).Gap(6).AlignItems(ui.Center).
		Background(d.Sidebar).BorderWidth(0, 0, 1, 0).BorderColor(d.Line1).Children(func() {
		iconButton(c.Key("titlebar-sidebar"), a.t("sidebar.toggle"), "sidebar").OnClick(func() {
			if width < workbenchBreakpoint {
				a.Page = "distros"
				a.DetailOpen = false
			} else {
				a.SidebarCollapsed = !a.SidebarCollapsed
			}
		})
		ui.ButtonBase(c.Key("titlebar-brand")).Label(a.t("nav.distros")).Gap(7).Padding(0, 4).Shrink(0).
			Children(func() {
				ui.Icon(c, icons["terminal"]).FontSize(iconSm).TextColor(d.Accent)
				ui.Text(c, "Lite WSL").FontSize(metaSize).FontWeight(600).TextColor(d.Text).SingleLine()
			}).OnClick(func() { a.Page = "distros"; a.DetailOpen = false })
		ui.Text(c, "/").FontSize(metaSize).TextColor(d.Text4)
		label := a.t("page." + a.Page)
		ui.Text(c, label).FontSize(metaSize).TextColor(d.Text2).SingleLine().MinWidth(0)
		ui.Box(c.Key("titlebar-drag")).Grow(1).FillHeight().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()
		iconButton(c.Key("titlebar-refresh"), a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh() })
		iconButton(c.Key("titlebar-install"), a.t("header.install"), "plus").OnClick(func() { a.Page = "install" })
		iconButton(c.Key("titlebar-backup"), a.t("header.import"), "backup").OnClick(func() { a.Page = "backup"; a.BackupTab = 0 })
		if width < workbenchBreakpoint {
			iconButton(c.Key("titlebar-actions"), a.t("nav.actions"), "actions").OnClick(func() { a.Page = "actions" })
			iconButton(c.Key("titlebar-activity"), a.t("nav.activity"), "load").OnClick(func() { a.Page = "activity" })
		}
		iconButton(c.Key("titlebar-shutdown"), a.t("distro.shutdown"), "power").OnClick(func() { a.AskLifecycle("shutdown", wsl.Distro{}) })
		iconButton(c.Key("titlebar-settings"), a.t("nav.settings"), "settings").OnClick(func() { a.OpenSettings() })
	})
}
