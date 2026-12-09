package config

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lite-wsl/internal/wsl"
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

func TestCheckedSaveRejectsConcurrentExternalEdit(t *testing.T) {
	dir := t.TempDir()
	path := WSLConfigPath(dir)
	original := []byte("[wsl2]\nmemory=4GB\n")
	if e := os.WriteFile(path, original, 0600); e != nil {
		t.Fatal(e)
	}
	doc, existed, e := LoadFile(path)
	if e != nil || !existed {
		t.Fatalf("%v %v", e, existed)
	}
	doc.Set("wsl2", "memory", "8GB")
	// 模拟另一个编辑器在载入后写入。
	if e := os.WriteFile(path, []byte("[wsl2]\nmemory=16GB\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := SaveFileChecked(path, doc, original, existed); e == nil || !strings.Contains(e.Error(), "外部修改") {
		t.Fatalf("%v", e)
	}
	b, _ := os.ReadFile(path)
	if string(b) != "[wsl2]\nmemory=16GB\n" {
		t.Fatalf("外部修改被覆盖: %q", b)
	}
	backups, _ := filepath.Glob(path + ".bak-*")
	if len(backups) != 0 {
		t.Fatalf("被拒绝的保存留下了备份: %v", backups)
	}
	if tmp, _ := filepath.Glob(filepath.Join(dir, ".wslconfig-*.tmp")); len(tmp) != 0 {
		t.Fatalf("临时文件残留: %v", tmp)
	}

	// 目标文件的出现/消失同样算“外部修改”。
	if _, e := SaveFileChecked(path, doc, nil, false); e == nil || !strings.Contains(e.Error(), "外部修改") {
		t.Fatalf("%v", e)
	}
	fresh := filepath.Join(dir, "other", ".wslconfig")
	doc2, existed, _ := LoadFile(fresh)
	doc2.Set("wsl2", "swap", "0")
	if _, e := SaveFileChecked(fresh, doc2, nil, existed); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(fresh); !strings.Contains(string(b), "swap = 0") {
		t.Fatalf("%q", b)
	}
	if _, e := SaveFileChecked(fresh, doc2, []byte("[wsl2]\nswap=0\n"), existed); e == nil || !strings.Contains(e.Error(), "外部修改") {
		t.Fatalf("已存在但原文不符时应拒绝: %v", e)
	}
}

func TestLoadFileRejectsOversized(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".wslconfig")
	if e := os.WriteFile(path, bytes.Repeat([]byte("#"), MaxConfigBytes+1), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, e := LoadFile(path); e == nil || !strings.Contains(e.Error(), "1 MiB") {
		t.Fatalf("%v", e)
	}
}

type resolvingFake struct {
	checked   bool
	resolved  wsl.Distro
	writeArgs string
	input     []byte
	err       error
}

func (f *resolvingFake) Resolve(ctx context.Context, d wsl.Distro) (wsl.Distro, error) {
	f.checked = true
	if f.err != nil {
		return wsl.Distro{}, f.err
	}
	f.resolved = d
	return d, nil
}

func (f *resolvingFake) Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error) {
	f.resolved = d
	f.input = input
	f.writeArgs = args[len(args)-1]
	return "", nil
}

func TestDistroConfigVerifiesIdentityBeforeWriting(t *testing.T) {
	f := &resolvingFake{}
	if _, e := WriteDistroChecked(context.Background(), f, wsl.Distro{Name: "Ubuntu", ID: "{a}"}, "[boot]\nsystemd=true\n", ""); e != nil {
		t.Fatal(e)
	}
	if !f.checked || f.resolved.ID != "{a}" {
		t.Fatal("写入前未核对目标身份")
	}
	f = &resolvingFake{err: errors.New("目标身份已变化")}
	if _, e := WriteDistroChecked(context.Background(), f, wsl.Distro{Name: "Ubuntu", ID: "{a}"}, "[boot]\nsystemd=true\n", ""); e == nil || !strings.Contains(e.Error(), "身份已变化") {
		t.Fatalf("%v", e)
	}
	if f.writeArgs != "" {
		t.Fatal("身份不符时仍执行写入")
	}
	if _, e := ReadDistroText(context.Background(), f, wsl.Distro{Name: "Ubuntu"}); e == nil {
		t.Fatal("读取也应核对身份")
	}
}

