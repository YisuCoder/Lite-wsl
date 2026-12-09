package app

import "github.com/egoist/mygo/ui"

func (a *App) viewInstall(c *ui.Context) {
	d := design(c)
	notice(c, a.OnlineErr, true)
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		sectionHeading(c, a.t("install.catalog"), a.t("install.catalogHint"), "")
		if len(a.Online) == 0 {
			panel(c).Children(func() {
				ui.Column(c).Padding(28, 12).Center().Gap(10).Children(func() {
					ui.Icon(c, icons["install"]).FontSize(iconEmpty).TextColor(d.Muted)
					ui.Text(c, a.t("install.fetchHint")).FontSize(bodySize).TextColor(d.Muted)
				})
			})
			return
		}
		settingGroup(c).Children(func() {
			for i, o := range a.Online {
				if i > 0 {
					separator(c)
				}
				ui.Row(c.Key(o.Name)).Padding(10, 16).Gap(12).Children(func() {
					ui.Icon(c, icons["terminal"]).FontSize(iconLg).TextColor(d.Accent).Shrink(0)
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, o.Name).FontSize(bodySize).Bold().SingleLine()
						ui.Text(c, o.Description).FontSize(metaSize).TextColor(d.Muted).SingleLine()
					})
					actionButton(c, a.t("install.install")+" "+o.Name, "plus", secondary).OnClick(func() { a.Install(o.Name); a.invalidate() })
				})
			}
		})
	})
}
