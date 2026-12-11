package slider_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderPurePaintAnimationBudgets(t *testing.T) {
	t.Run("precision-bubble-and-thumb-springs", func(t *testing.T) {
		v := ui.NewSignal(35.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(56, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: "Budget"})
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
				slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: "Elastic"})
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

	t.Run("reasoning-particle-stream-steady-state", func(t *testing.T) {
		sel := ui.NewSignal("ultra")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "high", Label: "High"},
			{ID: "ultra", Label: "Ultra", Ultra: true},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				slider.ReasoningSlider(sel, levels, slider.ReasoningSliderOptions{
					Label: "Effort",
					Speed: slider.ReasoningSpeedUltrafast,
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark))
		h.Advance(320 * time.Millisecond)

		h.AssertBudget("reasoning-stream-frames", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(320 * time.Millisecond)
		})
	})

	t.Run("basic-reasoning-pixel-field-steady-state", func(t *testing.T) {
		sel := ui.NewSignal("max")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "max", Label: "Max"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				slider.BasicReasoningSlider(sel, levels, slider.BasicReasoningSliderOptions{Label: "Basic"})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark))
		h.Advance(240 * time.Millisecond)

		h.AssertBudget("basic-pixel-field-frames", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			h.Advance(320 * time.Millisecond)
		})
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
				slider.Slider(v, 0, 100, slider.Options{Label: "Scaled", ReduceMotion: true})
			})
		}, testkit.WithSize(420, 160))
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
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: "Range", ReduceMotion: true})
			})
		}, testkit.WithSize(420, 160))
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
				slider.ElasticSlider(v, 0, 100, slider.ElasticSliderOptions{Label: "Elastic", ReduceMotion: true})
			})
		}, testkit.WithSize(420, 160))
		a := sliderAccess(t, h, ui.RoleSlider, "Elastic")
		y := a.Bounds.Y + a.Bounds.H/2
		x80 := a.Bounds.X + a.Bounds.W*0.80
		pressXY(h, x80, y)
		releaseXY(h, x80, y)
		if math.Abs(v.Peek()-80) > 2.5 {
			t.Fatalf("scaled elastic slider press at 80%% = %g, want ~80", v.Peek())
		}
	})

	t.Run("reasoning-and-basic-slider", func(t *testing.T) {
		selA := ui.NewSignal("low")
		selB := ui.NewSignal("low")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16), s.Gap(12), s.Pose(pose)).Children(func() {
				slider.ReasoningSlider(selA, levels, slider.ReasoningSliderOptions{Label: "Reasoning", ReduceMotion: true})
				slider.BasicReasoningSlider(selB, levels, slider.BasicReasoningSliderOptions{Label: "Basic", ReduceMotion: true})
			})
		}, testkit.WithSize(420, 220))
		for _, tc := range []struct {
			label string
			sig   *ui.Signal[string]
		}{
			{"Reasoning", selA},
			{"Basic", selB},
		} {
			a := sliderAccess(t, h, ui.RoleSlider, tc.label)
			y := a.Bounds.Y + a.Bounds.H/2
			xRight := a.Bounds.X + a.Bounds.W - 8*scale
			pressXY(h, xRight, y)
			releaseXY(h, xRight, y)
			if tc.sig.Peek() != "high" {
				t.Fatalf("scaled %s press at right stop = %q, want high", tc.label, tc.sig.Peek())
			}
		}
	})
}

