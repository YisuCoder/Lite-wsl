package actions

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"lite-wsl/internal/wsl"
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

func TestScopeRejectedAndSudoUsesInteractiveTerminal(t *testing.T) {
	f := &fakeRunner{}
	a := Action{ID: "root", Name: "管理", Command: "id -u", Scope: "specific", Distros: []string{"Ubuntu"}, RequiresSudo: true, RunInTerminal: true}
	if _, e := Run(context.Background(), f, a, wsl.Distro{Name: "Debian"}); e == nil || f.launched != "" {
		t.Fatal("范围外仍执行")
	}
	if _, e := Run(context.Background(), f, a, wsl.Distro{Name: "Ubuntu"}); e != nil {
		t.Fatal(e)
	}
	if f.launched != "sudo -- env 'DISTRO_NAME=Ubuntu' 'DISTRO_ID=' sh -lc 'id -u'" {
		t.Fatalf("sudo 未提升整个命令: %q", f.launched)
	}
}

type boundaryRunner struct{ args []string }

func (f *boundaryRunner) Launch(context.Context, string, wsl.Distro, string) error { return nil }
func (f *boundaryRunner) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.args = args
	return "", nil
}
func TestVariablesUseEnvironmentArgumentsEvenInsideQuotes(t *testing.T) {
	f := &boundaryRunner{}
	d := wsl.Distro{Name: `x"$(id)'&`, ID: "{id}"}
	command := `printf '%s' "$DISTRO_NAME"`
	_, e := Run(context.Background(), f, Action{ID: "a", Name: "a", Scope: "all", Command: command}, d)
	if e != nil {
		t.Fatal(e)
	}
	if len(f.args) != 6 || f.args[0] != "env" || f.args[1] != "DISTRO_NAME="+d.Name || f.args[5] != command {
		t.Fatalf("参数边界错误: %q", f.args)
	}
	if strings.Contains(f.args[5], d.Name) {
		t.Fatal("发行版名被拼进用户 shell 源码")
	}
}

func TestExportWritesRequestedPathNotLibrary(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "library", "actions.json")
	s := NewService(lib)
	if e := s.Save([]Action{{ID: "a", Name: "更新", Command: "true", Scope: "all"}}); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(lib)
	if e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(dir, "export.json")
	if e := s.Export(out); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(out)
	if e != nil || !strings.Contains(string(b), `"id": "a"`) {
		t.Fatalf("%v %q", e, b)
	}
	after, _ := os.ReadFile(lib)
	if string(after) != string(before) {
		t.Fatal("导出不应改动动作库本体")
	}
	if e := s.Export("relative.json"); e == nil || !strings.Contains(e.Error(), "绝对路径") {
		t.Fatalf("%v", e)
	}
	if e := s.ExportTo(dir); e == nil {
		t.Fatal("目录不能作为导出目标")
	}
}

func TestImportAndSaveValidation(t *testing.T) {
	dir := t.TempDir()
	s := NewService(filepath.Join(dir, "actions.json"))
	good := filepath.Join(dir, "good.json")
	if e := os.WriteFile(good, []byte(`[{"id":"a","name":"n","command":"true","scope":"all"}]`), 0600); e != nil {
		t.Fatal(e)
	}
	if e := s.Import("good.json"); e == nil || !strings.Contains(e.Error(), "绝对路径") {
		t.Fatalf("%v", e)
	}
	if e := s.Import(good); e != nil || len(s.List()) != 1 {
		t.Fatalf("%v", e)
	}
	big := filepath.Join(dir, "big.json")
	if e := os.WriteFile(big, make([]byte, MaxFileBytes+10), 0600); e != nil {
		t.Fatal(e)
	}
	if e := s.Import(big); e == nil || !strings.Contains(e.Error(), "1 MiB") {
		t.Fatalf("%v", e)
	}
	if e := s.Import(dir); e == nil {
		t.Fatal("目录不能作为导入来源")
	}
	if e := s.Import(filepath.Join(dir, "missing.json")); e == nil {
		t.Fatal("缺失文件应失败")
	}
	for name, action := range map[string]Action{
		"nul":            {ID: "a", Name: "n", Command: "true\x00", Scope: "all"},
		"empty-pattern":  {ID: "a", Name: "n", Command: "true", Scope: "pattern"},
		"bad-scope":      {ID: "a", Name: "n", Command: "true", Scope: "many"},
		"sudo-no-tty":    {ID: "a", Name: "n", Command: "true", Scope: "all", RequiresSudo: true},
		"empty-distros":  {ID: "a", Name: "n", Command: "true", Scope: "specific"},
		"blank-distro":   {ID: "a", Name: "n", Command: "true", Scope: "specific", Distros: []string{" "}},
		"newline-distro": {ID: "a", Name: "n", Command: "true", Scope: "specific", Distros: []string{"a\nb"}},
	} {
		if e := action.Validate(); e == nil {
			t.Fatalf("%s 应被拒绝", name)
		}
	}
	tooMany := make([]Action, MaxActions+1)
	for i := range tooMany {
		tooMany[i] = Action{ID: fmt.Sprint(i), Name: "n", Command: "true", Scope: "all"}
	}
	if e := s.Save(tooMany); e == nil || !strings.Contains(e.Error(), "上限") {
		t.Fatalf("%v", e)
	}
}

