package modelpicker_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSlidersPurePaintAnimationBudgets(t *testing.T) {
	t.Run("reasoning-particle-stream-steady-state", func(t *testing.T) {
		sel := ui.NewSignal("ultra")
		levels := []modelpicker.Level{
			{ID: "low", Label: "Low"},
			{ID: "high", Label: "High"},
			{ID: "ultra", Label: "Ultra", Ultra: true},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				modelpicker.ReasoningSlider(sel, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Effort"),
					Speed: func() modelpicker.Speed { return modelpicker.SpeedUltrafast },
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
		levels := []modelpicker.Level{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "max", Label: "Max"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				modelpicker.BasicSlider(sel, levels, modelpicker.BasicSliderOptions{Label: prop.Str("Basic")})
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

func TestReasoningSlidersWindowToLocalUnderTransformedAncestors(t *testing.T) {
	const scale = float32(0.75)
	pose := s.Transform{
		X:       32,
		Y:       12,
		Scale:   scale,
		OriginX: s.Frac(0),
		OriginY: s.Frac(0),
	}

	selA := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(16), s.Gap(12), s.Pose(pose)).Children(func() {
			modelpicker.ReasoningSlider(selA, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("Reasoning")})
			modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{Label: prop.Str("Basic")})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	for _, tc := range []struct {
		label string
		sig   *ui.Signal[string]
	}{
		{"Reasoning", selA},
		{"Basic", selB},
	} {
		a := h.MustAccessByRole(ui.RoleSlider, tc.label)
		y := a.Bounds.Y + a.Bounds.H/2
		xRight := a.Bounds.X + a.Bounds.W - 8*scale
		h.PressButton(ui.Point{X: xRight, Y: y}, 0, 1)
		h.ReleaseButton(ui.Point{X: xRight, Y: y}, 0)
		if tc.sig.Peek() != "high" {
			t.Fatalf("scaled %s press at right stop = %q, want high", tc.label, tc.sig.Peek())
		}
	}
}

func TestReasoningSlidersSiblingSecondaryPressRetiresCaptureAndPreservesHostValue(t *testing.T) {
	selR := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}
	var (
		sibClicks int
		reasonCh  int
		basicCh   int
	)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
			ui.ButtonBase().Label("Sibling").OnClick(func() { sibClicks++ }).Style(s.Width(96), s.Height(28))
			modelpicker.ReasoningSlider(selR, levels, modelpicker.ReasoningSliderOptions{
				Label:    prop.Str("Reasoning"),
				OnChange: func(string) { reasonCh++ },
			})
			modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{
				Label:    prop.Str("Basic"),
				OnChange: func(string) { basicCh++ },
			})
		})
	}, testkit.WithSize(400, 480), testkit.WithReduceMotion(true))
	sib := h.MustFind("Sibling")
	sibPt := ui.Point{X: sib.X + sib.W/2, Y: sib.Y + sib.H/2}

	// ReasoningSlider: primary release while secondary still held.
	ra := h.MustAccessByRole(ui.RoleSlider, "Reasoning")
	ryPos := ra.Bounds.Y + ra.Bounds.H/2
	h.PressButton(ui.Point{X: ra.Bounds.X + ra.Bounds.W*0.5, Y: ryPos}, 0, 1)
	h.MoveTo(sibPt)
	heldSelR := selR.Peek()
	h.PressButton(sibPt, 1, 1)
	heldReasonCh := reasonCh
	rRight := ra.Bounds.X + ra.Bounds.W - 4
	h.MoveTo(ui.Point{X: rRight, Y: ryPos})
	h.ReleaseButton(ui.Point{X: rRight, Y: ryPos}, 0)
	if selR.Peek() != heldSelR || reasonCh != heldReasonCh || sibClicks != 0 {
		t.Fatalf("reasoning slider edited while secondary held: sel=%q (want %q), ch=%d (want %d), sib=%d", selR.Peek(), heldSelR, reasonCh, heldReasonCh, sibClicks)
	}
	h.ReleaseButton(sibPt, 1)
	h.PressButton(ui.Point{X: rRight, Y: ryPos}, 0, 1)
	h.ReleaseButton(ui.Point{X: rRight, Y: ryPos}, 0)
	if selR.Peek() != "high" {
		t.Fatalf("reasoning slider failed to recover on next normal gesture: sel=%q, want high", selR.Peek())
	}

	// BasicSlider: primary release while secondary still held.
	ba := h.MustAccessByRole(ui.RoleSlider, "Basic")
	byPos := ba.Bounds.Y + ba.Bounds.H/2
	h.PressButton(ui.Point{X: ba.Bounds.X + ba.Bounds.W*0.5, Y: byPos}, 0, 1)
	h.MoveTo(sibPt)
	heldSelB := selB.Peek()
	h.PressButton(sibPt, 1, 1)
	heldBasicCh := basicCh
	bRight := ba.Bounds.X + ba.Bounds.W - 4
	h.MoveTo(ui.Point{X: bRight, Y: byPos})
	h.ReleaseButton(ui.Point{X: bRight, Y: byPos}, 0)
	if selB.Peek() != heldSelB || basicCh != heldBasicCh || sibClicks != 0 {
		t.Fatalf("basic slider edited while secondary held: sel=%q (want %q), ch=%d (want %d), sib=%d", selB.Peek(), heldSelB, basicCh, heldBasicCh, sibClicks)
	}
	h.ReleaseButton(sibPt, 1)
	h.PressButton(ui.Point{X: bRight, Y: byPos}, 0, 1)
	h.ReleaseButton(ui.Point{X: bRight, Y: byPos}, 0)
	if selB.Peek() != "high" {
		t.Fatalf("basic slider failed to recover on next normal gesture: sel=%q, want high", selB.Peek())
	}
	if sibClicks != 0 {
		t.Fatalf("sibling button received spurious clicks = %d, want 0", sibClicks)
	}
}

