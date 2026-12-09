package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func WSLConfigPath(home string) string { return filepath.Join(home, ".wslconfig") }

func LoadFile(path string) (*Document, bool, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		d, _ := Parse(nil)
		return d, false, nil
	}
	if e != nil {
		return nil, false, fmt.Errorf("读取 %s: %w", path, e)
	}
	d, e := Parse(b)
	if e != nil {
		return nil, false, fmt.Errorf("%s: %w", path, e)
	}
	return d, true, nil
}

// SaveFile 先备份已有文件，再以临时文件原子替换；权限保持仅当前用户可读写。
func SaveFile(path string, d *Document) (string, error) {
	if d == nil {
		return "", errors.New("配置为空")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return "", e
	}
	content := d.Bytes()
	if len(content) > 1<<20 {
		return "", errors.New("配置超过 1 MiB")
	}
	backup := ""
	if old, e := os.ReadFile(path); e == nil {
		backup = fmt.Sprintf("%s.bak-%d", path, time.Now().UnixNano())
		if e := os.WriteFile(backup, old, 0600); e != nil {
			return "", fmt.Errorf("备份失败: %w", e)
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".wslconfig-*.tmp")
	if e != nil {
		return "", e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if e = f.Chmod(0600); e != nil {
		f.Close()
		return "", e
	}
	if _, e = f.Write(content); e != nil {
		f.Close()
		return "", e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	if e = os.Rename(tmp, path); e != nil {
		return "", e
	}
	return backup, nil
}

func SaveFileChecked(path string, doc *Document, original []byte, existed bool) (string, error) {
	current, e := os.ReadFile(path)
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	if (e == nil) != existed || !bytes.Equal(current, original) {
		return "", errors.New("配置已被外部修改，请重新读取后合并")
	}
	return SaveFile(path, doc)
}
