//go:build !windows

package platform

import "os/exec"

func configureProcess(c *exec.Cmd, visible bool) {}
