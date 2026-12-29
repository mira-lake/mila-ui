package slider_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderPurePaintAnimationBudgets(t *testing.T) {
	t.Run("precision-bubble-and-thumb-springs", func(t *testing.T) {
		v := ui.NewSignal(35.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(56, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Budget")})
			})
		}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark))
		a := sliderAccess(t, h, ui.RoleSlider, "Budget")
		x0, y := sliderPoint(a, 0.35)
		pressXY(h, x0, y)
		for _, f := range []float32{0.45, 0.55, 0.65} {
			fx, _ := sliderPoint(a, f)
			moveXY(h, fx, y)
		}

		// Steady-state bubble open/tilt pendulum and thumb spring frames must be pure paint.
		h.AssertBudget("precision-bubble-open-and-tilt", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			for range 12 {
				h.Frame()
			}
		})
		releaseXY(h, x0, y)
		// Retraction spring frames before overlay unmount must also be pure paint.
		h.AssertBudget("precision-bubble-retract", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			for range 5 {
				h.Frame()
			}
		})
		h.Advance(time.Second)
	})

	t.Run("elastic-hover-pull-and-wake-frames", func(t *testing.T) {
		v := ui.NewSignal(50.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Elastic")})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark))
		a := sliderAccess(t, h, ui.RoleSlider, "Elastic")
		y := a.Bounds.Y + a.Bounds.H/2
		pressXY(h, a.Bounds.X+a.Bounds.W*0.5, y)
		moveXY(h, a.Bounds.X+a.Bounds.W+48, y)
		releaseXY(h, a.Bounds.X+a.Bounds.W+48, y)

		h.AssertBudget("elastic-rebound-and-wake", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			for range 12 {
				h.Frame()
			}
		})
		h.Advance(time.Second)
	})
}

func TestSliderWindowToLocalUnderTransformedAncestors(t *testing.T) {
	const scale = float32(0.75)
	pose := s.Transform{
		X:       32,
		Y:       12,
		Scale:   scale,
		OriginX: s.Frac(0),
		OriginY: s.Frac(0),
	}

	t.Run("precision-slider", func(t *testing.T) {
		v := ui.NewSignal(20.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16), s.Pose(pose)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Scaled")})
			})
		}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
		a := sliderAccess(t, h, ui.RoleSlider, "Scaled")
		inset := 10 * scale
		y := a.Bounds.Y + a.Bounds.H/2
		x75 := a.Bounds.X + inset + (a.Bounds.W-2*inset)*0.75
		x25 := a.Bounds.X + inset + (a.Bounds.W-2*inset)*0.25

		pressXY(h, x75, y)
		if math.Abs(v.Peek()-75) > 2.5 {
			t.Fatalf("scaled precision slider press at 75%% = %g, want ~75 (bounds=%+v)", v.Peek(), a.Bounds)
		}
		moveXY(h, x25, y)
		releaseXY(h, x25, y)
		if math.Abs(v.Peek()-25) > 2.5 {
			t.Fatalf("scaled precision slider drag to 25%% = %g, want ~25", v.Peek())
		}
	})

	t.Run("range-slider", func(t *testing.T) {
		lo := ui.NewSignal(20.0)
		hi := ui.NewSignal(80.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16), s.Pose(pose)).Children(func() {
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: prop.Str("Range")})
			})
		}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
		g := sliderAccess(t, h, ui.RoleGroup, "Range")
		inset := 10 * scale
		y := g.Bounds.Y + g.Bounds.H/2
		x60 := g.Bounds.X + inset + (g.Bounds.W-2*inset)*0.60
		pressXY(h, x60, y)
		releaseXY(h, x60, y)
		if math.Abs(hi.Peek()-60) > 2.5 {
			t.Fatalf("scaled range slider press at 60%% gave high=%g, want ~60", hi.Peek())
		}
	})

	t.Run("elastic-slider", func(t *testing.T) {
		v := ui.NewSignal(10.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16), s.Pose(pose)).Children(func() {
				slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Elastic")})
			})
		}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
		a := sliderAccess(t, h, ui.RoleSlider, "Elastic")
		y := a.Bounds.Y + a.Bounds.H/2
		x80 := a.Bounds.X + a.Bounds.W*0.80
		pressXY(h, x80, y)
		releaseXY(h, x80, y)
		if math.Abs(v.Peek()-80) > 2.5 {
			t.Fatalf("scaled elastic slider press at 80%% = %g, want ~80", v.Peek())
		}
	})
}

