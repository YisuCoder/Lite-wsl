package wsl

import (
	"regexp"
	"strconv"
	"strings"
)

var columns = regexp.MustCompile(`\s{2,}`)

func Names(s string) []string {
	var n []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if l != "" {
			n = append(n, l)
		}
	}
	return n
}
func ParseVerbose(s string) []Distro {
	var ds []Distro
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		v, e := strconv.Atoi(f[len(f)-1])
		if e != nil || (v != 1 && v != 2) {
			continue
		}
		name := strings.TrimSpace(strings.Join(f[:len(f)-2], " "))
		def := strings.HasPrefix(name, "*")
		name = strings.TrimSpace(strings.TrimPrefix(name, "*"))
		state := Unknown
		switch strings.ToLower(f[len(f)-2]) {
		case "running", "运行中", "正在运行":
			state = Running
		case "stopped", "已停止":
			state = Stopped
		default:
			state = Transition
		}
		ds = append(ds, Distro{Name: name, Version: v, State: state, Default: def})
	}
	return ds
}
func ParseOnline(s string) []Online {
	var result []Online
	started := false
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		f := columns.Split(l, 2)
		if len(f) < 2 {
			continue
		}
		if strings.EqualFold(f[0], "NAME") {
			started = true
			continue
		}
		if !started {
			continue
		}
		result = append(result, Online{f[0], f[1]})
	}
	return result
}
