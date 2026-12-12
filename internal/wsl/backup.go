package wsl

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateImportTarget checks only identity and path; it never creates a directory or starts WSL.
func (c *Client) ValidateImportTarget(ctx context.Context, name, dir string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if !filepath.IsAbs(dir) {
		return errors.New("请使用绝对安装路径")
	}
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		return errors.New("安装目录已占用，必须指定尚不存在的目录")
	}
	distros, err := c.List(ctx)
	if err != nil {
		return err
	}
	for _, distro := range distros {
		if strings.EqualFold(distro.Name, name) {
			return errors.New("发行版名称已存在")
		}
	}
	return nil
}

func (c *Client) validateImport(ctx context.Context, name, dir, archive string) error {
	if e := ValidateName(name); e != nil {
		return e
	}
	if !filepath.IsAbs(dir) || !filepath.IsAbs(archive) {
		return errors.New("请使用绝对路径")
	}
	// WSL 会拒绝把 .vhd/.vhdx 当 tar 导入（除非加 --vhd，那会改变安装语义），
	// 这里提前给出明确提示，而不是让用户在长时间等待后拿到原始错误。
	switch strings.ToLower(filepath.Ext(archive)) {
	case ".vhd", ".vhdx":
		return errors.New("归档不能是 .vhd/.vhdx 虚拟磁盘；请使用 tar 归档导入")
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

// exportFormat 按扩展名推断 --export --format；扩展名要压缩但 WSL 不支持 --format 时
// 明确拒绝，避免产出“名字是 .tar.gz、内容却是 tar”的文件。
func (c *Client) exportFormat(ctx context.Context, path string) ([]string, error) {
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		return c.formatArgs(ctx, "tar.gz")
	case strings.HasSuffix(lower, ".tar.xz") || strings.HasSuffix(lower, ".txz"):
		return c.formatArgs(ctx, "tar.xz")
	case strings.HasSuffix(lower, ".gz"), strings.HasSuffix(lower, ".xz"):
		return nil, errors.New("无法从扩展名推断导出格式；请使用 .tar、.tar.gz 或 .tar.xz")
	}
	return nil, nil
}

func (c *Client) formatArgs(ctx context.Context, format string) ([]string, error) {
	caps, e := c.Probe(ctx)
	if e != nil {
		return nil, e
	}
	if !caps.Format {
		return nil, fmt.Errorf("当前 WSL 不支持 --export --format；请改用 .tar 扩展名，否则 %s 里的内容与扩展名不符", "."+format)
	}
	return []string{"--format", format}, nil
}

func (c *Client) Export(ctx context.Context, d Distro, path string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	if !filepath.IsAbs(path) {
		return errors.New("请使用绝对路径")
	}
	extra, e := c.exportFormat(ctx, path)
	if e != nil {
		return e
	}
	// O_EXCL 预留目标，禁止覆盖用户已有归档；失败仅移除本次预留的文件。
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	f.Close()
	args := append([]string{"--export", d.Name, path}, extra...)
	_, e = c.call(ctx, true, nil, args...)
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