func TestSliderSiblingSecondaryPressRetiresCaptureAndPreservesHostValue(t *testing.T) {
	t.Run("primary-release-while-secondary-held", func(t *testing.T) {
		val := ui.NewSignal(20.0)
		siVal := ui.NewSignal(20.0)
		lo := ui.NewSignal(20.0)
		hi := ui.NewSignal(80.0)
		var (
			sibClicks int
			precCh    int
			siCh      int
			rangeCh   int
		)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
				ui.ButtonBase().Label("Sibling").OnClick(func() { sibClicks++ }).Style(s.Width(96), s.Height(28))
				slider.Slider(val, 0, 100, slider.Options{
					Label:    prop.Str("Precision"),
					OnChange: func() { precCh++ },
				})
				slider.Input(siVal, 0, 100, slider.SliderInputOptions{
					Options: slider.Options{
						Label:    prop.Str("NumericSlider"),
						OnChange: func() { siCh++ },
					},
					InputLabel: prop.Str("NumericValue"),
				})
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{
					Label:    prop.Str("Range"),
					OnChange: func() { rangeCh++ },
				})
			})
		}, testkit.WithSize(400, 480), testkit.WithReduceMotion(true))
		sib := h.MustFind("Sibling")
		sibPt := ui.Point{X: sib.X + sib.W/2, Y: sib.Y + sib.H/2}

		// 1. Precision Slider: hold primary, move over sibling, press secondary (keep held),
		// move back and release primary BEFORE releasing secondary.
		pa := sliderAccess(t, h, ui.RoleSlider, "Precision")
		px, py := sliderPoint(pa, 0.4)
		px2, _ := sliderPoint(pa, 0.9)
		pressXY(h, px, py)
		moveXY(h, sibPt.X, sibPt.Y)
		heldVal := val.Peek()
		h.PressButton(sibPt, 1, 1)
		heldCh := precCh
		// Primary release occurs while secondary is STILL held.
		moveXY(h, px2, py)
		h.ReleaseButton(ui.Point{X: px2, Y: py}, 0)
		if val.Peek() != heldVal || precCh != heldCh {
			t.Fatalf("precision slider edited on primary release while secondary held: val=%g (want %g), changes=%d (want %d)", val.Peek(), heldVal, precCh, heldCh)
		}
		if sibClicks != 0 {
			t.Fatalf("sibling click fired on secondary press + primary release: got %d, want 0", sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		if val.Peek() != heldVal || precCh != heldCh || sibClicks != 0 {
			t.Fatalf("precision slider/sibling state changed on secondary release: val=%g ch=%d sib=%d", val.Peek(), precCh, sibClicks)
		}
		// Next normal primary gesture must work cleanly.
		pressXY(h, px2, py)
		releaseXY(h, px2, py)
		if val.Peek() <= heldVal || precCh <= heldCh {
			t.Fatalf("precision slider failed to recover on next normal gesture: val=%g (was %g), ch=%d", val.Peek(), heldVal, precCh)
		}

		// Same-track secondary press with secondary released AFTER primary.
		pressXY(h, px, py)
		heldOnTrack := val.Peek()
		heldTrackCh := precCh
		h.PressButton(ui.Point{X: px, Y: py}, 1, 1)
		moveXY(h, px2, py)
		h.ReleaseButton(ui.Point{X: px2, Y: py}, 0)
		h.ReleaseButton(ui.Point{X: px2, Y: py}, 1)
		if val.Peek() != heldOnTrack || precCh != heldTrackCh {
			t.Fatalf("precision slider edited after same-track secondary press: val=%g (want %g), ch=%d (want %d)", val.Peek(), heldOnTrack, precCh, heldTrackCh)
		}

		// 2. SliderInput track: same primary-release-while-secondary-held sequence.
		sa := sliderAccess(t, h, ui.RoleSlider, "NumericSlider")
		sx, sy := sliderPoint(sa, 0.35)
		sx2, _ := sliderPoint(sa, 0.85)
		pressXY(h, sx, sy)
		moveXY(h, sibPt.X, sibPt.Y)
		heldSI := siVal.Peek()
		h.PressButton(sibPt, 1, 1)
		heldSICh := siCh
		moveXY(h, sx2, sy)
		h.ReleaseButton(ui.Point{X: sx2, Y: sy}, 0)
		if siVal.Peek() != heldSI || siCh != heldSICh || sibClicks != 0 {
			t.Fatalf("slider input edited while secondary held: val=%g (want %g), ch=%d (want %d), sib=%d", siVal.Peek(), heldSI, siCh, heldSICh, sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		pressXY(h, sx2, sy)
		releaseXY(h, sx2, sy)
		if siVal.Peek() <= heldSI || siCh <= heldSICh {
			t.Fatalf("slider input failed to recover on next normal gesture: val=%g (was %g), ch=%d", siVal.Peek(), heldSI, siCh)
		}

		// 3. RangeSlider: primary release while secondary still held.
		rg := sliderAccess(t, h, ui.RoleGroup, "Range")
		rx, ry := sliderPoint(rg, 0.25)
		rx2, _ := sliderPoint(rg, 0.65)
		rxRecover, _ := sliderPoint(rg, 0.35)
		pressXY(h, rx, ry)
		moveXY(h, sibPt.X, sibPt.Y)
		heldLo, heldHi := lo.Peek(), hi.Peek()
		h.PressButton(sibPt, 1, 1)
		heldRCh := rangeCh
		moveXY(h, rx2, ry)
		h.ReleaseButton(ui.Point{X: rx2, Y: ry}, 0)
		if lo.Peek() != heldLo || hi.Peek() != heldHi || rangeCh != heldRCh || sibClicks != 0 {
			t.Fatalf("range slider edited while secondary held: range=[%g,%g] (want [%g,%g]), ch=%d (want %d), sib=%d", lo.Peek(), hi.Peek(), heldLo, heldHi, rangeCh, heldRCh, sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		pressXY(h, rxRecover, ry)
		releaseXY(h, rxRecover, ry)
		if lo.Peek() <= heldLo || rangeCh <= heldRCh {
			t.Fatalf("range slider failed to recover on next normal gesture: lo=%g (was %g), ch=%d", lo.Peek(), heldLo, rangeCh)
		}
		if sibClicks != 0 {
			t.Fatalf("sibling button received spurious clicks = %d, want 0", sibClicks)
		}
	})

	t.Run("elastic-rollback-and-host-override", func(t *testing.T) {
		val := ui.NewSignal(25.0)
		commits, cancels, sibClicks := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.ButtonBase().Label("Sibling").OnClick(func() { sibClicks++ }).Style(s.Width(96), s.Height(28))
				slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Elastic"),
					OnCommit: func() { commits++ },
					OnCancel: func() { cancels++ },
				})
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
		sib := h.MustFind("Sibling")
		sibPt := ui.Point{X: sib.X + sib.W/2, Y: sib.Y + sib.H/2}
		ea := sliderAccess(t, h, ui.RoleSlider, "Elastic")
		ey := ea.Bounds.Y + ea.Bounds.H/2
		eTargetX := ea.Bounds.X + ea.Bounds.W*0.75

		// Case 1: Secondary press on sibling rolls back uncommitted preview and fires OnCancel;
		// releasing primary while secondary is STILL held must neither edit nor commit nor click sibling.
		pressXY(h, eTargetX, ey)
		if val.Peek() <= 50 {
			t.Fatalf("expected preview near 75, got %g", val.Peek())
		}
		h.PressButton(sibPt, 1, 1)
		if val.Peek() != 25 || commits != 0 || cancels != 1 {
			t.Fatalf("before primary release: val=%g commits=%d cancels=%d, want 25/0/1", val.Peek(), commits, cancels)
		}
		moveXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		h.ReleaseButton(ui.Point{X: ea.Bounds.X + ea.Bounds.W*0.9, Y: ey}, 0)
		if val.Peek() != 25 || commits != 0 || cancels != 1 || sibClicks != 0 {
			t.Fatalf("after primary release while secondary held: val=%g commits=%d cancels=%d sib=%d, want 25/0/1/0", val.Peek(), commits, cancels, sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		if val.Peek() != 25 || commits != 0 || cancels != 1 || sibClicks != 0 {
			t.Fatalf("after secondary release: val=%g commits=%d cancels=%d sib=%d, want 25/0/1/0", val.Peek(), commits, cancels, sibClicks)
		}

		// Case 2: Host overwrites value mid-drag before secondary press -> newer host value is preserved
		// across primary release (while secondary is held) and secondary release.
		pressXY(h, ea.Bounds.X+ea.Bounds.W*0.80, ey)
		val.Set(62)
		h.Frame()
		h.PressButton(sibPt, 1, 1)
		h.ReleaseButton(ui.Point{X: ea.Bounds.X + ea.Bounds.W*0.9, Y: ey}, 0)
		h.ReleaseButton(sibPt, 1)
		if val.Peek() != 62 || commits != 0 || cancels != 1 || sibClicks != 0 {
			t.Fatalf("host overwrite must not be clobbered by rollback: val=%g commits=%d cancels=%d sib=%d, want 62/0/1/0", val.Peek(), commits, cancels, sibClicks)
		}

		// Case 3: Next normal primary gesture commits cleanly.
		pressXY(h, eTargetX, ey)
		releaseXY(h, eTargetX, ey)
		if val.Peek() <= 65 || commits != 1 || cancels != 1 {
			t.Fatalf("elastic slider failed to recover on next normal gesture: val=%g commits=%d cancels=%d", val.Peek(), commits, cancels)
		}
	})
}

func TestSliderDynamicSubtreeThemeAndDirection(t *testing.T) {
	t.Run("dynamic-themed-subtree", func(t *testing.T) {
		lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		oledApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		subTheme := ui.NewSignal(lightApp.Tokens().Native)

		v := ui.NewSignal(50.0)
		ev := ui.NewSignal(50.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Themed(subTheme).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Precision")})
						slider.ElasticSlider(ev, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("Elastic")})
					})
				})
			})
		}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		snapLight := append([]byte(nil), h.Image().Pix...)
		subTheme.Set(darkApp.Tokens().Native)
		h.SettleFrames(3)
		snapDark := append([]byte(nil), h.Image().Pix...)
		if bytes.Equal(snapLight, snapDark) {
			t.Fatal("dynamic ui.Themed(signal) switch light->dark did not update slider pixels")
		}

		subTheme.Set(oledApp.Tokens().Native)
		h.SettleFrames(3)
		snapOLED := append([]byte(nil), h.Image().Pix...)
		if bytes.Equal(snapDark, snapOLED) {
			t.Fatal("dynamic ui.Themed(signal) switch dark->OLED did not update slider pixels")
		}
	})

	t.Run("subtree-rtl-direction", func(t *testing.T) {
		v := ui.NewSignal(50.0)
		lo := ui.NewSignal(20.0)
		hi := ui.NewSignal(80.0)
		ev := ui.NewSignal(50.0)
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("RTL Precision"), Step: 10})
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: prop.Str("RTL Range"), Step: 10})
				slider.ElasticSlider(ev, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("RTL Elastic"), Step: 10})
			})
		}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))

		// Precision RTL: clicking near right edge sets low value; Left arrow increases value.
		pa := sliderAccess(t, h, ui.RoleSlider, "RTL Precision")
		rx, ry := sliderPoint(pa, 0.9)
		clickXY(h, rx, ry)
		if v.Peek() != 10 {
			t.Fatalf("RTL precision right-edge click = %g, want 10", v.Peek())
		}
		h.Key(0, ui.KeyLeft)
		if v.Peek() != 20 {
			t.Fatalf("RTL precision Left arrow = %g, want 20", v.Peek())
		}

		// Elastic RTL: Left arrow increases value.
		h.MustFocus("RTL Elastic")
		h.Key(0, ui.KeyLeft)
		if ev.Peek() != 60 {
			t.Fatalf("RTL elastic Left arrow = %g, want 60", ev.Peek())
		}
	})
}

