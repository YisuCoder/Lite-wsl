package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lite-wsl/internal/actions"
	"lite-wsl/internal/app"
	"lite-wsl/internal/config"
	"lite-wsl/internal/platform"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
)

func main() {
	demo := flag.Bool("demo", false, "使用模拟数据预览界面，不访问真实 WSL")
	flag.Parse()

	dataDir, e := mygo.App.Path(mygo.PathUserData)
	if e != nil {
		base, _ := os.UserConfigDir()
		dataDir = filepath.Join(base, "Lite WSL")
	}
	if e := os.MkdirAll(dataDir, 0700); e != nil {
		log.Fatal(e)
	}

	client := wsl.New(platform.ExecRunner{})
	client.Registry = platform.Registrations
	var backend app.Backend = app.Real{Client: client}
	if *demo {
		backend = app.NewDemo()
	}

	acts := actions.NewService(filepath.Join(dataDir, "actions.json"))
	loadErr := acts.Load()
	store := settings.NewStore(dataDir)
	a := app.New(backend, store, acts, tasks.NewManager())
	a.Demo = *demo
	home, _ := os.UserHomeDir()
	a.WSLConfigPath = config.WSLConfigPath(home)
	a.LoadWSLConfig()
	if loadErr != nil {
		a.Toast = loadErr.Error()
	}
	a.ThemeApply = func(name string) {
		switch name {
		case "light":
			mygo.Theme.SetSource(mygo.ThemeLight)
		case "dark":
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
	}
	a.ApplyTheme()

	var poller *app.Poller
	mygo.App.SetName("Lite WSL")
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{Title: "Lite WSL", Width: 1200, Height: 840, Content: ui.View(a.View)})
		a.Dispatch = func(f func()) { win.Update(f) }
		a.Invalidate = win.Invalidate

		var tray *mygo.Tray
		showWindow := func() { win.Show(); win.Focus() }
		a.OnQuitPrompt = showWindow
		setupTray := func() {
			tr, err := a.SetupTray(showWindow, func() {
				if d, ok := a.SelectedDistro(); ok {
					a.Launch("terminal", d, "")
				} else {
					a.Toast = "请先选择发行版"
				}
				win.Invalidate()
			}, func() { a.Refresh(); win.Invalidate() }, func() { a.RequestQuit() })
			if err == nil {
				tray = tr
			}
		}
		setupTray()

		// quitting 区分用户主动退出与普通关窗；退出时 OnClose 不能再拦成托盘。
		var quitting atomic.Bool
		win.OnClose(func(e *mygo.CloseEvent) {
			if shouldHideOnClose(a.Settings.CloseToTray, tray != nil, quitting.Load()) {
				e.PreventDefault()
				win.Hide()
			}
		})
		a.OnQuitConfirmed = func() { quitting.Store(true); mygo.App.Quit() }
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if quitting.Load() {
				return
			}
			if e.SessionEnding {
				quitting.Store(true)
				return
			}
			if a.Tasks == nil || !a.Tasks.BusyAny() {
				quitting.Store(true)
				return
			}
			e.PreventDefault()
			showWindow()
			a.Confirm = &app.Confirm{Kind: "quit"}
			win.Invalidate()
		})
		mygo.App.OnQuitCanceled(func() { quitting.Store(false); a.Confirm = nil; win.Invalidate() })
		mygo.App.OnQuit(func() {
			if poller != nil {
				poller.Stop()
			}
			if tray != nil {
				tray.Destroy()
			}
		})

		a.Refresh()
		every := time.Duration(a.Settings.PollSeconds) * time.Second
		poller = app.NewPoller(every, func(ctx context.Context) (map[string]wsl.Resources, string) {
			ds, e := backend.List(ctx)
			if e != nil {
				return nil, e.Error()
			}
			return app.FetchResources(ctx, backend, ds)
		}, func(res map[string]wsl.Resources, note string) {
			win.Update(func() { a.ApplyResources(res, note) })
		})
		poller.Start(context.Background())
	})
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}

// shouldHideOnClose 只拦截普通关窗；主动退出和系统会话结束时必须放行。
func shouldHideOnClose(closeToTray, trayAvailable, quitting bool) bool {
	return closeToTray && trayAvailable && !quitting
}
