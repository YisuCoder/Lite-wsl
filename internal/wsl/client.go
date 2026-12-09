package wsl

import (
	"context"
	"errors"
	"fmt"
	"lite-wsl/internal/platform"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Runner                   platform.Runner
	Registry                 func() ([]platform.Registration, error)
	Timeout                  time.Duration
	mu                       sync.Mutex
	probeMu                  sync.Mutex
	probed, idSupported      bool
	caps                     Capabilities
	TerminalCommand, IDEPath string
}

func New(r platform.Runner) *Client { return &Client{Runner: r, Timeout: 20 * time.Second} }
func (c *Client) call(ctx context.Context, long bool, input []byte, args ...string) (string, error) {
	if !long {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	r, e := c.Runner.Run(ctx, platform.Request{Program: "wsl.exe", Args: args, Input: input})
	out, errout := Decode(r.Stdout), Decode(r.Stderr)
	if e != nil || r.ExitCode != 0 {
		kind := "命令失败"
		combined := strings.ToLower(out + errout)
		switch {
		case errors.Is(e, exec.ErrNotFound):
			kind = "未安装 WSL"
		case errors.Is(e, context.DeadlineExceeded):
			kind = "查询超时"
		case strings.Contains(combined, "0x80070005") || strings.Contains(combined, "e_accessdenied"):
			kind = "权限不足"
		case strings.Contains(combined, "0x8007019e"):
			kind = "WSL 功能未启用"
		case strings.Contains(combined, "0x80370102"):
			kind = "虚拟化不可用"
		}
		if e != nil {
			return "", fmt.Errorf("%s (exit=%d): %w\n%s%s", kind, r.ExitCode, e, out, errout)
		}
		return "", fmt.Errorf("%s (exit=%d): %s%s", kind, r.ExitCode, out, errout)
	}
	return out, nil
}
func (c *Client) List(ctx context.Context) ([]Distro, error) {
	quiet, e := c.call(ctx, false, nil, "--list", "--quiet")
	if e != nil {
		return nil, e
	}
	names := Names(quiet)
	if len(names) == 0 {
		return []Distro{}, nil
	}
	verbose, e := c.call(ctx, false, nil, "--list", "--verbose")
	if e != nil {
		return nil, e
	}
	running, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return nil, e
	}
	run := map[string]bool{}
	for _, n := range Names(running) {
		run[n] = true
	}
	parsed := ParseVerbose(verbose)
	var regs []platform.Registration
	if c.Registry != nil {
		regs, e = c.Registry()
		if e != nil {
			return nil, fmt.Errorf("读取注册表: %w", e)
		}
	}
	ds := make([]Distro, 0, len(names))
	for _, name := range names {
		d := Distro{Name: name, State: Unknown}
		for _, p := range parsed {
			if p.Name == name {
				d = p
				break
			}
		}
		if run[name] {
			d.State = Running
		} else if d.State != Transition {
			d.State = Stopped
		}
		for _, r := range regs {
			if r.Name == name {
				d.ID = r.ID
				d.Path = r.Path
			}
		}
		ds = append(ds, d)
	}
	return ds, nil
}
func (c *Client) target(ctx context.Context, d Distro) []string {
	if c.capabilities(ctx) && d.ID != "" {
		return []string{"--distribution-id", d.ID}
	}
	return []string{"-d", d.Name}
}
func ValidateName(s string) error {
	if strings.TrimSpace(s) == "" || strings.HasPrefix(s, "-") || strings.ContainsAny(s, "\x00\r\n/\\") {
		return errors.New("发行版名称无效")
	}
	return nil
}
func (c *Client) Exec(ctx context.Context, d Distro, root bool, input []byte, args ...string) (string, error) {
	if e := ValidateName(d.Name); e != nil {
		return "", e
	}
	a := c.target(ctx, d)
	if root {
		a = append(a, "-u", "root")
	}
	a = append(a, "--exec")
	a = append(a, args...)
	return c.call(ctx, false, input, a...)
}
