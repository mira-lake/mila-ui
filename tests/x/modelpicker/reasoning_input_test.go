package modelpicker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSlidersAncestorAndDirectDisabledIndependent(t *testing.T) {
	ancestorDis := ui.NewSignal(true)
	callerDis := ui.NewSignal(true)

	selR := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := ui.NewSignalFunc([]modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Disabled(ancestorDis).Children(func() {
			modelpicker.ReasoningSlider(selR, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("DynReason"),
			}).Disabled(callerDis)
			modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{
				Label: prop.Str("DynBasic"),
			}).Disabled(callerDis)
		})
	}, testkit.WithSize(380, 420), testkit.WithReduceMotion(true))

	checkAllDisabled := func(want bool, phase string) {
		t.Helper()
		for _, name := range []string{"DynReason", "DynBasic"} {
			if a := h.MustAccessByRole(ui.RoleSlider, name); a.Disabled != want {
				t.Fatalf("%s: %s Disabled=%v, want %v", phase, name, a.Disabled, want)
			}
		}
	}

	clickAllRight := func() {
		for _, name := range []string{"DynReason", "DynBasic"} {
			a := h.MustAccessByRole(ui.RoleSlider, name)
			h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W*0.85, Y: a.Bounds.Y + a.Bounds.H/2})
		}
	}

	// Both ancestor Disabled and caller Disabled are true.
	checkAllDisabled(true, "both-true")

	// Clear ancestor Disabled while caller Disabled remains true: every control MUST stay disabled.
	ancestorDis.Set(false)
	h.Frame()
	checkAllDisabled(true, "only-caller-true")
	clickAllRight()
	if selR.Peek() != "low" || selB.Peek() != "low" {
		t.Fatalf("caller-disabled controls were edited after ancestor Disabled cleared: r=%q b=%q",
			selR.Peek(), selB.Peek())
	}

	// Now clear caller Disabled too: all controls become enabled and editable.
	callerDis.Set(false)
	h.Frame()
	checkAllDisabled(false, "both-false")
	clickAllRight()
	if selR.Peek() != "high" || selB.Peek() != "high" {
		t.Fatalf("controls did not become editable when both locks cleared: r=%q b=%q",
			selR.Peek(), selB.Peek())
	}

	// Re-enable ancestor Disabled alone: all controls become disabled again.
	ancestorDis.Set(true)
	h.Frame()
	checkAllDisabled(true, "only-ancestor-true")
}

