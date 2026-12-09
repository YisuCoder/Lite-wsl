package app

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/config"
	"lite-wsl/internal/i18n"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func New(b Backend, store *settings.Store, acts *actions.Service, tm *tasks.Manager) *App {
	a := &App{Backend: b, Store: store, Actions: acts, Tasks: tm, Page: "distros", Resources: map[string]wsl.Resources{}, DistroConf: map[string]string{}}
	a.Settings = settings.Defaults()
	if store != nil {
		v, e := store.Load()
		a.Settings = v
		if e != nil {
			a.Toast = e.Error()
		}
	}
	a.applySettingsFields()
	if tm != nil {
		tm.OnChange = func() { a.invalidate() }
	}
	return a
}

func (a *App) applySettingsFields() {
	a.Lang, a.ThemeSetting = a.Settings.Language, a.Settings.Theme
	if a.Lang == "en" {
		a.LangIdx = 1
	} else {
		a.LangIdx = 0
	}
	switch a.ThemeSetting {
	case "light":
		a.ThemeIdx = 1
	case "dark":
		a.ThemeIdx = 2
	default:
		a.ThemeIdx = 0
	}
	a.SettingsPoll = strconv.Itoa(a.Settings.PollSeconds)
}

func (a *App) t(key string, args ...any) string { return i18n.T(a.Lang, key, args...) }
func (a *App) invalidate() {
	if a.Invalidate != nil {
		a.invalidateNow()
	}
}
func (a *App) invalidateNow() { a.Invalidate() }

// async 在真实应用中把工作放到 goroutine，并在主线程应用结果；测试同步执行。
func async[T any](a *App, work func(context.Context) (T, error), apply func(T, error)) {
	if a.Dispatch == nil {
		v, e := work(context.Background())
		apply(v, e)
		return
	}
	go func() {
		v, e := work(context.Background())
		a.Dispatch(func() { apply(v, e); a.invalidate() })
	}()
}

func (a *App) Refresh() {
	async(a, a.Backend.List, func(ds []wsl.Distro, e error) {
		if e != nil {
			a.ListErr = e.Error()
			a.Distros = nil
			a.Selected = ""
			return
		}
		a.ListErr = ""
		a.Distros = ds
		if a.Selected != "" {
			found := false
			for _, d := range ds {
				if d.Name == a.Selected {
					found = true
				}
			}
			if !found {
				a.Selected = ""
			}
		}
	})
}

func (a *App) RefreshOnline() {
	async(a, a.Backend.Online, func(list []wsl.Online, e error) {
		if e != nil {
			a.OnlineErr = e.Error()
			a.Online = nil
			return
		}
		a.OnlineErr = ""
		a.Online = list
	})
}

func (a *App) Select(name string) {
	a.Selected = name
	a.ConfTarget = name
	a.ConfText = a.DistroConf[name]
	a.ConfMsg, a.ConfErr = "", ""
}

func (a *App) SelectedDistro() (wsl.Distro, bool) {
	for _, d := range a.Distros {
		if d.Name == a.Selected {
			return d, true
		}
	}
	return wsl.Distro{}, false
}

func (a *App) AskLifecycle(op string, d wsl.Distro) {
	switch op {
	case "stop":
		a.Confirm = &Confirm{Kind: "stop", Distro: d}
	case "restart":
		a.Confirm = &Confirm{Kind: "restart", Distro: d}
	case "shutdown":
		a.Confirm = &Confirm{Kind: "shutdown"}
	case "unregister":
		a.Confirm = &Confirm{Kind: "unregister", Distro: d}
	default:
		a.runLifecycle(op, d)
	}
}

func (a *App) runLifecycle(op string, d wsl.Distro) {
	async(a, func(ctx context.Context) (bool, error) { return true, a.Backend.Lifecycle(ctx, op, d) }, func(_ bool, e error) {
		if e != nil {
			a.Toast = e.Error()
			return
		}
		a.Toast = ""
		a.Refresh()
	})
}

