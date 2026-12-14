package slider_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderAncestorAndDirectDisabledIndependent(t *testing.T) {
	ancestorDis := ui.NewSignal(true)
	callerDis := ui.NewSignal(true)

	vPrec := ui.NewSignal(40.0)
	lo := ui.NewSignal(20.0)
	hi := ui.NewSignal(80.0)
	vElast := ui.NewSignal(40.0)
	selR := ui.NewSignal("low")
	selB := ui.NewSignal("low")
	levels := ui.NewSignalFunc([]slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "mid", Label: "Mid"},
		{ID: "high", Label: "High"},
	}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Disabled(ancestorDis).Children(func() {
			slider.Slider(vPrec, 0, 100, slider.Options{
				Label: prop.Str("DynPrec"),
			}).Disabled(callerDis)
			slider.RangeSlider(lo, hi, 0, 100, slider.Options{
				Label: prop.Str("DynRange"),
			}).Disabled(callerDis)
			slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("DynElastic"),
			}).Disabled(callerDis)
			slider.ReasoningSlider(selR, levels, slider.ReasoningSliderOptions{
				Label: prop.Str("DynReason"),
			}).Disabled(callerDis)
			slider.BasicReasoningSlider(selB, levels, slider.BasicReasoningSliderOptions{
				Label: prop.Str("DynBasic"),
			}).Disabled(callerDis)
		})
	}, testkit.WithSize(380, 420), testkit.WithReduceMotion(true))

	checkAllDisabled := func(want bool, phase string) {
		t.Helper()
		for _, name := range []string{"DynPrec", "DynElastic", "DynReason", "DynBasic"} {
			if a := sliderAccess(t, h, ui.RoleSlider, name); a.Disabled != want {
				t.Fatalf("%s: %s Disabled=%v, want %v", phase, name, a.Disabled, want)
			}
		}
		if rg := sliderAccess(t, h, ui.RoleGroup, "DynRange"); rg.Disabled != want {
			t.Fatalf("%s: DynRange Disabled=%v, want %v", phase, rg.Disabled, want)
		}
	}

	clickAllRight := func() {
		for _, name := range []string{"DynPrec", "DynElastic", "DynReason", "DynBasic"} {
			a := sliderAccess(t, h, ui.RoleSlider, name)
			clickXY(h, a.Bounds.X+a.Bounds.W*0.85, a.Bounds.Y+a.Bounds.H/2)
		}
		rg := sliderAccess(t, h, ui.RoleGroup, "DynRange")
		rx, ry := sliderPoint(rg, 0.9)
		clickXY(h, rx, ry)
	}

	// Both ancestor Disabled and caller Disabled are true.
	checkAllDisabled(true, "both-true")

	// Clear ancestor Disabled while caller Disabled remains true: every control MUST stay disabled.
	ancestorDis.Set(false)
	h.Frame()
	checkAllDisabled(true, "only-caller-true")
	clickAllRight()
	if vPrec.Peek() != 40 || lo.Peek() != 20 || hi.Peek() != 80 || vElast.Peek() != 40 || selR.Peek() != "low" || selB.Peek() != "low" {
		t.Fatalf("caller-disabled controls were edited after ancestor Disabled cleared: prec=%g range=[%g,%g] elast=%g r=%q b=%q",
			vPrec.Peek(), lo.Peek(), hi.Peek(), vElast.Peek(), selR.Peek(), selB.Peek())
	}

	// Now clear caller Disabled too: all controls become enabled and editable.
	callerDis.Set(false)
	h.Frame()
	checkAllDisabled(false, "both-false")
	clickAllRight()
	if vPrec.Peek() <= 50 || hi.Peek() <= 80 || vElast.Peek() <= 50 || selR.Peek() != "high" || selB.Peek() != "high" {
		t.Fatalf("controls did not become editable when both locks cleared: prec=%g range=[%g,%g] elast=%g r=%q b=%q",
			vPrec.Peek(), lo.Peek(), hi.Peek(), vElast.Peek(), selR.Peek(), selB.Peek())
	}

	// Re-enable ancestor Disabled alone: all controls become disabled again.
	ancestorDis.Set(true)
	h.Frame()
	checkAllDisabled(true, "only-ancestor-true")
}

