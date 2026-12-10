package wsl

import (
	"context"
	"errors"
	"lite-wsl/internal/platform"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type archiveRunner struct {
	fail       string
	help       string
	exported   string
	imported   string
	exportArgs []string
}

func (f *archiveRunner) Run(ctx context.Context, r platform.Request) (platform.Result, error) {
	if ctx.Err() != nil {
		return platform.Result{ExitCode: -1}, ctx.Err()
	}
	if len(r.Args) == 0 {
		return ok(""), nil
	}
	switch r.Args[0] {
	case "--help":
		return ok(f.help), nil
	case "--export":
		f.exportArgs = append(f.exportArgs, strings.Join(r.Args, " "))
		f.exported = r.Args[2]
		if f.fail == "export" {
			return platform.Result{ExitCode: 1, Stderr: []byte("模拟磁盘空间不足")}, nil
		}
		if e := os.WriteFile(f.exported, []byte("mock-tar"), 0600); e != nil {
			return platform.Result{}, e
		}
	case "--import":
		f.imported = r.Args[2]
		if e := os.WriteFile(filepath.Join(f.imported, "ext4.vhdx"), []byte("mock-vhd"), 0600); e != nil {
			return platform.Result{}, e
		}
		if f.fail == "import" {
			return platform.Result{ExitCode: 1}, errors.New("模拟导入失败")
		}
	case "--list":
		if len(r.Args) > 1 && r.Args[1] == "--running" {
			return ok(""), nil
		}
		if len(r.Args) > 1 && r.Args[1] == "--verbose" {
			return ok("Ubuntu Stopped 2\n"), nil
		}
		return ok("Ubuntu\n"), nil
	}
	return ok(""), nil
}
func TestCloneCleansOnlyOwnedTemporaryFiles(t *testing.T) {
	for _, fail := range []string{"", "export", "import"} {
		t.Run(fail, func(t *testing.T) {
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			f := &archiveRunner{fail: fail}
			c := New(f)
			target := filepath.Join(t.TempDir(), "copy")
			e := c.Clone(context.Background(), Distro{Name: "Ubuntu"}, "Copy", target)
			if (e != nil) != (fail != "") {
				t.Fatalf("%v", e)
			}
			files, _ := os.ReadDir(tmp)
			if len(files) != 0 {
				t.Fatal("本任务临时目录未清理")
			}
			if fail == "import" {
				b, e := os.ReadFile(filepath.Join(target, "ext4.vhdx"))
				if e != nil || string(b) != "mock-vhd" {
					t.Fatal("导入失败误删部分 VHD")
				}
			}
		})
	}
}
func TestExportNeverOverwritesExistingArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep.tar")
	os.WriteFile(path, []byte("user-data"), 0600)
	f := &archiveRunner{}
	c := New(f)
	if c.Export(context.Background(), Distro{Name: "Ubuntu"}, path) == nil {
		t.Fatal("覆盖已有归档")
	}
	b, _ := os.ReadFile(path)
	if string(b) != "user-data" || f.exported != "" {
		t.Fatal("已有数据被修改")
	}
}

func TestExportFormatFollowsExtension(t *testing.T) {
	dir := t.TempDir()
	withFormat := &archiveRunner{help: "--export --format --list"}
	c := New(withFormat)
	for _, tc := range []struct {
		name string
		want string
	}{{"a.tar", "--export Ubuntu "}, {"a.tar.gz", "--format tar.gz"}, {"a.tar.xz", "--format tar.xz"}} {
		path := filepath.Join(dir, tc.name)
		if e := c.Export(context.Background(), Distro{Name: "Ubuntu"}, path); e != nil {
			t.Fatalf("%s: %v", tc.name, e)
		}
		if _, e := os.Stat(path); e != nil {
			t.Fatalf("%s 未生成: %v", tc.name, e)
		}
		if got := withFormat.exportArgs[len(withFormat.exportArgs)-1]; !strings.Contains(got, tc.want) {
			t.Fatalf("%s 缺少 %q: %q", tc.name, tc.want, got)
		}
	}
	if strings.Contains(withFormat.exportArgs[0], "--format") {
		t.Fatalf(".tar 不应指定格式: %q", withFormat.exportArgs[0])
	}

	// 不支持 --format 的 WSL：压缩扩展名必须明确拒绝，不能产出名不符实的归档。
	noFormat := &archiveRunner{help: "--export --list"}
	c = New(noFormat)
	path := filepath.Join(dir, "b.tar.gz")
	if e := c.Export(context.Background(), Distro{Name: "Ubuntu"}, path); e == nil || !strings.Contains(e.Error(), "--format") {
		t.Fatalf("%v", e)
	}
	if len(noFormat.exportArgs) != 0 {
		t.Fatal("不支持格式时仍执行导出")
	}
	if _, e := os.Stat(path); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("被拒绝的导出不应留下文件")
	}
	tgz := &archiveRunner{help: "--export --format --list"}
	c = New(tgz)
	if e := c.Export(context.Background(), Distro{Name: "Ubuntu"}, filepath.Join(dir, "c.tgz")); e != nil {
		t.Fatal(e)
	}
	if got := tgz.exportArgs[len(tgz.exportArgs)-1]; !strings.Contains(got, "--format tar.gz") {
		t.Fatalf("%q", got)
	}
	if e := c.Export(context.Background(), Distro{Name: "Ubuntu"}, filepath.Join(dir, "d.gz")); e == nil || !strings.Contains(e.Error(), "推断") {
		t.Fatalf("%v", e)
	}
}

func TestImportRejectsVHDAndOccupiedDirectory(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "disk.vhdx")
	if e := os.WriteFile(archive, []byte("vhd"), 0600); e != nil {
		t.Fatal(e)
	}
	f := &archiveRunner{help: "--export --list"}
	c := New(f)
	if e := c.Import(context.Background(), "Copy", filepath.Join(dir, "copy"), archive); e == nil || !strings.Contains(e.Error(), "虚拟磁盘") {
		t.Fatalf("%v", e)
	}
	if f.imported != "" {
		t.Fatal("被拒绝的导入仍执行了 WSL 导入")
	}

	tar := filepath.Join(dir, "rootfs.tar")
	if e := os.WriteFile(tar, []byte("tar"), 0600); e != nil {
		t.Fatal(e)
	}
	occupied := filepath.Join(dir, "occupied")
	if e := os.Mkdir(occupied, 0700); e != nil {
		t.Fatal(e)
	}
	if e := c.Import(context.Background(), "Copy", occupied, tar); e == nil || !strings.Contains(e.Error(), "已占用") {
		t.Fatalf("%v", e)
	}
	if e := c.Import(context.Background(), "Copy", filepath.Join(dir, "ok"), filepath.Join(dir, "empty.tar")); e == nil {
		t.Fatal("缺少归档应失败")
	}
}
