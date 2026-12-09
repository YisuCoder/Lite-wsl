package tasks

import (
	"context"
	"errors"
	"testing"
	"time"
)

func wait(t *testing.T, m *Manager, id string, want State) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if v, _ := m.Task(id); v.State == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	v, _ := m.Task(id)
	t.Fatalf("state=%s want %s", v.State, want)
}
func TestSubmitFailureStagesAndMutex(t *testing.T) {
	m := NewManager()
	started := make(chan struct{})
	release := make(chan struct{})
	id, e := m.Submit(context.Background(), "op", "backup", "导出", func(ctx context.Context, stage func(string)) error {
		stage("导出中")
		close(started)
		<-release
		return errors.New("磁盘已满")
	})
	if e != nil {
		t.Fatal(e)
	}
	<-started
	if _, e := m.Submit(context.Background(), "op", "backup", "重复", func(context.Context, func(string)) error { return nil }); e == nil {
		t.Fatal("同名任务应被拒绝")
	}
	close(release)
	wait(t, m, id, Failed)
	v, _ := m.Task(id)
	if v.Err != "磁盘已满" || v.Stage != "失败" {
		t.Fatalf("%+v", v)
	}
	if m.Busy("op") {
		t.Fatal("失败后互斥未释放")
	}
	id2, _ := m.Submit(context.Background(), "op2", "import", "导入", func(context.Context, func(string)) error { return nil })
	wait(t, m, id2, Succeeded)
	m.ClearFinished()
	if len(m.Snapshot()) != 0 {
		t.Fatal("完成任务未清理")
	}
}
func TestCanceledState(t *testing.T) {
	m := NewManager()
	ctx, cancel := context.WithCancel(context.Background())
	id, _ := m.Submit(ctx, "k", "install", "安装", func(ctx context.Context, stage func(string)) error { <-ctx.Done(); return ctx.Err() })
	cancel()
	wait(t, m, id, Canceled)
	v, _ := m.Task(id)
	if v.Stage != "已取消客户端等待" {
		t.Fatalf("%+v", v)
	}
}