func TestSliderZeroFrameAncestorDisableBlocksDragAndLabels(t *testing.T) {
	t.Run("zero-frame-ancestor-disable-mid-drag-with-keep-focus", func(t *testing.T) {
		vPrec := ui.NewSignal(20.0)
		lo := ui.NewSignal(20.0)
		hi := ui.NewSignal(80.0)
		vElast := ui.NewSignal(20.0)
		selR := ui.NewSignal("low")
		selB := ui.NewSignal("low")
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}
		var (
			precCh, rangeCh, elastCommits, reasonCh, basicCh int
			ancestor                                         ui.Element
		)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
				ui.ButtonBase().Label("OutsideFocus").Style(s.Width(100), s.Height(24))
				ancestor = ui.Column().Style(s.Width(s.Fill), s.Gap(10))
				ancestor.Children(func() {
					slider.Slider(vPrec, 0, 100, slider.Options{
						Label:    prop.Str("ZF-Prec"),
						OnChange: func() { precCh++ },
					}).KeepFocus()
					slider.RangeSlider(lo, hi, 0, 100, slider.Options{
						Label:    prop.Str("ZF-Range"),
						OnChange: func() { rangeCh++ },
					}).KeepFocus()
					slider.ElasticSlider(vElast, 0, 100, slider.ElasticSliderOptions{
						Label:    prop.Str("ZF-Elastic"),
						OnCommit: func() { elastCommits++ },
					}).KeepFocus()
					slider.ReasoningSlider(selR, levels, slider.ReasoningSliderOptions{
						Label:    prop.Str("ZF-Reason"),
						OnChange: func(string) { reasonCh++ },
					}).KeepFocus()
					slider.BasicReasoningSlider(selB, levels, slider.BasicReasoningSliderOptions{
						Label:    prop.Str("ZF-Basic"),
						OnChange: func(string) { basicCh++ },
					}).KeepFocus()
				})
			})
		}, testkit.WithSize(400, 440), testkit.WithReduceMotion(true))

		// Keep focus on an external button outside ancestor so disabling ancestor
		// does not deliver OnFocus(false) to any slider.
		out := h.MustFind("OutsideFocus")
		clickXY(h, out.X+out.W/2, out.Y+out.H/2)

		resetAncestor := func() {
			ancestor.Disabled(false)
			h.Frame()
		}

		// 1. Precision Slider: zero-frame ancestor disable before Move AND before Release.
		pa := sliderAccess(t, h, ui.RoleSlider, "ZF-Prec")
		px1, py := sliderPoint(pa, 0.35)
		px2, _ := sliderPoint(pa, 0.90)
		pressXY(h, px1, py)
		chBefore := precCh
		ancestor.Disabled(true)
		vPrec.Set(61)
		moveXY(h, px2, py)
		if vPrec.Peek() != 61 || precCh != chBefore {
			t.Fatalf("ZF-Prec move mutated after zero-frame ancestor disable: val=%g (want 61), ch=%d (want %d)", vPrec.Peek(), precCh, chBefore)
		}
		releaseXY(h, px2, py)
		resetAncestor()

		pressXY(h, px1, py)
		chBefore = precCh
		ancestor.Disabled(true)
		vPrec.Set(62)
		releaseXY(h, px2, py)
		if vPrec.Peek() != 62 || precCh != chBefore {
			t.Fatalf("ZF-Prec release mutated after zero-frame ancestor disable: val=%g (want 62), ch=%d (want %d)", vPrec.Peek(), precCh, chBefore)
		}
		resetAncestor()

		// 2. RangeSlider: zero-frame ancestor disable before Move AND before Release.
		rg := sliderAccess(t, h, ui.RoleGroup, "ZF-Range")
		rx1, ry := sliderPoint(rg, 0.25)
		rx2, _ := sliderPoint(rg, 0.65)
		pressXY(h, rx1, ry)
		rChBefore := rangeCh
		ancestor.Disabled(true)
		lo.Set(33)
		moveXY(h, rx2, ry)
		if lo.Peek() != 33 || rangeCh != rChBefore {
			t.Fatalf("ZF-Range move mutated after zero-frame ancestor disable: lo=%g (want 33), ch=%d (want %d)", lo.Peek(), rangeCh, rChBefore)
		}
		releaseXY(h, rx2, ry)
		resetAncestor()

		pressXY(h, rx1, ry)
		rChBefore = rangeCh
		ancestor.Disabled(true)
		lo.Set(34)
		releaseXY(h, rx2, ry)
		if lo.Peek() != 34 || rangeCh != rChBefore {
			t.Fatalf("ZF-Range release mutated after zero-frame ancestor disable: lo=%g (want 34), ch=%d (want %d)", lo.Peek(), rangeCh, rChBefore)
		}
		resetAncestor()

		// 3. ElasticSlider: zero-frame ancestor disable before Move AND before Release.
		ea := sliderAccess(t, h, ui.RoleSlider, "ZF-Elastic")
		ey := ea.Bounds.Y + ea.Bounds.H/2
		pressXY(h, ea.Bounds.X+ea.Bounds.W*0.4, ey)
		ancestor.Disabled(true)
		vElast.Set(64)
		moveXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		if vElast.Peek() != 64 || elastCommits != 0 {
			t.Fatalf("ZF-Elastic move mutated after zero-frame ancestor disable: val=%g (want 64), commits=%d (want 0)", vElast.Peek(), elastCommits)
		}
		releaseXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		resetAncestor()

		pressXY(h, ea.Bounds.X+ea.Bounds.W*0.4, ey)
		ancestor.Disabled(true)
		vElast.Set(65)
		releaseXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		if vElast.Peek() != 65 || elastCommits != 0 {
			t.Fatalf("ZF-Elastic release mutated or committed after zero-frame ancestor disable: val=%g (want 65), commits=%d (want 0)", vElast.Peek(), elastCommits)
		}
		resetAncestor()

		// 4. ReasoningSlider: zero-frame ancestor disable before Move AND before Release.
		ra := sliderAccess(t, h, ui.RoleSlider, "ZF-Reason")
		ryPos := ra.Bounds.Y + ra.Bounds.H/2
		pressXY(h, ra.Bounds.X+ra.Bounds.W*0.5, ryPos)
		rsChBefore := reasonCh
		ancestor.Disabled(true)
		selR.Set("low")
		moveXY(h, ra.Bounds.X+ra.Bounds.W-4, ryPos)
		if selR.Peek() != "low" || reasonCh != rsChBefore {
			t.Fatalf("ZF-Reason move mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selR.Peek(), reasonCh, rsChBefore)
		}
		releaseXY(h, ra.Bounds.X+ra.Bounds.W-4, ryPos)
		resetAncestor()

		pressXY(h, ra.Bounds.X+ra.Bounds.W*0.5, ryPos)
		rsChBefore = reasonCh
		ancestor.Disabled(true)
		selR.Set("low")
		releaseXY(h, ra.Bounds.X+ra.Bounds.W-4, ryPos)
		if selR.Peek() != "low" || reasonCh != rsChBefore {
			t.Fatalf("ZF-Reason release mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selR.Peek(), reasonCh, rsChBefore)
		}
		resetAncestor()

		// 5. BasicReasoningSlider: zero-frame ancestor disable before Move AND before Release.
		ba := sliderAccess(t, h, ui.RoleSlider, "ZF-Basic")
		byPos := ba.Bounds.Y + ba.Bounds.H/2
		pressXY(h, ba.Bounds.X+ba.Bounds.W*0.5, byPos)
		bsChBefore := basicCh
		ancestor.Disabled(true)
		selB.Set("low")
		moveXY(h, ba.Bounds.X+ba.Bounds.W-4, byPos)
		if selB.Peek() != "low" || basicCh != bsChBefore {
			t.Fatalf("ZF-Basic move mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selB.Peek(), basicCh, bsChBefore)
		}
		releaseXY(h, ba.Bounds.X+ba.Bounds.W-4, byPos)
		resetAncestor()

		pressXY(h, ba.Bounds.X+ba.Bounds.W*0.5, byPos)
		bsChBefore = basicCh
		ancestor.Disabled(true)
		selB.Set("low")
		releaseXY(h, ba.Bounds.X+ba.Bounds.W-4, byPos)
		if selB.Peek() != "low" || basicCh != bsChBefore {
			t.Fatalf("ZF-Basic release mutated after zero-frame ancestor disable: sel=%q (want low), ch=%d (want %d)", selB.Peek(), basicCh, bsChBefore)
		}
	})

	t.Run("zero-frame-ancestor-disable-blocks-reasoning-label-clicks", func(t *testing.T) {
		for _, kind := range []string{"capsule", "basic"} {
			t.Run(kind, func(t *testing.T) {
				sel := ui.NewSignal("low")
				changes := 0
				levels := []slider.ReasoningLevel{
					{ID: "low", Label: "LowStop"},
					{ID: "mid", Label: "MidStop"},
					{ID: "high", Label: "HighStop"},
				}
				var ancestor ui.Element
				h := testkit.New(t, func() {
					ancestor = ui.Column().Style(s.Width(s.Fill), s.Padding(16))
					ancestor.Children(func() {
						if kind == "basic" {
							slider.BasicReasoningSlider(sel, levels, slider.BasicReasoningSliderOptions{
								Label:    prop.Str("Effort"),
								OnChange: func(string) { changes++ },
							})
						} else {
							slider.ReasoningSlider(sel, levels, slider.ReasoningSliderOptions{
								Label:    prop.Str("Effort"),
								OnChange: func(string) { changes++ },
							})
						}
					})
				}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))

				highBtn := sliderAccess(t, h, ui.RoleButton, "HighStop")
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

func TestSliderRemountNilSourceIsolatesFromPreviousOwner(t *testing.T) {
	t.Run("precision-and-elastic", func(t *testing.T) {
		pA := ui.NewSignal(30.0)
		pBound := ui.NewSignal(true)
		eA := ui.NewSignal(30.0)
		eBound := ui.NewSignal(true)
		eCommits, eCancels := 0, 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(56, 24), s.Gap(24)).Children(func() {
				ui.DynamicOn(pBound.Get, func(bound bool) {
					var sig *ui.Signal[float64]
					if bound {
						sig = pA
					}
					slider.Slider(sig, 0, 100, slider.Options{
						Label: prop.Str("NilPrec"),
					})
				})
				ui.DynamicOn(eBound.Get, func(bound bool) {
					var sig *ui.Signal[float64]
					if bound {
						sig = eA
					}
					slider.ElasticSlider(sig, 0, 100, slider.ElasticSliderOptions{
						Label:    prop.Str("NilElastic"),
						OnCommit: func() { eCommits++ },
						OnCancel: func() { eCancels++ },
					})
				})
			})
		}, testkit.WithSize(380, 260), testkit.WithReduceMotion(true))

		// Precision Slider: drag while bound to pA -> bubble opens -> remount with nil.
		pa := sliderAccess(t, h, ui.RoleSlider, "NilPrec")
		px1, py := sliderPoint(pa, 0.4)
		px2, _ := sliderPoint(pa, 0.85)
		pressXY(h, px1, py)
		h.Frame()
		if !h.HasText(fmt.Sprintf("%.0f", pA.Peek())) {
			t.Fatalf("expected precision drag bubble while dragging pA (val=%g)", pA.Peek())
		}
		heldPA := pA.Peek()

		pBound.Set(false)
		h.Frame()
		if h.HasText(fmt.Sprintf("%.0f", heldPA)) {
			t.Fatalf("precision bubble remained visible after A -> nil remount")
		}
		// Continuing drag and keyboard stepping during nil must NOT mutate pA.
		moveXY(h, px2, py)
		releaseXY(h, px2, py)
		clickXY(h, px2, py)
		h.Key(0, ui.KeyRight)
		h.Frame()
		if pA.Peek() != heldPA {
			t.Fatalf("pA mutated during nil remount: got %g, want %g", pA.Peek(), heldPA)
		}
		pBound.Set(true)
		h.Frame()
		if pA.Peek() != heldPA {
			t.Fatalf("pA changed unexpectedly on nil -> A remount: got %g, want %g", pA.Peek(), heldPA)
		}
		clickXY(h, px2, py)
		if pA.Peek() <= heldPA {
			t.Fatalf("precision slider did not respond to fresh gesture after nil -> A: got %g (was %g)", pA.Peek(), heldPA)
		}

		// ElasticSlider: start drag on eA -> remount with nil -> preview rolls back on eA.
		ea := sliderAccess(t, h, ui.RoleSlider, "NilElastic")
		ey := ea.Bounds.Y + ea.Bounds.H/2
		pressXY(h, ea.Bounds.X+ea.Bounds.W*0.75, ey)
		if eA.Peek() <= 50 {
			t.Fatalf("expected elastic preview on eA, got %g", eA.Peek())
		}
		eBound.Set(false)
		h.Frame()
		if eA.Peek() != 30 || eCancels != 1 || eCommits != 0 {
			t.Fatalf("elastic A -> nil did not cleanly roll back eA: eA=%g cancels=%d commits=%d, want 30/1/0", eA.Peek(), eCancels, eCommits)
		}
		moveXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		releaseXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		clickXY(h, ea.Bounds.X+ea.Bounds.W*0.9, ey)
		if eA.Peek() != 30 {
			t.Fatalf("eA mutated while nil: got %g, want 30", eA.Peek())
		}
		eBound.Set(true)
		h.Frame()
		clickXY(h, ea.Bounds.X+ea.Bounds.W*0.8, ey)
		if eA.Peek() <= 60 {
			t.Fatalf("elastic slider failed fresh gesture after nil -> A: got %g", eA.Peek())
		}
	})

	t.Run("range-sliderinput-and-reasoning", func(t *testing.T) {
		loA := ui.NewSignal(20.0)
		hiA := ui.NewSignal(80.0)
		rangeBound := ui.NewSignal(true)

		siA := ui.NewSignal(40.0)
		siBound := ui.NewSignal(true)

		rA := ui.NewSignal("low")
		rBound := ui.NewSignal(true)
		bA := ui.NewSignal("low")
		bBound := ui.NewSignal(true)
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "Low"},
			{ID: "mid", Label: "Mid"},
			{ID: "high", Label: "High"},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.DynamicOn(rangeBound.Get, func(bound bool) {
					var lo, hi *ui.Signal[float64]
					if bound {
						lo, hi = loA, hiA
					}
					slider.RangeSlider(lo, hi, 0, 100, slider.Options{
						Label: prop.Str("NilRange"),
					})
				})
				ui.DynamicOn(siBound.Get, func(bound bool) {
					var sig *ui.Signal[float64]
					if bound {
						sig = siA
					}
					slider.SliderInput(sig, 0, 100, slider.SliderInputOptions{
						Options: slider.Options{
							Label: prop.Str("NilSI"),
						},
						InputLabel: prop.Str("NilSIBox"),
					})
				})
				ui.DynamicOn(rBound.Get, func(bound bool) {
					var sig *ui.Signal[string]
					if bound {
						sig = rA
					}
					slider.ReasoningSlider(sig, levels, slider.ReasoningSliderOptions{
						Label: prop.Str("NilReason"),
					})
				})
				ui.DynamicOn(bBound.Get, func(bound bool) {
					var sig *ui.Signal[string]
					if bound {
						sig = bA
					}
					slider.BasicReasoningSlider(sig, levels, slider.BasicReasoningSliderOptions{
						Label: prop.Str("NilBasic"),
					})
				})
			})
		}, testkit.WithSize(400, 380), testkit.WithReduceMotion(true))

		rg := sliderAccess(t, h, ui.RoleGroup, "NilRange")
		rx1, ry := sliderPoint(rg, 0.3)
		rx2, _ := sliderPoint(rg, 0.7)
		pressXY(h, rx1, ry)
		heldLo, heldHi := loA.Peek(), hiA.Peek()
		rangeBound.Set(false)
		h.Frame()
		moveXY(h, rx2, ry)
		releaseXY(h, rx2, ry)
		clickXY(h, rx2, ry)
		if loA.Peek() != heldLo || hiA.Peek() != heldHi {
			t.Fatalf("range A mutated during nil: got [%g,%g], want [%g,%g]", loA.Peek(), hiA.Peek(), heldLo, heldHi)
		}
		rangeBound.Set(true)
		h.Frame()
		clickXY(h, rx2, ry)
		if loA.Peek() == heldLo && hiA.Peek() == heldHi {
			t.Fatal("range failed fresh gesture after nil -> A")
		}

		sia := sliderAccess(t, h, ui.RoleSlider, "NilSI")
		sx1, sy := sliderPoint(sia, 0.5)
		sx2, _ := sliderPoint(sia, 0.85)
		pressXY(h, sx1, sy)
		heldSI := siA.Peek()
		siBound.Set(false)
		h.Frame()
		moveXY(h, sx2, sy)
		releaseXY(h, sx2, sy)
		siBox := sliderAccess(t, h, ui.RoleTextField, "NilSIBox")
		clickXY(h, siBox.Bounds.X+siBox.Bounds.W/2, siBox.Bounds.Y+siBox.Bounds.H/2)
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("75")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if siA.Peek() != heldSI {
			t.Fatalf("SliderInput A mutated during nil: got %g, want %g", siA.Peek(), heldSI)
		}
		siBound.Set(true)
		h.Frame()
		clickXY(h, sx2, sy)
		if siA.Peek() <= heldSI {
			t.Fatalf("SliderInput failed fresh gesture after nil -> A: got %g (was %g)", siA.Peek(), heldSI)
		}

		for _, tc := range []struct {
			label string
			sig   *ui.Signal[string]
			bound *ui.Signal[bool]
		}{
			{"NilReason", rA, rBound},
			{"NilBasic", bA, bBound},
		} {
			a := sliderAccess(t, h, ui.RoleSlider, tc.label)
			y := a.Bounds.Y + a.Bounds.H/2
			pressXY(h, a.Bounds.X+a.Bounds.W*0.5, y)
			held := tc.sig.Peek()
			tc.bound.Set(false)
			h.Frame()
			moveXY(h, a.Bounds.X+a.Bounds.W-4, y)
			releaseXY(h, a.Bounds.X+a.Bounds.W-4, y)
			clickXY(h, a.Bounds.X+a.Bounds.W-4, y)
			if tc.sig.Peek() != held {
				t.Fatalf("%s owner mutated during nil: got %q, want %q", tc.label, tc.sig.Peek(), held)
			}
			tc.bound.Set(true)
			h.Frame()
			clickXY(h, a.Bounds.X+a.Bounds.W-4, y)
			if tc.sig.Peek() != "high" {
				t.Fatalf("%s failed fresh gesture after nil -> A: got %q, want high", tc.label, tc.sig.Peek())
			}
		}
	})
}

