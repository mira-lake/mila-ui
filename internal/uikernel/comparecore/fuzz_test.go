package comparecore_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
)

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func checkFiniteRect(t *testing.T, label string, r comparecore.Rect) {
	t.Helper()
	if !isFinite32(r.X) || !isFinite32(r.Y) || !isFinite32(r.W) || !isFinite32(r.H) {
		t.Fatalf("%s has non-finite rect: %+v", label, r)
	}
	if r.W <= 0 || r.H <= 0 {
		t.Fatalf("%s has non-positive dimensions: %+v", label, r)
	}
}

func FuzzPositionFormatAndStep(f *testing.F) {
	f.Add(0.5, 0.05, 0.0, false, float32(12))
	f.Add(0.0, -0.05, 1.0, true, float32(-5))
	f.Add(1.0, 1e-10, 0.5, false, float32(0))
	f.Add(math.NaN(), math.NaN(), math.Inf(1), true, float32(math.NaN()))
	f.Add(math.Inf(-1), math.Inf(1), math.Inf(-1), false, float32(math.Inf(1)))
	f.Add(1e300, -1e300, -0.0, false, float32(math.MaxFloat32))

	f.Fuzz(func(t *testing.T, rawPos, step, absTarget float64, absolute bool, radius float32) {
		lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
			Bounds:  comparecore.Rect{W: 100, H: 100},
			Shown:   1,
			Edge:    comparecore.EdgeHide,
			Focused: true,
			Radius:  radius,
		})
		if lay.FrameFocus.Visible && (!isFinite32(lay.FrameFocus.RingRadius) || lay.FrameFocus.RingRadius < 0) {
			t.Fatalf("FrameFocus.RingRadius(%v) = %v", radius, lay.FrameFocus.RingRadius)
		}

		pctStr := comparecore.FormatPercent(rawPos * 100)
		if !strings.HasSuffix(pctStr, "%") || len(pctStr) < 2 || len(pctStr) > 4 {
			t.Fatalf("FormatPercent(%v) = %q", rawPos*100, pctStr)
		}

		st := comparecore.NewState()
		frame := st.BeginFrame(comparecore.FrameInput{
			RawPos: rawPos,
			InView: true,
			Step:   step,
		})
		if !isFinite64(frame.Current) || frame.Current < 0 || frame.Current > 1 {
			t.Fatalf("BeginFrame Current = %v out of [0,1]", frame.Current)
		}
		if !isFinite64(frame.FineStep) || frame.FineStep <= 0 || frame.FineStep > 1 {
			t.Fatalf("FineStep = %v out of (0,1]", frame.FineStep)
		}
		if !isFinite64(frame.CoarseStep) || frame.CoarseStep < frame.FineStep || frame.CoarseStep > 1 {
			t.Fatalf("CoarseStep = %v inconsistent with FineStep=%v", frame.CoarseStep, frame.FineStep)
		}

		// Independent oracle for stepping direction and boundedness.
		next, changed := st.ApplyKeyStep(rawPos, step, absolute, absTarget, false)
		if !isFinite64(next) || next < 0 || next > 1 {
			t.Fatalf("ApplyKeyStep next = %v out of [0,1]", next)
		}
		if !absolute && isFinite64(step) {
			if step > 0 && next < frame.Current {
				t.Fatalf("positive step %v decreased position %v -> %v", step, frame.Current, next)
			}
			if step < 0 && next > frame.Current {
				t.Fatalf("negative step %v increased position %v -> %v", step, frame.Current, next)
			}
		}
		if changed && isFinite64(rawPos) && rawPos >= 0 && rawPos <= 1 && next == rawPos {
			t.Fatalf("ApplyKeyStep reported changed=true for identical in-range value %v", rawPos)
		}
	})
}

