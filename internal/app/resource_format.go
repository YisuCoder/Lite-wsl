package app

import (
	"fmt"
	"lite-wsl/internal/wsl"
	"strconv"
	"strings"
)

// resourceValues 仅格式化现有后端数据；不存在的数据明确显示不可用。
func (a *App) formatResourceValues(x wsl.Distro) (string, string, string) {
	missing := a.t("resource.unavailable")
	if x.State != wsl.Running {
		missing = a.t("resource.stopped")
		return missing, missing, missing
	}
	r, ok := a.Resources[x.Name]
	if !ok {
		return missing, missing, missing
	}
	memory, disk, load := strings.TrimSpace(r.Memory), strings.TrimSpace(r.Disk), strings.TrimSpace(r.Load)
	// /proc/meminfo 的值为虚拟机视角，这里只显示可用与总量，不声称是发行版独占。
	var total, available uint64
	for _, line := range strings.Split(memory, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		n, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			total = n
		case "MemAvailable:":
			available = n
		}
	}
	if total > 0 {
		memory = fmt.Sprintf("%.1f / %.1f GiB", float64(total-min(available, total))/(1024*1024), float64(total)/(1024*1024))
	}
	lines := strings.Split(disk, "\n")
	if len(lines) > 1 {
		f := strings.Fields(lines[len(lines)-1])
		if len(f) >= 6 {
			disk = f[2] + " / " + f[1] + " · " + f[4]
		}
	}
	if f := strings.Fields(load); len(f) >= 3 {
		load = strings.Join(f[:3], " / ")
	}
	if memory == "" {
		memory = missing
	}
	if disk == "" {
		disk = missing
	}
	if load == "" {
		load = missing
	}
	return memory, disk, load
}

func (a *App) RebuildResourceLabels() {
	a.ResourceLabels = map[string][3]string{}
	for _, d := range a.Distros {
		m, v, l := a.formatResourceValues(d)
		a.ResourceLabels[d.Name] = [3]string{m, v, l}
	}
}
func (a *App) resourceValues(d wsl.Distro) (string, string, string) {
	if d.State != wsl.Running {
		return "—", "—", "—"
	}
	if x, ok := a.ResourceLabels[d.Name]; ok {
		return x[0], x[1], x[2]
	}
	return "—", "—", "—"
}
