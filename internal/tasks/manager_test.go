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

func TestClearFinishedNotifiesOutsideLockAndPrunes(t *testing.T) {
	m := NewManager()
	m.Limit = 3
	completed := make(chan struct{}, 1)
	m.OnComplete = func(Task) { completed <- struct{}{} }
	for i := 0; i < 8; i++ {
		_, e := m.Submit(context.Background(), "k", "x", "完成", func(context.Context, func(string)) error { return nil })
		if e != nil {
			t.Fatal(e)
		}
		<-completed
	}
	if len(m.Snapshot()) > 3 {
		t.Fatal("历史任务无限增长")
	}
	for _, task := range m.Snapshot() {
		if task.Cancel != nil {
			t.Fatal("完成后保留 cancel")
		}
	}
	m.OnChange = func() { _ = m.Snapshot() }
	done := make(chan struct{})
	go func() { m.ClearFinished(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("回调重入锁死")
	}
}

func TestPrunesAtSubmitWithRunningTasks(t *testing.T) {
	m := NewManager()
	m.Limit = 3
	block := make(chan struct{})
	done := make(chan struct{}, 10)
	m.OnComplete = func(Task) { done <- struct{}{} }
	m.Submit(context.Background(), "running", "x", "运行", func(ctx context.Context, stage func(string)) error { <-block; return nil })
	for i := 0; i < 8; i++ {
		m.Submit(context.Background(), "done", "x", "完成", func(ctx context.Context, stage func(string)) error { return nil })
		<-done
	}
	if got := len(m.Snapshot()); got > 4 {
		t.Fatalf("历史上限失控: %d", got)
	}
	close(block)
	<-done
}
