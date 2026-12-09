package wsl

import (
	"context"
	"errors"
	"strings"
)

// resourceQuery 一次 shell 调用取回三类数据，减少对同一发行版的进程启动次数。
// 只读 /proc 与 df，不写文件、不启动服务，也不改变发行版状态。
const resourceQuery = `cat /proc/meminfo; printf '\n__DISK__\n'; df -h /; printf '\n__LOAD__\n'; cat /proc/loadavg`

// Resources 取单个发行版的资源。先只读查一次运行列表，绝不为已停止的发行版执行 Linux 命令
// （Exec 在 WSL2 上会隐式启动发行版）。
func (c *Client) Resources(ctx context.Context, d Distro) (Resources, error) {
	// 每次资源采样先核对运行列表；不为已停止发行版执行 Linux 命令。
	s, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return Resources{}, e
	}
	if !runningNames(s)[d.Name] {
		return Resources{}, errors.New("资源不可用：发行版未运行")
	}
	return c.resourcesRunning(ctx, d)
}

func (c *Client) resourcesRunning(ctx context.Context, d Distro) (Resources, error) {
	out, e := c.Exec(ctx, d, false, nil, "sh", "-c", resourceQuery)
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
	// Memory 是 WSL 虚拟机视角的共享内存，Disk 来自 df，Load 是平均负载而非 CPU 使用率。
	return Resources{strings.Join(mem, "\n"), strings.TrimSpace(q[0]), strings.TrimSpace(q[1])}, nil
}

func runningNames(list string) map[string]bool {
	names := map[string]bool{}
	for _, n := range Names(list) {
		names[n] = true
	}
	return names
}

// BatchResources 每次快照只校正一次运行列表，之后的 Linux 采样串行执行（并发上限 1），
// 单个发行版失败只记录该发行版的错误，不影响其他发行版。
func (c *Client) BatchResources(ctx context.Context, ds []Distro) (map[string]Resources, string) {
	result := map[string]Resources{}
	running, e := c.call(ctx, false, nil, "--list", "--running", "--quiet")
	if e != nil {
		return result, e.Error()
	}
	names := runningNames(running)
	var notes []string
	done := map[string]bool{}
	for _, d := range ds {
		if ctx.Err() != nil {
			break
		}
		if d.State != Running || !names[d.Name] || done[d.Name] {
			continue
		}
		done[d.Name] = true
		r, e := c.resourcesRunning(ctx, d)
		if e != nil {
			if ctx.Err() != nil {
				// 取消不是发行版故障，不要把 "context canceled" 混进资源提示。
				break
			}
			notes = append(notes, d.Name+": "+e.Error())
			continue
		}
		result[d.Name] = r
	}
	return result, strings.Join(notes, "; ")
}
