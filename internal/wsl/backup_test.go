package wsl

import (
	"context"
	"errors"
	"lite-wsl/internal/platform"
	"os"
	"path/filepath"
	"testing"
)

type archiveRunner struct {
	fail     string
	exported string
	imported string
}

func (f *archiveRunner) Run(ctx context.Context, r platform.Request) (platform.Result, error) {
	if ctx.Err() != nil {
		return platform.Result{ExitCode: -1}, ctx.Err()
	}
	if len(r.Args) == 0 {
		return ok(""), nil
	}
	switch r.Args[0] {
	case "--export":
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