func TestSliderInputNilSharesSingleOwner(t *testing.T) {
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			slider.SliderInput(nil, 0, 100, slider.SliderInputOptions{
				Options: slider.Options{
					Label:    prop.Str("SharedTrack"),
					Step:     5,
					OnChange: func() { changes++ },
				},
				InputLabel: prop.Str("SharedInput"),
			})
		})
	}, testkit.WithSize(380, 120), testkit.WithReduceMotion(true))

	// 1. Numeric edit updates BOTH formatted text and track accessibility Now.
	box := sliderAccess(t, h, ui.RoleTextField, "SharedInput")
	clickXY(h, box.Bounds.X+box.Bounds.W/2, box.Bounds.Y+box.Bounds.H/2)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("45")
	h.Key(0, ui.KeyEnter)
	h.Frame()

	track := sliderAccess(t, h, ui.RoleSlider, "SharedTrack")
	box = sliderAccess(t, h, ui.RoleTextField, "SharedInput")
	if track.Now != 45 || box.Value != "45" || changes != 1 {
		t.Fatalf("after numeric edit: track.Now=%g box.Value=%q changes=%d, want 45/\"45\"/1", track.Now, box.Value, changes)
	}

	// 2. Dragging slider updates BOTH track Now and numeric input text in lockstep.
	tx, ty := sliderPoint(track, 0.80)
	clickXY(h, tx, ty)
	h.Frame()
	track = sliderAccess(t, h, ui.RoleSlider, "SharedTrack")
	box = sliderAccess(t, h, ui.RoleTextField, "SharedInput")
	wantText := fmt.Sprintf("%.0f", track.Now)
	if track.Now <= 60 || box.Value != wantText || changes < 2 {
		t.Fatalf("after slider click: track.Now=%g box.Value=%q (want %q) changes=%d", track.Now, box.Value, wantText, changes)
	}
}

