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

// Task 描述一次用户可见的长任务。不提供虚假百分比，只暴露阶段与状态。
type Task struct {
	ID, Key, Kind, Title, Stage, Err string
	State                            State
	Started, Updated                 time.Time
	Cancel                           func()
}

type Manager struct {
	mu         sync.Mutex
	tasks      map[string]*Task
	order      []string
	running    map[string]string
	seq        int
	OnChange   func()
	OnComplete func(Task)
	Limit      int
}

func NewManager() *Manager { return &Manager{tasks: map[string]*Task{}, running: map[string]string{}} }

func (m *Manager) changed() {
	if m.OnChange != nil {
		m.OnChange()
	}
}

// Submit 启动后台任务；同一互斥键同时只允许一个任务。
func (m *Manager) Submit(ctx context.Context, key, kind, title string, fn func(ctx context.Context, stage func(string)) error) (string, error) {
	m.mu.Lock()
	if id, ok := m.running[key]; ok {
		cur := m.tasks[id]
		m.mu.Unlock()
		return "", fmt.Errorf("该操作正在进行中（%s）", cur.Title)
	}
	m.seq++
	id := fmt.Sprintf("task-%d", m.seq)
	runCtx, cancel := context.WithCancel(ctx)
	t := &Task{ID: id, Key: key, Kind: kind, Title: title, Stage: "准备中", State: Pending, Started: time.Now(), Cancel: cancel}
	m.tasks[id] = t
	m.order = append(m.order, id)
	m.running[key] = id
	limit := m.Limit
	if limit <= 0 {
		limit = 100
	}
	for len(m.order) > limit {
		removed := false
		for i, oldID := range m.order {
			old := m.tasks[oldID]
			if old.State != Pending && old.State != Running {
				delete(m.tasks, oldID)
				m.order = append(m.order[:i], m.order[i+1:]...)
				removed = true
				break
			}
		}
		if !removed {
			break
		}
	}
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
		err := fn(runCtx, stage)
		cancel()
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
		limit := m.Limit
		if limit <= 0 {
			limit = 100
		}
		for len(m.order) > limit {
			removed := false
			for i, oldID := range m.order {
				old := m.tasks[oldID]
				if old.State != Pending && old.State != Running {
					delete(m.tasks, oldID)
					m.order = append(m.order[:i], m.order[i+1:]...)
					removed = true
					break
				}
			}
			if !removed {
				break
			}
		}
		m.mu.Unlock()
		m.changed()
		if m.OnComplete != nil {
			m.OnComplete(finished)
		}
	}()
	return id, nil
}

// Cancel 只取消客户端等待；WSL 作业可能仍在运行，界面必须明确提示。
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	t, ok := m.tasks[id]
	if !ok {
		m.mu.Unlock()
		return errors.New("任务不存在")
	}
	if t.State != Pending && t.State != Running {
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
		out = append(out, *m.tasks[id])
	}
	return out
}
func (m *Manager) ClearFinished() {
	m.mu.Lock()
	keep := m.order[:0]
	for _, id := range m.order {
		t := m.tasks[id]
		if t.State == Pending || t.State == Running {
			keep = append(keep, id)
		} else {
			delete(m.tasks, id)
		}
	}
	m.order = keep
	m.mu.Unlock()
	m.changed()
}
