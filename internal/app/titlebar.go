package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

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

// viewApplicationTitleBar 绘制单层 44px 集成顶栏：左侧品牌与侧栏无缝衔接，右侧承载页面标题、拖动区与操作，
// 并严格为原生 Windows 窗口按钮预留右侧空白区域。
func (a *App) viewApplicationTitleBar(c *ui.Context) {
	d := design(c)
	width, _ := c.Size()
	layout := applicationTitleBarLayout(width, c.TitleBar())
	rightPad := layout.RightPadding
	if rightPad > 0 {
		rightPad += 8
	} else {
		rightPad = 16
	}
	ui.Row(c.Key("application-titlebar")).Height(layout.Height).Shrink(0).FillWidth().Background(d.Canvas).Children(func() {
		brand := ui.Row(c.Key("titlebar-brand")).Width(layout.SidebarWidth).Shrink(0).FillHeight().Gap(8).Padding(0, 14).
			Background(d.Sidebar).BorderWidth(0, 1, 0, 0).BorderColor(d.BorderSubtle).DragWindow()
		if layout.Rail {
			brand.Padding(0).Justify(ui.Center)
		}
		brand.Children(func() {
			ui.Icon(c, icons["terminal"]).FontSize(iconLg).TextColor(d.Accent)
			if !layout.Rail {
				ui.Text(c, "Lite WSL").FontSize(copySize).Bold().SingleLine()
			}
		})
		ui.Row(c.Key("titlebar-content")).Grow(1).MinWidth(0).FillHeight().Padding(0, rightPad, 0, 16).Gap(8).
			Background(d.Canvas).BorderWidth(0, 0, 1, 0).BorderColor(d.BorderSubtle).Children(func() {
			ui.Text(c, a.t("page."+a.Page)).FontSize(titleSize).Bold().SingleLine().Shrink(0)
			if a.Page == "distros" {
				indices := a.filteredDistros()
				countText := fmt.Sprintf("%d", len(indices))
				if len(indices) != len(a.Distros) {
					countText = fmt.Sprintf("%d / %d", len(indices), len(a.Distros))
				}
				ui.Text(c, countText).SingleLine().FontSize(captionSize).Padding(1, 7).Radius(pillRadius).
					TextColor(d.Muted).Background(d.Surface).Border(1, d.BorderSubtle).Shrink(0).
					Tooltip(a.t("filter.results", len(indices)))
			}
			// 中间弹性空白区支持拖动与双击最大化；右侧操作之后保留原生窗口按钮区。
			ui.Box(c.Key("titlebar-drag")).Grow(1).MinWidth(16).FillHeight().Role(ui.RoleGroup).Label(a.t("titlebar.drag")).DragWindow()
			if a.Page == "distros" {
				ui.Row(c).Shrink(0).Gap(6).Children(func() {
					iconButton(c, a.t("common.refresh"), "refresh").OnClick(func() { a.Refresh(); a.invalidate() })
					actionButton(c, a.t("backup.importTab"), "backup", secondary).Label(a.t("header.import")).OnClick(func() { a.Page = "backup"; a.BackupTab = 0 })
					actionButton(c, a.t("header.install"), "plus", primary).OnClick(func() { a.Page = "install" })
				})
			} else if a.Page == "install" {
				actionButton(c, a.t("install.online"), "refresh", secondary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
			}
		})
	})
}