func TestSliderSiblingSecondaryPressRetiresCaptureAndPreservesHostValue(t *testing.T) {
	t.Run("all-six-entries-primary-release-while-secondary-held", func(t *testing.T) {
		val := ui.NewSignal(20.0)
		siVal := ui.NewSignal(20.0)
		lo := ui.NewSignal(20.0)
		hi := ui.NewSignal(80.0)
		selR := ui.NewSignal("low")
		selB := ui.NewSignal("low")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		var (
			sibClicks int
			precCh    int
			siCh      int
			rangeCh   int
			reasonCh  int
			basicCh   int
		)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
				ui.ButtonBase().Label("Sibling").OnClick(func() { sibClicks++ }).Style(s.Width(96), s.Height(28))
				slider.Slider(val, 0, 100, slider.Options{
					Label:        "Precision",
					ReduceMotion: true,
					OnChange:     func() { precCh++ },
				})
				slider.SliderInput(siVal, 0, 100, slider.SliderInputOptions{
					Options: slider.Options{
						Label:        "NumericSlider",
						ReduceMotion: true,
						OnChange:     func() { siCh++ },
					},
					InputLabel: "NumericValue",
				})
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{
					Label:        "Range",
					ReduceMotion: true,
					OnChange:     func() { rangeCh++ },
				})
				slider.ReasoningSlider(selR, levels, slider.ReasoningSliderOptions{
					Label:        "Reasoning",
					ReduceMotion: true,
					OnChange:     func(string) { reasonCh++ },
				})
				slider.BasicReasoningSlider(selB, levels, slider.BasicReasoningSliderOptions{
					Label:        "Basic",
					ReduceMotion: true,
					OnChange:     func(string) { basicCh++ },
				})
			})
		}, testkit.WithSize(400, 480))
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

		// 4. ReasoningSlider: primary release while secondary still held.
		ra := sliderAccess(t, h, ui.RoleSlider, "Reasoning")
		ryPos := ra.Bounds.Y + ra.Bounds.H/2
		pressXY(h, ra.Bounds.X+ra.Bounds.W*0.5, ryPos)
		moveXY(h, sibPt.X, sibPt.Y)
		heldSelR := selR.Peek()
		h.PressButton(sibPt, 1, 1)
		heldReasonCh := reasonCh
		rRight := ra.Bounds.X + ra.Bounds.W - 4
		moveXY(h, rRight, ryPos)
		h.ReleaseButton(ui.Point{X: rRight, Y: ryPos}, 0)
		if selR.Peek() != heldSelR || reasonCh != heldReasonCh || sibClicks != 0 {
			t.Fatalf("reasoning slider edited while secondary held: sel=%q (want %q), ch=%d (want %d), sib=%d", selR.Peek(), heldSelR, reasonCh, heldReasonCh, sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		pressXY(h, rRight, ryPos)
		releaseXY(h, rRight, ryPos)
		if selR.Peek() != "high" {
			t.Fatalf("reasoning slider failed to recover on next normal gesture: sel=%q, want high", selR.Peek())
		}

		// 5. BasicReasoningSlider: primary release while secondary still held.
		ba := sliderAccess(t, h, ui.RoleSlider, "Basic")
		byPos := ba.Bounds.Y + ba.Bounds.H/2
		pressXY(h, ba.Bounds.X+ba.Bounds.W*0.5, byPos)
		moveXY(h, sibPt.X, sibPt.Y)
		heldSelB := selB.Peek()
		h.PressButton(sibPt, 1, 1)
		heldBasicCh := basicCh
		bRight := ba.Bounds.X + ba.Bounds.W - 4
		moveXY(h, bRight, byPos)
		h.ReleaseButton(ui.Point{X: bRight, Y: byPos}, 0)
		if selB.Peek() != heldSelB || basicCh != heldBasicCh || sibClicks != 0 {
			t.Fatalf("basic slider edited while secondary held: sel=%q (want %q), ch=%d (want %d), sib=%d", selB.Peek(), heldSelB, basicCh, heldBasicCh, sibClicks)
		}
		h.ReleaseButton(sibPt, 1)
		pressXY(h, bRight, byPos)
		releaseXY(h, bRight, byPos)
		if selB.Peek() != "high" {
			t.Fatalf("basic slider failed to recover on next normal gesture: sel=%q, want high", selB.Peek())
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
					Label:        "Elastic",
					ReduceMotion: true,
					OnCommit:     func() { commits++ },
					OnCancel:     func() { cancels++ },
				})
			})
		}, testkit.WithSize(360, 160))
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
		sel := ui.NewSignal("mid")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Themed(subTheme).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						slider.Slider(v, 0, 100, slider.Options{Label: "Precision", ReduceMotion: true})
						slider.ElasticSlider(ev, 0, 100, slider.ElasticSliderOptions{Label: "Elastic", ReduceMotion: true})
						slider.ReasoningSlider(sel, levels, slider.ReasoningSliderOptions{Label: "Reasoning", ReduceMotion: true})
					})
				})
			})
		}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceLight))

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
		sel := ui.NewSignal("mid")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{Label: "RTL Precision", Step: 10, ReduceMotion: true})
				slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: "RTL Range", Step: 10, ReduceMotion: true})
				slider.ElasticSlider(ev, 0, 100, slider.ElasticSliderOptions{Label: "RTL Elastic", Step: 10, ReduceMotion: true})
				slider.BasicReasoningSlider(sel, levels, slider.BasicReasoningSliderOptions{Label: "RTL Basic", ReduceMotion: true})
			})
		}, testkit.WithSize(360, 280))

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

		// BasicReasoningSlider RTL: Left arrow moves forward from mid -> high.
		h.MustFocus("RTL Basic")
		h.Key(0, ui.KeyLeft)
		if sel.Peek() != "high" {
			t.Fatalf("RTL basic Left arrow = %q, want high", sel.Peek())
		}
	})
}