func TestElasticSliderEscapeCancelAndRemountRollback(t *testing.T) {
	valA := ui.NewSignal(20.0)
	valB := ui.NewSignal(40.0)
	useB := ui.NewSignal(false)
	commits, cancelA, cancelB := 0, 0, 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ui.DynamicOn(useB.Get, func(alt bool) {
				sig := valA
				onCancel := func() { cancelA++ }
				if alt {
					sig = valB
					onCancel = func() { cancelB++ }
				}
				slider.ElasticSlider(sig, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("CancelSwap"),
					OnCommit: func() { commits++ },
					OnCancel: onCancel,
				})
			})
		})
	}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))

	ea := sliderAccess(t, h, ui.RoleSlider, "CancelSwap")
	ey := ea.Bounds.Y + ea.Bounds.H/2
	xRight := ea.Bounds.X + ea.Bounds.W*0.75

	// 1. Escape mid-drag rolls back preview and fires cancelA.
	pressXY(h, xRight, ey)
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if valA.Peek() != 20 || cancelA != 1 || commits != 0 {
		t.Fatalf("Escape cancel: val=%g A=%d commits=%d, want 20/1/0", valA.Peek(), cancelA, commits)
	}

	// 2. Normal release commits without firing cancel.
	pressXY(h, xRight, ey)
	releaseXY(h, xRight, ey)
	if valA.Peek() <= 60 || commits != 1 || cancelA != 1 {
		t.Fatalf("normal release: val=%g commits=%d A=%d", valA.Peek(), commits, cancelA)
	}

	// 3. Remounting to valB mid-drag rolls back valA using valA's OnCancel without touching valB.
	valA.Set(25)
	h.Frame()
	pressXY(h, xRight, ey)
	useB.Set(true)
	h.Frame()
	if valA.Peek() != 25 || valB.Peek() != 40 || cancelA != 2 || cancelB != 0 {
		t.Fatalf("owner remount mid-drag: valA=%g valB=%g A=%d B=%d, want 25/40/2/0", valA.Peek(), valB.Peek(), cancelA, cancelB)
	}
}

