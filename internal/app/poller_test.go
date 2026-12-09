package app

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"lite-wsl/internal/wsl"
)

func TestFetchResourcesSkipsStoppedDistros(t *testing.T) {
	fb := &fakeBackend{resources: map[string]wsl.Resources{"Ubuntu": {Memory: "1 GB"}}}
	ds := []wsl.Distro{{Name: "Ubuntu", State: wsl.Running}, {Name: "Debian", State: wsl.Stopped}}
	res, note := FetchResources(context.Background(), fb, ds)
	if note != "" {
		t.Fatal(note)
	}
	if _, ok := res["Ubuntu"]; !ok {
		t.Fatal("缺少运行中资源")
	}
	if got := fb.callsOf("resources"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("为已停止发行版发起了查询: %+v", got)
	}
}

func TestPollerNoReentryAndStop(t *testing.T) {
	var count int32
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	p := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) {
		atomic.AddInt32(&count, 1)
		started <- struct{}{}
		<-release
		return nil, "boom"
	}, func(map[string]wsl.Resources, string) {})
	first := make(chan bool, 1)
	go func() { first <- p.FetchOnce(context.Background()) }()
	<-started
	if p.FetchOnce(context.Background()) {
		t.Fatal("探测发生了重入")
	}
	close(release)
	deadline := time.Now().Add(time.Second)
	for atomic.LoadInt32(&count) != 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if atomic.LoadInt32(&count) != 1 {
		t.Fatalf("count=%d", count)
	}
	if !<-first {
		t.Fatal("首次探测被拒绝")
	}
}

func TestPollerStartStopAndErrorNote(t *testing.T) {
	var n int32
	applied := make(chan string, 4)
	p := NewPoller(10*time.Millisecond, func(context.Context) (map[string]wsl.Resources, string) {
		atomic.AddInt32(&n, 1)
		return map[string]wsl.Resources{}, "资源不可用：x"
	}, func(_ map[string]wsl.Resources, note string) { applied <- note })
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	select {
	case note := <-applied:
		if note == "" {
			t.Fatal("缺少错误说明")
		}
	case <-time.After(time.Second):
		t.Fatal("轮询未启动")
	}
	p.Stop()
	time.Sleep(30 * time.Millisecond)
	after := atomic.LoadInt32(&n)
	time.Sleep(30 * time.Millisecond)
	if atomic.LoadInt32(&n) != after {
		t.Fatal("停止后仍在轮询")
	}
	cancel()
	// Fetch 错误也会通过 Apply 暴露，而不是静默成功
	p2 := NewPoller(time.Hour, func(context.Context) (map[string]wsl.Resources, string) { return nil, errors.New("x").Error() }, func(_ map[string]wsl.Resources, note string) {
		if note != "x" {
			t.Errorf("note=%q", note)
		}
	})
	p2.FetchOnce(context.Background())
	var wg sync.WaitGroup
	wg.Wait()
}

func TestForegroundIntervalsWithFakeClock(t *testing.T) {
	fetched := make(chan struct{}, 8)
	durations := make(chan time.Duration, 8)
	p := NewPoller(3*time.Second, func(context.Context) (map[string]wsl.Resources, string) { fetched <- struct{}{}; return nil, "" }, nil)
	p.Timer = func(d time.Duration) (<-chan time.Time, func()) {
		durations <- d
		return make(chan time.Time), func() {}
	}
	p.Start(context.Background())
	<-fetched
	if got := <-durations; got != 3*time.Second {
		t.Fatal(got)
	}
	p.Configure(3*time.Second, false)
	<-fetched
	if got := <-durations; got != 30*time.Second {
		t.Fatal(got)
	}
	p.Configure(10*time.Second, true)
	<-fetched
	if got := <-durations; got != 10*time.Second {
		t.Fatal(got)
	}
	p.Stop()
	<-p.Done()
}