func TestDistroWriteScriptMentionsStaleLock(t *testing.T) {
	f := &checkedExecutor{}
	if _, e := WriteDistroChecked(context.Background(), f, wsl.Distro{Name: "Ubuntu"}, "[boot]\nsystemd=true\n", "x"); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(f.script, "/etc/.lite-wsl-conf.lock") || !strings.Contains(f.script, "可删除") {
		t.Fatalf("缺少陈旧锁提示: %s", f.script)
	}
	if !strings.Contains(f.script, "sha256sum") || strings.Contains(f.script, "systemd=true") {
		t.Fatal("脚本内容不正确")
	}
}

// TestDistroWriteScriptIsValidShell 对生成的写入脚本做语法校验（需要 sh，Windows 上跳过）。
// 只执行 sh -n，不会触碰 /etc。
func TestDistroWriteScriptIsValidShell(t *testing.T) {
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh，跳过脚本语法校验")
	}
	for _, original := range []string{"", "[boot]\nsystemd=true\n"} {
		f := &checkedExecutor{}
		if _, e := WriteDistroChecked(context.Background(), f, wsl.Distro{Name: "Ubuntu"}, "[boot]\nsystemd=true\n", original); e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(t.TempDir(), "write-wsl-conf.sh")
		if e := os.WriteFile(path, []byte(f.script), 0600); e != nil {
			t.Fatal(e)
		}
		if out, e := exec.Command(shell, "-n", path).CombinedOutput(); e != nil {
			t.Fatalf("%v\n%s", e, out)
		}
	}
}

type scriptResult struct {
	code   int
	stderr string
}

// runWriteScript 在临时目录里执行真实的写入脚本（不触碰 /etc），用于验证锁与冲突语义。
func runWriteScript(t *testing.T, dir string, original []byte, text string, prepare func(lock string)) (scriptResult, string, string) {
	t.Helper()
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh，跳过写入脚本行为测试")
	}
	if _, e := exec.LookPath("sha256sum"); e != nil {
		t.Skip("没有 sha256sum")
	}
	conf := filepath.Join(dir, "wsl.conf")
	lock := filepath.Join(dir, ".lock")
	backup := filepath.Join(dir, "wsl.conf.bak")
	if original != nil {
		if e := os.WriteFile(conf, original, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if prepare != nil {
		prepare(lock)
	}
	sum := sha256.Sum256(original)
	script := distroWriteScript(distroWritePaths{Conf: conf, Backup: backup, Lock: lock, Hash: fmt.Sprintf("%x", sum), Sleep: "0"})
	cmd := exec.Command(shell, "-c", script)
	cmd.Stdin = strings.NewReader(text)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stderr
	e = cmd.Run()
	code := 0
	if e != nil {
		var ee *exec.ExitError
		if errors.As(e, &ee) {
			code = ee.ExitCode()
		} else {
			t.Fatalf("%v: %s", e, stderr.String())
		}
	}
	return scriptResult{code, stderr.String()}, conf, lock
}

func TestDistroWriteScriptLockLifecycle(t *testing.T) {
	dir := t.TempDir()
	text := "[boot]\nsystemd = true\n"
	res, conf, lock := runWriteScript(t, dir, []byte("[boot]\nsystemd=true\n"), text, nil)
	if res.code != 0 {
		t.Fatalf("exit=%d stderr=%s", res.code, res.stderr)
	}
	if b, _ := os.ReadFile(conf); string(b) != text {
		t.Fatalf("内容 %q", b)
	}
	if _, e := os.Stat(lock); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("成功后锁未释放")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "wsl.conf.bak")); string(b) != "[boot]\nsystemd=true\n" {
		t.Fatalf("备份 %q", b)
	}
}

func TestDistroWriteScriptReclaimsStaleLock(t *testing.T) {
	deadPID := 999999
	old := time.Now().Add(-time.Hour).Unix()
	for name, owner := range map[string]string{
		"holder-exited": fmt.Sprintf("%d %d\n", deadPID, time.Now().Unix()),
		"too-old":       fmt.Sprintf("%d %d\n", os.Getpid(), old),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			res, conf, lock := runWriteScript(t, dir, nil, "[wsl2]\nmemory = 8GB\n", func(lock string) {
				if e := os.Mkdir(lock, 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(filepath.Join(lock, "owner"), []byte(owner), 0600); e != nil {
					t.Fatal(e)
				}
			})
			if res.code != 0 {
				t.Fatalf("陈旧锁未被回收: exit=%d stderr=%s", res.code, res.stderr)
			}
			if b, _ := os.ReadFile(conf); !strings.Contains(string(b), "memory = 8GB") {
				t.Fatalf("%q", b)
			}
			if _, e := os.Stat(lock); !errors.Is(e, os.ErrNotExist) {
				t.Fatal("回收后锁未释放")
			}
		})
	}
}

