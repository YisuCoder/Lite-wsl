package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/mirror"
	"lite-wsl/internal/tasks"
)

func mirrorFixture(t *testing.T, a *App, server *httptest.Server, payload []byte) {
	t.Helper()
	hash := sha256.Sum256(payload)
	a.MirrorConfig = mirror.Config{Image: "Test rootfs", SHA256: hex.EncodeToString(hash[:]), InstallRoot: t.TempDir(), Sources: []mirror.Source{
		{ID: "first", Name: "First", URL: server.URL + "/first", Enabled: true},
		{ID: "second", Name: "Second", URL: server.URL + "/second", Enabled: true},
	}}
	a.MirrorDownloader = mirror.New(server.Client())
	a.MirrorName = "Mirror-New"
	a.MirrorDir = filepath.Join(a.MirrorConfig.InstallRoot, a.MirrorName)
}

func waitMirror(t *testing.T, a *App, id string, state tasks.State) tasks.Task {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if task, ok := a.Tasks.Task(id); ok && task.State == state {
			return task
		}
		time.Sleep(5 * time.Millisecond)
	}
	task, _ := a.Tasks.Task(id)
	t.Fatalf("mirror task %s did not reach %s: %+v", id, state, task)
	return tasks.Task{}
}

func TestMirrorControllerDownloadsBeforeSingleImport(t *testing.T) {
	payload := []byte(strings.Repeat("rootfs-fixture", 300))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			if r.URL.Path == "/second" {
				time.Sleep(20 * time.Millisecond)
			}
			w.Write(payload)
			return
		}
		if r.URL.Path == "/first" {
			w.Write([]byte("checksum failure"))
			return
		}
		w.Write(payload)
	}))
	defer server.Close()
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	mirrorFixture(t, a, server, payload)
	a.InstallFromMirrors()
	task := waitMirror(t, a, a.mirrorSnapshot().TaskID, tasks.Succeeded)
	calls := fb.callsOf("import")
	if len(calls) != 1 || calls[0].target != "Mirror-New" || len(fb.callsOf("install")) != 0 {
		t.Fatalf("mirror path must import once, not invoke WSL catalog install: %+v", calls)
	}
	if task.BytesDone != int64(len(payload)) || task.BytesTotal != task.BytesDone {
		t.Fatalf("download bytes were not retained in activity: %+v", task)
	}
	archive := strings.SplitN(calls[0].detail, "|", 2)[1]
	if _, err := os.Stat(archive); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("completed import left a temporary download")
	}
	if a.mirrorSnapshot().Busy || a.mirrorSnapshot().Progress.Phase != "done" {
		t.Fatal("completion was not applied to the mirror page")
	}
}

func TestMirrorCreationMutexAlsoBlocksOfficialAndTarImport(t *testing.T) {
	entered := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	mirrorFixture(t, a, server, []byte("rootfs"))
	a.InstallFromMirrors()
	id := a.mirrorSnapshot().TaskID
	<-entered
	a.Install(strings.ToUpper(a.MirrorName))
	a.ImportName, a.ImportDir, a.ImportArchive = a.MirrorName, a.MirrorDir, "test.tar"
	a.DoImport()
	if len(fb.callsOf("install")) != 0 || len(fb.callsOf("import")) != 0 || a.BackupErr == "" {
		t.Fatal("one target must share a creation lock across every install method")
	}
	if err := a.Tasks.Cancel(id); err != nil {
		t.Fatal(err)
	}
	waitMirror(t, a, id, tasks.Canceled)
	if a.mirrorSnapshot().Busy {
		t.Fatal("cancel did not release mirror UI busy state")
	}
}

type mirrorPreflightFailure struct{ *fakeBackend }

func (b mirrorPreflightFailure) ValidateImportTarget(context.Context, string, string) error {
	return errors.New("target already occupied")
}

func TestMirrorPreflightRunsBeforeAnyNetwork(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	defer server.Close()
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	a.Backend = mirrorPreflightFailure{fb}
	mirrorFixture(t, a, server, []byte("rootfs"))
	a.InstallFromMirrors()
	waitMirror(t, a, a.mirrorSnapshot().TaskID, tasks.Failed)
	if requests.Load() != 0 || len(fb.callsOf("import")) != 0 {
		t.Fatal("occupied targets must be rejected before downloading")
	}
}

