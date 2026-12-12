package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestHairlinesSurviveFractionalScaling guards the Windows 125%/150% case where a
// 1 DIP border lands on a fractional device pixel and can vanish when rounded down.
func TestHairlinesSurviveFractionalScaling(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		a := previewApp(t)
		a.SetThemeID("dark")
		tt := ui.NewTester(func(c *ui.Context) {
			a.configureDesign(c)
			ui.Column(c).Padding(0).Children(func() { panel(c).Height(60).FillWidth() })
		}, 200, 80)
		tt.SetScale(scale)
		tt.Frame()
		// The panel's top border sits on the first device row of the 1 DIP edge.
		var found bool
		for y := 0; y < int(4*scale); y++ {
			for x := 10; x < 190; x++ {
				if c := pixel(t, tt, x, y); c.R > 20 || c.G > 20 || c.B > 20 {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("scale %g: panel border disappeared", scale)
		}
	}
}

// TestMinWindowKeepsPrimaryActionReachable verifies the 760x520 floor still shows the
// mirror page's primary action without horizontal overflow.
func TestMinWindowKeepsPrimaryActionReachable(t *testing.T) {
	a := previewApp(t)
	a.Page, a.InstallTab, a.SidebarCollapsed = "install", 1, true
	tt := ui.NewTester(a.View, 760, 520)
	tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
	if err := tt.Click("测速并安装"); err != nil {
		t.Fatalf("primary mirror action is unreachable at the minimum window size: %v", err)
	}
	if !tt.HasText("SHA-256") {
		t.Fatal("integrity badge is missing at the minimum window size")
	}
}
