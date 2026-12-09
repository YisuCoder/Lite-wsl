package wsl

import (
	"context"
	"encoding/binary"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"os/exec"

	"lite-wsl/internal/platform"
)

type fakeRunner struct {
	mu      sync.Mutex
	calls   []platform.Request
	replies []platform.Result
	errs    []error
	wait    bool
}

func (f *fakeRunner) Run(ctx context.Context, r platform.Request) (platform.Result, error) {
	f.mu.Lock()
	f.calls = append(f.calls, r)
	i := len(f.calls) - 1
	var rep platform.Result
	var err error
	if i < len(f.replies) {
		rep = f.replies[i]
	}
	if i < len(f.errs) {
		err = f.errs[i]
	}
	wait := f.wait
	f.mu.Unlock()
	if wait {
		select {
		case <-ctx.Done():
			return platform.Result{ExitCode: -1}, ctx.Err()
		}
	}
	return rep, err
}
func (f *fakeRunner) last() platform.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[len(f.calls)-1]
}
func ok(s string) platform.Result { return platform.Result{Stdout: []byte(s)} }
func utf16le(s string) []byte {
	b := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

func TestDecodeUTF16Chinese(t *testing.T) {
	raw := utf16le("  名称  状态  版本\r\n* Ubuntu  运行中  2\r\n")
	if got := Decode(raw); !strings.Contains(got, "运行中") || strings.ContainsRune(got, '\ufeff') {
		t.Fatalf("got %q", got)
	}
	if got := Decode([]byte("\xef\xbb\xbfUbuntu")); got != "Ubuntu" {
		t.Fatalf("bom %q", got)
	}
	if got := Decode([]byte("中文")); got != "中文" {
		t.Fatalf("utf8 %q", got)
	}
}

func TestParseVerboseLocalizedAndSpaces(t *testing.T) {
	out := "  NAME                   STATE           VERSION\r\n* My Ubuntu 24.04        Running         2\r\n  docker-desktop         Stopped         2\r\n  legacy                 Installing      1\r\n"
	ds := ParseVerbose(out)
	if len(ds) != 3 {
		t.Fatalf("got %+v", ds)
	}
	if ds[0].Name != "My Ubuntu 24.04" || !ds[0].Default || ds[0].State != Running {
		t.Fatalf("first %+v", ds[0])
	}
	if ds[2].State != Transition {
		t.Fatalf("transition %+v", ds[2])
	}
	if got := Names("\r\n  Ubuntu  \r\n\r\n"); len(got) != 1 || got[0] != "Ubuntu" {
		t.Fatalf("names %q", got)
	}
	if got := ParseOnline("NAME  FRIENDLY NAME\r\nUbuntu  Ubuntu 24.04\r\n"); len(got) != 1 || got[0].Name != "Ubuntu" {
		t.Fatalf("online %+v", got)
	}
}

func TestListMergeRegistryAndEmpty(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{platform.Result{Stdout: utf16le("Ubuntu\r\n")}, ok("* Ubuntu  Running  2\r\n"), ok("Ubuntu\r\n")}}
	c := New(f)
	c.Registry = func() ([]platform.Registration, error) {
		return []platform.Registration{{Name: "Ubuntu", ID: "{guid}", Path: `C:\x`}}, nil
	}
	ds, e := c.List(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if len(ds) != 1 || ds[0].ID != "{guid}" || ds[0].State != Running || !ds[0].Default {
		t.Fatalf("%+v", ds[0])
	}
	f2 := &fakeRunner{replies: []platform.Result{ok("")}}
	c2 := New(f2)
	empty, e := c2.List(context.Background())
	if e != nil || len(empty) != 0 {
		t.Fatalf("%v %+v", e, empty)
	}
}

func TestListErrorsClassified(t *testing.T) {
	cases := []struct {
		res  platform.Result
		err  error
		want string
	}{
		{platform.Result{Stderr: []byte("访问被拒绝 0x80070005"), ExitCode: 5}, nil, "权限不足"},
		{platform.Result{Stderr: []byte("WSL 功能未启用 0x8007019e"), ExitCode: 1}, nil, "WSL 功能未启用"},
		{platform.Result{}, &exec.Error{Name: "wsl.exe", Err: exec.ErrNotFound}, "未安装 WSL"},
	}
	for _, tc := range cases {
		c := New(&fakeRunner{replies: []platform.Result{tc.res}, errs: []error{tc.err}})
		_, e := c.List(context.Background())
		if e == nil || !strings.Contains(e.Error(), tc.want) {
			t.Errorf("%s: %v", tc.want, e)
		}
	}
}

func TestTimeout(t *testing.T) {
	c := New(&fakeRunner{wait: true})
	c.Timeout = 40 * time.Millisecond
	_, e := c.List(context.Background())
	if e == nil || !strings.Contains(e.Error(), "查询超时") {
		t.Fatalf("%v", e)
	}
}

func TestDistributionIDFallbackAndBoundaries(t *testing.T) {
	d := Distro{Name: "My Distro", ID: "{id}"}
	f := &fakeRunner{replies: []platform.Result{ok("用法: wsl --help")}}
	c := New(f)
	if _, e := c.Exec(context.Background(), d, false, nil, "uname"); e != nil {
		t.Fatal(e)
	}
	got := f.calls[len(f.calls)-1].Args
	if strings.Join(got, " ") != "-d My Distro --exec uname" {
		t.Fatalf("%q", got)
	}
	f2 := &fakeRunner{replies: []platform.Result{ok("--distribution-id"), ok("")}}
	c2 := New(f2)
	if _, e := c2.Exec(context.Background(), d, true, []byte("x"), "echo", "a b"); e != nil {
		t.Fatal(e)
	}
	got = f2.calls[len(f2.calls)-1].Args
	if strings.Join(got, "|") != "--distribution-id|{id}|-u|root|--exec|echo|a b" {
		t.Fatalf("%q", got)
	}
	if _, e := c2.Exec(context.Background(), Distro{Name: "bad\nname"}, false, nil, "sh"); e == nil {
		t.Fatal("换行名称应被拒绝")
	}
	if _, e := c2.Exec(context.Background(), Distro{Name: "-x"}, false, nil, "sh"); e == nil {
		t.Fatal("短横线开头应被拒绝")
	}
}

func TestLargeOutputAndImportValidation(t *testing.T) {
	big := strings.Repeat("x", 2<<20)
	f := &fakeRunner{replies: []platform.Result{ok(big)}}
	c := New(f)
	c.probed, c.idSupported = true, true
	c.Registry = func() ([]platform.Registration, error) { return nil, nil }
	out, e := c.Exec(context.Background(), Distro{Name: "Ubuntu"}, false, nil, "cat")
	if e != nil || len(out) != len(big) {
		t.Fatalf("%v %d", e, len(out))
	}
	if e := c.Import(context.Background(), "Ubuntu", "relative/dir", "/tmp/x.tar"); e == nil {
		t.Fatal("相对路径应被拒绝")
	}
}

func TestResourcesNeverStartsStopped(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("Other\r\n")}}
	c := New(f)
	if _, e := c.Resources(context.Background(), Distro{Name: "Ubuntu"}); e == nil || !strings.Contains(e.Error(), "未运行") {
		t.Fatalf("%v", e)
	}
	if len(f.calls) != 1 {
		t.Fatalf("对已停止发行版发起了额外命令: %d", len(f.calls))
	}
}