func FuzzPointerAndKeyboardTransitions(f *testing.F) {
	f.Add(0.5, float32(400), float32(200), float32(260), float32(60), float32(800), uint8(0), int64(280*time.Millisecond))
	f.Add(math.NaN(), float32(0), float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.MaxFloat32), uint8(0xff), int64(0))
	f.Add(1.0, float32(1e-30), float32(-1e38), float32(1e38), float32(1e38), float32(-1e38), uint8(0x55), int64(-100))
	f.Add(0.0, float32(800), float32(10), float32(790), float32(780), float32(500), uint8(0x0f), int64(1))
	f.Add(float64(-14), float32(800), float32(10), float32(790), float32(780), float32(500), uint8(0x0f), int64(1))
	f.Add(float64(16), float32(800), float32(10), float32(790), float32(780), float32(500), uint8(0x20), int64(1))
	f.Add(math.NaN(), float32(800), float32(10), float32(790), float32(780), float32(500), uint8(0x08), int64(1))
	f.Add(math.NaN(), float32(800), float32(10), float32(790), float32(780), float32(500), uint8(0x20), int64(1))

	f.Fuzz(func(t *testing.T, initPos float64, width, downX, moveX, dx, vx float32, flags uint8, springNs int64) {
		rtl := flags&1 != 0
		reduced := flags&2 != 0
		disableFlick := flags&4 != 0
		cancel := flags&8 != 0
		rebind := flags&16 != 0
		cut := flags&32 != 0
		mode := comparecore.SurfaceDrag
		if flags&64 != 0 {
			mode = comparecore.HandleOnly
		}
		edge := comparecore.EdgePeek
		if flags&128 != 0 {
			edge = comparecore.EdgeHide
		}

		st := comparecore.NewState()
		pos := initPos
		springDur := time.Duration(springNs)

		// Frame 1: mount & press/drag.
		f1 := st.BeginFrame(comparecore.FrameInput{RawPos: pos, InView: true, Step: 0.05})
		if !f1.Rebound {
			t.Fatalf("first mount must report Rebound=true: %+v", f1)
		}
		if f1.RestorePos {
			pos = f1.RestoredPos
		}
		st.HandlePointerEvent(comparecore.PointerEvent{
			Kind: comparecore.PointerDown, X: downX, Clicks: int(flags%3) + 1,
		})
		st.HandlePointerEvent(comparecore.PointerEvent{
			Kind: comparecore.PointerMove, X: moveX,
		})
		ed1 := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: pos, Current: f1.Current, Width: width, RTL: rtl, Reduced: reduced,
			Interaction: mode, DisableFlick: disableFlick, SpringDuration: springDur,
			DragDX: dx, HeldPrimary: true,
		})
		hadUncommitted := false
		if ed1.Pending {
			if ed1.WriteValue {
				if !isFinite64(ed1.NextPos) || ed1.NextPos < 0 || ed1.NextPos > 1 {
					t.Fatalf("drag edit NextPos = %v out of [0,1]", ed1.NextPos)
				}
				pos = ed1.NextPos
			}
			hadUncommitted = !ed1.FireCommit
			st.ApplyEdit(ed1)
		}
		mp1 := st.PlanMotion(f1.Current, f1.Reduced)
		if !mp1.Jump {
			t.Fatalf("first-mount MotionPlan must jump, got %+v", mp1)
		}
		if !isFinite32(mp1.Target) || mp1.Target < 0 || mp1.Target > 1 || !isFinite32(mp1.FlickVel) || math.Abs(float64(mp1.FlickVel)) > 12 {
			t.Fatalf("invalid MotionPlan 1: %+v", mp1)
		}
		vis1 := st.FinishVisual(comparecore.VisualFinishInput{
			Target: mp1.Target, RawShown: mp1.Target, PosSettled: true,
			Reduced: f1.Reduced, Mode: mode, Edge: edge, RTL: rtl,
		})
		if !isFinite32(vis1.Shown) || vis1.Shown < 0 || vis1.Shown > 1 {
			t.Fatalf("FinishVisual 1 Shown = %v", vis1.Shown)
		}
		st.RecordLastValue(pos)

		// Frame 2: optional rebind/cut + release/cancel.
		f2 := st.BeginFrame(comparecore.FrameInput{
			RawPos: pos, BoundChanged: rebind, InView: true, Disabled: cut, Reduced: reduced,
		})
		if hadUncommitted && !f2.Rebound && f2.Cut {
			if !f2.RestorePos || !comparecore.SameFloat(f2.RestoredPos, initPos) {
				t.Fatalf("cut after uncommitted drag must restore drag origin %v, got frame=%+v", initPos, f2)
			}
		}
		if f2.RestorePos {
			if !comparecore.SameFloat(f2.RestoredPos, initPos) {
				t.Fatalf("RestoredPos = %v, want raw drag origin %v", f2.RestoredPos, initPos)
			}
			pos = f2.RestoredPos
		}
		if wantCur := comparecore.ClampPosition(pos); f2.Current != wantCur {
			t.Fatalf("BeginFrame 2 Current = %v, want %v", f2.Current, wantCur)
		}
		st.HandlePointerEvent(comparecore.PointerEvent{
			Kind: comparecore.PointerUp, X: moveX, Clicks: int(flags%3) + 1, Canceled: cancel,
		})
		ed2 := st.ResolvePointer(comparecore.PointerStepInput{
			RawPos: pos, Current: f2.Current, Width: width, RTL: rtl, Reduced: f2.Reduced,
			Interaction: mode, DisableFlick: disableFlick, SpringDuration: springDur,
			PressCanceled: cancel, DragVX: vx, DragEnded: true,
		})
		if cancel && ed2.FireCommit {
			t.Fatalf("cancel edit must never commit: %+v", ed2)
		}
		if cancel && hadUncommitted && !f2.Rebound && !f2.Cut && !comparecore.SameFloat(pos, initPos) {
			if !ed2.Pending || !ed2.WriteValue || !ed2.FireChange || !comparecore.SameFloat(ed2.NextPos, initPos) {
				t.Fatalf("cancel after uncommitted preview = %+v, want pending write+change restoring %v", ed2, initPos)
			}
		}
		if ed2.Pending {
			if ed2.WriteValue {
				if cancel {
					if !comparecore.SameFloat(ed2.NextPos, initPos) {
						t.Fatalf("cancel edit = %+v, want restore to raw origin %v", ed2, initPos)
					}
				} else if !isFinite64(ed2.NextPos) || ed2.NextPos < 0 || ed2.NextPos > 1 {
					t.Fatalf("release edit NextPos = %v out of [0,1]", ed2.NextPos)
				}
				pos = ed2.NextPos
			}
			st.ApplyEdit(ed2)
		}
		mp2 := st.PlanMotion(pos, f2.Reduced)
		if wantTarget := float32(comparecore.ClampPosition(pos)); mp2.Target != wantTarget {
			t.Fatalf("MotionPlan 2 Target = %v, want %v", mp2.Target, wantTarget)
		}
		if (f2.Rebound || f2.Reduced) && !mp2.Jump {
			t.Fatalf("rebind/reduced MotionPlan must jump (rebound=%v reduced=%v ed2Pending=%v): %+v", f2.Rebound, f2.Reduced, ed2.Pending, mp2)
		}
		if !isFinite32(mp2.Target) || mp2.Target < 0 || mp2.Target > 1 || !isFinite32(mp2.FlickVel) || math.Abs(float64(mp2.FlickVel)) > 12 {
			t.Fatalf("invalid MotionPlan 2: %+v", mp2)
		}
		vis2 := st.FinishVisual(comparecore.VisualFinishInput{
			Target: mp2.Target, RawShown: mp2.Target, PosSettled: !mp2.UseFlickVel,
			Reduced: f2.Reduced, Mode: mode, Edge: edge, RTL: rtl, Disabled: f2.Cut,
		})
		if vis2.RailHidden && (mode != comparecore.HandleOnly || edge != comparecore.EdgeHide || st.PressActive()) {
			t.Fatalf("RailHidden violated contract: mode=%v edge=%v active=%v", mode, edge, st.PressActive())
		}
		_ = st.HitTest(moveX, 50, comparecore.Rect{X: 0, Y: 0, W: width, H: 100})
		st.RecordLastValue(pos)
	})
}