func TestReasoningSlidersAmbientRepaintSteadyStateAllocsAndInPlaceNotify(t *testing.T) {
	t.Run("steady-state-ambient-frames-avoid-per-frame-slice-clones", func(t *testing.T) {
		const stopCount = 500
		big := make([]slider.ReasoningLevel, stopCount)
		for i := range big {
			big[i] = slider.ReasoningLevel{
				ID:    fmt.Sprintf("s%d", i),
				Label: fmt.Sprintf("Stop %d", i),
				Ultra: i == stopCount-1,
			}
		}
		levelsSig := ui.NewSignalFunc(big, nil)
		selCapsule := ui.NewSignal(big[stopCount-1].ID)
		selBasic := ui.NewSignal(big[stopCount-1].ID)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
				slider.ReasoningSlider(selCapsule, levelsSig, slider.ReasoningSliderOptions{
					Label: prop.Str("BigCapsule"),
					Speed: func() slider.ReasoningSpeed { return slider.ReasoningSpeedUltrafast },
				})
				slider.BasicReasoningSlider(selBasic, levelsSig, slider.BasicReasoningSliderOptions{
					Label: prop.Str("BigBasic"),
				})
			})
		}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceDark))

		// Warm up initial layout, text measurement, and scratch buffers.
		for range 8 {
			h.Advance(16 * time.Millisecond)
		}

		// Steady-state ambient frames must remain pure-paint and O(1) allocation
		// (a single 500-stop ReasoningLevel slice clone alone would be ~28 KB/frame).
		const frames = 100
		h.AssertBudget("ambient-100-frames-pure-paint", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			for range frames {
				h.Advance(16 * time.Millisecond)
			}
			runtime.ReadMemStats(&m1)
			var delta uint64
			if m1.TotalAlloc > m0.TotalAlloc {
				delta = m1.TotalAlloc - m0.TotalAlloc
			}
			perFrame := delta / frames
			// Two 500-element []ReasoningLevel clones per frame would allocate ~56 KB/frame.
			if perFrame > 8192 {
				t.Fatalf("steady-state ambient allocation too high: %d bytes/frame across %d frames (expected no per-frame O(N) slice clone)", perFrame, frames)
			}
		})
	})

	t.Run("in-place-slice-mutation-with-notify-updates-both-sliders", func(t *testing.T) {
		levels := []slider.ReasoningLevel{
			{ID: "low", Label: "InitialLow"},
			{ID: "mid", Label: "InitialMid", Ultra: false},
			{ID: "high", Label: "InitialHigh"},
		}
		levelsSig := ui.NewSignalFunc(levels, nil)
		selR := ui.NewSignal("mid")
		selB := ui.NewSignal("mid")

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				slider.ReasoningSlider(selR, levelsSig, slider.ReasoningSliderOptions{
					Label: prop.Str("NotifyReason"),
				})
				slider.BasicReasoningSlider(selB, levelsSig, slider.BasicReasoningSliderOptions{
					Label: prop.Str("NotifyBasic"),
				})
			})
		}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))

		if !h.HasText("InitialMid") {
			t.Fatal("expected initial label InitialMid before in-place mutation")
		}

		// Mutate the backing slice in place and notify the signal.
		levels[1].Label = "BoostedMid"
		levels[1].Ultra = true
		levelsSig.Notify()
		h.Frame()

		if !h.HasText("BoostedMid") {
			t.Fatal("expected BoostedMid label after in-place slice mutation + Notify()")
		}
		if h.HasText("InitialMid") {
			t.Fatal("stale InitialMid label remained after in-place slice mutation + Notify()")
		}
	})
}

