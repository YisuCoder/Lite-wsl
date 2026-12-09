package wsl

import (
	"context"
	"fmt"
	"lite-wsl/internal/platform"
	"strings"
)

type Capabilities struct{ DistributionID, Move, Resize, DefaultUser, Convert bool }

// Probe 接受帮助文本的非零退出码；WSL 3.0.5 的 --help 实测返回 255。
// 只有识别到真实命令选项才缓存成功，不以本地化描述或版本猜测能力。
func (c *Client) Probe(ctx context.Context) (Capabilities, error) {
	c.probeMu.Lock()
	defer c.probeMu.Unlock()
	c.mu.Lock()
	if c.probed {
		caps := c.caps
		c.mu.Unlock()
		return caps, nil
	}
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	r, e := c.Runner.Run(ctx, platform.Request{Program: "wsl.exe", Args: []string{"--help"}})
	if ctx.Err() != nil {
		return Capabilities{}, ctx.Err()
	}
	text := Decode(r.Stdout) + Decode(r.Stderr)
	if !strings.Contains(text, "--") {
		return Capabilities{}, fmt.Errorf("无法识别 WSL 帮助输出 (exit=%d): %v %s", r.ExitCode, e, text)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.caps = Capabilities{strings.Contains(text, "--distribution-id"), strings.Contains(text, "--move"), strings.Contains(text, "--resize"), strings.Contains(text, "--set-default-user"), strings.Contains(text, "--set-version")}
	c.probed = true
	c.idSupported = c.caps.DistributionID
	return c.caps, nil
}
func (c *Client) capabilities(ctx context.Context) bool {
	caps, _ := c.Probe(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	return caps.DistributionID || c.idSupported
}
