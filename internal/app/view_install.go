package app

import "github.com/egoist/mygo/ui"

func (a *App) viewInstall(c *ui.Context) {
	d := design(c)
	notice(c, a.OnlineErr, true)
	panel(c).Children(func() {
		sectionHeading(c, a.t("install.catalog"), a.t("install.catalogHint"), "install")
		if len(a.Online) == 0 {
			ui.Column(c).Padding(36, 12).Center().Gap(14).Children(func() {
				ui.Icon(c, icons["install"]).FontSize(36).TextColor(d.Accent)
				ui.Text(c, a.t("install.fetchHint")).TextColor(d.Muted)
			})
			return
		}
		separator(c)
		for i, o := range a.Online {
			if i > 0 {
				separator(c)
			}
			ui.Row(c.Key(o.Name)).Gap(14).Padding(5, 0).Children(func() {
				ui.Box(c).Size(42, 42).Radius(12).Background(d.AccentSoft).Center().Children(func() { ui.Icon(c, icons["terminal"]).FontSize(23).TextColor(d.Accent) })
				ui.Column(c).Grow(1).Gap(6).Children(func() { ui.Text(c, o.Name).FontSize(copySize).Bold(); ui.Text(c, o.Description).TextColor(d.Muted) })
				actionButton(c, a.t("install.install")+" "+o.Name, "plus", secondary).OnClick(func() { a.Install(o.Name); a.invalidate() })
			})
		}
	})
}
