package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"lite-wsl/internal/wsl"
)

// FetchResources 仅查询运行中的发行版；不会为了监控启动已停止发行版。
func FetchResources(ctx context.Context, b Backend, ds []wsl.Distro) (map[string]wsl.Resources, string) {
	res := map[string]wsl.Resources{}
	var errs []string
	for _, d := range ds {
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

type Poller struct {
	mu      sync.Mutex
	busy    bool
	stop    chan struct{}
	done    chan struct{}
	stopped bool
	Every   time.Duration
	Fetch   func(context.Context) (map[string]wsl.Resources, string)
	Apply   func(map[string]wsl.Resources, string)
}

func NewPoller(every time.Duration, fetch func(context.Context) (map[string]wsl.Resources, string), apply func(map[string]wsl.Resources, string)) *Poller {
	if every <= 0 {
		every = 5 * time.Second
	}
	return &Poller{Every: every, Fetch: fetch, Apply: apply, stopped: true}
}

// FetchOnce 不重入：上一次探测未结束时直接跳过。
func (p *Poller) FetchOnce(ctx context.Context) bool {
	p.mu.Lock()
	if p.busy {
		p.mu.Unlock()
		return false
	}
	p.busy = true
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.busy = false; p.mu.Unlock() }()
	res, note := p.Fetch(ctx)
	if p.Apply != nil {
		p.Apply(res, note)
	}
	return true
}

func (p *Poller) Start(ctx context.Context) {
	p.mu.Lock()
	if !p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = false
	p.stop = make(chan struct{})
	p.done = make(chan struct{})
	stop, done := p.stop, p.done
	p.mu.Unlock()
	go func() {
		defer close(done)
		tick := time.NewTicker(p.Every)
		defer tick.Stop()
		p.FetchOnce(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-tick.C:
				p.FetchOnce(ctx)
			}
		}
	}()
}

func (p *Poller) Stop() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	stop, done := p.stop, p.done
	p.mu.Unlock()
	close(stop)
	<-done
}