func TestReasoningSlidersZeroFrameAncestorDisableBlocksDragAndLabels(t *testing.T) {
	t.Run("zero-frame-ancestor-disable-mid-drag-with-keep-focus", func(t *testing.T) {
		selR := ui.NewSignal("low")
		selB := ui.NewSignal("low")
		levels := []modelpicker.Level{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		var (
			reasonCh, basicCh int
			ancestor          ui.Element
		)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
				ui.ButtonBase().Label("OutsideFocus").Style(s.Width(100), s.Height(24))
				ancestor = ui.Column().Style(s.Width(s.Fill), s.Gap(10))
				ancestor.Children(func() {
					modelpicker.ReasoningSlider(selR, levels, modelpicker.ReasoningSliderOptions{
						Label:    prop.Str("ZF-Reason"),
						OnChange: func(string) { reasonCh++ },
					}).KeepFocus()
					modelpicker.BasicSlider(selB, levels, modelpicker.BasicSliderOptions{
						Label:    prop.Str("ZF-Basic"),
						OnChange: func(string) { basicCh++ },
					}).KeepFocus()
				})
			})
		}, testkit.WithSize(400, 440), testkit.WithReduceMotion(true))

		// Keep focus on an external button outside ancestor so disabling ancestor
		// does not deliver OnFocus(false) to any slider.
		out := h.MustFind("OutsideFocus")
		h.ClickAt(ui.Point{X: out.X + out.W/2, Y: out.Y + out.H/2})

		resetAncestor := func() {
			ancestor.Disabled(false)
			h.Frame()
		}

		// ReasoningSlider: zero-frame ancestor disable before Move AND before Release.
		ra := h.MustAccessByRole(ui.RoleSlider, "ZF-Reason")
		ryPos := ra.Bounds.Y + ra.Bounds.H/2
		h.PressButton(ui.Point{X: ra.Bounds.X + ra.Bounds.W*0.5, Y: ryPos}, 0, 1)
		rsChBefore := reasonCh
		ancestor.Disabled(true)
		selR.Set("low")
		h.MoveTo(ui.Point{X: ra.Bounds.X + ra.Bounds.W - 4, Y: ryPos})
		if selR.Peek() != "low" || reasonCh != rsChBefore {
			t.Fatalf("ZF-Reason move mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selR.Peek(), reasonCh, rsChBefore)
		}
		h.ReleaseButton(ui.Point{X: ra.Bounds.X + ra.Bounds.W - 4, Y: ryPos}, 0)
		resetAncestor()

		h.PressButton(ui.Point{X: ra.Bounds.X + ra.Bounds.W*0.5, Y: ryPos}, 0, 1)
		rsChBefore = reasonCh
		ancestor.Disabled(true)
		selR.Set("low")
		h.ReleaseButton(ui.Point{X: ra.Bounds.X + ra.Bounds.W - 4, Y: ryPos}, 0)
		if selR.Peek() != "low" || reasonCh != rsChBefore {
			t.Fatalf("ZF-Reason release mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selR.Peek(), reasonCh, rsChBefore)
		}
		resetAncestor()

		// BasicSlider: zero-frame ancestor disable before Move AND before Release.
		ba := h.MustAccessByRole(ui.RoleSlider, "ZF-Basic")
		byPos := ba.Bounds.Y + ba.Bounds.H/2
		h.PressButton(ui.Point{X: ba.Bounds.X + ba.Bounds.W*0.5, Y: byPos}, 0, 1)
		bsChBefore := basicCh
		ancestor.Disabled(true)
		selB.Set("low")
		h.MoveTo(ui.Point{X: ba.Bounds.X + ba.Bounds.W - 4, Y: byPos})
		if selB.Peek() != "low" || basicCh != bsChBefore {
			t.Fatalf("ZF-Basic move mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selB.Peek(), basicCh, bsChBefore)
		}
		h.ReleaseButton(ui.Point{X: ba.Bounds.X + ba.Bounds.W - 4, Y: byPos}, 0)
		resetAncestor()

		h.PressButton(ui.Point{X: ba.Bounds.X + ba.Bounds.W*0.5, Y: byPos}, 0, 1)
		bsChBefore = basicCh
		ancestor.Disabled(true)
		selB.Set("low")
		h.ReleaseButton(ui.Point{X: ba.Bounds.X + ba.Bounds.W - 4, Y: byPos}, 0)
		if selB.Peek() != "low" || basicCh != bsChBefore {
			t.Fatalf("ZF-Basic release mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selB.Peek(), basicCh, bsChBefore)
		}
	})

	t.Run("zero-frame-ancestor-disable-blocks-reasoning-label-clicks", func(t *testing.T) {
		for _, kind := range []string{"capsule", "basic"} {
			t.Run(kind, func(t *testing.T) {
				sel := ui.NewSignal("low")
				changes := 0
				levels := []modelpicker.Level{
					{ID: "low", Label: "LowStop"},
					{ID: "mid", Label: "MidStop"},
					{ID: "high", Label: "HighStop"},
				}
				var ancestor ui.Element
				h := testkit.New(t, func() {
					ancestor = ui.Column().Style(s.Width(s.Fill), s.Padding(16))
					ancestor.Children(func() {
						renderTestReasoningSlider(kind, sel, levels, nil, func(string) { changes++ })
					})
				}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))

				highBtn := h.MustAccessByRole(ui.RoleButton, "HighStop")
				pt := ui.Point{X: highBtn.Bounds.X + highBtn.Bounds.W/2, Y: highBtn.Bounds.Y + highBtn.Bounds.H/2}
				h.Press(pt, 0)
				// Disable ancestor with ZERO intervening Frame() before pointer release.
				ancestor.Disabled(true)
				h.Release(pt)
				if sel.Peek() != "low" || changes != 0 {
					t.Fatalf("%s label click applied after zero-frame ancestor disable: sel=%q changes=%d, want low/0", kind, sel.Peek(), changes)
				}
			})
		}
	})
}