func (a *App) ConfirmRun() {
	c := a.Confirm
	if c == nil {
		return
	}
	if c.Kind == "unregister" && strings.TrimSpace(c.Input) != c.Distro.Name {
		c.Err = a.t("confirm.nameMismatch")
		return
	}
	a.Confirm = nil
	switch c.Kind {
	case "stop", "restart":
		a.runLifecycle(c.Kind, c.Distro)
	case "shutdown":
		a.runLifecycle("shutdown", wsl.Distro{})
	case "unregister":
		a.runLifecycle("unregister", c.Distro)
	case "readconf":
		a.doReadConf(c.Distro)
	case "writeconf":
		a.doWriteConf(c.Distro)
	case "action":
		a.runActionConfirmed(c)
	case "taskcancel":
		if e := a.Tasks.Cancel(c.Input); e != nil {
			a.Toast = e.Error()
		} else {
			a.Toast = a.t("task.cancelHint")
		}
	case "quit":
		if a.OnQuitConfirmed != nil {
			a.OnQuitConfirmed()
		}
	}
}

func (a *App) Launch(kind string, d wsl.Distro, cmd string) {
	async(a, func(ctx context.Context) (bool, error) { return true, a.Backend.Launch(ctx, kind, d, cmd) }, func(_ bool, e error) {
		if e != nil {
			a.Toast = e.Error()
		}
	})
}

func (a *App) Install(name string) {
	if _, e := a.Tasks.Submit(context.Background(), "install:"+name, "install", a.t("install.install")+" "+name, func(ctx context.Context, stage func(string)) error {
		stage("下载并安装")
		return a.Backend.Install(ctx, name)
	}); e != nil {
		a.Toast = e.Error()
	}
	a.invalidate()
}

