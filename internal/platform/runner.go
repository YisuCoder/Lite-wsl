package platform

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

type Request struct {
	Program           string
	Args              []string
	Input             []byte
	Visible, Detached bool
}
type Result struct {
	Stdout, Stderr []byte
	ExitCode       int
}
type Runner interface {
	Run(context.Context, Request) (Result, error)
}
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, r Request) (Result, error) {
	cmd := exec.CommandContext(ctx, r.Program, r.Args...)
	if r.Detached {
		cmd = exec.Command(r.Program, r.Args...)
	}
	cmd.Env = append([]string{}, os.Environ()...)
	for i := len(cmd.Env) - 1; i >= 0; i-- {
		if strings.HasPrefix(strings.ToUpper(cmd.Env[i]), "WSL_UTF8=") {
			cmd.Env = append(cmd.Env[:i], cmd.Env[i+1:]...)
		}
	}
	cmd.Env = append(cmd.Env, "WSL_UTF8=1")
	configureProcess(cmd, r.Visible)
	cmd.Stdin = bytes.NewReader(r.Input)
	var out, errout bytes.Buffer
	// os/exec 为两个独立管道并发复制输出，避免单管道阻塞。
	cmd.Stdout = &out
	cmd.Stderr = &errout
	if r.Detached {
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return Result{ExitCode: -1}, err
		}
		go func() { _ = cmd.Wait() }()
		return Result{}, nil
	}
	err := cmd.Run()
	code := 0
	if err != nil {
		code = -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return Result{out.Bytes(), errout.Bytes(), code}, err
}
