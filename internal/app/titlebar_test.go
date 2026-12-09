package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestApplicationTitleBarLayout(t *testing.T) {
	for _, tc := range []struct {
		name                string
		width               float32
		bar                 ui.TitleBar
		height, side, right float32
		rail                bool
	}{
		{"Windows 标准按钮", 1200, ui.TitleBar{Height: 36, Right: 138}, 36, 172, 138, false},
		{"Windows rail", 800, ui.TitleBar{Height: 36, Right: 138}, 36, 56, 138, true},
		{"更高标题栏", 1200, ui.TitleBar{Height: 48, Right: 180}, 48, 172, 180, false},
		{"Linux/headless 零占用", 1200, ui.TitleBar{}, 36, 172, 0, false},
		{"零占用 rail", 800, ui.TitleBar{}, 36, 56, 0, true},
		{"负值防御", 800, ui.TitleBar{Height: -1, Right: -10}, 36, 56, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := applicationTitleBarLayout(tc.width, tc.bar)
			if l.Height != tc.height || l.SidebarWidth != tc.side || l.RightPadding != tc.right || l.Rail != tc.rail {
				t.Fatalf("布局=%+v", l)
			}
		})
	}
}
func TestTitleBarBrandAndNativeButtonReservation(t *testing.T) {
	for _, width := range []int{800, 1200} {
		for _, dark := range []bool{false, true} {
			for _, lang := range []string{"zh", "en"} {
				a := previewApp(t)
				a.Lang = lang
				tt := ui.NewTesterWith(a.View, width, 840, ui.TesterOptions{Dark: dark})
				// v0.9.2 的 tester 可直接模拟原生标题栏按钮占用，无需伪造绘制按钮。
				tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
				count := 0
				for _, text := range tt.Texts() {
					if text == "Lite WSL" {
						count++
					}
					if text == "Lite WSL  0.1" {
						t.Fatal("侧栏底部重复品牌")
					}
				}
				expected := 1
				if width < 1000 {
					expected = 0
				}
				if count != expected {
					t.Fatalf("width=%d lang=%s dark=%v 品牌数量=%d", width, lang, dark, count)
				}
				// 检查实际渲染树的品牌边界，必须在侧栏和原生按钮区之前。
				for _, node := range tt.AccessAll() {
					if node.Name == "Lite WSL" {
						if node.Bounds.X+node.Bounds.W > sidebarWidth || node.Bounds.Y+node.Bounds.H > 36 {
							t.Fatalf("品牌越界: %+v", node.Bounds)
						}
					}
				}
				drag, ok := tt.AccessByRole(ui.RoleGroup, a.t("titlebar.drag"))
				if !ok || drag.Bounds.X+drag.Bounds.W > float32(width)-138 || drag.Bounds.Y < 0 || drag.Bounds.Y+drag.Bounds.H > 36 {
					t.Fatalf("原生按钮预留区被拖动控件覆盖: %+v", drag.Bounds)
				}
				if drag.Bounds.X != sidebarWidthFor(float32(width)) {
					t.Fatalf("标题栏未与侧栏对齐: %+v", drag.Bounds)
				}
				label := a.t("header.install")
				if node, ok := tt.Access(label); !ok || node.Bounds.Y < 36 {
					t.Fatalf("页面操作挤入标题栏：%s %+v", label, node.Bounds)
				}
			}
		}
	}
}