func TestSliderNilConstantClosuresAndSliceSnapshots(t *testing.T) {
	marks := []slider.SliderMark{{Value: 0, Label: "Min"}, {Value: 100, Label: "Max"}}

	vPrec := ui.NewSignal(30.0)
	vElast := ui.NewSignal(40.0)

	// All constant closures below must run with zero panics and zero StaticEffects
	// (automatically asserted by testkit.New on cleanup).
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			// Nil value signals across all constructors.
			slider.Slider(nil, 0, 100, slider.Options{Label: prop.Str("NilPrec"), Marks: marks})
			slider.RangeSlider(nil, nil, 0, 100, slider.Options{Label: prop.Str("NilRange")})
			slider.ElasticSlider(nil, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("NilElastic")})
			slider.Input(nil, 0, 100, slider.SliderInputOptions{Options: slider.Options{Label: prop.Str("NilInput")}})
			// Constant closures for prop.Text and live getters.
			slider.Slider(vPrec, 0, 100, slider.Options{
				Label: prop.Str("FuncWins"),
				Step:  25,
				Marks: marks,
			})

			slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{
				Label:    prop.Str("ElasticFunc"),
				Step:     10,
				Slim:     true,
				Segments: 24,
				Color:    func() s.Color { return s.Color{} },
				OnCommit: func() {},
				OnCancel: func() {},
			})
		})
	}, testkit.WithSize(420, 620), testkit.WithReduceMotion(true))

	// Mutate caller's slices after mount; mounted sliders must keep their snapshots.
	marks[0].Label = "CORRUPTED"
	h.Frame()

	// Verify Slider step and label snapshot.
	a := sliderAccess(t, h, ui.RoleSlider, "FuncWins")
	if a.Disabled {
		t.Fatal("slider should be enabled by default")
	}
	h.MustFocus("FuncWins")
	h.Key(0, ui.KeyRight)
	if vPrec.Peek() != 50 {
		t.Fatalf("Step=25 got %g, want 50", vPrec.Peek())
	}

	// Verify ElasticSlider step.
	ea := sliderAccess(t, h, ui.RoleSlider, "ElasticFunc")
	if ea.Disabled {
		t.Fatal("ElasticSlider should be enabled by default")
	}
	h.MustFocus("ElasticFunc")
	h.Key(0, ui.KeyRight)
	if vElast.Peek() != 50 {
		t.Fatalf("ElasticSlider Step=10 got %g, want 50", vElast.Peek())
	}
}

