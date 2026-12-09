package wsl

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type DetailInfo struct {
	ID, Path, VHDPath, WSLVersion, LinuxOS string
	VHDBytes                               int64
	VHDKnown                               bool
}

var linuxUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]*[$]?$`)
var resizeValue = regexp.MustCompile(`^[1-9][0-9]*(B|M|MB|G|GB|T|TB)$`)

func (c *Client) Details(ctx context.Context, d Distro) (DetailInfo, error) {
	info := DetailInfo{ID: d.ID, Path: d.Path}
	text, e := c.call(ctx, false, nil, "--version")
	if e != nil {
		return info, e
	}
	info.WSLVersion = strings.TrimSpace(text)
	if d.Path != "" {
		info.VHDPath = filepath.Join(d.Path, "ext4.vhdx")
		fi, e := os.Stat(info.VHDPath)
		if e == nil && fi.Mode().IsRegular() {
			info.VHDBytes = fi.Size()
			info.VHDKnown = true
		} else if e != nil && !errors.Is(e, os.ErrNotExist) {
			return info, e
		}
	}
	return info, nil
}
func (c *Client) SystemInfo(ctx context.Context, d Distro) (string, error) {
	ds, e := c.List(ctx)
	if e != nil {
		return "", e
	}
	for _, x := range ds {
		if x.Name == d.Name && x.State == Running {
			return c.Exec(ctx, x, false, nil, "cat", "/etc/os-release")
		}
	}
	return "", errors.New("发行版未运行；系统信息查询不会自动启动它")
}
func (c *Client) Manage(ctx context.Context, d Distro, op, value string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	caps, e := c.Probe(ctx)
	if e != nil {
		return e
	}
	var args []string
	switch op {
	case "move":
		if !caps.Move {
			return errors.New("当前 WSL 不支持 --manage --move")
		}
		if !filepath.IsAbs(value) {
			return errors.New("目标必须为绝对路径")
		}
		if _, e := os.Lstat(value); !errors.Is(e, os.ErrNotExist) {
			return errors.New("目标目录必须尚不存在")
		}
		args = []string{"--manage", d.Name, "--move", value}
	case "resize":
		if !caps.Resize {
			return errors.New("当前 WSL 不支持 --manage --resize（需支持该选项的 Store WSL，官方要求 2.5+）")
		}
		if !resizeValue.MatchString(value) {
			return errors.New("容量应为正整数与单位，例如 256GB；不支持小数")
		}
		args = []string{"--manage", d.Name, "--resize", value}
	case "user":
		if !caps.DefaultUser {
			return errors.New("当前 WSL 不支持 --set-default-user；可读取 wsl.conf 后修改 [user] default")
		}
		if !linuxUser.MatchString(value) {
			return errors.New("Linux 用户名无效")
		}
		args = []string{"--manage", d.Name, "--set-default-user", value}
	case "version":
		if !caps.Convert {
			return errors.New("当前 WSL 不支持 --set-version")
		}
		if value != "1" && value != "2" {
			return errors.New("WSL 版本只能为 1 或 2")
		}
		args = []string{"--set-version", d.Name, value}
	default:
		return errors.New("未知管理操作")
	}
	ds, e := c.List(ctx)
	if e != nil {
		return e
	}
	found := false
	for _, x := range ds {
		if x.Name == d.Name {
			if d.ID != "" && x.ID != d.ID {
				return errors.New("目标身份已变化")
			}
			found = true
			if x.State != Stopped && op != "user" {
				return errors.New("请先明确停止目标发行版，再执行管理操作")
			}
			if op == "resize" && x.Version != 2 {
				return errors.New("磁盘扩容仅适用于 WSL 2")
			}
		}
		if op == "resize" && x.State != Stopped {
			return errors.New("扩容前必须由用户明确关闭所有 WSL 发行版；本操作不会自动 shutdown")
		}
	}
	if !found {
		return errors.New("发行版已不存在")
	}
	if _, e = c.call(ctx, true, nil, args...); e != nil {
		return e
	}
	if op == "move" || op == "version" {
		after, e := c.List(ctx)
		if e != nil {
			return fmt.Errorf("命令完成但结果刷新失败: %w", e)
		}
		for _, x := range after {
			if x.Name == d.Name {
				if op == "version" && fmt.Sprint(x.Version) != value {
					return errors.New("转换命令完成，但列表版本未达到目标")
				}
				if op == "move" && !strings.EqualFold(filepath.Clean(x.Path), filepath.Clean(value)) {
					return errors.New("移动命令完成，但注册表安装路径尚未确认；请刷新核对")
				}
				return nil
			}
		}
		return errors.New("命令完成后未找到目标发行版")
	}
	return nil
}
