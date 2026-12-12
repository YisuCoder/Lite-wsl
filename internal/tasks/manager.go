package tasks

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type State string

const (
	Pending   State = "pending"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Canceled  State = "canceled"
)

// Task 描述一次用户可见的长任务。阶段与状态照实暴露；BytesDone/BytesTotal 只记录
// 实际传输字节，BytesTotal 为 0 表示长度未知，由界面决定不显示百分比。
// Cancel 只取消客户端等待；完成后会被置空，快照里不再持有取消函数。
type Task struct {
	ID, Key, Kind, Title, Stage, Err string
	State                            State
	BytesDone, BytesTotal            int64
	Started, Updated                 time.Time
	Cancel                           func()
}

// SetBytes 记录该 key 正在运行任务的真实传输字节；total <= 0 表示长度未知，
// 不据此推算完成百分比。
func (m *Manager) SetBytes(key string, done, total int64) {
	m.mu.Lock()
	task := m.tasks[m.running[key]]
	if task == nil || !active(task) {
		m.mu.Unlock()
		return
	}
	task.BytesDone, task.BytesTotal = max(done, 0), max(total, 0)
	m.mu.Unlock()
	m.changed()
}

type Manager struct {
	mu         sync.Mutex
	tasks      map[string]*Task
	order      []string
	running    map[string]string
	seq        int
	OnChange   func()
	OnComplete func(Task)
	// Limit 是任务历史条数上限（含运行中）；<=0 时使用默认值。
	Limit int
}

const defaultLimit = 100

func NewManager() *Manager { return &Manager{tasks: map[string]*Task{}, running: map[string]string{}} }

// hooks 在锁内取回调，调用方在锁外执行，回调因此可以安全重入 Manager。
// OnChange/OnComplete/Limit 必须在第一次 Submit 前设置。
func (m *Manager) hooks() (func(), func(Task)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.OnChange, m.OnComplete
}

func (m *Manager) changed() {
	if onChange, _ := m.hooks(); onChange != nil {
		onChange()
	}
}

func (m *Manager) limitLocked() int {
	if m.Limit <= 0 {
		return defaultLimit
	}
	return m.Limit
}

func active(t *Task) bool { return t != nil && (t.State == Pending || t.State == Running) }

// pruneLocked 单次遍历按顺序丢弃最旧的已结束任务，直到回到上限。
// 运行中的任务永不删除；全部在运行时保持超额，等完成后由下一次回收处理。
func (m *Manager) pruneLocked() {
	if len(m.order) <= m.limitLocked() {
		return
	}
	drop := len(m.order) - m.limitLocked()
	keep := m.order[:0]
	for _, id := range m.order {
		if drop > 0 && !active(m.tasks[id]) {
			delete(m.tasks, id)
			drop--
			continue
		}
		keep = append(keep, id)
	}
	m.order = keep
}

// Submit 启动后台任务；同一互斥键同时只允许一个任务。
func (m *Manager) Submit(ctx context.Context, key, kind, title string, fn func(ctx context.Context, stage func(string)) error) (string, error) {
	m.mu.Lock()
	if id, ok := m.running[key]; ok {
		cur := m.tasks[id]
		m.mu.Unlock()
		if cur != nil {
			return "", fmt.Errorf("该操作正在进行中（%s）", cur.Title)
		}
		return "", errors.New("该操作正在进行中")
	}
	m.seq++
	id := fmt.Sprintf("task-%d", m.seq)
	runCtx, cancel := context.WithCancel(ctx)
	t := &Task{ID: id, Key: key, Kind: kind, Title: title, Stage: "准备中", State: Pending, Started: time.Now(), Cancel: cancel}
	m.tasks[id] = t
	m.order = append(m.order, id)
	m.running[key] = id
	m.pruneLocked()
	m.mu.Unlock()
	m.changed()
	go func() {
		m.mu.Lock()
		t.State = Running
		t.Stage = "执行中"
		t.Updated = time.Now()
		m.mu.Unlock()
		m.changed()
		stage := func(s string) {
			m.mu.Lock()
			t.Stage = s
			t.Updated = time.Now()
			m.mu.Unlock()
			m.changed()
		}
		err := runGuarded(fn, runCtx, stage)
		cancel() // 无论成功、失败、取消都回收上下文，避免 cancel 泄漏
		m.mu.Lock()
		delete(m.running, key)
		t.Updated = time.Now()
		switch {
		case err != nil && errors.Is(err, context.Canceled):
			t.State, t.Err, t.Stage = Canceled, err.Error(), "已取消客户端等待"
		case err != nil:
			t.State, t.Err, t.Stage = Failed, err.Error(), "失败"
		default:
			t.State, t.Stage = Succeeded, "完成"
		}
		t.Cancel = nil
		finished := *t
		onComplete := m.OnComplete
		m.pruneLocked()
		m.mu.Unlock()
		m.changed()
		if onComplete != nil {
			onComplete(finished)
		}
	}()
	return id, nil
}

// runGuarded 把任务函数的 panic 变成 Failed，避免一个任务的 bug 拖垮整个进程、
// 同时保证 running 表与历史都不会被永久占住。
func runGuarded(fn func(context.Context, func(string)) error, ctx context.Context, stage func(string)) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("任务内部错误: %v", r)
		}
	}()
	return fn(ctx, stage)
}

// Cancel 只取消客户端等待；WSL 作业可能仍在运行，界面必须明确提示。
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	t, ok := m.tasks[id]
	if !ok {
		m.mu.Unlock()
		return errors.New("任务不存在")
	}
	if !active(t) {
		m.mu.Unlock()
		return errors.New("任务已结束")
	}
	cancel := t.Cancel
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}
func (m *Manager) Busy(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.running[key]
	return ok
}
func (m *Manager) BusyAny() bool { m.mu.Lock(); defer m.mu.Unlock(); return len(m.running) > 0 }
func (m *Manager) Task(id string) (Task, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[id]
	if !ok {
		return Task{}, false
	}
	return *t, true
}
func (m *Manager) Snapshot() []Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Task, 0, len(m.order))
	for _, id := range m.order {
		if t, ok := m.tasks[id]; ok {
			out = append(out, *t)
		}
	}
	return out
}

// ClearFinished 在锁外通知；没有可清理项时不触发重绘。
func (m *Manager) ClearFinished() {
	m.mu.Lock()
	keep := m.order[:0]
	removed := false
	for _, id := range m.order {
		t := m.tasks[id]
		if active(t) {
			keep = append(keep, id)
			continue
		}
		delete(m.tasks, id)
		removed = true
	}
	m.order = keep
	m.mu.Unlock()
	if removed {
		m.changed()
	}
}
