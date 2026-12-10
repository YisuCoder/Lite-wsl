package app

import "github.com/egoist/mygo/ui"

func (a *App) viewInstall(c *ui.Context) {
	d := design(c)
	pageHeader(c, a.t("page.install"), a.t("desc.install"), func() {
		actionButton(c, a.t("install.online"), "refresh", secondary).OnClick(func() { a.RefreshOnline(); a.invalidate() })
	})
	notice(c, a.OnlineErr, true)
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		settingGroupLabel(c, a.t("install.catalog"))
		if len(a.Online) == 0 {
			panel(c).Children(func() {
				ui.Column(c).Padding(36, 16).Center().Gap(12).Children(func() {
					ui.Box(c).Size(52, 52).Radius(cardRadius).Background(d.SubtleFill).Center().Children(func() {
						ui.Icon(c, icons["install"]).FontSize(24).TextColor(d.Muted)
					})
					ui.Text(c, a.t("install.catalog")).FontSize(cardTitleSize).Bold()
					ui.Text(c, a.t("install.fetchHint")).FontSize(metaSize).TextColor(d.Muted)
				})
			})
			return
		}
		settingGroup(c).Children(func() {
			for i, o := range a.Online {
				if i > 0 {
					insetSeparator(c)
				}
				ui.Row(c.Key(o.Name)).Padding(16, 20).Gap(14).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(40, 40).Radius(rowRadius).Background(d.AccentSoft).Center().Shrink(0).Children(func() {
						ui.Icon(c, icons["terminal"]).FontSize(iconLg).TextColor(d.Accent)
					})
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						ui.Text(c, o.Name).FontSize(cardTitleSize).Bold().SingleLine()
						ui.Text(c, o.Description).FontSize(metaSize).TextColor(d.Muted).SingleLine()
					})
					actionButton(c, a.t("install.install")+" "+o.Name, "plus", secondary).OnClick(func() { a.Install(o.Name); a.invalidate() })
				})
			}
		})
		ui.Text(c, a.t("install.catalogHint")).FontSize(captionSize).TextColor(d.Muted).Padding(2, 4)
	})
}