func TestLaunchStrategies(t *testing.T) {
	f := &fakeRunner{replies: []platform.Result{ok("")}}
	c := New(f)
	c.probed, c.idSupported = true, true
	d := Distro{Name: "My Distro", ID: "{id}"}
	if e := c.Launch(context.Background(), "terminal", d, ""); e != nil {
		t.Fatal(e)
	}
	req := f.last()
	if req.Program != "wsl.exe" || !req.Detached || !req.Visible {
		t.Fatalf("%+v", req)
	}
	c.TerminalCommand = "wt"
	if e := c.Launch(context.Background(), "terminal", d, "echo hi"); e != nil {
		t.Fatal(e)
	}
	req = f.last()
	if req.Program != "wt.exe" || strings.Join(req.Args, " ") != "wsl.exe --distribution-id {id} --cd ~ --exec sh -lc echo hi" {
		t.Fatalf("%q", req.Args)
	}
	c.TerminalCommand = "cmd"
	_ = c.Launch(context.Background(), "terminal", d, "")
	if req = f.last(); req.Program != "cmd.exe" || req.Args[0] != "/c" {
		t.Fatalf("%+v", req)
	}
	c.TerminalCommand = "alacritty -e $WSL -d $DISTRO_NAME"
	_ = c.Launch(context.Background(), "terminal", d, "")
	req = f.last()
	if req.Program != "alacritty" || req.Args[0] != "-e" || req.Args[1] != "wsl.exe" || req.Args[3] != "My Distro" {
		t.Fatalf("%+v", req)
	}
	_ = c.Launch(context.Background(), "explorer", d, "")
	req = f.last()
	if req.Program != "explorer.exe" || req.Args[0] != `\\wsl.localhost\My Distro\` {
		t.Fatalf("%q", req.Args)
	}
	c.IDEPath = "code-insiders"
	if e := c.Launch(context.Background(), "ide", d, ""); e != nil {
		t.Fatal(e)
	}
	req = f.last()
	if req.Program != "wsl.exe" || strings.Join(req.Args[len(req.Args)-3:], " ") != "sh -lc code-insiders ~" {
		t.Fatalf("%q", req.Args)
	}
}