func (a *App) DoImport() {
	name, dir, archive := strings.TrimSpace(a.ImportName), strings.TrimSpace(a.ImportDir), strings.TrimSpace(a.ImportArchive)
	a.BackupMsg, a.BackupErr = "", ""
	if name == "" || dir == "" || archive == "" {
		a.BackupErr = a.t("backup.needImport")
		return
	}
	if _, e := a.Tasks.Submit(context.Background(), "import:"+name, "import", a.t("backup.import")+" "+name, func(ctx context.Context, stage func(string)) error {
		stage("校验并导入")
		return a.Backend.Import(ctx, name, dir, archive)
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

func (a *App) DoExport() {
	d, ok := a.SelectedDistro()
	if !ok || strings.TrimSpace(a.ExportPath) == "" {
		a.BackupErr = a.t("backup.needExport")
		return
	}
	a.BackupMsg, a.BackupErr = "", ""
	if _, e := a.Tasks.Submit(context.Background(), "export:"+d.Name, "export", a.t("backup.export")+" "+d.Name, func(ctx context.Context, stage func(string)) error {
		stage("导出到 tar")
		return a.Backend.Export(ctx, d, strings.TrimSpace(a.ExportPath))
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

func (a *App) DoClone() {
	d, ok := a.SelectedDistro()
	if !ok || strings.TrimSpace(a.CloneName) == "" || strings.TrimSpace(a.CloneDir) == "" {
		a.BackupErr = a.t("backup.needClone")
		return
	}
	name, dir := strings.TrimSpace(a.CloneName), strings.TrimSpace(a.CloneDir)
	a.BackupMsg, a.BackupErr = "", ""
	if _, e := a.Tasks.Submit(context.Background(), "clone:"+d.Name, "clone", a.t("backup.clone")+" "+d.Name, func(ctx context.Context, stage func(string)) error {
		stage("导出临时 tar")
		return a.Backend.Clone(ctx, d, name, dir)
	}); e != nil {
		a.BackupErr = e.Error()
	}
	a.invalidate()
}

func (a *App) ReadConf() {
	d, ok := a.SelectedDistro()
	if !ok {
		a.ConfErr = "请先选择发行版"
		return
	}
	a.ConfErr, a.ConfMsg = "", ""
	if d.State != wsl.Running {
		a.Confirm = &Confirm{Kind: "readconf", Distro: d}
		return
	}
	a.doReadConf(d)
}

func (a *App) doReadConf(d wsl.Distro) {
	async(a, func(ctx context.Context) (string, error) { return a.Backend.ReadDistroConfig(ctx, d) }, func(s string, e error) {
		if e != nil {
			a.ConfErr = e.Error()
			return
		}
		doc, pe := config.Parse([]byte(s))
		if pe != nil {
			a.ConfErr = pe.Error()
			return
		}
		a.ConfTarget, a.ConfText = d.Name, string(doc.Bytes())
		a.DistroConf[d.Name] = a.ConfText
	})
}

func (a *App) WriteConf() {
	d, ok := a.SelectedDistro()
	if !ok {
		a.ConfErr = "请先选择发行版"
		return
	}
	if _, e := config.Parse([]byte(a.ConfText)); e != nil {
		a.ConfErr = e.Error()
		return
	}
	a.ConfErr, a.ConfMsg = "", ""
	if d.State != wsl.Running {
		a.Confirm = &Confirm{Kind: "writeconf", Distro: d}
		return
	}
	a.doWriteConf(d)
}

func (a *App) doWriteConf(d wsl.Distro) {
	text := a.ConfText
	async(a, func(ctx context.Context) (string, error) { return a.Backend.WriteDistroConfig(ctx, d, text) }, func(backup string, e error) {
		if e != nil {
			a.ConfErr = e.Error()
			return
		}
		a.ConfMsg = a.t("settings.restartHint") + " " + a.t("settings.backupPath", backup)
		a.DistroConf[d.Name] = text
	})
}

func (a *App) SaveSettings() {
	a.Settings.Language = a.Lang
	switch a.ThemeIdx {
	case 1:
		a.Settings.Theme = "light"
	case 2:
		a.Settings.Theme = "dark"
	default:
		a.Settings.Theme = "system"
	}
	n, e := strconv.Atoi(strings.TrimSpace(a.SettingsPoll))
	if e != nil {
		a.SettingsErr = a.t("settings.pollInvalid")
		return
	}
	a.Settings.PollSeconds = n
	if e := a.Settings.Validate(); e != nil {
		a.SettingsErr = e.Error()
		return
	}
	if a.Store != nil {
		if e := a.Store.Save(a.Settings); e != nil {
			a.SettingsErr = e.Error()
			return
		}
	}
	a.SettingsErr = ""
	a.SettingsMsg = a.t("settings.saved")
	a.ApplyTheme()
	if a.RuntimeApply != nil {
		a.RuntimeApply(a.Settings)
	}
}

func (a *App) SaveWSLConfig() {
	if a.WSLConfig == nil {
		a.WSLConfigErr = "尚未加载 .wslconfig"
		return
	}
	doc, e := config.Parse([]byte(a.WSLConfigText))
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	path := a.WSLConfigPath
	if path == "" {
		a.WSLConfigErr = "配置路径为空"
		return
	}
	backup, e := config.SaveFile(path, doc)
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	a.WSLConfig = doc
	a.WSLConfigText = string(doc.Bytes())
	a.WSLConfigErr = ""
	if backup != "" {
		a.WSLConfigMsg = a.t("settings.backupPath", backup)
	} else {
		a.WSLConfigMsg = a.t("settings.saved")
	}
}

func (a *App) LoadWSLConfig() {
	if a.WSLConfigPath == "" {
		a.WSLConfigErr = "配置路径为空"
		return
	}
	doc, exists, e := config.LoadFile(a.WSLConfigPath)
	if e != nil {
		a.WSLConfigErr = e.Error()
		return
	}
	a.WSLConfig = doc
	a.WSLConfigText = string(doc.Bytes())
	if !exists {
		a.WSLConfigMsg = "文件不存在，保存后创建"
	}
}

func (a *App) AddAction() {
	d := a.ActionDraft
	d.Distros = splitList([]string{a.ActionDistrosText})
	d.ID = strings.TrimSpace(d.ID)
	d.Name = strings.TrimSpace(d.Name)
	d.Command = strings.TrimSpace(d.Command)
	if e := d.Validate(); e != nil {
		a.ActionErr = a.t("actions.invalid", e.Error())
		return
	}
	list := a.Actions.List()
	list = append(list, d)
	if e := a.Actions.Save(list); e != nil {
		a.ActionErr = e.Error()
		return
	}
	a.ActionDraft = actions.Action{Scope: "all"}
	a.ActionErr = ""
	a.ActionMsg = a.t("settings.saved")
}

func splitList(in []string) []string {
	if len(in) == 1 {
		in = strings.Split(in[0], ",")
	}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (a *App) DeleteAction(id string) {
	list := a.Actions.List()
	out := list[:0]
	for _, x := range list {
		if x.ID != id {
			out = append(out, x)
		}
	}
	if e := a.Actions.Save(out); e != nil {
		a.ActionErr = e.Error()
	}
}

func (a *App) RunAction(a1 actions.Action, d wsl.Distro) {
	if a1.Confirm {
		a.Confirm = &Confirm{Kind: "action", Distro: d, Input: a1.ID}
		return
	}
	a.execAction(a1, d)
}

func (a *App) runActionConfirmed(c *Confirm) {
	for _, x := range a.Actions.List() {
		if x.ID == c.Input {
			a.execAction(x, c.Distro)
			return
		}
	}
}

func (a *App) execAction(a1 actions.Action, d wsl.Distro) {
	a.ActionErr, a.ActionMsg = "", ""
	async(a, func(ctx context.Context) (string, error) { return a.Backend.RunAction(ctx, a1, d) }, func(out string, e error) {
		if e != nil {
			a.ActionErr = e.Error()
			return
		}
		if out != "" {
			a.ActionMsg = "输出: " + out
		}
	})
}

func (a *App) SaveActionsExport(path string) {
	if !strings.HasPrefix(strings.TrimSpace(path), "/") && !strings.Contains(path, ":\\") {
		a.ActionErr = a.t("backup.badPath")
		return
	}
	if e := a.Actions.ExportTo(strings.TrimSpace(path)); e != nil {
		a.ActionErr = e.Error()
	} else {
		a.ActionMsg = a.t("settings.saved")
	}
}

func (a *App) ImportActions(path string) {
	if e := a.Actions.Import(strings.TrimSpace(path)); e != nil {
		a.ActionErr = e.Error()
	} else {
		a.ActionMsg = a.t("settings.saved")
	}
}

func (a *App) SetLanguage(idx int) {
	a.LangIdx = idx
	if idx == 1 {
		a.Lang = "en"
	} else {
		a.Lang = "zh"
	}
	a.Settings.Language = a.Lang
}

// ApplyResources 只更新已运行发行版；无变化时返回 false，避免无谓重绘。
func (a *App) ApplyResources(res map[string]wsl.Resources, note string) bool {
	if reflect.DeepEqual(a.Resources, res) && a.ResourceNote == note {
		return false
	}
	a.Resources = res
	a.ResourceNote = note
	return true
}

func (a *App) resourceText(d wsl.Distro) string {
	if d.State != wsl.Running {
		return a.t("distro.resourcesUnavailable")
	}
	r, ok := a.Resources[d.Name]
	if !ok {
		return a.t("distro.resourcesUnavailable")
	}
	return a.t("distro.resources", strings.TrimSpace(fmt.Sprintf("%s | %s", r.Memory, r.Disk)))
}

var _ = time.Now
