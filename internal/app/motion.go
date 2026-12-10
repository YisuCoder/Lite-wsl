package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Tern 设计体系动效常量，参数与 docs/TERN-DESIGN-SYSTEM.md 严格一致。
var (
	easeStandard = ui.CubicBezier(0.2, 0.7, 0.2, 1)
	easeOut      = ui.CubicBezier(0.16, 1, 0.3, 1)

	springSmooth = ui.Smooth
	springSnappy = ui.Snappy
	springSwitch = ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond, Bounce: 0.15}}

	animHoverIn  = ui.Animation{Duration: 0, NonMotion: true}
	animHoverOut = ui.Animation{Duration: 150 * time.Millisecond, Ease: easeStandard, NonMotion: true}
	animColorOut = ui.Animation{Duration: 250 * time.Millisecond, Ease: easeOut, NonMotion: true, Oklab: true}
	animPressIn  = ui.Animation{Duration: 100 * time.Millisecond, Ease: easeOut}
	animPressOut = ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}
	animKnobHold = ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}
)

// hoverColor 实现 Tern 核心的非对称悬停手感：移入 0ms 零延迟，移出 150ms 柔和渐隐。
func hoverColor(e ui.Element, key any, target ui.Color, instant bool) ui.Color {
	if instant {
		// MyGo 中 Duration==0 代表默认 500ms 弹簧；用 1ns 同步锚点并立即返回目标色，保证真正 0ms 移入。
		_ = e.AnimateColor(key, target, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
		return target
	}
	return e.AnimateColor(key, target, animHoverOut)
}

// applyPressScale 为可点击控件提供 Tern 同款 0.97 微缩按压反馈（100ms 压下、300ms 弹回）。
func applyPressScale(e ui.Element) {
	target := float32(1)
	anim := animPressOut
	if e.Pressed() {
		target = 0.97
		anim = animPressIn
	}
	s := e.AnimateTo("press-scale", target, anim)
	if s > 0 && s != 1 {
		e.Scale(s, s)
	}
}

// modalTransition 返回 Tern 居中模态弹窗的进出场动画（340ms 上浮淡入，140ms 快离场加轻模糊）。
func modalTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     340 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: 10, Scale: 0.97, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0, Blur: 2},
	}
}

// backdropTransition 返回模态遮罩的淡入淡出过渡（180ms 进，140ms 出）。
func backdropTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     180 * time.Millisecond,
		Ease:         easeStandard,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// errorBannerTransition 返回错误横幅轻下滑入动画（300ms easeOut）。
func errorBannerTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     300 * time.Millisecond,
		Ease:         easeOut,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     easeStandard,
		Enter:        &ui.Motion{Y: -4, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// ternSwitch 复刻 Tern 物理阻尼胶囊开关（36×22 轨道、18px 滑块、按住拉伸至 22px、350ms 弹簧滑动）。
func ternSwitch(c *ui.Context, key, label string, on *bool) ui.Element {
	d := design(c)
	const (
		trackW   float32 = 36
		trackH   float32 = 22
		knobBase float32 = 18
		knobHeld float32 = 22
		inset    float32 = 2
	)
	btn := ui.ButtonBase(c.Key(key)).Role(ui.RoleSwitch).Label(label).Checked(*on).
		Size(trackW, trackH).Radius(pillRadius).Shrink(0).Justify(ui.Start).AlignItems(ui.Center)

	trackTarget := d.Line3
	if d.Dark {
		trackTarget = ui.RGBA(255, 255, 255, 0.13)
	}
	borderTarget := d.Line1
	if *on {
		trackTarget = d.AccentFill
		borderTarget = ui.RGBA(0, 0, 0, 0.04)
	} else if btn.Hovered() {
		borderTarget = d.Line2
	}
	trackBg := btn.AnimateColor("sw-track", trackTarget, animColorOut)
	borderColor := hoverColor(btn, "sw-border", borderTarget, btn.Hovered())
	btn.Background(trackBg).Border(1, borderColor)

	knobWTarget := knobBase
	if btn.Pressed() {
		knobWTarget = knobHeld
	}
	knobW := btn.AnimateTo("sw-w", knobWTarget, animKnobHold)
	if knobW < knobBase {
		knobW = knobBase
	}
	leftTarget := inset
	if *on {
		leftTarget = trackW - knobW - inset
	}
	left := btn.AnimateTo("sw-x", leftTarget, springSwitch)

	btn.Children(func() {
		ui.Box(c).Size(knobW, knobBase).Radius(pillRadius).Background(ui.RGB(255, 255, 255)).
			Translate(left, 0).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.25))
	}).OnClick(func() {
		*on = !*on
	})
	return btn
}

// ternMeter 复刻 Tern 4px 圆角微进度条，填充变化采用 500ms 无过冲弹簧过渡。
func ternMeter(c *ui.Context, key string, ratio float32, barColor ui.Color) {
	d := design(c)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	pct := ratio * 100
	if pct > 0 && pct < 4 {
		pct = 4
	}
	track := ui.Box(c.Key(key)).FillWidth().Height(4).Radius(pillRadius).Background(d.Line2).Clip()
	fillPct := track.AnimateTo("meter-pct", pct, springSmooth)
	track.Children(func() {
		ui.Box(c).Height(4).WidthPercent(fillPct).Radius(pillRadius).Background(barColor)
	})
}