type winHomeRunner struct {
	launched string
	args     []string
}

func (f *winHomeRunner) Launch(ctx context.Context, kind string, d wsl.Distro, command string) error {
	f.launched = command
	return nil
}
func (f *winHomeRunner) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.args = args
	return "", nil
}

func TestWindowsHomeIsDerivedWithoutSplicingUserCommand(t *testing.T) {
	d := wsl.Distro{Name: "Ubuntu", ID: "{id}"}
	action := Action{ID: "a", Name: "a", Scope: "all", Command: `cp "$WINDOWS_HOME/x" .`}
	f := &winHomeRunner{}
	if _, e := Run(context.Background(), f, action, d); e != nil {
		t.Fatal(e)
	}
	if len(f.args) != 8 || f.args[0] != "env" || f.args[1] != "DISTRO_NAME=Ubuntu" || f.args[2] != "DISTRO_ID={id}" {
		t.Fatalf("参数边界错误: %q", f.args)
	}
	script := f.args[5]
	if f.args[3] != "sh" || f.args[4] != "-c" || f.args[6] != "lite-wsl" || f.args[7] != action.Command {
		t.Fatalf("%q", f.args)
	}
	for _, want := range []string{"cmd.exe", "%USERPROFILE%", "wslpath -u", `exec sh -lc "$1"`} {
		if !strings.Contains(script, want) {
			t.Fatalf("脚本缺少 %q: %s", want, script)
		}
	}
	if strings.Contains(script, "WINDOWS_HOME/x") {
		t.Fatal("用户命令被拼进了脚本")
	}

	// 不引用 WINDOWS_HOME 的动作保持原有执行形状，不额外探测。
	plain := Action{ID: "b", Name: "b", Scope: "all", Command: "uname -a"}
	if _, e := Run(context.Background(), f, plain, d); e != nil {
		t.Fatal(e)
	}
	if len(f.args) != 6 || f.args[5] != "uname -a" {
		t.Fatalf("%q", f.args)
	}
}

func TestWindowsHomeInTerminalAndSudo(t *testing.T) {
	d := wsl.Distro{Name: "Ubuntu", ID: "{id}"}
	f := &winHomeRunner{}
	action := Action{ID: "a", Name: "a", Scope: "all", RunInTerminal: true, RequiresSudo: true, Command: `ls "$WINDOWS_HOME"`}
	if _, e := Run(context.Background(), f, action, d); e != nil {
		t.Fatal(e)
	}
	got := f.launched
	for _, want := range []string{"cmd.exe", "wslpath -u", `sudo -- env 'DISTRO_NAME=Ubuntu' 'DISTRO_ID={id}' WINDOWS_HOME="$WINDOWS_HOME" sh -lc 'ls "$WINDOWS_HOME"'`} {
		if !strings.Contains(got, want) {
			t.Fatalf("缺少 %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "cmd.exe") != 1 {
		t.Fatalf("探测被重复插入: %s", got)
	}
}

// TestGeneratedShellCommandsAreValid 校验终端命令与 WINDOWS_HOME 脚本的 shell 语法。
// 只执行 sh -n，不执行任何实际命令。
func TestGeneratedShellCommandsAreValid(t *testing.T) {
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh，跳过脚本语法校验")
	}
	d := wsl.Distro{Name: "O'Brien WSL", ID: "{id}"}
	for _, a := range []Action{
		{ID: "a", Name: "a", Scope: "all", Command: `echo "$WINDOWS_HOME" && printf '%s' "$DISTRO_NAME"`},
		{ID: "b", Name: "b", Scope: "all", RunInTerminal: true, RequiresSudo: true, Command: `sudo ls "$WINDOWS_HOME"`},
		{ID: "c", Name: "c", Scope: "all", RunInTerminal: true, Command: "sudo apt update && echo done"},
	} {
		path := filepath.Join(t.TempDir(), "cmd.sh")
		if e := os.WriteFile(path, []byte(buildTerminalCommand(a, d, needsWindowsHome(a.Command))), 0600); e != nil {
			t.Fatal(e)
		}
		if out, e := exec.Command(shell, "-n", path).CombinedOutput(); e != nil {
			t.Fatalf("%s: %v\n%s", a.ID, e, out)
		}
	}
	f := &winHomeRunner{}
	if _, e := Run(context.Background(), f, Action{ID: "d", Name: "d", Scope: "all", Command: `cat "$WINDOWS_HOME/x"`}, d); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "exec.sh")
	if e := os.WriteFile(path, []byte(f.args[5]), 0600); e != nil {
		t.Fatal(e)
	}
	if out, e := exec.Command(shell, "-n", path).CombinedOutput(); e != nil {
		t.Fatalf("%v\n%s", e, out)
	}
}