func FuzzDualViewportAndLabelClearance(f *testing.F) {
	f.Add(float32(0.5), float32(400), float32(60), true, false)
	f.Add(float32(0), float32(0), float32(0), false, true)
	f.Add(float32(1), float32(-10), float32(math.MaxFloat32), true, true)
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), false, false)
	f.Add(float32(0.25), float32(1e38), float32(1e37), true, false)

	f.Fuzz(func(t *testing.T, shown, width, badgeW float32, leading, rtl bool) {
		lay := comparecore.ComputeDualViewport(shown, rtl)
		// Independent oracle: never both Invisible; all insets finite in [0, 100].
		if lay.Before.Invisible && lay.After.Invisible {
			t.Fatalf("both viewports invisible for shown=%v rtl=%v", shown, rtl)
		}
		for _, in := range []comparecore.ClipInsets{lay.Before.Insets, lay.After.Insets} {
			for _, v := range []float32{in.Top, in.Right, in.Bottom, in.Left} {
				if !isFinite32(v) || v < 0 || v > 100 {
					t.Fatalf("invalid clip inset %v in %+v", v, lay)
				}
			}
		}
		if lay.Before.Clipped && lay.After.Clipped {
			// Complementary horizontal insets sum to 100%.
			sum := lay.Before.Insets.Left + lay.Before.Insets.Right + lay.After.Insets.Left + lay.After.Insets.Right
			if math.Abs(float64(sum-100)) > 1e-3 {
				t.Fatalf("complementary clip insets sum = %v, want 100 (lay=%+v)", sum, lay)
			}
			// RTL mirror check.
			mirror := comparecore.ComputeDualViewport(shown, !rtl)
			if mirror.Before.Insets.Left != lay.Before.Insets.Right || mirror.Before.Insets.Right != lay.Before.Insets.Left {
				t.Fatalf("Before RTL mirror broken: rtl=%v %+v vs %+v", rtl, lay.Before.Insets, mirror.Before.Insets)
			}
			if mirror.After.Insets.Left != lay.After.Insets.Right || mirror.After.Insets.Right != lay.After.Insets.Left {
				t.Fatalf("After RTL mirror broken: rtl=%v %+v vs %+v", rtl, lay.After.Insets, mirror.After.Insets)
			}
		}

		vis := comparecore.LabelVisibility(shown, width, badgeW, leading, rtl)
		if !isFinite32(vis) || vis < 0 || vis > 1 {
			t.Fatalf("LabelVisibility = %v out of [0,1]", vis)
		}
		// Monotonicity oracle: moving shown from s1 to s2 >= s1 never decreases leading visibility.
		if isFinite32(shown) && shown >= 0 && shown <= 0.9 {
			visHigher := comparecore.LabelVisibility(shown+0.1, width, badgeW, true, rtl)
			visBase := comparecore.LabelVisibility(shown, width, badgeW, true, rtl)
			if visHigher+1e-6 < visBase {
				t.Fatalf("leading LabelVisibility non-monotonic: s=%v->%v, s+0.1->%v", shown, visBase, visHigher)
			}
		}
	})
}

