package platform

import (
	"os/exec"
	"syscall"
)

func configureProcess(c *exec.Cmd, visible bool) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: !visible}
	if visible {
		c.SysProcAttr.CreationFlags = 0x00000010
	}
}
