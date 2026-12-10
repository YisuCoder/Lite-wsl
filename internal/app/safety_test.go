package app

import (
	"context"
	"errors"
	"lite-wsl/internal/wsl"
	"testing"
	"time"
)

func TestStopCancelsFetchWithoutWaitingForUI(t *testing.T) {
	entered := make(chan struct{})
	canceled := make(chan struct{})
	release := make(chan struct{})
	applied := make(chan struct{}, 1)
	p := NewPoller(time.Hour, func(ctx context.Context) (map[string]wsl.Resources, string) {
		close(entered)
		<-ctx.Done()
		close(canceled)
		<-release
		return nil, "late"
	}, func(map[string]wsl.Resources, string) { applied <- struct{}{} })
	p.Start(context.Background())
	<-entered
	returned := make(chan struct{})
	go func() { p.Stop(); close(returned) }()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("Stop 阻塞 UI")
	}
	<-canceled
	close(release)
	<-p.Done()
	select {
	case <-applied:
		t.Fatal("停止后仍提交了结果")
	default:
	}
}
func TestSnapshotUpdatesStatesAndAvoidsUnchangedRedraw(t *testing.T) {
	a := previewApp(t)
	s := Snapshot{Distros: []wsl.Distro{{Name: "Ubuntu", State: wsl.Stopped, Default: false}, {Name: "Debian", State: wsl.Running, Default: true}}, Resources: map[string]wsl.Resources{}}
	if !a.ApplySnapshot(s) {
		t.Fatal("新状态未应用")
	}
	if a.Distros[0].State != wsl.Stopped || !a.Distros[1].Default {
		t.Fatal("列表/默认项未同步")
	}
	if a.ApplySnapshot(s) {
		t.Fatal("无变化仍要求重绘")
	}
}

type changingConfig struct {
	*fakeBackend
	text string
	fail bool
}

func (b *changingConfig) ReadDistroConfig(context.Context, wsl.Distro) (string, error) {
	if b.fail {
		return "", errors.New("读取失败")
	}
	return b.text, nil
}
func TestConfigRequiresLoadedIdentityAndDetectsConflict(t *testing.T) {
	fb := &fakeBackend{distros: []wsl.Distro{{Name: "Ubuntu", ID: "A", State: wsl.Running}, {Name: "Debian", ID: "B", State: wsl.Running}}}
	a, _ := newTestApp(t, fb)
	b := &changingConfig{fakeBackend: fb, text: "[boot]\nsystemd=true"}
	a.Backend = b
	a.Select("Ubuntu")
	a.WriteConf()
	if len(fb.callsOf("writeconf")) > 0 || a.ConfErr == "" {
		t.Fatal("未读取就允许写入")
	}
	a.ReadConf()
	if !a.ConfLoaded {
		t.Fatal("读取未就绪")
	}
	a.ConfText = "[boot]\nsystemd=false"
	b.text = "[boot]\nsystemd=true\n# external"
	a.WriteConf()
	if len(fb.callsOf("writeconf")) > 0 || a.ConfLoaded {
		t.Fatal("冲突未拒绝")
	}
	a.ReadConf()
	a.Select("Debian")
	if a.ConfLoaded {
		t.Fatal("切换目标未使配置失效")
	}
	a.ReadConf()
	a.ConfText = ""
	a.WriteConf()
	if a.Confirm == nil || a.Confirm.Kind != "clearconf" {
		t.Fatal("清空未要求确认")
	}
}
