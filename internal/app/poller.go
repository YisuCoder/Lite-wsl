package app

import (
	"context"
	"fmt"
	"lite-wsl/internal/wsl"
	"strings"
	"sync"
	"time"
)

func FetchResources(ctx context.Context, b Backend, ds []wsl.Distro) (map[string]wsl.Resources, string) {
	res := map[string]wsl.Resources{}
	var errs []string
	for _, d := range ds {
		if ctx.Err() != nil {
			break
		}
		if d.State != wsl.Running {
			continue
		}
		r, e := b.Resources(ctx, d)
		if e != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", d.Name, e))
			continue
		}
		res[d.Name] = r
	}
	return res, strings.Join(errs, "; ")
}

// Poller 的 Stop 只取消上下文，不等待后台 Fetch 或 UI 回调。
// Done 仅供测试和事件循环结束后的回收使用，不能在 UI 事件中等待。
type Poller struct {
	Timer func(time.Duration) (<-chan time.Time, func())

	mu                                 sync.Mutex
	busy, stopped, started, foreground bool
	generation                         uint64
	cancel                             context.CancelFunc
	done                               chan struct{}
	wake                               chan struct{}
	Every                              time.Duration
	Fetch                              func(context.Context) (map[string]wsl.Resources, string)
	Apply                              func(map[string]wsl.Resources, string)
}

func NewPoller(every time.Duration, fetch func(context.Context) (map[string]wsl.Resources, string), apply func(map[string]wsl.Resources, string)) *Poller {
	if every <= 0 {
		every = 5 * time.Second
	}
	return &Poller{Every: every, Fetch: fetch, Apply: apply, stopped: true, foreground: true, wake: make(chan struct{}, 1)}
}
func (p *Poller) FetchOnce(ctx context.Context) bool {
	p.mu.Lock()
	if p.busy || ctx.Err() != nil {
		p.mu.Unlock()
		return false
	}
	p.busy = true
	gen, managed := p.generation, p.started
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.busy = false; p.mu.Unlock() }()
	res, note := p.Fetch(ctx)
	p.mu.Lock()
	valid := ctx.Err() == nil && (!managed || (!p.stopped && gen == p.generation))
	p.mu.Unlock()
	if valid && p.Apply != nil {
		p.Apply(res, note)
	}
	return true
}
func (p *Poller) Start(parent context.Context) {
	p.mu.Lock()
	if !p.stopped {
		p.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	p.cancel = cancel
	p.stopped = false
	p.started = true
	p.generation++
	p.done = make(chan struct{})
	done := p.done
	p.mu.Unlock()
	go func() {
		defer close(done)
		p.FetchOnce(ctx)
		for {
			p.mu.Lock()
			every := p.Every
			if !p.foreground {
				every = max(30*time.Second, every*6)
			}
			p.mu.Unlock()
			factory := p.Timer
			if factory == nil {
				factory = func(d time.Duration) (<-chan time.Time, func()) {
					t := time.NewTimer(d)
					return t.C, func() { t.Stop() }
				}
			}
			ch, stop := factory(every)
			select {
			case <-ctx.Done():
				stop()
				return
			case <-p.wake:
				stop()
			case <-ch:
			}
			if ctx.Err() != nil {
				return
			}
			p.FetchOnce(ctx)
		}
	}()
}
func (p *Poller) Stop() {
	p.mu.Lock()
	p.stopped = true
	p.generation++
	cancel := p.cancel
	p.cancel = nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
func (p *Poller) Done() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done == nil {
		ch := make(chan struct{})
		close(ch)
		return ch
	}
	return p.done
}
func (p *Poller) Configure(every time.Duration, foreground bool) {
	p.mu.Lock()
	if p.Every == every && p.foreground == foreground {
		p.mu.Unlock()
		return
	}
	p.Every = every
	p.foreground = foreground
	p.mu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *Poller) Refresh() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *Poller) Active() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.started && !p.stopped }
