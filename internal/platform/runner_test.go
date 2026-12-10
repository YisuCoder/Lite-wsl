package platform

import (
	"bytes"
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCappedBufferKeepsLimitAndReportsFullWrite(t *testing.T) {
	c := &cappedBuffer{limit: 4}
	n, e := c.Write([]byte("ab"))
	if n != 2 || e != nil || c.truncated {
		t.Fatalf("%d %v %v", n, e, c.truncated)
	}
	// 超限后仍必须报告已写入，避免子进程因短写提前退出。
	n, e = c.Write([]byte("cdef"))
	if n != 4 || e != nil || !c.truncated {
		t.Fatalf("短写: %d %v %v", n, e, c.truncated)
	}
	got := string(c.Bytes())
	if !strings.HasPrefix(got, "abcd") || !strings.Contains(got, "已截断") {
		t.Fatalf("%q", got)
	}
	if c2 := (&cappedBuffer{limit: 4}); func() bool { c2.Write([]byte("abcd")); return c2.truncated }() {
		t.Fatal("刚好等于上限不应标记截断")
	}
}

func TestExecRunnerCapsHugeOutput(t *testing.T) {
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh，跳过端到端输出上限测试")
	}
	old := captureLimit
	captureLimit = 64 << 10
	defer func() { captureLimit = old }()

	// 输出约为上限的 8 倍；stderr 保持小输出。
	r, e := (ExecRunner{}).Run(context.Background(), Request{
		Program: shell,
		Args:    []string{"-c", "head -c " + strconv.Itoa(8*captureLimit) + " /dev/zero | tr '\\0' x; echo err >&2"},
	})
	if e != nil {
		t.Fatal(e)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", r.ExitCode, r.Stderr)
	}
	if !r.Truncated {
		t.Fatal("未标记截断")
	}
	if len(r.Stdout) != captureLimit+len(truncatedMark) {
		t.Fatalf("stdout=%d", len(r.Stdout))
	}
	if !bytes.HasSuffix(r.Stdout, []byte(truncatedMark)) {
		t.Fatal("截断标记缺失")
	}
	if strings.Contains(string(r.Stderr), "已截断") || !strings.Contains(string(r.Stderr), "err") {
		t.Fatalf("stderr 被错误处理: %q", r.Stderr)
	}
}

func TestDetachedReturnsImmediately(t *testing.T) {
	shell, e := exec.LookPath("sh")
	if e != nil {
		t.Skip("没有 sh，跳过 detached 测试")
	}
	start := time.Now()
	r, e := (ExecRunner{}).Run(context.Background(), Request{
		Program:  shell,
		Args:     []string{"-c", "sleep 2"},
		Detached: true,
		Visible:  false,
	})
	if e != nil {
		t.Fatal(e)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d", r.ExitCode)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("detached 启动等待了 %s", elapsed)
	}
}
