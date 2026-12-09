package wsl

import (
	"context"
	"errors"
	"os/exec"
	"strings"

	"lite-wsl/internal/platform"
)

func (c *Client) Lifecycle(ctx context.Context, op string, d Distro) error {
	if e := ValidateName(d.Name); e != nil && op != "shutdown" {
		return e
	}
	var e error
	switch op {
	case "start":
		_, e = c.Exec(ctx, d, false, nil, "/bin/true")
	case "stop":
		_, e = c.call(ctx, false, nil, "--terminate", d.Name)
	case "restart":
		if e = c.Lifecycle(ctx, "stop", d); e == nil {
			e = c.Lifecycle(ctx, "start", d)
		}
	case "default":
		_, e = c.call(ctx, false, nil, "--set-default", d.Name)
	case "unregister":
		_, e = c.call(ctx, true, nil, "--unregister", d.Name)
	case "shutdown":
		_, e = c.call(ctx, false, nil, "--shutdown")
	default:
		e = errors.New("未知操作")
	}
	return e
}
func (c *Client) Launch(ctx context.Context, kind string, d Distro, command string) error {
	if e := ValidateName(d.Name); e != nil {
		return e
	}
	c.mu.Lock()
	terminalCommand, idePath := c.TerminalCommand, c.IDEPath
	c.mu.Unlock()
	r := platform.Request{Detached: true, Visible: true}
	wslArgs := append(c.target(ctx, d), "--cd", "~")
	if command != "" {
		wslArgs = append(wslArgs, "--exec", "sh", "-lc", command)
	}
	switch kind {
	case "terminal":
		term := strings.TrimSpace(terminalCommand)
		if term == "" {
			term = "auto"
		}
		switch term {
		case "wt", "wt-preview":
			r.Program = "wt.exe"
			r.Args = append([]string{"wsl.exe"}, wslArgs...)
		case "cmd":
			// 经典控制台直接运行 wsl.exe，不经过 cmd.exe 的元字符解析。
			r.Program = "wsl.exe"
			r.Args = wslArgs
		case "auto":
			if _, e := exec.LookPath("wt.exe"); e == nil {
				r.Program = "wt.exe"
				r.Args = append([]string{"wsl.exe"}, wslArgs...)
			} else {
				r.Program = "wsl.exe"
				r.Args = wslArgs
			}
		default:
			fields := strings.Fields(term)
			if len(fields) == 0 {
				return errors.New("终端命令为空")
			}
			r.Program = expandToken(fields[0], d)
			for _, f := range fields[1:] {
				r.Args = append(r.Args, expandToken(f, d))
			}
			r.Args = append(r.Args, wslArgs...)
		}
	case "explorer":
		r.Program = "explorer.exe"
		r.Args = []string{`\\wsl.localhost\` + d.Name + `\`}
	case "ide":
		ide := strings.TrimSpace(idePath)
		if ide == "" {
			ide = "code"
		}
		_, e := c.Exec(ctx, d, false, nil, "sh", "-lc", ide+" ~")
		return e
	default:
		return errors.New("未知启动器")
	}
	_, e := c.Runner.Run(ctx, r)
	return e
}

func expandToken(s string, d Distro) string {
	return strings.NewReplacer("$DISTRO_NAME", d.Name, "$DISTRO_ID", d.ID, "$WSL", "wsl.exe").Replace(s)
}

func (c *Client) ConfigureLaunchers(terminal, ide string) {
	c.mu.Lock()
	c.TerminalCommand = terminal
	c.IDEPath = ide
	c.mu.Unlock()
}