func TestSliderNilTypedNilConstantClosuresAndSliceSnapshots(t *testing.T) {
	marks := []slider.SliderMark{{Value: 0, Label: "Min"}, {Value: 100, Label: "Max"}}
	levels := []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "high", Label: "High"},
	}
	var nilLevelsSig *ui.Signal[[]slider.ReasoningLevel]
	var nilLevelsFn func() []slider.ReasoningLevel

	vPrec := ui.NewSignal(30.0)
	vElast := ui.NewSignal(40.0)
	sel := ui.NewSignal("low")

	// All constant closures below must run with zero panics and zero StaticEffects
	// (automatically asserted by testkit.New on cleanup).
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			// Nil value signals across all constructors.
			slider.Slider(nil, 0, 100, slider.Options{Label: "NilPrec", Marks: marks})
			slider.RangeSlider(nil, nil, 0, 100, slider.Options{Label: "NilRange"})
			slider.ElasticSlider(nil, 0, 100, slider.ElasticSliderOptions{Label: "NilElastic"})
			slider.SliderInput(nil, 0, 100, slider.SliderInputOptions{Label: "NilInput"})
			slider.ReasoningSlider(nil, levels, slider.ReasoningSliderOptions{Label: "NilReasoning"})
			slider.BasicReasoningSlider(nil, levels, slider.BasicReasoningSliderOptions{Label: "NilBasic"})

			// Typed-nil list sources.
			slider.ReasoningSlider(sel, nilLevelsSig, slider.ReasoningSliderOptions{Label: "TypedNilSig"})
			slider.BasicReasoningSlider(sel, nilLevelsFn, slider.BasicReasoningSliderOptions{Label: "TypedNilFn"})

			// Constant closures + *Func precedence over static fields.
			slider.Slider(vPrec, 0, 100, slider.Options{
				Label:            "StaticWrong",
				LabelFunc:        func() string { return "FuncWins" },
				Step:             1,
				StepFunc:         func() float64 { return 25 },
				Disabled:         true,
				DisabledFunc:     func() bool { return false },
				HideBubble:       true,
				HideBubbleFunc:   func() bool { return false },
				ReduceMotion:     false,
				ReduceMotionFunc: func() bool { return true },
				MinFunc:          func() float64 { return 0 },
				MaxFunc:          func() float64 { return 100 },
				MarksFunc:        func() []slider.SliderMark { return marks },
				ValueFunc:        func() *ui.Signal[float64] { return vPrec },
			})

			slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{
				Label:            "ElasticStatic",
				LabelFunc:        func() string { return "ElasticFunc" },
				StepFunc:         func() float64 { return 10 },
				Disabled:         true,
				DisabledFunc:     func() bool { return false },
				SlimFunc:         func() bool { return true },
				SegmentsFunc:     func() int { return 24 },
				ColorFunc:        func() s.Color { return s.Color{} },
				ReduceMotionFunc: func() bool { return true },
				OnCommitFunc:     func() func() { return func() {} },
				OnCancelFunc:     func() func() { return func() {} },
				MinFunc:          func() float64 { return 0 },
				MaxFunc:          func() float64 { return 100 },
				ValueFunc:        func() *ui.Signal[float64] { return vElast },
			})

			slider.ReasoningSlider(sel, levels, slider.ReasoningSliderOptions{
				Label:            "ReasonStatic",
				LabelFunc:        func() string { return "ReasonFunc" },
				Disabled:         true,
				DisabledFunc:     func() bool { return false },
				FastFunc:         func() bool { return false },
				Speed:            slider.ReasoningSpeedUltrafast,
				SpeedFunc:        func() slider.ReasoningSpeed { return slider.ReasoningSpeedStandard },
				ReduceMotionFunc: func() bool { return true },
				SelectedFunc:     func() *ui.Signal[string] { return sel },
			})
		})
	}, testkit.WithSize(420, 620))

	// Mutate caller's slices after mount; mounted sliders must keep their snapshots.
	marks[0].Label = "CORRUPTED"
	levels[0].ID = "corrupted"
	h.Frame()

	// Verify *Func precedence: LabelFunc beat Label, DisabledFunc=false beat Disabled=true, StepFunc=25 beat Step=1.
	a := sliderAccess(t, h, ui.RoleSlider, "FuncWins")
	if a.Disabled {
		t.Fatal("DisabledFunc=false must take precedence over static Disabled=true")
	}
	h.MustFocus("FuncWins")
	h.Key(0, ui.KeyRight)
	if vPrec.Peek() != 50 {
		t.Fatalf("StepFunc=25 must take precedence over Step=1: got %g, want 50", vPrec.Peek())
	}

	// Verify ElasticSlider DisabledFunc=false beat Disabled=true.
	ea := sliderAccess(t, h, ui.RoleSlider, "ElasticFunc")
	if ea.Disabled {
		t.Fatal("ElasticSlider DisabledFunc=false must beat Disabled=true")
	}
	h.MustFocus("ElasticFunc")
	h.Key(0, ui.KeyRight)
	if vElast.Peek() != 50 {
		t.Fatalf("ElasticSlider StepFunc=10 got %g, want 50", vElast.Peek())
	}

	// Verify ReasoningSlider snapshot survived caller slice mutation.
	h.MustFocus("ReasonFunc")
	h.Key(0, ui.KeyRight)
	if sel.Peek() != "high" {
		t.Fatalf("ReasoningSlider selection after caller slice mutation = %q, want high", sel.Peek())
	}
}

