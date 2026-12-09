package app

import "github.com/egoist/mygo/ui"

func (a *App) viewBackup(c *ui.Context) {
	d := design(c)
	ui.Column(c).MaxWidth(840).FillWidth().Gap(20).Children(func() {
		tabs(c, "backup-tabs", &a.BackupTab, a.t("backup.importTab"), a.t("backup.exportTab"), a.t("backup.cloneTab"))
		panel(c).Gap(22).Children(func() {
			switch a.BackupTab {
			case 0:
				sectionHeading(c, a.t("backup.importTitle"), a.t("backup.importHint"), "backup")
				separator(c)
				field(c, "import-name", a.t("backup.name"), a.t("backup.nameHint"), &a.ImportName)
				field(c, "import-dir", a.t("backup.dir"), a.t("backup.dirHint"), &a.ImportDir)
				a.pathPicker(c, "import-directory", &a.ImportDir, "new-directory")
				field(c, "import-archive", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ImportArchive)
				a.pathPicker(c, "import-file", &a.ImportArchive, "open-tar")
			case 1:
				sectionHeading(c, a.t("backup.exportTitle"), a.t("backup.exportHint"), "backup")
				a.viewBackupTarget(c)
				field(c, "export-path", a.t("backup.archive"), a.t("backup.archiveHint"), &a.ExportPath)
				a.pathPicker(c, "export-file", &a.ExportPath, "save-tar")
			case 2:
				sectionHeading(c, a.t("backup.cloneTitle"), a.t("backup.cloneHint"), "distros")
				a.viewBackupTarget(c)
				field(c, "clone-name", a.t("backup.name"), a.t("backup.nameHint"), &a.CloneName)
				field(c, "clone-dir", a.t("backup.dir"), a.t("backup.dirHint"), &a.CloneDir)
				a.pathPicker(c, "clone-directory", &a.CloneDir, "new-directory")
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
		ui.Text(c, a.t("task.cancelHint")).FontSize(captionSize).TextColor(d.Muted)
	})
}

func (a *App) viewBackupTarget(c *ui.Context) {
	d := design(c)
	ui.Column(c).Padding(14).Gap(5).Radius(controlRadius).Background(d.Inset).Children(func() {
		ui.Text(c, a.t("backup.target")).FontSize(captionSize).TextColor(d.Muted)
		if x, ok := a.SelectedDistro(); ok {
			ui.Text(c, x.Name).Bold()
		} else {
			ui.Text(c, a.t("backup.choose"))
		}
	})
}
