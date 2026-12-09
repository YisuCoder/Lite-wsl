package wsl

import (
	"context"
	"errors"
	"strings"
)

func (c *Client) Resources(ctx context.Context, d Distro) (Resources, error) {
	// 每次资源采样先核对运行列表；不为已停止发行版执行 Linux 命令。
	s, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return Resources{}, e
	}
	found := false
	for _, n := range Names(s) {
		if n == d.Name {
			found = true
		}
	}
	if !found {
		return Resources{}, errors.New("资源不可用：发行版未运行")
	}
	out, e := c.Exec(ctx, d, false, nil, "sh", "-c", `cat /proc/meminfo; printf '\n__DISK__\n'; df -h /; printf '\n__LOAD__\n'; cat /proc/loadavg`)
	if e != nil {
		return Resources{}, e
	}
	p := strings.Split(out, "__DISK__")
	if len(p) != 2 {
		return Resources{}, errors.New("资源输出格式无效")
	}
	q := strings.Split(p[1], "__LOAD__")
	if len(q) != 2 {
		return Resources{}, errors.New("资源输出格式无效")
	}
	var mem []string
	for _, l := range strings.Split(p[0], "\n") {
		if strings.HasPrefix(l, "MemTotal:") || strings.HasPrefix(l, "MemAvailable:") {
			mem = append(mem, l)
		}
	}
	return Resources{strings.Join(mem, "\n"), strings.TrimSpace(q[0]), strings.TrimSpace(q[1])}, nil
}