func TestSliderCallerOwnedDisabledPreserved(t *testing.T) {
	vPrec := ui.NewSignal(50.0)
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(80.0)
	vElast := ui.NewSignal(50.0)
	selA := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := ui.NewSignalFunc([]slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
			slider.Slider(vPrec, 0, 100, slider.Options{Label: "OwnedPrec", ReduceMotion: true}).Disabled(true)
			slider.RangeSlider(lo, hi, 0, 100, slider.Options{Label: "OwnedRange", ReduceMotion: true}).Disabled(true)
			slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{Label: "OwnedElastic", ReduceMotion: true}).Disabled(true)
			slider.ReasoningSlider(selA, levels, slider.ReasoningSliderOptions{Label: "OwnedReason", ReduceMotion: true}).Disabled(true)
			slider.BasicReasoningSlider(selB, levels, slider.BasicReasoningSliderOptions{Label: "OwnedBasic", ReduceMotion: true}).Disabled(true)
		})
	}, testkit.WithSize(380, 360))

	// Trigger reactive updates that must never overwrite caller-chained Disabled(true).
	vPrec.Set(40)
	lo.Set(30)
	vElast.Set(40)
	selA.Set("mid")
	selB.Set("mid")
	h.SetMode(theme.AppearanceDark)
	h.Frame()

	for _, name := range []string{"OwnedPrec", "OwnedElastic", "OwnedReason", "OwnedBasic"} {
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

	if vPrec.Peek() != 40 || lo.Peek() != 30 || hi.Peek() != 80 || vElast.Peek() != 40 || selA.Peek() != "mid" || selB.Peek() != "mid" {
		t.Fatalf("caller-disabled sliders were mutated by clicks: prec=%g range=[%g,%g] elastic=%g reason=%q basic=%q",
			vPrec.Peek(), lo.Peek(), hi.Peek(), vElast.Peek(), selA.Peek(), selB.Peek())
	}
}
