package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/settings"
	"lite-wsl/internal/tasks"
	"lite-wsl/internal/wsl"
	"testing"
)

func benchmarkApp(n int) *App {
	a := &App{Page: "distros", Lang: "zh", ListIndex: -1, Settings: settings.Defaults(), Tasks: tasks.NewManager(), Resources: map[string]wsl.Resources{}, ResourceLabels: map[string][3]string{}}
	for i := 0; i < n; i++ {
		a.Distros = append(a.Distros, wsl.Distro{Name: fmt.Sprintf("Ubuntu-Development-%03d", i), ID: fmt.Sprintf("guid-%d", i), State: wsl.Stopped, Version: 2})
	}
	return a
}
func BenchmarkWorkbench(b *testing.B) {
	for _, n := range []int{10, 50, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a := benchmarkApp(n)
			tt := ui.NewTester(a.View, 1200, 840)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
func BenchmarkResourceSnapshot(b *testing.B) {
	for _, n := range []int{10, 50, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			a := benchmarkApp(n)
			for i := range a.Distros {
				a.Distros[i].State = wsl.Running
			}
			r := map[string]wsl.Resources{}
			for _, d := range a.Distros {
				r[d.Name] = wsl.Resources{Memory: "MemTotal: 8388608 kB\nMemAvailable: 6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted\n/dev/sdc 256G 18G 238G 8% /", Load: "0.12 0.08 0.04 1/100 123"}
			}
			snapshot := Snapshot{Distros: a.Distros, Resources: r}
			a.ApplySnapshot(snapshot)
			b.ReportAllocs()
			b.ResetTimer()
			// 每轮都是“无变化”的稳态快照：这正是 5 秒轮询里最常见的路径。
			for b.Loop() {
				if a.ApplySnapshot(snapshot) {
					b.Fatal("无变化快照仍要求重绘")
				}
			}
		})
	}
}
