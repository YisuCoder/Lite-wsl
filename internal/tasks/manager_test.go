package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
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

func waitComplete(t *testing.T, ch <-chan Task) Task {
	t.Helper()
	select {
	case task := <-ch:
		return task
	case <-time.After(2 * time.Second):
		t.Fatal("等待任务完成超时")
		return Task{}
	}
}

// 任务的 panic 必须变成可见的失败，且释放互斥键，不能拖垮进程或永久占住任务表。
func TestPanicTaskFailsAndReleasesKey(t *testing.T) {
	m := NewManager()
	done := make(chan Task, 1)
	m.OnComplete = func(task Task) { done <- task }
	id, e := m.Submit(context.Background(), "k", "x", "崩溃任务", func(context.Context, func(string)) error {
		panic("boom")
	})
	if e != nil {
		t.Fatal(e)
	}
	task := waitComplete(t, done)
	if task.State != Failed || !strings.Contains(task.Err, "任务内部错误") {
		t.Fatalf("%+v", task)
	}
	if task.Cancel != nil {
		t.Fatal("失败后仍保留 cancel")
	}
	if m.Busy("k") {
		t.Fatal("panic 后互斥键未释放")
	}
	if v, ok := m.Task(id); !ok || v.State != Failed {
		t.Fatalf("%+v %v", v, ok)
	}
}

// 没有可清理项时不应触发重绘。
func TestClearFinishedWithoutFinishedDoesNotNotify(t *testing.T) {
	m := NewManager()
	var changes int32
	m.OnChange = func() { atomic.AddInt32(&changes, 1) }
	block := make(chan struct{})
	done := make(chan Task, 1)
	m.OnComplete = func(task Task) { done <- task }
	m.Submit(context.Background(), "k", "x", "运行中", func(ctx context.Context, stage func(string)) error { <-block; return nil })
	before := atomic.LoadInt32(&changes)
	m.ClearFinished()
	if got := atomic.LoadInt32(&changes); got != before {
		t.Fatalf("无变化仍通知了 %d 次", got-before)
	}
	if len(m.Snapshot()) != 1 {
		t.Fatal("清理误删了运行中任务")
	}
	close(block)
	waitComplete(t, done)
}

// OnChange/OnComplete 在锁外调用，可以直接重入 Manager 查询状态。
func TestHooksReenterManager(t *testing.T) {
	m := NewManager()
	var changes int32
	m.OnChange = func() {
		atomic.AddInt32(&changes, 1)
		_ = m.Snapshot()
		_ = m.BusyAny()
		m.ClearFinished()
	}
	done := make(chan Task, 1)
	m.OnComplete = func(task Task) {
		_ = m.Snapshot()
		m.Busy(task.Key)
		m.Cancel(task.ID)
		done <- task
	}
	id, e := m.Submit(context.Background(), "k", "x", "重入", func(ctx context.Context, stage func(string)) error {
		stage("阶段")
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if task := waitComplete(t, done); task.ID != id || task.State != Succeeded {
		t.Fatalf("%+v", task)
	}
	if atomic.LoadInt32(&changes) == 0 {
		t.Fatal("阶段变化没有通知")
	}
	if m.Busy("k") {
		t.Fatal("完成后互斥键未释放")
	}
}

// 并发提交/完成不丢锁、不让任务表越过上限。
func TestConcurrentTasksStayBounded(t *testing.T) {
	m := NewManager()
	m.Limit = 5
	done := make(chan Task, 32)
	m.OnComplete = func(task Task) { done <- task }
	const n = 20
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, e := m.Submit(context.Background(), fmt.Sprintf("k-%d", i), "x", "并发", func(context.Context, func(string)) error { return nil })
			if e != nil {
				t.Errorf("submit: %v", e)
			}
		}(i)
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		waitComplete(t, done)
	}
	if got := len(m.Snapshot()); got > 5 {
		t.Fatalf("历史条数=%d 超过上限 5", got)
	}
	if m.BusyAny() {
		t.Fatal("全部完成后仍报告忙")
	}
}

// 调低上限后，下一次 Submit 会把历史压回新上限。
func TestLoweringLimitPrunesOnNextSubmit(t *testing.T) {
	m := NewManager()
	done := make(chan Task, 16)
	m.OnComplete = func(task Task) { done <- task }
	for i := 0; i < 8; i++ {
		if _, e := m.Submit(context.Background(), "k", "x", "历史", func(context.Context, func(string)) error { return nil }); e != nil {
			t.Fatal(e)
		}
		waitComplete(t, done)
	}
	if got := len(m.Snapshot()); got != 8 {
		t.Fatalf("历史条数=%d", got)
	}
	m.Limit = 3
	if _, e := m.Submit(context.Background(), "last", "x", "收尾", func(context.Context, func(string)) error { return nil }); e != nil {
		t.Fatal(e)
	}
	waitComplete(t, done)
	if got := len(m.Snapshot()); got != 3 {
		t.Fatalf("上限调低后历史条数=%d，期望 3", got)
	}
}