func TestReasoningSlidersDynamicSubtreeThemeAndDirection(t *testing.T) {
	t.Run("dynamic-themed-subtree", func(t *testing.T) {
		lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		oledApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		subTheme := ui.NewSignal(lightApp.Tokens().Native)

		sel := ui.NewSignal("mid")
		levels := []modelpicker.Level{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Themed(subTheme).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						modelpicker.ReasoningSlider(sel, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("Reasoning")})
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
		sel := ui.NewSignal("mid")
		levels := []modelpicker.Level{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				modelpicker.BasicSlider(sel, levels, modelpicker.BasicSliderOptions{Label: prop.Str("RTL Basic")})
			})
		}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))

		// BasicSlider RTL: Left arrow moves forward from mid -> high.
		h.MustFocus("RTL Basic")
		h.Key(0, ui.KeyLeft)
		if sel.Peek() != "high" {
			t.Fatalf("RTL basic Left arrow = %q, want high", sel.Peek())
		}
	})
}

func TestReasoningSlidersNilTypedNilConstantClosuresAndSliceSnapshots(t *testing.T) {
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "high", Label: "High"},
	}
	var nilLevelsSig *ui.Signal[[]modelpicker.Level]
	var nilLevelsFn func() []modelpicker.Level

	sel := ui.NewSignal("low")

	// All constant closures below must run with zero panics and zero StaticEffects
	// (automatically asserted by testkit.New on cleanup).
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			// Nil value signals across all constructors.
			modelpicker.ReasoningSlider(nil, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("NilReasoning")})
			modelpicker.BasicSlider(nil, levels, modelpicker.BasicSliderOptions{Label: prop.Str("NilBasic")})

			// Typed-nil list sources.
			modelpicker.ReasoningSlider(sel, nilLevelsSig, modelpicker.ReasoningSliderOptions{Label: prop.Str("TypedNilSig")})
			modelpicker.BasicSlider(sel, nilLevelsFn, modelpicker.BasicSliderOptions{Label: prop.Str("TypedNilFn")})

			// Constant closures for prop.Text and live getters.
			modelpicker.ReasoningSlider(sel, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("ReasonFunc"),
				Speed: func() modelpicker.Speed { return modelpicker.SpeedStandard },
			})
		})
	}, testkit.WithSize(420, 620), testkit.WithReduceMotion(true))

	// Mutate caller's slices after mount; mounted sliders must keep their snapshots.
	levels[0].ID = "corrupted"
	h.Frame()

	// Verify ReasoningSlider snapshot survived caller slice mutation.
	h.MustFocus("ReasonFunc")
	h.Key(0, ui.KeyRight)
	if sel.Peek() != "high" {
		t.Fatalf("ReasoningSlider selection after caller slice mutation = %q, want high", sel.Peek())
	}
}

func TestReasoningSlidersCallerOwnedDisabledPreserved(t *testing.T) {
	selA := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := ui.NewSignalFunc([]modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
			modelpicker.ReasoningSlider(selA, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("OwnedReason")}).Disabled(true)
			modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{Label: prop.Str("OwnedBasic")}).Disabled(true)
		})
	}, testkit.WithSize(380, 360), testkit.WithReduceMotion(true))

	// Trigger reactive updates that must never overwrite caller-chained Disabled(true).
	selA.Set("mid")
	selB.Set("mid")
	h.SetMode(theme.AppearanceDark)
	h.Frame()

	for _, name := range []string{"OwnedReason", "OwnedBasic"} {
		a := h.MustAccessByRole(ui.RoleSlider, name)
		if !a.Disabled {
			t.Fatalf("%s lost caller-chained Disabled(true) after reactive updates", name)
		}
		h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W*0.8, Y: a.Bounds.Y + a.Bounds.H/2})
	}

	if selA.Peek() != "mid" || selB.Peek() != "mid" {
		t.Fatalf("caller-disabled sliders were mutated by clicks: reason=%q basic=%q",
			selA.Peek(), selB.Peek())
	}
}