func TestDistroWriteScriptRefusesLiveLock(t *testing.T) {
	sleep, e := exec.LookPath("sleep")
	if e != nil {
		t.Skip("没有 sleep")
	}
	holder := exec.Command(sleep, "10")
	if e := holder.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = holder.Process.Kill(); _, _ = holder.Process.Wait() }()

	dir := t.TempDir()
	owner := fmt.Sprintf("%d %d\n", holder.Process.Pid, time.Now().Unix())
	res, conf, lock := runWriteScript(t, dir, []byte("keep\n"), "overwrite\n", func(lock string) {
		if e := os.Mkdir(lock, 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(lock, "owner"), []byte(owner), 0600); e != nil {
			t.Fatal(e)
		}
	})
	if res.code != 3 {
		t.Fatalf("持有者存活时应拒绝: exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "可删除") {
		t.Fatalf("缺少清理提示: %s", res.stderr)
	}
	if b, _ := os.ReadFile(conf); string(b) != "keep\n" {
		t.Fatalf("被拒绝的写入改动了配置: %q", b)
	}
	if _, e := os.Stat(lock); e != nil {
		t.Fatal("活跃锁不应被删除")
	}
}

func TestDistroWriteScriptWithoutOwnerUsesAge(t *testing.T) {
	// 没有 owner 文件的锁：新锁视为被持有（可能是刚 mkdir 的并发进程）。
	dir := t.TempDir()
	res, _, _ := runWriteScript(t, dir, nil, "x = 1\n", func(lock string) {
		if e := os.Mkdir(lock, 0700); e != nil {
			t.Fatal(e)
		}
	})
	if res.code != 3 {
		t.Fatalf("新锁应保留: exit=%d stderr=%s", res.code, res.stderr)
	}

	// 同一个锁把目录时间改成 10 分钟前：视为强杀残留并回收。
	dir = t.TempDir()
	res, conf, _ := runWriteScript(t, dir, nil, "x = 1\n", func(lock string) {
		if e := os.Mkdir(lock, 0700); e != nil {
			t.Fatal(e)
		}
		old := time.Now().Add(-10 * time.Minute)
		if e := os.Chtimes(lock, old, old); e != nil {
			t.Fatal(e)
		}
	})
	if res.code != 0 {
		t.Fatalf("旧的无主锁应被回收: exit=%d stderr=%s", res.code, res.stderr)
	}
	if b, _ := os.ReadFile(conf); !strings.Contains(string(b), "x = 1") {
		t.Fatalf("%q", b)
	}
}

func TestDistroWriteScriptRejectsConflictAndCleansLock(t *testing.T) {
	dir := t.TempDir()
	res, conf, lock := runWriteScript(t, dir, []byte("original\n"), "new\n", nil)
	// original 的摘要与当前文件一致时正常写入。
	if res.code != 0 {
		t.Fatalf("exit=%d", res.code)
	}
	dir = t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "wsl.conf"), []byte("changed-externally\n"), 0600); e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256([]byte("original\n"))
	shell, _ := exec.LookPath("sh")
	if _, e := exec.LookPath("sha256sum"); e != nil {
		t.Skip("没有 sha256sum")
	}
	conf = filepath.Join(dir, "wsl.conf")
	lock = filepath.Join(dir, ".lock")
	script := distroWriteScript(distroWritePaths{Conf: conf, Lock: lock, Backup: filepath.Join(dir, "bak"), Hash: fmt.Sprintf("%x", sum), Sleep: "0"})
	cmd := exec.Command(shell, "-c", script)
	cmd.Stdin = strings.NewReader("new\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	e := cmd.Run()
	var ee *exec.ExitError
	if !errors.As(e, &ee) || ee.ExitCode() != 4 {
		t.Fatalf("冲突未被拒绝: %v %s", e, stderr.String())
	}
	if !strings.Contains(stderr.String(), "外部修改") {
		t.Fatalf("%s", stderr.String())
	}
	if b, _ := os.ReadFile(conf); string(b) != "changed-externally\n" {
		t.Fatalf("冲突时改动了文件: %q", b)
	}
	if _, e := os.Stat(lock); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("冲突后锁未释放")
	}
	if _, e := os.Stat(filepath.Join(dir, "bak")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("冲突时不应产生备份")
	}
}
