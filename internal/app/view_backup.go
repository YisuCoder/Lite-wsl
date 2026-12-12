package app

import "github.com/egoist/mygo/ui"

func (a *App) viewBackup(c *ui.Context) {
	d := design(c)
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		pageHeader(c, a.t("page.backup"), a.t("desc.backup"), func() {
			tabs(c, "backup-tabs", &a.BackupTab, a.t("backup.importTab"), a.t("backup.exportTab"), a.t("backup.cloneTab"))
		})
		panel(c).Gap(14).Children(func() {
			switch a.BackupTab {
			case 0:
				sectionHeading(c, a.t("backup.importTitle"), a.t("backup.importHint"), "")
				separator(c)
				field(c, "import-name", a.t("backup.name"), a.t("backup.nameHint"), &a.ImportName)
				a.pathField(c, "import-dir", "import-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.ImportDir, "new-directory")
				a.pathField(c, "import-archive", "import-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ImportArchive, "open-tar")
			case 1:
				sectionHeading(c, a.t("backup.exportTitle"), a.t("backup.exportHint"), "")
				a.viewBackupTarget(c)
				a.pathField(c, "export-path", "export-file", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ExportPath, "save-tar")
			case 2:
				sectionHeading(c, a.t("backup.cloneTitle"), a.t("backup.cloneHint"), "")
				a.viewBackupTarget(c)
				field(c, "clone-name", a.t("backup.name"), a.t("backup.nameHint"), &a.CloneName)
				a.pathField(c, "clone-dir", "clone-directory", a.t("backup.dir"), a.t("backup.dirHint"), &a.CloneDir, "new-directory")
			}
			notice(c, a.BackupErr, true)
			notice(c, a.BackupMsg, false)
			separator(c)
			ui.Row(c).Justify(ui.End).Children(func() {
				switch a.BackupTab {
				case 0:
					actionButton(c, a.t("backup.import"), "install", primary).OnClick(func() { a.DoImport(); a.invalidate() })
				case 1:
					actionButton(c, a.t("backup.export"), "backup", primary).OnClick(func() { a.DoExport(); a.invalidate() })
				case 2:
					actionButton(c, a.t("backup.clone"), "distros", primary).OnClick(func() { a.DoClone(); a.invalidate() })
				}
			})
		})
		ui.Text(c, a.t("task.cancelHint")).FontSize(captionSize).TextColor(d.Text3).Padding(0, 4)
	})
}

func (a *App) pathField(c *ui.Context, fieldKey, pickerKey, label, hint string, value *string, kind string) {
	d := design(c)
	ui.Column(c).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(metaSize).FontWeight(500).TextColor(d.Text2)
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			input := ui.TextInput(c.Key(fieldKey), value).Label(label).Grow(1).MinWidth(0).Height(controlHeight).
				Padding(0, 10).Radius(controlRadius).Background(d.FieldBg).Border(1, d.Line2).FontSize(bodySize).
				Tooltip(*value)
			if input.Focused() {
				input.Border(1, d.Accent)
			}
			a.pathPicker(c, pickerKey, value, kind)
		})
		if hint != "" {
			ui.Text(c, hint).FontSize(captionSize).TextColor(d.Text3)
		}
	})
}

func (a *App) viewBackupTarget(c *ui.Context) {
	d := design(c)
	ui.Row(c).FillWidth().Padding(9, 12).Gap(10).Radius(rowRadius).Background(d.WellBg).Border(1, d.Line1).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.t("backup.target")).FontSize(metaSize).TextColor(d.Text3).Shrink(0)
		if x, ok := a.SelectedDistro(); ok {
			ui.Text(c, x.Name).FontSize(bodySize).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Tooltip(x.Name)
			statusPill(c, x.State, a.stateLabel(string(x.State)))
		} else {
			ui.Text(c, a.t("backup.choose")).FontSize(bodySize).TextColor(d.Text3)
		}
	})
}
