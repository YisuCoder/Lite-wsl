package app

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/i18n"
	"lite-wsl/internal/mirror"
	"lite-wsl/internal/theme"
)

func probedResults() []mirror.Result {
	return []mirror.Result{
		{Source: mirror.Source{ID: "ustc", Name: "USTC"}, Latency: 241 * time.Millisecond, BytesPerSecond: 2.03 * (1 << 20), Size: 341 << 20},
		{Source: mirror.Source{ID: "sjtu", Name: "SJTUG"}, Latency: 493 * time.Millisecond, BytesPerSecond: 1.49 * (1 << 20), Size: 341 << 20},
		{Source: mirror.Source{ID: "official", Name: "Ubuntu official"}, Error: "context deadline exceeded"},
		{Source: mirror.Source{ID: "tuna", Name: "TUNA"}, Error: "HTTP 403"},
	}
}

// galleryTask 让状态栏与任务活动显示真实的运行中任务，而不是空任务记录。
func galleryTask(a *App, phase, source string, done, total int64) {
	stage := i18n.T(a.Lang, "mirror.phase."+phase)
	if source != "" {
		stage += " · " + source
	}
	ready := make(chan struct{})
	_, _ = a.Tasks.Submit(context.Background(), "gallery", "mirror-install", "Ubuntu-24.04", func(ctx context.Context, setStage func(string)) error {
		setStage(stage)
		close(ready)
		<-ctx.Done()
		return ctx.Err()
	})
	<-ready
	a.Tasks.SetBytes("gallery", done, total)
}

type galleryScene struct {
	name    string
	w, h    int
	scale   float32
	reduced bool
	apply   func(*App)
}

// LITE_WSL_GALLERY_DIR renders the shipping views at real device scales so a
// Windows run can inspect 100%/125%/150% text metrics and reduced-motion frames.
func TestGalleryAtDeviceScales(t *testing.T) {
	dir := os.Getenv("LITE_WSL_GALLERY_DIR")
	if dir == "" {
		t.Skip("set LITE_WSL_GALLERY_DIR to render device-scale evidence")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	scenes := []galleryScene{
		{name: "home", w: 1220, h: 800},
		{name: "mirror", w: 1220, h: 800, apply: func(a *App) { a.Page, a.InstallTab = "install", 1 }},
		{name: "mirror-progress", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.MirrorConfig.Sources[0].Enabled = false
			a.changeMirror(func(s *mirrorStatus) {
				s.Busy, s.TaskID = true, "gallery"
				s.Progress = mirror.Progress{Phase: "downloading", Source: "USTC", Done: 96 << 20, Total: 341 << 20}
				s.Failures = []string{"TUNA: HTTP 403"}
				s.Results = probedResults()
			})
			galleryTask(a, "downloading", "USTC", 96<<20, 341<<20)
		}},
		{name: "mirror-probed", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.changeMirror(func(s *mirrorStatus) {
				s.Progress = mirror.Progress{Phase: "probed", Source: "USTC"}
				s.Results = probedResults()
			})
		}},
		{name: "mirror-unknown-length", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.changeMirror(func(s *mirrorStatus) {
				s.Busy, s.TaskID = true, "gallery-unknown"
				s.Progress = mirror.Progress{Phase: "downloading", Source: "SJTUG", Done: 27 << 20}
				s.Results = probedResults()
			})
			galleryTask(a, "downloading", "SJTUG", 27<<20, 0)
		}},
		{name: "mirror-importing", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.changeMirror(func(s *mirrorStatus) {
				s.Busy, s.TaskID = true, "gallery-import"
				s.Progress = mirror.Progress{Phase: "importing", Source: "USTC", Done: 341 << 20, Total: 341 << 20}
				s.Results = probedResults()
				s.Failures = []string{"TUNA: HTTP 403"}
			})
			galleryTask(a, "importing", "", 341<<20, 341<<20)
		}},
		{name: "mirror-done", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.changeMirror(func(s *mirrorStatus) {
				s.Progress = mirror.Progress{Phase: "done", Source: "USTC", Done: 341 << 20, Total: 341 << 20}
				s.Results = probedResults()
				s.Failures = []string{"TUNA: HTTP 403"}
			})
		}},
		{name: "mirror-failed", w: 1220, h: 800, apply: func(a *App) {
			a.Page, a.InstallTab = "install", 1
			a.changeMirror(func(s *mirrorStatus) {
				s.Progress = mirror.Progress{Phase: "failed"}
				s.Results = probedResults()
				s.Error = "no reachable mirror; check probe results"
			})
		}},
		{name: "activity", w: 1000, h: 700, apply: func(a *App) {
			a.Page = "activity"
			ready := make(chan struct{})
			_, _ = a.Tasks.Submit(context.Background(), "gallery", "mirror-install", "Ubuntu-24.04", func(ctx context.Context, stage func(string)) error {
				stage("正在下载镜像 · USTC")
				close(ready)
				<-ctx.Done()
				return ctx.Err()
			})
			<-ready
			a.Tasks.SetBytes("gallery", 96<<20, 341<<20)
		}},
		{name: "settings", w: 1000, h: 700, apply: func(a *App) { a.Page = "settings" }},
		{name: "mirror-760", w: 760, h: 600, apply: func(a *App) { a.Page, a.InstallTab, a.SidebarCollapsed = "install", 1, true }},
		{name: "settings-mirror", w: 1000, h: 700, apply: func(a *App) { a.Page = "settings"; a.SettingsTab = 4 }},
		{name: "settings-760", w: 760, h: 600, apply: func(a *App) { a.Page, a.SidebarCollapsed = "settings", true }},
	}
	for _, scene := range scenes {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for _, cfg := range []struct{ theme, lang string }{{"dark", "zh"}, {"light", "en"}} {
				for _, reduced := range []bool{false, true} {
					if reduced && scale != 1.5 {
						continue
					}
					name := fmt.Sprintf("%s-%s-%s-%gx%s", scene.name, cfg.theme, cfg.lang, scale, map[bool]string{false: "motion", true: "reduced"}[reduced])
					t.Run(name, func(t *testing.T) {
						a := previewApp(t)
						a.Lang = cfg.lang
						a.SetThemeID(cfg.theme)
						if scene.apply != nil {
							scene.apply(a)
						}
						opts := ui.TesterOptions{Dark: theme.IsDark(cfg.theme, false), Preferences: ui.Preferences{ReduceMotion: reduced}}
						tt := ui.NewTesterWith(a.View, scene.w, scene.h, opts)
						tt.SetScale(scale)
						tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
						tt.Frame()
						path := filepath.Join(dir, name+".png")
						f, err := os.Create(path)
						if err != nil {
							t.Fatal(err)
						}
						defer f.Close()
						if err := png.Encode(f, tt.Image()); err != nil {
							t.Fatal(err)
						}
					})
				}
			}
		}
	}
}
