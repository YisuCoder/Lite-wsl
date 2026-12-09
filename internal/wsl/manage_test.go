package wsl

import (
	"context"
	"errors"
	"lite-wsl/internal/platform"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const allHelp = "--distribution-id --manage --move --resize --set-default-user --set-version"

func stoppedList(version string) []platform.Result {
	return []platform.Result{ok("Ubuntu\n"), ok("* Ubuntu Stopped " + version + "\n"), ok("")}
}
func TestProbeAcceptsActualNonzeroHelp(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{{Stdout: []byte(allHelp), ExitCode: 255}}, errs: []error{errors.New("exit status 255")}}
	c := New(f)
	caps, e := c.Probe(context.Background())
	if e != nil || !caps.Move || !caps.Resize || !caps.Convert || !caps.DistributionID {
		t.Fatalf("%+v %v", caps, e)
	}
}
func TestManagementContracts(t *testing.T) {
	for _, tc := range []struct{ op, value, flag string }{{"resize", "256GB", "--resize"}, {"user", "alice", "--set-default-user"}, {"version", "1", "--set-version"}} {
		t.Run(tc.op, func(t *testing.T) {
			replies := []platform.Result{ok(allHelp)}
			replies = append(replies, stoppedList("2")...)
			replies = append(replies, ok(""))
			if tc.op == "version" {
				replies = append(replies, stoppedList("1")...)
			}
			f := &fakeRunner{replies: replies}
			c := New(f)
			if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, tc.op, tc.value); e != nil {
				t.Fatal(e)
			}
			found := false
			for _, r := range f.calls {
				if strings.Contains(strings.Join(r.Args, "|"), tc.flag) {
					found = true
					if r.Args[len(r.Args)-1] != tc.value {
						t.Fatalf("%q", r.Args)
					}
				}
			}
			if !found {
				t.Fatal("没有执行管理命令")
			}
		})
	}
}
func TestMoveChecksPathAndVerifiesRegistry(t *testing.T) {
	target := filepath.Join(t.TempDir(), "Moved")
	replies := []platform.Result{ok(allHelp)}
	replies = append(replies, stoppedList("2")...)
	replies = append(replies, ok(""))
	replies = append(replies, stoppedList("2")...)
	f := &fakeRunner{replies: replies}
	c := New(f)
	n := 0
	c.Registry = func() ([]platform.Registration, error) {
		n++
		path := "old"
		if n > 1 {
			path = target
		}
		return []platform.Registration{{Name: "Ubuntu", ID: "id", Path: path}}, nil
	}
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu", ID: "id"}, "move", target); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(target); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("模拟测试不应创建真实安装目录")
	}
}
func TestManagementRejectsUnsupportedAndRunningResize(t *testing.T) {
	c := New(&fakeRunner{replies: []platform.Result{ok("--list --help")}})
	if c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", "1TB") == nil {
		t.Fatal("不支持选项仍执行")
	}
	f := &fakeRunner{replies: []platform.Result{ok(allHelp), ok("Ubuntu\nOther\n"), ok("Ubuntu Stopped 2\nOther Running 2\n"), ok("Other\n")}}
	c = New(f)
	if e := c.Manage(context.Background(), Distro{Name: "Ubuntu"}, "resize", "128GB"); e == nil || !strings.Contains(e.Error(), "关闭所有") {
		t.Fatalf("%v", e)
	}
	for _, r := range f.calls {
		if len(r.Args) > 0 && r.Args[0] == "--manage" {
			t.Fatal("尚有运行发行版时执行扩容")
		}
	}
}
func TestDetailsVHDAndOSDoesNotStartStopped(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "ext4.vhdx"), []byte("fake-vhd"), 0600); e != nil {
		t.Fatal(e)
	}
	c := New(&fakeRunner{replies: []platform.Result{ok("WSL version: 3.0.5")}})
	info, e := c.Details(context.Background(), Distro{Name: "Ubuntu", ID: "id", Path: dir})
	if e != nil || !info.VHDKnown || info.VHDBytes != 8 {
		t.Fatalf("%+v %v", info, e)
	}
	f := &fakeRunner{replies: stoppedList("2")}
	c = New(f)
	if _, e := c.SystemInfo(context.Background(), Distro{Name: "Ubuntu"}); e == nil {
		t.Fatal("不应启动停止态查询系统")
	}
	if len(f.calls) != 3 {
		t.Fatal("额外执行了 Linux 命令")
	}
}

type helpGate struct{ entered, release chan struct{} }

func (g *helpGate) Run(context.Context, platform.Request) (platform.Result, error) {
	close(g.entered)
	<-g.release
	return ok(allHelp), nil
}
func TestLauncherSettingsDoNotWaitForHelpIO(t *testing.T) {
	g := &helpGate{make(chan struct{}), make(chan struct{})}
	c := New(g)
	finished := make(chan struct{})
	go func() { c.Probe(context.Background()); close(finished) }()
	<-g.entered
	configured := make(chan struct{})
	go func() { c.ConfigureLaunchers("wt", "code"); close(configured) }()
	select {
	case <-configured:
	case <-time.After(time.Second):
		close(g.release)
		t.Fatal("应用设置被后台帮助 IO 锁阻塞")
	}
	close(g.release)
	<-finished
}
