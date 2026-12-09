package wsl

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func (c *Client) validateImport(ctx context.Context, name, dir, archive string) error {
	if e := ValidateName(name); e != nil {
		return e
	}
	if !filepath.IsAbs(dir) || !filepath.IsAbs(archive) {
		return errors.New("请使用绝对路径")
	}
	s, e := os.Stat(archive)
	if e != nil {
		return e
	}
	if !s.Mode().IsRegular() || s.Size() == 0 {
		return errors.New("归档必须是非空普通文件")
	}
	if _, e = os.Lstat(dir); !errors.Is(e, os.ErrNotExist) {
		return errors.New("安装目录已占用，必须指定尚不存在的目录（含已有 VHD 时拒绝）")
	}
	ds, e := c.List(ctx)
	if e != nil {
		return e
	}
	for _, d := range ds {
		if d.Name == name {
			return errors.New("发行版名称已存在")
		}
	}
	return nil
}
func (c *Client) Import(ctx context.Context, name, dir, archive string) error {
	if e := c.validateImport(ctx, name, dir, archive); e != nil {
		return e
	}
	if e := os.MkdirAll(filepath.Dir(dir), 0700); e != nil {
		return e
	}
	if e := os.Mkdir(dir, 0700); e != nil {
		return e
	}
	_, e := c.call(ctx, true, nil, "--import", name, dir, archive, "--version", "2")
	if e != nil {
		// 失败时不删除目录，避免误删 WSL 可能已创建的部分 VHD。
		return fmt.Errorf("导入失败；未删除安装目录，请检查注册状态: %w", e)
	}
	return nil
}
func (c *Client) Export(ctx context.Context, d Distro, path string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	if !filepath.IsAbs(path) {
		return errors.New("请使用绝对路径")
	}
	// O_EXCL 预留目标，禁止覆盖用户归档；失败仅移除本次预留的文件。
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	f.Close()
	_, e = c.call(ctx, true, nil, "--export", d.Name, path)
	if e != nil && ctx.Err() == nil {
		_ = os.Remove(path)
	}
	return e
}
func (c *Client) Clone(ctx context.Context, d Distro, name, dir string) error {
	tmp, e := os.MkdirTemp("", "lite-wsl-clone-")
	if e != nil {
		return e
	}
	defer func() {
		if ctx.Err() == nil {
			_ = os.RemoveAll(tmp)
		}
	}()
	archive := filepath.Join(tmp, "rootfs.tar")
	if e = c.Export(ctx, d, archive); e != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("客户端取消，临时归档保留在 %s，请确认 WSL 作业结束后清理: %w", tmp, e)
		}
		return e
	}
	return c.Import(ctx, name, dir, archive)
}