func TestSliderCallerOwnedDisabledPreserved(t *testing.T) {
	vPrec := ui.NewSignal(50.0)
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(80.0)
	vElast := ui.NewSignal(50.0)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
			slider.Slider(vPrec, 0, 100, slider.Options{Label: prop.Str("OwnedPrec")}).Disabled(true)
			slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: prop.Str("OwnedRange")}).Disabled(true)
			slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{Label: prop.Str("OwnedElastic")}).Disabled(true)
		})
	}, testkit.WithSize(380, 360), testkit.WithReduceMotion(true))

	// Trigger reactive updates that must never overwrite caller-chained Disabled(true).
	vPrec.Set(40)
	lo.Set(30)
	vElast.Set(40)
	h.SetMode(theme.AppearanceDark)
	h.Frame()

	for _, name := range []string{"OwnedPrec", "OwnedElastic"} {
		a := sliderAccess(t, h, ui.RoleSlider, name)
		if !a.Disabled {
			t.Fatalf("%s lost caller-chained Disabled(true) after reactive updates", name)
		}
		clickXY(h, a.Bounds.X+a.Bounds.W*0.8, a.Bounds.Y+a.Bounds.H/2)
	}
	rg := sliderAccess(t, h, ui.RoleGroup, "OwnedRange")
	if !rg.Disabled {
		t.Fatal("OwnedRange lost caller-chained Disabled(true) after reactive updates")
	}
	rx, ry := sliderPoint(rg, 0.9)
	clickXY(h, rx, ry)

	if vPrec.Peek() != 40 || lo.Peek() != 30 || hi.Peek() != 80 || vElast.Peek() != 40 {
		t.Fatalf("caller-disabled sliders were mutated by clicks: prec=%g range=[%g,%g] elastic=%g",
			vPrec.Peek(), lo.Peek(), hi.Peek(), vElast.Peek())
	}
}

func TestSliderLocalDirection(t *testing.T) {
	v := ui.NewSignal(50.0)
	h := testkit.New(t, func() {
		slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Volume"), Step: 10}).Direction(ui.RightToLeft)
	})
	x, y := sliderPoint(sliderAccess(t, h, ui.RoleSlider, "Volume"), 0.9)
	clickXY(h, x, y)
	if v.Peek() != 10 {
		t.Errorf("right-edge click = %g, want 10", v.Peek())
	}
	h.Key(0, ui.KeyLeft)
	if v.Peek() != 20 {
		t.Errorf("Left arrow = %g, want 20", v.Peek())
	}
}
