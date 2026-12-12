package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"lite-wsl/internal/i18n"
	"lite-wsl/internal/mirror"
	"lite-wsl/internal/wsl"
)

type mirrorStatus struct {
	Busy     bool
	TaskID   string
	Results  []mirror.Result
	Failures []string
	Progress mirror.Progress
	Error    string
}

func creationKey(name string) string { return "create:" + strings.ToLower(strings.TrimSpace(name)) }

func (a *App) initMirror() {
	a.MirrorConfig = mirror.Defaults()
	dataDir := ""
	if a.Store != nil {
		dataDir = filepath.Dir(a.Store.Path)
		a.MirrorConfigPath = filepath.Join(dataDir, "mirrors.json")
		loaded, err := mirror.Load(a.MirrorConfigPath)
		a.MirrorConfig = loaded
		if err != nil {
			a.MirrorErr = err.Error()
		}
	}
	if dataDir == "" {
		dataDir, _ = os.UserConfigDir()
		dataDir = filepath.Join(dataDir, "Lite WSL")
	}
	if a.MirrorConfig.InstallRoot == "" {
		a.MirrorConfig.InstallRoot = filepath.Join(dataDir, "distros")
	}
	a.MirrorConfigText = a.MirrorConfig.JSON()
	a.MirrorCaretTop = true
	a.InstallTab = 1
	a.MirrorName = "Ubuntu-24.04"
	a.MirrorDir = filepath.Join(a.MirrorConfig.InstallRoot, a.MirrorName)
}

func (a *App) mirrorSnapshot() mirrorStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.mirrorState
	s.Results = append([]mirror.Result(nil), s.Results...)
	s.Failures = append([]string(nil), s.Failures...)
	return s
}

func (a *App) changeMirror(change func(*mirrorStatus)) {
	a.mu.Lock()
	change(&a.mirrorState)
	a.mu.Unlock()
	a.invalidate()
}

func (a *App) SaveMirrorConfig() {
	if a.mirrorSnapshot().Busy {
		return
	}
	config, err := mirror.Parse(a.MirrorConfigText)
	if err == nil && !isAbsPath(config.InstallRoot) {
		err = errors.New(a.t("mirror.rootRequired"))
	}
	if err == nil && a.MirrorConfigPath != "" {
		err = mirror.Save(a.MirrorConfigPath, config)
	}
	if err != nil {
		a.MirrorErr = err.Error()
		return
	}
	oldDefault := filepath.Join(a.MirrorConfig.InstallRoot, a.MirrorName)
	if a.MirrorDir == "" || a.MirrorDir == oldDefault {
		a.MirrorDir = filepath.Join(config.InstallRoot, a.MirrorName)
	}
	a.MirrorConfig = config
	a.MirrorErr, a.MirrorMsg = "", a.t("settings.saved")
	a.changeMirror(func(s *mirrorStatus) { *s = mirrorStatus{} })
}

func (a *App) runMirror(install bool) {
	if a.mirrorSnapshot().Busy {
		return
	}
	config := a.MirrorConfig.Clone()
	if err := config.Validate(); err != nil {
		a.MirrorErr = err.Error()
		return
	}
	enabled := false
	for _, source := range config.Sources {
		enabled = enabled || source.Enabled
	}
	if !enabled {
		a.MirrorErr = a.t("mirror.noEnabled")
		return
	}
	name, dir := strings.TrimSpace(a.MirrorName), strings.TrimSpace(a.MirrorDir)
	if install {
		if err := wsl.ValidateName(name); err != nil {
			a.MirrorErr = err.Error()
			return
		}
		if !isAbsPath(dir) {
			a.MirrorErr = a.t("mirror.rootRequired")
			return
		}
	}
	a.MirrorErr, a.MirrorMsg = "", ""
	key, kind, title := "mirror-probe", "mirror-probe", a.t("mirror.probe")
	if install {
		key, kind, title = creationKey(name), "mirror-install", a.t("mirror.install")+" "+name
	}
	lang := a.Lang
	d := a.MirrorDownloader
	if d == nil {
		d = mirror.New(nil)
	}
	backend := a.Backend
	a.changeMirror(func(s *mirrorStatus) { *s = mirrorStatus{Busy: true, Progress: mirror.Progress{Phase: "probing"}} })
	taskID, err := a.Tasks.Submit(a.taskContext(), key, kind, title, func(ctx context.Context, stage func(string)) (resultErr error) {
		defer func() {
			a.changeMirror(func(s *mirrorStatus) {
				s.Busy = false
				if resultErr != nil {
					s.Error = resultErr.Error()
					s.Progress.Phase = "failed"
					if errors.Is(resultErr, context.Canceled) {
						s.Progress.Phase = "canceled"
					}
				}
			})
		}()
		onResult := func(r mirror.Result) {
			a.changeMirror(func(s *mirrorStatus) { s.Results = append(s.Results, r) })
		}
		onProgress := func(p mirror.Progress) {
			a.changeMirror(func(s *mirrorStatus) {
				if p.Source == "" {
					p.Source = s.Progress.Source
				}
				s.Progress = p
				if p.Phase == "fallback" {
					s.Failures = append(s.Failures, p.Message)
				}
			})
			if p.Phase == "downloading" || p.Phase == "verified" {
				a.Tasks.SetBytes(key, p.Done, p.Total)
			}
			text := i18n.T(lang, "mirror.phase."+p.Phase)
			if p.Source != "" {
				text += " · " + p.Source
			}
			if p.Message != "" {
				text += " · " + p.Message
			}
			stage(text)
		}
		if !install {
			onProgress(mirror.Progress{Phase: "probing"})
			results := d.Probe(ctx, config.Sources, onResult)
			if err := ctx.Err(); err != nil {
				return err
			}
			if len(mirror.Rank(results)) == 0 {
				return errors.New(i18n.T(lang, "mirror.unreachable"))
			}
			onProgress(mirror.Progress{Phase: "probed", Source: mirror.Rank(results)[0].Source.Name})
			return nil
		}
		if preflight, ok := backend.(interface {
			ValidateImportTarget(context.Context, string, string) error
		}); ok {
			if err := preflight.ValidateImportTarget(ctx, name, dir); err != nil {
				return err
			}
		}
		return d.Install(ctx, config, "", func(ctx context.Context, archive string) error {
			return backend.Import(ctx, name, dir, archive)
		}, onResult, onProgress)
	})
	if err != nil {
		a.changeMirror(func(s *mirrorStatus) { s.Busy = false; s.Error = err.Error() })
		return
	}
	a.changeMirror(func(s *mirrorStatus) { s.TaskID = taskID })
}

func (a *App) ProbeMirrors()       { a.runMirror(false) }
func (a *App) InstallFromMirrors() { a.runMirror(true) }
