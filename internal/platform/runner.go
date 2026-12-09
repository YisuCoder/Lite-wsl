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

// maxOutputBytes 限制单条流捕获量；超限后仍持续读取并丢弃，避免子进程因管道写满而阻塞。
const maxOutputBytes = 2 << 20

var outputTruncatedMarker = []byte("\n[输出已截断：超过 2 MiB]\n")

type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	limit := b.limit
	if limit <= 0 {
		limit = maxOutputBytes
	}
	room := limit - b.buf.Len()
	if room > 0 {
		if len(p) <= room {
			_, _ = b.buf.Write(p)
		} else {
			_, _ = b.buf.Write(p[:room])
			b.truncated = true
		}
	} else {
		b.truncated = true
	}
	return len(p), nil
}

func (b *cappedBuffer) Bytes() []byte {
	out := b.buf.Bytes()
	if !b.truncated {
		return out
	}
	// 复制后追加标记，不能修改 bytes.Buffer 的底层数组边界。
	marked := make([]byte, 0, len(out)+len(outputTruncatedMarker))
	marked = append(marked, out...)
	return append(marked, outputTruncatedMarker...)
}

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
	var out, errout cappedBuffer
	// os/exec 为两个独立管道并发复制输出，避免单管道阻塞；每条流独立限流。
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