func FuzzDividerAndHitTestGeometry(f *testing.F) {
	f.Add(float32(10), float32(20), float32(400), float32(200), float32(0.5), float32(12), float32(0.5), float32(0.2), float32(2), float32(2), float32(210), float32(120), uint8(0))
	f.Add(float32(0), float32(0), float32(0), float32(0), float32(0), float32(-4), float32(2), float32(-1), float32(0), float32(-1), float32(0), float32(0), uint8(0xff))
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.NaN()), float32(math.Inf(1)), float32(math.NaN()), float32(math.Inf(-1)), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.Inf(1)), float32(math.NaN()), uint8(0x55))
	f.Add(float32(1e38), float32(1e38), float32(100), float32(100), float32(0.015), float32(8), float32(1), float32(1), float32(2), float32(2), float32(1e38), float32(1e38), uint8(0x3f))

	f.Fuzz(func(t *testing.T, rx, ry, rw, rh, shown, radius, hover, press, focusW, focusOff, px, py float32, flags uint8) {
		rtl := flags&1 != 0
		edge := comparecore.EdgePeek
		if flags&2 != 0 {
			edge = comparecore.EdgeHide
		}
		focused := flags&4 != 0
		highContrast := flags&8 != 0
		hasHalo := flags&16 != 0
		mode := comparecore.SurfaceDrag
		if flags&32 != 0 {
			mode = comparecore.HandleOnly
		}
		settled := flags&64 != 0
		disabled := flags&128 != 0

		bounds := comparecore.Rect{X: rx, Y: ry, W: rw, H: rh}
		lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
			Bounds:       bounds,
			Shown:        shown,
			Radius:       radius,
			RTL:          rtl,
			Edge:         edge,
			Hover:        hover,
			Press:        press,
			Focused:      focused,
			HighContrast: highContrast,
			FocusWidth:   focusW,
			FocusOffset:  focusOff,
			FocusHasHalo: hasHalo,
		})

		// Independent geometric invariants.
		if edge == comparecore.EdgeHide && lay.Peek.Visible {
			t.Fatalf("EdgeHide must never show Peek tab: %+v", lay)
		}
		if edge == comparecore.EdgePeek && lay.FrameFocus.Visible {
			t.Fatalf("EdgePeek must never show FrameFocus: %+v", lay)
		}
		if lay.Line.Visible {
			checkFiniteRect(t, "Line.CaseRect", lay.Line.CaseRect)
			checkFiniteRect(t, "Line.CoreRect", lay.Line.CoreRect)
			if !isFinite32(lay.Line.Alpha) || lay.Line.Alpha < 0 || lay.Line.Alpha > 1 {
				t.Fatalf("Line.Alpha out of [0,1]: %v", lay.Line.Alpha)
			}
		}
		if lay.Handle.Visible {
			checkFiniteRect(t, "Handle.Collar", lay.Handle.Collar)
			checkFiniteRect(t, "Handle.Box", lay.Handle.Box)
			if !isFinite32(lay.Handle.Alpha) || lay.Handle.Alpha < 0 || lay.Handle.Alpha > 1 {
				t.Fatalf("Handle.Alpha out of [0,1]: %v", lay.Handle.Alpha)
			}
			for _, chev := range lay.Handle.Chevrons {
				for _, pt := range chev {
					if !isFinite32(pt.X) || !isFinite32(pt.Y) {
						t.Fatalf("non-finite chevron point: %+v", pt)
					}
				}
			}
			if lay.Handle.Focus.Visible {
				checkFiniteRect(t, "Handle.Focus.Ring", lay.Handle.Focus.Ring)
				if lay.Handle.Focus.HasHalo {
					checkFiniteRect(t, "Handle.Focus.Halo", lay.Handle.Focus.Halo)
				}
			}
		}
		if lay.Peek.Visible {
			checkFiniteRect(t, "Peek.Collar", lay.Peek.Collar)
			checkFiniteRect(t, "Peek.Box", lay.Peek.Box)
			checkFiniteRect(t, "Peek.Bar", lay.Peek.Bar)
			if !isFinite32(lay.Peek.Alpha) || lay.Peek.Alpha < 0 || lay.Peek.Alpha > 1 {
				t.Fatalf("Peek.Alpha out of [0,1]: %v", lay.Peek.Alpha)
			}
			if lay.Peek.Focus.Visible {
				checkFiniteRect(t, "Peek.Focus.Ring", lay.Peek.Focus.Ring)
			}
		}
		if lay.FrameFocus.Visible {
			checkFiniteRect(t, "FrameFocus.Ring", lay.FrameFocus.Ring)
			if lay.FrameFocus.HasHalo {
				checkFiniteRect(t, "FrameFocus.Halo", lay.FrameFocus.Halo)
			}
		}

		// HitTest invariants on identical visual snapshot.
		st := comparecore.NewState()
		st.FinishVisual(comparecore.VisualFinishInput{
			Target:     shown,
			RawShown:   shown,
			PosSettled: settled,
			Mode:       mode,
			Edge:       edge,
			RTL:        rtl,
			Disabled:   disabled,
		})
		hit := st.HitTest(px, py, bounds)
		if disabled && hit {
			t.Fatal("disabled HitTest returned true")
		}
		if (!isFinite32(rx) || !isFinite32(ry) || !isFinite32(rw) || !isFinite32(rh) || rw <= 0 || rh <= 0) && hit {
			t.Fatalf("invalid bounds %+v produced HitTest=true", bounds)
		}
	})
}