func TestMirrorConfigurationIsSeparateFromUnsavedSettings(t *testing.T) {
	a := previewApp(t)
	original, err := a.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	a.Settings.CloseToTray = !original.CloseToTray
	a.SettingsPoll = "invalid draft"
	config := a.MirrorConfig.Clone()
	config.Sources[0].Enabled = false
	a.MirrorConfigText = config.JSON()
	a.SaveMirrorConfig()
	loaded, err := mirror.Load(a.MirrorConfigPath)
	if err != nil || loaded.Sources[0].Enabled {
		t.Fatalf("mirror configuration not saved: %v", err)
	}
	settings, err := a.Store.Load()
	if err != nil || settings != original {
		t.Fatal("saving sources unexpectedly committed general settings drafts")
	}
}

func TestMirrorPageShowsMeasuredProgressWithoutInventingPercent(t *testing.T) {
	a := previewApp(t)
	a.Page, a.InstallTab = "install", 1
	a.changeMirror(func(s *mirrorStatus) {
		s.Busy = true
		s.Progress = mirror.Progress{Phase: "downloading", Source: "USTC", Done: 1 << 20, Total: -1}
	})
	tt := ui.NewTester(a.View, 800, 600)
	if !tt.HasText("正在下载镜像") || !tt.HasText("1.0 MiB") || strings.Contains(texts(tt), "%") {
		t.Fatalf("unknown-length progress should show bytes, not percentage: %s", texts(tt))
	}
}

func TestMirrorSourceSwitchUpdatesDraftConfiguration(t *testing.T) {
	a := previewApp(t)
	a.Page, a.InstallTab = "install", 1
	id := a.MirrorConfig.Sources[1].Name
	tt := ui.NewTester(a.View, 1200, 1600)
	r, ok := tt.Find(id)
	if !ok {
		t.Fatal("source row is not rendered")
	}
	tt.ClickAt(1150, r.Y+r.H/2)
	tt.Frame()
	if a.MirrorConfig.Sources[1].Enabled || !strings.Contains(a.MirrorConfigText, `"enabled": false`) {
		t.Fatalf("switch did not update the editable draft: %s", a.MirrorConfigText)
	}
	saved, err := mirror.Load(a.MirrorConfigPath)
	if err != nil || !saved.Sources[1].Enabled {
		t.Fatal("toggling in the page must not write the configuration without Save")
	}
}

func TestMirrorPageKeepsFallbackHistoryAndDropsCancelHintWhenIdle(t *testing.T) {
	a := previewApp(t)
	a.Page, a.InstallTab = "install", 1
	a.changeMirror(func(s *mirrorStatus) {
		s.Progress = mirror.Progress{Phase: "done", Source: "USTC", Done: 341 << 20, Total: 341 << 20}
		s.Failures = []string{"https://mirror.sjtu.edu.cn/…: HTTP 502"}
	})
	tt := ui.NewTester(a.View, 1000, 900)
	if !tt.HasText("该源下载失败，已尝试后续源 · https://mirror.sjtu.edu.cn/…: HTTP 502") {
		t.Fatalf("fallback history disappeared: %s", texts(tt))
	}
	if tt.HasText("取消可停止测速与下载；进入导入阶段后只取消客户端等待，可能保留临时归档供 WSL 继续读取。") {
		t.Fatal("idle page still offers cancel instructions")
	}
	if !tt.HasText("已写入 341.0 MiB") {
		t.Fatalf("finished size is missing: %s", texts(tt))
	}
}

func TestMirrorEditorReturnsToTopAndResetStatesItsEffect(t *testing.T) {
	a := previewApp(t)
	a.OpenSettings()
	a.Page, a.SettingsTab = "settings", 4
	tt := ui.NewTester(a.View, 1000, 900)
	tt.Frame()
	if a.MirrorCaretTop {
		t.Fatal("the caret flag must be consumed once the editor rendered")
	}
	// 回顶请求是一次性的：点击重置后由紧接着的一次渲染消费，并留下可长期存在的说明文案。
	// 渲染结果（JSON 首行可见）由 gallery 截图与产品经理复核确认，这里守住状态契约。
	if err := tt.Click("填入内置配置"); err != nil {
		t.Fatal(err)
	}
	if a.MirrorMsg != a.t("mirror.resetNotice") {
		t.Fatalf("reset must state that saving applies it: %q", a.MirrorMsg)
	}
	if a.MirrorCaretTop {
		t.Fatal("the reset request should be consumed by the following render")
	}
	if !strings.Contains(a.MirrorConfigText, mirror.Defaults().Sources[0].URL) {
		t.Fatal("built-in sources were not filled into the draft")
	}
	if err := tt.Click("外观"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("镜像源配置"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsTab != 4 {
		t.Fatal("did not return to the mirror category")
	}
	if a.MirrorCaretTop {
		t.Fatal("the category switch request should be consumed by its render")
	}
}