func TestElasticSliderKeepFocusEscapeRespectsTextFocus(t *testing.T) {
	t.Run("button-focused-escape-cancels-preview", func(t *testing.T) {
		val := ui.NewSignal(20.0)
		commits, cancels := 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.ButtonBase().Label("FocusBtn").Style(s.Width(100), s.Height(28))
				slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("KF-Elastic"),
					OnCommit: func() { commits++ },
					OnCancel: func() { cancels++ },
				}).KeepFocus()
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))

		btn := h.MustFind("FocusBtn")
		clickXY(h, btn.X+btn.W/2, btn.Y+btn.H/2)
		if !h.Focused("FocusBtn") {
			t.Fatal("expected FocusBtn focused before KeepFocus drag")
		}

		ea := sliderAccess(t, h, ui.RoleSlider, "KF-Elastic")
		ey := ea.Bounds.Y + ea.Bounds.H/2
		pressXY(h, ea.Bounds.X+ea.Bounds.W*0.8, ey)
		if !h.Focused("FocusBtn") {
			t.Fatal("KeepFocus drag stole focus from FocusBtn")
		}
		if val.Peek() <= 60 {
			t.Fatalf("expected active preview near 80, got %g", val.Peek())
		}

		// Pressing Escape while non-text button holds focus must cancel the ElasticSlider preview.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if val.Peek() != 20 || cancels != 1 || commits != 0 {
			t.Fatalf("KeepFocus Escape with button focus: val=%g cancels=%d commits=%d, want 20/1/0", val.Peek(), cancels, commits)
		}
		releaseXY(h, ea.Bounds.X+ea.Bounds.W*0.8, ey)
		if val.Peek() != 20 || commits != 0 {
			t.Fatalf("release after KeepFocus Escape committed: val=%g commits=%d, want 20/0", val.Peek(), commits)
		}
	})

	t.Run("text-editor-focused-escape-not-swallowed", func(t *testing.T) {
		val := ui.NewSignal(20.0)
		txt := ui.NewSignal("hello")
		commits, cancels, editorEscapes := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ed := ui.TextInputBase(txt)
				ed.Label("TextEditor").Style(s.Width(180), s.Height(28))
				ed.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyEscape {
						editorEscapes++
						return true
					}
					return false
				})
				slider.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("KF-Elastic-Text"),
					OnCommit: func() { commits++ },
					OnCancel: func() { cancels++ },
				}).KeepFocus()
			})
		}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))

		ed := h.MustFind("TextEditor")
		clickXY(h, ed.X+ed.W/2, ed.Y+ed.H/2)
		if !h.Focused("TextEditor") {
			t.Fatal("expected TextEditor focused before KeepFocus drag")
		}

		ea := sliderAccess(t, h, ui.RoleSlider, "KF-Elastic-Text")
		ey := ea.Bounds.Y + ea.Bounds.H/2
		xTarget := ea.Bounds.X + ea.Bounds.W*0.8
		pressXY(h, xTarget, ey)
		if !h.Focused("TextEditor") {
			t.Fatal("KeepFocus drag stole focus from TextEditor")
		}
		previewVal := val.Peek()
		if previewVal <= 60 {
			t.Fatalf("expected active preview near 80, got %g", previewVal)
		}

		// Pressing Escape while a text editor holds focus must deliver Escape to the
		// editor and NOT cancel or swallow it for the KeepFocus slider.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if editorEscapes != 1 || cancels != 0 || val.Peek() != previewVal {
			t.Fatalf("text editor Escape handling: editorEscapes=%d cancels=%d val=%g (want 1/0/%g)", editorEscapes, cancels, val.Peek(), previewVal)
		}

		// Normal pointer release commits cleanly.
		releaseXY(h, xTarget, ey)
		if commits != 1 || cancels != 0 || val.Peek() <= 60 {
			t.Fatalf("release after text-editor Escape: commits=%d cancels=%d val=%g", commits, cancels, val.Peek())
		}
	})
}