func FuzzWipeTransitionsAndSweepLine(f *testing.F) {
	f.Add(uint8(0), float32(0.5), float32(400), float32(200), int64(260*time.Millisecond), int64(260*time.Millisecond))
	f.Add(uint8(0xff), float32(0.02), float32(0), float32(100), int64(-1), int64(0))
	f.Add(uint8(0x55), float32(math.NaN()), float32(math.MaxFloat32), float32(math.MaxFloat32), int64(0), int64(100))
	f.Add(uint8(0xaa), float32(math.Inf(1)), float32(300), float32(150), int64(100), int64(-50))

	f.Fuzz(func(t *testing.T, flags uint8, rawShown, w, h float32, durNs, defNs int64) {
		var ws comparecore.WipeState
		pane1 := comparecore.Before
		if flags&1 != 0 {
			pane1 = comparecore.After
		}
		pane2 := comparecore.Before
		if flags&2 != 0 {
			pane2 = comparecore.After
		}
		visible := flags&4 != 0
		disabledNow := flags&8 != 0
		reduced := flags&16 != 0
		paintDis := flags&32 != 0
		settled := flags&64 != 0
		rtl := flags&128 != 0

		runPass := func(pane comparecore.Pane, vis, disNow, red, pDis bool) {
			plan := ws.BeginFrame(comparecore.WipeFrameInput{
				Active:      pane,
				Visible:     vis,
				DisabledNow: disNow,
				Reduced:     red,
				Duration:    time.Duration(durNs),
				DefaultDur:  time.Duration(defNs),
			})
			if plan.Target != 0 && plan.Target != 1 {
				t.Fatalf("WipePlan Target = %v, want 0 or 1", plan.Target)
			}
			if plan.Duration < 0 {
				t.Fatalf("WipePlan Duration = %v < 0", plan.Duration)
			}
			var shown float32
			var drawSweep bool
			switch plan.Action {
			case comparecore.WipeJump:
				shown = ws.FinishJump(plan.Target)
			case comparecore.WipeHoldDisabled:
				shown = plan.Target
			case comparecore.WipeAnimate:
				if plan.PreJump && (!isFinite32(plan.PreJumpValue) || plan.PreJumpValue < 0 || plan.PreJumpValue > 1) {
					t.Fatalf("invalid PreJumpValue = %v", plan.PreJumpValue)
				}
				shown, drawSweep = ws.FinishAnimate(rawShown, plan.Target, settled)
			}
			if !isFinite32(shown) || shown < 0 || shown > 1 {
				t.Fatalf("Wipe shown = %v out of [0,1]", shown)
			}
			if drawSweep && (shown <= 0 || shown >= 1) {
				t.Fatalf("drawSweep true at boundary shown=%v", shown)
			}
			ws.ObservePaint(shown, pDis)
		}

		// Multi-pass sequence exercising initial mount, late-disable, re-enable resume, and reversal.
		runPass(pane1, visible, disabledNow, reduced, paintDis)
		runPass(pane2, true, false, false, !paintDis)
		runPass(pane1, true, false, false, false)

		// Independent sweep-line geometry & symmetry oracle.
		rect := comparecore.Rect{X: 0, Y: 0, W: w, H: h}
		line := comparecore.ComputeWipeSweepLine(rect, rawShown, rtl)
		if line.Visible {
			checkFiniteRect(t, "WipeSweep.CaseRect", line.CaseRect)
			checkFiniteRect(t, "WipeSweep.CoreRect", line.CoreRect)
			if !isFinite32(line.Alpha) || line.Alpha <= 0.001 || line.Alpha > 1 {
				t.Fatalf("visible WipeSweep Alpha = %v out of (0.001, 1]", line.Alpha)
			}
		}
		if isFinite32(rawShown) && rawShown >= 0 && rawShown <= 1 {
			sym := comparecore.ComputeWipeSweepLine(rect, 1-rawShown, rtl)
			if line.Visible != sym.Visible {
				// Allow boundary rounding only right at 0.001 threshold.
				if math.Abs(float64(line.Alpha-sym.Alpha)) > 1e-3 {
					t.Fatalf("sweep visibility asymmetry at %v vs %v: %+v vs %+v", rawShown, 1-rawShown, line, sym)
				}
			}
		}
	})
}
