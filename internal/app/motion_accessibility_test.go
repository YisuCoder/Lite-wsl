package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPressScaleHonorsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "reduced"}[reduced], func(t *testing.T) {
			tt := ui.NewTesterWith(func(c *ui.Context) {
				button := ui.ButtonBase(c).Label("Press").Size(100, 40)
				applyPressScale(c, button)
			}, 200, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			tt.Press(50, 20)
			tt.Advance(150 * time.Millisecond)
			pressed, _ := tt.Access("Press")
			if reduced && pressed.Bounds.W != 100 {
				t.Fatalf("reduced motion must disable press scaling: %+v", pressed.Bounds)
			}
			if !reduced && (pressed.Bounds.W >= 100 || pressed.Bounds.W < 96) {
				t.Fatalf("normal press did not shrink to 0.97: %+v", pressed.Bounds)
			}
			tt.Release(50, 20)
			tt.Advance(350 * time.Millisecond)
			released, _ := tt.Access("Press")
			if released.Bounds.W < 99.9 {
				t.Fatalf("release did not restore button bounds: %+v", released.Bounds)
			}
		})
	}
}

func TestHoverEntersImmediatelyAndLeavesWithFade(t *testing.T) {
	var actual ui.Color
	base, hover := ui.RGB(20, 20, 20), ui.RGB(100, 100, 100)
	tt := ui.NewTester(func(c *ui.Context) {
		e := ui.ButtonBase(c).Label("Hover").Size(100, 40)
		target := base
		if e.Hovered() {
			target = hover
		}
		actual = hoverColor(e, "hover", target, e.Hovered())
		e.Background(actual)
	}, 200, 100)
	tt.Move(50, 20)
	if actual != hover {
		t.Fatal("hover-in must apply immediately")
	}
	tt.Advance(time.Millisecond)
	tt.Move(150, 80)
	if actual == base {
		t.Fatal("hover-out should fade, not jump")
	}
	tt.Advance(200 * time.Millisecond)
	if actual != base {
		t.Fatalf("hover-out did not settle after 150ms: %+v", actual)
	}
}

func TestMeterReducedMotionJumpsToMeasuredValue(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		a := previewApp(t)
		ratio := float32(0.1)
		view := func(c *ui.Context) {
			a.configureDesign(c)
			ui.Column(c).Width(200).Children(func() { ternMeter(c, "meter", ratio, design(c).Accent) })
		}
		tt := ui.NewTesterWith(view, 220, 20, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
		before := pixel(t, tt, 150, 2)
		ratio = 0.9
		tt.Frame()
		immediate := pixel(t, tt, 150, 2)
		if reduced && immediate == before {
			t.Fatal("reduced motion meter must update without a moving animation")
		}
		if !reduced && immediate != before {
			t.Fatal("normal meter should interpolate instead of jumping")
		}
		tt.Advance(time.Second)
		if pixel(t, tt, 150, 2) == before {
			t.Fatal("meter did not reach the measured ratio")
		}
	}
}