func TestReasoningSlidersRemountNilSourceIsolatesFromPreviousOwner(t *testing.T) {
	rA := ui.NewSignal("low")
	rBound := ui.NewSignal(true)
	bA := ui.NewSignal("low")
	bBound := ui.NewSignal(true)
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.DynamicOn(rBound.Get, func(bound bool) {
				var sig *ui.Signal[string]
				if bound {
					sig = rA
				}
				modelpicker.ReasoningSlider(sig, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("NilReason"),
				})
			})
			ui.DynamicOn(bBound.Get, func(bound bool) {
				var sig *ui.Signal[string]
				if bound {
					sig = bA
				}
				modelpicker.BasicSlider(sig, levels, modelpicker.BasicSliderOptions{
					Label: prop.Str("NilBasic"),
				})
			})
		})
	}, testkit.WithSize(400, 380), testkit.WithReduceMotion(true))

	for _, tc := range []struct {
		label string
		sig   *ui.Signal[string]
		bound *ui.Signal[bool]
	}{
		{"NilReason", rA, rBound},
		{"NilBasic", bA, bBound},
	} {
		a := h.MustAccessByRole(ui.RoleSlider, tc.label)
		y := a.Bounds.Y + a.Bounds.H/2
		h.PressButton(ui.Point{X: a.Bounds.X + a.Bounds.W*0.5, Y: y}, 0, 1)
		held := tc.sig.Peek()
		tc.bound.Set(false)
		h.Frame()
		h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W - 4, Y: y})
		h.ReleaseButton(ui.Point{X: a.Bounds.X + a.Bounds.W - 4, Y: y}, 0)
		h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 4, Y: y})
		if tc.sig.Peek() != held {
			t.Fatalf("%s owner mutated during nil: got %q, want %q", tc.label, tc.sig.Peek(), held)
		}
		tc.bound.Set(true)
		h.Frame()
		h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 4, Y: y})
		if tc.sig.Peek() != "high" {
			t.Fatalf("%s failed fresh gesture after nil -> A: got %q, want high", tc.label, tc.sig.Peek())
		}
	}
}

func TestReasoningSliderDragCanceled(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "remount"} {
		t.Run(cause, func(t *testing.T) {
			firstEffort := ui.NewSignal("medium")
			secondEffort := ui.NewSignal("medium")

			useSecond := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.DynamicOn(useSecond.Get, func(alt bool) {
						effSig := firstEffort
						if alt {
							effSig = secondEffort
						}
						modelpicker.ReasoningSlider(effSig, sampleReasoningLevels(), modelpicker.ReasoningSliderOptions{
							Label:    prop.Str("Level"),
							OnChange: func(string) { changes++ },
						})
					})
				})
			}, testkit.WithSize(340, 120))

			track := h.MustAccessByRole(ui.RoleSlider, "Level").Bounds
			y := track.Y + track.H/2
			start, end := track.X+track.W*.35, track.X+track.W*.9
			h.PressButton(ui.Point{X: start, Y: y}, 0, 1)
			switch cause {
			case "window":
				h.SetWindowHidden(true)
				h.SetWindowHidden(false)
			case "route":
				hidden.Set(true)
				h.Frame()
				h.Frame()
				hidden.Set(false)
			case "disabled":
				disabled.Set(true)
				h.Frame()
				disabled.Set(false)
			case "remount":
				secondEffort.Set(firstEffort.Peek())
				useSecond.Set(true)
			}
			curEffort := firstEffort
			if useSecond.Peek() {
				curEffort = secondEffort
			}
			wantEffort := curEffort.Peek()
			wantChanges := changes
			h.Frame()
			h.MoveTo(ui.Point{X: end, Y: y})
			h.ReleaseButton(ui.Point{X: end, Y: y}, 0)
			if curEffort.Peek() != wantEffort || changes != wantChanges {
				t.Fatalf("canceled drag edited the model: effort=%q/%q changes=%d/%d",
					curEffort.Peek(), wantEffort, changes, wantChanges)
			}
			h.ClickAt(ui.Point{X: end, Y: y})
			if changes == wantChanges {
				t.Fatal("fresh pointer action was not accepted")
			}
		})
	}
}