func TestReasoningSlidersDynamicSingleStopAccessibilityDisabled(t *testing.T) {
	for _, kind := range []string{"capsule", "basic"} {
		t.Run(kind, func(t *testing.T) {
			multi := []slider.ReasoningLevel{
				{ID: "low", Label: "Low"},
				{ID: "mid", Label: "Mid"},
				{ID: "high", Label: "High"},
			}
			singleSelected := []slider.ReasoningLevel{
				{ID: "low", Label: "Low"},
			}
			singleUnselected := []slider.ReasoningLevel{
				{ID: "only", Label: "Only"},
			}
			expanded := []slider.ReasoningLevel{
				{ID: "only", Label: "Only"},
				{ID: "extra", Label: "Extra"},
			}

			levelsSig := ui.NewSignalFunc(multi, slices.Equal)
			sel := ui.NewSignal("low")
			callerDis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					var el ui.Element
					if kind == "basic" {
						el = slider.BasicReasoningSlider(sel, levelsSig, slider.BasicReasoningSliderOptions{
							Label: prop.Str("DynStop"),
						})
					} else {
						el = slider.ReasoningSlider(sel, levelsSig, slider.ReasoningSliderOptions{
							Label: prop.Str("DynStop"),
						})
					}
					el.Disabled(callerDis)
				})
			}, testkit.WithSize(380, 140), testkit.WithReduceMotion(true))

			assertDisabled := func(want bool, phase string) {
				t.Helper()
				if a := sliderAccess(t, h, ui.RoleSlider, "DynStop"); a.Disabled != want {
					t.Fatalf("%s (%s): Disabled=%v, want %v", kind, phase, a.Disabled, want)
				}
			}

			// 1. Multi-stop -> interactive (Disabled=false).
			assertDisabled(false, "multi-initial")

			// 2. Shrink to single already-selected stop -> Disabled=true.
			levelsSig.Set(singleSelected)
			h.Frame()
			assertDisabled(true, "single-selected")

			// 3. Switch to single unselected stop -> Disabled=false; clicking activates it -> Disabled=true.
			levelsSig.Set(singleUnselected)
			h.Frame()
			assertDisabled(false, "single-unselected")
			a := sliderAccess(t, h, ui.RoleSlider, "DynStop")
			clickXY(h, a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			h.Frame()
			if sel.Peek() != "only" {
				t.Fatalf("%s: clicking single unselected stop yielded %q, want only", kind, sel.Peek())
			}
			assertDisabled(true, "single-after-activation")

			// 4. Expand back to multi-stop -> Disabled=false.
			levelsSig.Set(expanded)
			h.Frame()
			assertDisabled(false, "re-expanded-multi")

			// 5. Caller-chained Disabled(true) stays disabled across every transition.
			callerDis.Set(true)
			h.Frame()
			for _, tc := range []struct {
				name   string
				levels []slider.ReasoningLevel
			}{
				{"caller-multi", multi},
				{"caller-single-selected", []slider.ReasoningLevel{{ID: "only", Label: "Only"}}},
				{"caller-single-unselected", singleSelected},
				{"caller-expanded", expanded},
			} {
				levelsSig.Set(tc.levels)
				h.Frame()
				assertDisabled(true, tc.name)
			}
		})
	}
}

