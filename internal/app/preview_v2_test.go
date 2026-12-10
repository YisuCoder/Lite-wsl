package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkbenchV2Previews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("显式指定预览目录后导出 PNG")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	render := func(t *testing.T, name string, a *App, w, h int, dark bool) {
		tt := ui.NewTesterWith(a.View, w, h, ui.TesterOptions{Dark: dark})
		tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
		f, e := os.Create(filepath.Join(dir, name+".png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(f, tt.Image()); e != nil {
			f.Close()
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	fixture := func(t *testing.T, n int) *App {
		a := previewApp(t)
		a.Settings.Theme = "system"
		fb := a.Backend.(*fakeBackend)
		fb.distros = nil
		r := a.Resources["Ubuntu"]
		a.Resources = map[string]wsl.Resources{}
		for i := 0; i < n; i++ {
			name := "Ubuntu"
			if i > 0 {
				name = fmt.Sprintf("Development-Workspace-With-A-Long-Name-%02d", i)
			}
			state := wsl.Stopped
			if i%2 == 0 {
				state = wsl.Running
				a.Resources[name] = r
			}
			fb.distros = append(fb.distros, wsl.Distro{Name: name, ID: fmt.Sprintf("{demo-%03d}", i), Path: `D:\WSL\` + name, State: state, Version: 2, Default: i == 0})
		}
		a.Refresh()
		a.RebuildResourceLabels()
		a.Backend = advancedFake{fb}
		return a
	}
	for _, n := range []int{1, 10, 50} {
		for _, lang := range []string{"zh", "en"} {
			for _, dark := range []bool{false, true} {
				for _, size := range [][2]int{{800, 600}, {1200, 840}} {
					theme := "light"
					if dark {
						theme = "dark"
					}
					name := fmt.Sprintf("workbench-%d-%s-%s-%dx%d", n, lang, theme, size[0], size[1])
					t.Run(name, func(t *testing.T) {
						a := fixture(t, n)
						if lang == "en" {
							a.SetLanguage(1)
						}
						if dark {
							a.Settings.Theme = "dark"
						} else {
							a.Settings.Theme = "light"
						}
						a.ThemeIdx = themeIndex(a.Settings.Theme)
						if size[0] >= 1100 {
							a.Select("Ubuntu")
							a.DetailOpen = true
						}
						render(t, name, a, size[0], size[1], dark)
					})
				}
			}
		}
	}
	for _, state := range []string{"empty", "loading", "error", "task-running", "task-failed", "confirmation", "narrow-detail", "config", "management"} {
		t.Run(state, func(t *testing.T) {
			a := fixture(t, 10)
			switch state {
			case "empty":
				a.Distros = nil
			case "loading":
				a.Distros = nil
				a.Loading = true
			case "error":
				a.ListErr = "模拟错误：权限不足 (0x80070005)"
			case "task-running":
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				a.Tasks.Submit(ctx, "preview", "import", "模拟导入任务", func(ctx context.Context, stage func(string)) error {
					stage("导入中；仅测试夹具")
					<-ctx.Done()
					return ctx.Err()
				})
				waitTask(t, a, tasks.Running)
				a.Page = "activity"
			case "task-failed":
				a.Tasks.Submit(context.Background(), "preview", "export", "模拟导出任务", func(context.Context, func(string)) error {
					return errors.New("磁盘空间不足：模拟错误原文")
				})
				waitTask(t, a, tasks.Failed)
				a.Page = "activity"
			case "confirmation":
				a.AskLifecycle("unregister", a.Distros[0])
			case "narrow-detail":
				a.Select("Ubuntu")
				a.DetailOpen = true
			case "config":
				a.Select("Ubuntu")
				a.DetailOpen = true
				a.DetailTab = 1
				a.ConfAdvanced = true
				a.doReadConf(a.Distros[0])
			case "management":
				a.Select("Ubuntu")
				a.DetailOpen = true
				a.DetailTab = 2
			}
			w, h := 1200, 840
			if state == "narrow-detail" {
				w, h = 800, 600
			}
			render(t, "state-"+state, a, w, h, true)
		})
	}
}
func TestLargeListBuildsOnlyVisibleRows(t *testing.T) {
	a := benchmarkApp(200)
	tt := ui.NewTester(a.View, 1200, 840)
	first, last := a.DistroList.Visible()
	if last-first > 35 {
		t.Fatalf("可见区域构建过多行: %d..%d", first, last)
	}
	if tt.HasText("Ubuntu-Development-199") {
		t.Fatal("未裁剪不可见行")
	}
}
