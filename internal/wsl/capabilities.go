package wsl

import (
	"context"
	"strings"
)

// capabilities 探测一次 wsl.exe 是否支持 --distribution-id；旧版本回退 -d。
func (c *Client) capabilities(ctx context.Context) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.probed {
		return c.idSupported
	}
	help, e := c.call(ctx, false, nil, "--help")
	if e == nil {
		c.probed = true
		c.idSupported = strings.Contains(help, "--distribution-id")
	}
	return c.idSupported
}