func TestSlidersScaleRemountMidDragRetiresGestureAndBubble(t *testing.T) {
	type scaleSpec struct {
		minVal, maxVal, step float64
	}
	cases := []struct {
		name string
		next scaleSpec
	}{
		{"min-change", scaleSpec{10, 100, 1}},
		{"max-change", scaleSpec{0, 200, 1}},
		{"step-change", scaleSpec{0, 100, 10}},
	}
	baseScale := scaleSpec{0, 100, 1}

	for _, sc := range cases {
		t.Run(sc.name, func(t *testing.T) {
			scaleSig := ui.NewSignal(baseScale)

			vPrec := ui.NewSignal(40.0)
			lo := ui.NewSignal(20.0)
			hi := ui.NewSignal(80.0)
			vElast := ui.NewSignal(40.0)
			precCh, rangeCh, elastCommits, elastCancels := 0, 0, 0, 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(56, 24), s.Gap(24)).Children(func() {
					ui.DynamicOn(scaleSig.Get, func(cur scaleSpec) {
						slider.Slider(vPrec, cur.minVal, cur.maxVal, slider.Options{
							Label:    prop.Str("ScalePrec"),
							Step:     cur.step,
							OnChange: func() { precCh++ },
						})
						slider.RangeSlider(lo, hi, cur.minVal, cur.maxVal, slider.Options{
							Label:    prop.Str("ScaleRange"),
							Step:     cur.step,
							OnChange: func() { rangeCh++ },
						})
						slider.ElasticSlider(vElast, cur.minVal, cur.maxVal, slider.ElasticSliderOptions{
							Label:    prop.Str("ScaleElastic"),
							Step:     cur.step,
							OnCommit: func() { elastCommits++ },
							OnCancel: func() { elastCancels++ },
						})
					})
				})
			}, testkit.WithSize(400, 340), testkit.WithReduceMotion(true))

			resetScale := func() {
				scaleSig.Set(baseScale)
				h.Frame()
			}

			// 1. Precision Slider: press -> bubble open -> remount scale -> bubble dismissed.
			pa := sliderAccess(t, h, ui.RoleSlider, "ScalePrec")
			px, py := sliderPoint(pa, 0.55)
			pressXY(h, px, py)
			h.Frame()
			bubbleText := fmt.Sprintf("%.0f", vPrec.Peek())
			if !h.HasText(bubbleText) {
				t.Fatalf("%s precision: expected drag bubble %q before scale remount", sc.name, bubbleText)
			}
			heldPrec := vPrec.Peek()
			heldPrecCh := precCh
			scaleSig.Set(sc.next)
			h.Frame()
			if h.HasText(bubbleText) {
				t.Fatalf("%s precision: bubble %q remained visible after scale remount", sc.name, bubbleText)
			}
			releaseXY(h, px, py)
			if vPrec.Peek() != heldPrec || precCh != heldPrecCh {
				t.Fatalf("%s precision: release after scale remount mutated host: val=%g (want %g), ch=%d (want %d)",
					sc.name, vPrec.Peek(), heldPrec, precCh, heldPrecCh)
			}
			resetScale()

			// 2. RangeSlider: press -> bubble open -> remount scale -> bubble dismissed.
			rg := sliderAccess(t, h, ui.RoleGroup, "ScaleRange")
			rx, ry := sliderPoint(rg, 0.25)
			pressXY(h, rx, ry)
			h.Frame()
			rangeBubble := fmt.Sprintf("%.0f", lo.Peek())
			if !h.HasText(rangeBubble) {
				t.Fatalf("%s range: expected drag bubble %q before scale remount", sc.name, rangeBubble)
			}
			heldLo, heldHi := lo.Peek(), hi.Peek()
			heldRangeCh := rangeCh
			scaleSig.Set(sc.next)
			h.Frame()
			if h.HasText(rangeBubble) {
				t.Fatalf("%s range: bubble %q remained visible after scale remount", sc.name, rangeBubble)
			}
			releaseXY(h, rx, ry)
			if lo.Peek() != heldLo || hi.Peek() != heldHi || rangeCh != heldRangeCh {
				t.Fatalf("%s range: release after scale remount mutated host: [%g,%g] (want [%g,%g]), ch=%d (want %d)",
					sc.name, lo.Peek(), hi.Peek(), heldLo, heldHi, rangeCh, heldRangeCh)
			}
			resetScale()

			// 3. ElasticSlider: press -> preview active -> remount scale -> preview rolls back.
			ea := sliderAccess(t, h, ui.RoleSlider, "ScaleElastic")
			ey := ea.Bounds.Y + ea.Bounds.H/2
			ex := ea.Bounds.X + ea.Bounds.W*0.75
			pressXY(h, ex, ey)
			if vElast.Peek() <= 55 {
				t.Fatalf("%s elastic: expected preview near 75, got %g", sc.name, vElast.Peek())
			}
			scaleSig.Set(sc.next)
			h.Frame()
			if vElast.Peek() != 40 || elastCancels != 1 || elastCommits != 0 {
				t.Fatalf("%s elastic: scale remount did not roll back preview: val=%g cancels=%d commits=%d, want 40/1/0",
					sc.name, vElast.Peek(), elastCancels, elastCommits)
			}
			releaseXY(h, ex, ey)
			if vElast.Peek() != 40 || elastCommits != 0 {
				t.Fatalf("%s elastic: release after scale remount committed: val=%g commits=%d, want 40/0",
					sc.name, vElast.Peek(), elastCommits)
			}
		})
	}
}
