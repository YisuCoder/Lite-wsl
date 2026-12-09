package actions

import (
	"context"
	"lite-wsl/internal/wsl"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRunner struct {
	launched string
	exec     string
}

func (f *fakeRunner) Launch(ctx context.Context, kind string, d wsl.Distro, command string) error {
	f.launched = command
	return nil
}
func (f *fakeRunner) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.exec = args[len(args)-1]
	return "ok", nil
}
func TestExpandAndMatch(t *testing.T) {
	d := wsl.Distro{Name: "My Ubuntu", ID: "{guid}"}
	got := Expand("echo $DISTRO_NAME ${DISTRO_ID}", d)
	if got != `echo 'My Ubuntu' '{guid}'` {
		t.Fatalf("%q", got)
	}
	d2 := wsl.Distro{Name: `O'Brien`}
	if got := Expand("echo $DISTRO_NAME", d2); got != `echo 'O'\''Brien'` {
		t.Fatalf("quote %q", got)
	}
	a := Action{ID: "a", Name: "n", Command: "true", Scope: "specific", Distros: []string{"My Ubuntu"}}
	if !Match(a, d) || Match(a, wsl.Distro{Name: "Other"}) {
		t.Fatal("specific match")
	}
	if !Match(Action{ID: "b", Name: "n", Command: "true", Scope: "pattern", Pattern: "^My"}, d) {
		t.Fatal("pattern")
	}
}
func TestValidateSaveImportAndRun(t *testing.T) {
	dir := t.TempDir()
	s := NewService(filepath.Join(dir, "actions.json"))
	bad := []Action{{ID: "a", Name: "n", Command: "", Scope: "all"}}
	if s.Save(bad) == nil {
		t.Fatal("空命令应被拒绝")
	}
	if e := s.Save([]Action{{ID: "a", Name: "n", Command: "true", Scope: "all"}, {ID: "a", Name: "m", Command: "true", Scope: "all"}}); e == nil {
		t.Fatal("重复 id")
	}
	good := []Action{{ID: "a", Name: "更新", Command: "sudo apt update", Scope: "all", RunInTerminal: true, RequiresSudo: true}}
	if e := s.Save(good); e != nil {
		t.Fatal(e)
	}
	if e := s.Load(); e != nil {
		t.Fatal(e)
	}
	exp := filepath.Join(dir, "export.json")
	if e := s.ExportTo(exp); e != nil {
		t.Fatal(e)
	}
	s2 := NewService(filepath.Join(dir, "other.json"))
	if e := s2.Import(exp); e != nil || len(s2.List()) != 1 {
		t.Fatal(e)
	}
	f := &fakeRunner{}
	d := wsl.Distro{Name: "Ubuntu"}
	if _, e := Run(context.Background(), f, good[0], d); e != nil || !strings.Contains(f.launched, "sudo apt update") {
		t.Fatalf("%v %q", e, f.launched)
	}
	a := good[0]
	a.RunInTerminal = false
	if _, e := Run(context.Background(), f, a, d); e == nil {
		t.Fatal("sudo 非终端应被拒绝")
	}
	a = good[0]
	a.RunInTerminal = false
	a.RequiresSudo = false
	a.RequiresStopped = true
	d.State = wsl.Running
	if _, e := Run(context.Background(), f, a, d); e == nil {
		t.Fatal("运行中应拒绝")
	}
	if e := os.WriteFile(exp, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	if s2.Import(exp) == nil {
		t.Fatal("损坏导入应失败")
	}
}
