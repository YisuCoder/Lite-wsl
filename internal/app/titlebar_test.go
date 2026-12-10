package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestApplicationTitleBarLayout(t *testing.T) {
	for _, tc := range []struct {
		name                string
		width               float32
		bar                 ui.TitleBar
		height, side, right float32
		rail                bool
	}{
		{"Windows 标准按钮", 1200, ui.TitleBar{Height: 44, Right: 138}, 44, sidebarWidth, 138, false},
		{"Windows rail", 800, ui.TitleBar{Height: 44, Right: 138}, 44, railWidth, 138, true},
		{"旧 36px 系统读数取 44px 最小高度", 1200, ui.TitleBar{Height: 36, Right: 138}, 44, sidebarWidth, 138, false},
		{"更高标题栏", 1200, ui.TitleBar{Height: 48, Right: 180}, 48, sidebarWidth, 180, false},
		{"Linux/headless 零占用", 1200, ui.TitleBar{}, 44, sidebarWidth, 0, false},
		{"零占用 rail", 800, ui.TitleBar{}, 44, railWidth, 0, true},
		{"负值防御", 800, ui.TitleBar{Height: -1, Right: -10}, 44, railWidth, 0, true},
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
				// 模拟 Windows 原生标题栏按钮占用（138px 宽，44px 高）。
				tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 138, Bottom: 44})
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
				// 检查品牌在侧栏宽度和 44px 顶栏内，且无任何节点侵入右上角原生按钮安全区。
				nativeLeft := float32(width) - 138
				for _, node := range tt.AccessAll() {
					if node.Name == "Lite WSL" {
						if node.Bounds.X+node.Bounds.W > sidebarWidth || node.Bounds.Y+node.Bounds.H > titleBarHeight {
							t.Fatalf("品牌越界: %+v", node.Bounds)
						}
					}
					if node.Role == ui.RoleButton && node.Bounds.Y < titleBarHeight && node.Bounds.X+node.Bounds.W > nativeLeft {
						t.Fatalf("按钮侵入原生窗口按钮安全区: %s %+v", node.Name, node.Bounds)
					}
				}
				// 拖动区必须位于侧栏右侧、原生按钮预留区左侧、44px 顶栏高度内。
				drag, ok := tt.AccessByRole(ui.RoleGroup, a.t("titlebar.drag"))
				if !ok || drag.Bounds.X < sidebarWidthFor(float32(width)) || drag.Bounds.X+drag.Bounds.W > nativeLeft || drag.Bounds.Y < 0 || drag.Bounds.Y+drag.Bounds.H > titleBarHeight {
					t.Fatalf("拖动区越界或侵占原生按钮区: %+v", drag.Bounds)
				}
				// 页面主操作在标题栏下方页头中清晰可达且不越界。
				for _, key := range []string{"common.refresh", "header.import", "header.install"} {
					label := a.t(key)
					node, ok := tt.Access(label)
					if !ok {
						t.Fatalf("页面缺少主操作控件 %s", label)
					}
					if node.Bounds.Y < titleBarHeight || node.Bounds.X < sidebarWidthFor(float32(width)) || node.Bounds.X+node.Bounds.W > float32(width) {
						t.Fatalf("页头操作位置异常：%s %+v", label, node.Bounds)
					}
				}
			}
		}
	}
}
