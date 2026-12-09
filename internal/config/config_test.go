package config

import (
	"context"
	"lite-wsl/internal/wsl"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeEx struct {
	read, written string
	gotInput      []byte
	root          bool
}

func (f *fakeEx) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.root = root
	switch {
	case strings.Contains(args[len(args)-1], "cat /etc/wsl.conf"):
		return f.read, nil
	case strings.Contains(args[len(args)-1], "mv /etc/wsl.conf.tmp"):
		f.written = string(input)
		f.gotInput = input
		return "", nil
	}
	return "", nil
}
func TestWSLConfigBackupAndAtomicSave(t *testing.T) {
	dir := t.TempDir()
	p := WSLConfigPath(dir)
	doc, exists, e := LoadFile(p)
	if e != nil || exists {
		t.Fatalf("%v %v", e, exists)
	}
	doc.Set("wsl2", "memory", "8GB")
	backup, e := SaveFile(p, doc)
	if e != nil || backup != "" {
		t.Fatalf("%q %v", backup, e)
	}
	doc.Set("wsl2", "processors", "4")
	backup, e = SaveFile(p, doc)
	if e != nil || !strings.Contains(backup, ".wslconfig.bak-") {
		t.Fatalf("%q %v", backup, e)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "processors = 4") {
		t.Fatalf("%s", b)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0600 {
		t.Fatalf("权限 %v", fi.Mode())
	}
	files, _ := filepath.Glob(p + ".tmp-*")
	if len(files) != 0 {
		t.Fatal("临时文件残留")
	}
}
func TestDistroConfigRootWrite(t *testing.T) {
	f := &fakeEx{read: "[boot]\nsystemd=true\n"}
	d := wsl.Distro{Name: "Ubuntu"}
	doc, exists, e := ReadDistroConfig(context.Background(), f, d)
	if e != nil || !exists {
		t.Fatalf("%v", e)
	}
	if v, _ := doc.Get("boot", "systemd"); v != "true" {
		t.Fatalf("got %q", v)
	}
	doc.Set("interop", "appendWindowsPath", "false")
	backup, e := WriteDistroConfig(context.Background(), f, d, doc)
	if e != nil {
		t.Fatal(e)
	}
	if !f.root {
		t.Fatal("wsl.conf 必须以 root 写入")
	}
	if !strings.Contains(backup, "/etc/wsl.conf.bak-") {
		t.Fatal(backup)
	}
	if !strings.Contains(f.written, "appendWindowsPath = false") || !strings.Contains(f.written, "systemd=true") {
		t.Fatalf("%s", f.written)
	}
}

type checkedExecutor struct {
	input  []byte
	script string
}

func (f *checkedExecutor) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.input = input
	f.script = args[len(args)-1]
	return "", nil
}
func TestCheckedWriteCarriesExpectedVersionAndSeparateInput(t *testing.T) {
	f := &checkedExecutor{}
	text := "[boot]\ncommand=echo '$()'\n"
	_, e := WriteDistroChecked(context.Background(), f, wsl.Distro{Name: "Ubuntu"}, text, "original")
	if e != nil {
		t.Fatal(e)
	}
	if string(f.input) != text || strings.Contains(f.script, "command=echo") {
		t.Fatal("配置被拼入命令而非 stdin")
	}
	if strings.Count(f.script, "check_version") != 3 || !strings.Contains(f.script, "sha256sum") || !strings.Contains(f.script, "mktemp") {
		t.Fatal("缺少版本校验/原子写入")
	}
}
