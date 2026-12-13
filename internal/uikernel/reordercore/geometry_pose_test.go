package reordercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
)

func TestGeometrySlotsSpanLandingHysteresisAndNonFiniteGuards(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	bounds := []reordercore.Rect{
		{X: 10, Y: 100, W: 200, H: 40},
		{X: 10, Y: 148, W: 200, H: 80},
		{X: 10, Y: 236, W: 200, H: 40},
	}
	listRect := reordercore.Rect{X: 10, Y: 94, W: 200, H: 200}

	slots := reordercore.CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return bounds[i] },
		6, 8)
	if len(slots) != 3 {
		t.Fatalf("captured %d slots, want 3", len(slots))
	}
	// Expected resting Y: 6, 54 (6+40+8), 142 (54+80+8).
	if slots[0].Y != 6 || slots[1].Y != 54 || slots[2].Y != 142 {
		t.Fatalf("unexpected resting Ys: %+v", slots)
	}

	// Preserve existing height when one row temporarily reports zero bounds.
	boundsWithZero := append([]reordercore.Rect(nil), bounds...)
	boundsWithZero[1] = reordercore.Rect{}
	preserved := reordercore.CaptureRowSlots(slots, true, listRect, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return boundsWithZero[i] },
		6, 8)
	if len(preserved) != 3 || preserved[1].H != 80 {
		t.Fatalf("preserveExisting failed: %+v", preserved)
	}
	// Fresh capture rejects zero-height row.
	if fresh := reordercore.CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return boundsWithZero[i] },
		6, 8); len(fresh) != 0 {
		t.Fatalf("fresh capture with zero height should fail, got %+v", fresh)
	}
	// Unmeasured list width returns preserved slice unchanged, or empty for fresh.
	if got := reordercore.CaptureRowSlots(slots, true, reordercore.Rect{}, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return bounds[i] },
		6, 8); len(got) != 3 {
		t.Fatal("preserveExisting with zero list width should retain prior slots")
	}
	if got := reordercore.CaptureRowSlots(nil, false, reordercore.Rect{W: nan}, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return bounds[i] },
		6, 8); len(got) != 0 {
		t.Fatal("fresh capture with NaN list width should return empty")
	}

	// RowVisualTop and CaptureRowVisualYs.
	if top := reordercore.RowVisualTop(listRect, bounds[1], -1); top != 54 {
		t.Fatalf("RowVisualTop = %v, want 54", top)
	}
	if top := reordercore.RowVisualTop(reordercore.Rect{W: 0}, bounds[1], 12); top != 12 {
		t.Fatalf("RowVisualTop fallback = %v, want 12", top)
	}
	if top := reordercore.RowVisualTop(listRect, reordercore.Rect{Y: nan, H: 40}, 7); top != 7 {
		t.Fatalf("RowVisualTop NaN fallback = %v, want 7", top)
	}
	visYs := reordercore.CaptureRowVisualYs(listRect, 3,
		func(i int) string { return items[i].ID },
		func(i int) reordercore.Rect { return bounds[i] })
	if visYs["a"] != 6 || visYs["b"] != 54 || visYs["c"] != 142 {
		t.Fatalf("CaptureRowVisualYs = %+v", visYs)
	}
	if reordercore.CaptureRowVisualYs(reordercore.Rect{}, 3, nil, nil) != nil {
		t.Fatal("zero list CaptureRowVisualYs should return nil")
	}

	// RecordSlotOrdinals.
	reordercore.RecordSlotOrdinals(slots, func(i int) bool { return i == 0 }, func(i int) int { return i * 10 })
	if slots[0].Ordinal != 0 || slots[1].Ordinal != 10 || slots[2].Ordinal != 20 {
		t.Fatalf("RecordSlotOrdinals = %+v", slots)
	}

	// RowSlotsSpan & variable-height SlotLandingY.
	minY, maxBot := reordercore.RowSlotsSpan(slots)
	if minY != 6 || maxBot != 182 {
		t.Fatalf("RowSlotsSpan = (%v, %v), want (6, 182)", minY, maxBot)
	}
	// Moving slot 0 (h=40) down to slot 1 (y=54, h=80): landingY = 54 + 80 - 40 = 94.
	if ly := reordercore.SlotLandingY(slots, 0, 1); ly != 94 {
		t.Fatalf("SlotLandingY(0, 1) = %v, want 94", ly)
	}
	// Moving slot 2 (h=40) up to slot 1 (y=54, h=80): landingY = 54.
	if ly := reordercore.SlotLandingY(slots, 2, 1); ly != 54 {
		t.Fatalf("SlotLandingY(2, 1) = %v, want 54", ly)
	}
	if ly := reordercore.SlotLandingY(slots, -1, 1); ly != 0 {
		t.Fatalf("out of bounds SlotLandingY = %v", ly)
	}

	// Hysteresis prevents chatter right at midpoint between slot 0 (y=6) and slot 1 (landing y=94, mid=50).
	// Hysteresis on slot 0 (h=40) is min(5, 40*0.12) = 4.8.
	// At dragTop = 51: dist(0)=45, dist(1)=43 -> 43 + 4.8 >= 45 -> stays at currentTo=0!
	if got := reordercore.NearestLandingSlotY(slots, 0, 0, 51); got != 0 {
		t.Fatalf("hysteresis failed to hold slot 0 at dragTop=51: got %d", got)
	}
	// At dragTop = 55: dist(0)=49, dist(1)=39 -> 39 + 4.8 = 43.8 < 49 -> switches to 1!
	if got := reordercore.NearestLandingSlotY(slots, 0, 0, 55); got != 1 {
		t.Fatalf("failed to switch to slot 1 at dragTop=55: got %d", got)
	}
	// Non-finite dragTop values.
	if got := reordercore.NearestLandingSlotY(slots, 1, 1, nan); got != 1 {
		t.Fatalf("NaN dragTop = %d, want 1", got)
	}
	if got := reordercore.NearestLandingSlotY(slots, 1, 1, negInf); got != 0 {
		t.Fatalf("-Inf dragTop = %d, want 0", got)
	}
	if got := reordercore.NearestLandingSlotY(slots, 1, 1, posInf); got != 2 {
		t.Fatalf("+Inf dragTop = %d, want 2", got)
	}

	// AllowedLandingSlot normalization + rejection.
	target, raw, dis := reordercore.AllowedLandingSlot(slots, 0, 0, 145, nil, func(_, to int) bool { return to != 2 })
	if target != 0 || raw != 2 || !dis {
		t.Fatalf("AllowedLandingSlot rejected = (%d, %d, %v)", target, raw, dis)
	}
	target, raw, dis = reordercore.AllowedLandingSlot(slots, 2, 2, 0, func(_, r int) int {
		if r == 0 {
			return 1
		}
		return r
	}, nil)
	if target != 1 || raw != 1 || dis {
		t.Fatalf("AllowedLandingSlot normalized = (%d, %d, %v)", target, raw, dis)
	}

	// NeighborShift & ClampDragVisualY & ComputeGrabOffsetY & ScrollEdgeFade.
	if s := reordercore.NeighborShift(1, 0, 2, 48); s != -48 {
		t.Fatalf("NeighborShift down = %v, want -48", s)
	}
	if s := reordercore.NeighborShift(1, 2, 0, 48); s != 48 {
		t.Fatalf("NeighborShift up = %v, want 48", s)
	}
	if s := reordercore.NeighborShift(1, 0, 2, nan); s != 0 {
		t.Fatalf("NeighborShift NaN = %v, want 0", s)
	}

	if y := reordercore.ClampDragVisualY(slots, 0, -500, 10); y != 2 {
		t.Fatalf("ClampDragVisualY low clamp = %v, want 2 (6-4)", y)
	}
	if y := reordercore.ClampDragVisualY(slots, 0, 500, 10); y != 146 {
		t.Fatalf("ClampDragVisualY high clamp = %v, want 146 (182-40+4)", y)
	}
	if y := reordercore.ClampDragVisualY(slots, 0, nan, 10); y != 6 {
		t.Fatalf("ClampDragVisualY NaN fallback = %v, want 6", y)
	}
	if y := reordercore.ClampDragVisualY(slots, 0, negInf, 10); y != 2 {
		t.Fatalf("ClampDragVisualY -Inf = %v, want 2", y)
	}
	if y := reordercore.ClampDragVisualY(slots, 0, posInf, 10); y != 146 {
		t.Fatalf("ClampDragVisualY +Inf = %v, want 146", y)
	}

	if g := reordercore.ComputeGrabOffsetY(120, 4, 100, 40); g != 16 {
		t.Fatalf("ComputeGrabOffsetY normal = %v, want 16", g)
	}
	if g := reordercore.ComputeGrabOffsetY(100, 0, 100, 2); g != 4 {
		t.Fatalf("ComputeGrabOffsetY tiny height = %v, want 4", g)
	}
	if g := reordercore.ComputeGrabOffsetY(nan, 0, 100, 40); g != 20 {
		t.Fatalf("ComputeGrabOffsetY NaN = %v, want 20", g)
	}

	topA, botA, fadeH, show := reordercore.ScrollEdgeFade(
		reordercore.Rect{X: 0, Y: 0, W: 300, H: 100},
		reordercore.Rect{X: 0, Y: -6, W: 300, H: 200},
	)
	if !show || topA != 0.5 || botA != 1 || fadeH != 14 {
		t.Fatalf("ScrollEdgeFade = (%v, %v, %v, %v)", topA, botA, fadeH, show)
	}
	if _, _, _, show := reordercore.ScrollEdgeFade(
		reordercore.Rect{X: 0, Y: 0, W: 300, H: 100},
		reordercore.Rect{X: 0, Y: 0, W: 300, H: 80},
	); show {
		t.Fatal("non-overflowing list should not show edge fade")
	}
}

func TestStepAutoScrollZonesClampingRateAndZeroIdleSpin(t *testing.T) {
	defCfg := reordercore.DefaultAutoScrollConfig(0, 0)
	if defCfg.InitDT != 16*time.Millisecond || defCfg.MaxDT != 40*time.Millisecond {
		t.Fatalf("DefaultAutoScrollConfig(0, 0) = %+v", defCfg)
	}
	cfg := reordercore.DefaultAutoScrollConfig(16*time.Millisecond, 40*time.Millisecond)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	vp := reordercore.Rect{X: 0, Y: 0, W: 300, H: 200}
	lb := reordercore.Rect{X: 0, Y: -100, W: 300, H: 800}

	var last time.Time
	// Pointer in center (outside edge zone): no scroll, no timer schedule.
	res := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: 100, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 200, Now: t0, // winPtrY = 100
	}, cfg)
	if res.Scrolled || res.Schedule || !last.IsZero() {
		t.Fatalf("center pointer auto-scrolled: %+v", res)
	}

	// Pointer near bottom edge (winPtrY = 190 -> inside 44 DIP bottom zone): scrolls down.
	res = reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: 100, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0,
	}, cfg)
	if !res.Scrolled || !res.Schedule || res.NextScrollY <= 100 || res.Wait != 16*time.Millisecond {
		t.Fatalf("bottom edge auto-scroll failed: %+v", res)
	}

	// Too-soon tick (< MinDT=4ms): waits without scrolling.
	res2 := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: res.NextScrollY, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0.Add(2 * time.Millisecond),
	}, cfg)
	if res2.Scrolled || !res2.Schedule || res2.Wait != 14*time.Millisecond {
		t.Fatalf("early tick behavior = %+v", res2)
	}

	// Backward clock jump (-1ms < MinDT=4ms): keeps Y, waits 17ms, leaves lastTick intact.
	resBack := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: res.NextScrollY, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0.Add(-1 * time.Millisecond),
	}, cfg)
	if resBack.Scrolled || !resBack.Schedule || resBack.NextScrollY != res.NextScrollY ||
		resBack.Wait != 17*time.Millisecond || last != t0 {
		t.Fatalf("backward clock jump = %+v last=%v want last=%v", resBack, last, t0)
	}

	// Long gap (> MaxDT=40ms): clamps dt to MaxDT.
	res3 := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: res.NextScrollY, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0.Add(500 * time.Millisecond),
	}, cfg)
	if !res3.Scrolled || res3.NextScrollY-res.NextScrollY > cfg.MaxSpeed*0.041 {
		t.Fatalf("large dt was not clamped to MaxDT: delta=%v", res3.NextScrollY-res.NextScrollY)
	}

	// At bottom boundary: stops cleanly with Schedule=false (zero idle spin).
	resStop := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: 600, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0.Add(520 * time.Millisecond),
	}, cfg)
	if resStop.Scrolled || resStop.Schedule || !last.IsZero() {
		t.Fatalf("bottom boundary did not stop auto-scroll: %+v", resStop)
	}

	// Top edge scroll upward (winPtrY = 5).
	resUp := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: 100, MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 105, Now: t0.Add(600 * time.Millisecond),
	}, cfg)
	if !resUp.Scrolled || resUp.NextScrollY >= 100 {
		t.Fatalf("top edge auto-scroll failed: %+v", resUp)
	}

	// Beyond horizontal margin or vertical overshoot: resets cleanly.
	resOut := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: 100, MaxScrollY: 600,
		PointerLocalX: 400, PointerLocalY: 105, Now: t0.Add(620 * time.Millisecond),
	}, cfg)
	if resOut.Scrolled || resOut.Schedule || !last.IsZero() {
		t.Fatalf("horizontal overshoot did not stop: %+v", resOut)
	}

	// Non-finite input: resets cleanly without NaN propagation.
	resNaN := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
		Viewport: vp, ListBounds: lb, ScrollY: float32(math.NaN()), MaxScrollY: 600,
		PointerLocalX: 100, PointerLocalY: 290, Now: t0.Add(640 * time.Millisecond),
	}, cfg)
	if resNaN.Scrolled || resNaN.Schedule || math.IsNaN(float64(resNaN.NextScrollY)) {
		t.Fatalf("NaN input leaked: %+v", resNaN)
	}
}

func TestPlanRowPosesSettlingConvergenceAndZeroSteadyAllocs(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	slots := []reordercore.RowSlot{
		{ID: "a", X: 0, Y: 6, W: 200, H: 40},
		{ID: "b", X: 0, Y: 54, W: 200, H: 40},
		{ID: "c", X: 0, Y: 102, W: 200, H: 40},
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// 1. Active visual drag poses and landing well.
	var drag reordercore.DragState
	drag.DragVisualY = 100
	drag.DisallowedTarget = false
	scratch := make([]reordercore.RowPose, 0, 8)
	frame := reordercore.PlanRowPoses(&drag, scratch, items, true, 0, 2, slots, 8, false, now)
	if !frame.VisualActive || !frame.LandingWell.Visible || frame.LandingWell.Rect.Y != 102 {
		t.Fatalf("active drag landing well = %+v", frame.LandingWell)
	}
	if !frame.Poses[0].Lifted || frame.Poses[0].OffsetY != 94 || frame.Poses[0].ZIndex != 20 {
		t.Fatalf("lifted row pose = %+v", frame.Poses[0])
	}
	if frame.Poses[1].Kind != reordercore.PoseAnimate || frame.Poses[1].OffsetY != -48 ||
		frame.Poses[2].Kind != reordercore.PoseAnimate || frame.Poses[2].OffsetY != -48 {
		t.Fatalf("neighbor poses = %+v", frame.Poses)
	}

	// Reduced-motion active drag translates neighbors directly instead of animating.
	frameRed := reordercore.PlanRowPoses(&drag, frame.Poses, items, true, 0, 2, slots, 8, true, now)
	if frameRed.Poses[1].Kind != reordercore.PoseTranslate || frameRed.Poses[1].OffsetY != -48 {
		t.Fatalf("reduced neighbor pose = %+v", frameRed.Poses[1])
	}

	// 2. Three-frame FLIP settle convergence (NeedBreak -> Seeded -> Animate to 0 -> empty settles, zero idle spin).
	drag.ResetAll()
	drag.SetSettle("a", reordercore.SettlePose{Residual: -48, Velocity: 120, FromOrd: 1, Primary: true, NeedBreak: true})
	drag.SetSettle("b", reordercore.SettlePose{Residual: 48, NeedBreak: true})
	drag.DropGlowID = "a"
	drag.DropGlowUntil = now.Add(150 * time.Millisecond)

	// DisplayOrdinal holds FromOrd during NeedBreak and !Seeded frames.
	if ord := drag.DisplayOrdinal("a", 2, false, false); ord != 1 {
		t.Fatalf("DisplayOrdinal before break = %d, want 1", ord)
	}

	f1 := reordercore.PlanRowPoses(&drag, frame.Poses, items, false, -1, -1, nil, 8, false, now)
	if !f1.NeedInvalidate || f1.DropGlowWait != 150*time.Millisecond || !f1.Poses[0].DropGlow ||
		f1.Poses[0].Kind != reordercore.PoseTranslate || f1.Poses[0].OffsetY != -48 || f1.Poses[0].ZIndex != 8 {
		t.Fatalf("settle frame 1 = %+v", f1)
	}
	if ord := drag.DisplayOrdinal("a", 2, false, false); ord != 1 {
		t.Fatalf("DisplayOrdinal before seed = %d, want 1", ord)
	}

	f2 := reordercore.PlanRowPoses(&drag, f1.Poses, items, false, -1, -1, nil, 8, false, now.Add(16*time.Millisecond))
	if !f2.NeedInvalidate || f2.Poses[0].Kind != reordercore.PoseAnimate || f2.Poses[0].OffsetY != -48 ||
		f2.Poses[0].Spring != reordercore.SpringSettle || f2.Poses[0].Velocity != 120 {
		t.Fatalf("settle frame 2 = %+v", f2)
	}
	// Once seeded, ordinal rolls on the exact launch frame!
	if ord := drag.DisplayOrdinal("a", 2, false, false); ord != 2 {
		t.Fatalf("DisplayOrdinal on launch frame = %d, want 2", ord)
	}

	f3 := reordercore.PlanRowPoses(&drag, f2.Poses, items, false, -1, -1, nil, 8, false, now.Add(32*time.Millisecond))
	if f3.NeedInvalidate || len(drag.Settles) != 0 || f3.Poses[0].OffsetY != 0 {
		t.Fatalf("settle frame 3 should converge to 0 and stop invalidating: %+v settles=%d", f3, len(drag.Settles))
	}

	// After drop glow expires, idle frames have zero pending work (zero idle spin).
	f4 := reordercore.PlanRowPoses(&drag, f3.Poses, items, false, -1, -1, nil, 8, false, now.Add(200*time.Millisecond))
	if f4.NeedInvalidate || f4.DropGlowWait != 0 || drag.DropGlowID != "" {
		t.Fatalf("idle frame did not stop spinning: %+v", f4)
	}

	// 3. Declined settle uses SpringDecline and clears velocity.
	drag.SetSettle("a", reordercore.SettlePose{Residual: 30, Velocity: 500, Primary: true, Declined: true, Seeded: true})
	drag.SettleDeclined = true
	fDec := reordercore.PlanRowPoses(&drag, f4.Poses, items, false, -1, -1, nil, 8, false, now.Add(220*time.Millisecond))
	if fDec.Poses[0].Spring != reordercore.SpringDecline || fDec.Poses[0].Velocity != 0 || drag.SettleDeclined {
		t.Fatalf("declined settle = %+v settleDeclined=%v", fDec.Poses[0], drag.SettleDeclined)
	}

	// 4. Pre-lift press elevation while settling holds residual translate.
	drag.PressID = "b"
	drag.SetSettle("b", reordercore.SettlePose{Residual: 12})
	fPress := reordercore.PlanRowPoses(&drag, fDec.Poses, items, false, -1, -1, nil, 8, false, now.Add(240*time.Millisecond))
	if !fPress.Poses[1].Pressed || fPress.Poses[1].ZIndex != 10 || fPress.Poses[1].OffsetY != 12 {
		t.Fatalf("pressed pose = %+v", fPress.Poses[1])
	}
	// Reduced mode with press short-circuits without allocating/scanning N poses and clears settles/glow.
	drag.DropGlowID = "a"
	drag.DropGlowUntil = now.Add(500 * time.Millisecond)
	fPressRed := reordercore.PlanRowPoses(&drag, nil, items, false, -1, -1, nil, 8, true, now.Add(250*time.Millisecond))
	if !fPressRed.ReducedShortCircuit || len(fPressRed.Poses) != 0 || cap(fPressRed.Poses) != 0 ||
		fPressRed.PressedIdx != 1 || len(drag.Settles) != 0 || drag.DropGlowID != "" {
		t.Fatalf("reduced pressed short-circuit = %+v settles=%d glow=%q", fPressRed, len(drag.Settles), drag.DropGlowID)
	}
	drag.ResetAll()
	if allocsRed := testing.AllocsPerRun(200, func() {
		fr := reordercore.PlanRowPoses(&drag, nil, &items, false, -1, -1, nil, 8, true, now)
		if !fr.ReducedShortCircuit || fr.PressedIdx != -1 || len(fr.Poses) != 0 {
			t.Fatalf("unexpected reduced idle frame: %+v", fr)
		}
	}); allocsRed != 0 {
		t.Fatalf("reduced idle PlanRowPoses with nil dst allocated %.1f times/op, want 0", allocsRed)
	}

	// 5. ShowFlatTopDivider rules.
	if reordercore.ShowFlatTopDivider(0, false, false, false, -1, -1) ||
		reordercore.ShowFlatTopDivider(1, true, false, false, -1, -1) ||
		reordercore.ShowFlatTopDivider(1, false, true, false, -1, -1) ||
		reordercore.ShowFlatTopDivider(1, false, false, true, 1, 2) ||
		reordercore.ShowFlatTopDivider(2, false, false, true, 1, 2) ||
		!reordercore.ShowFlatTopDivider(1, false, false, false, -1, -1) {
		t.Fatal("ShowFlatTopDivider rules failed")
	}

	// 6. Steady-state zero allocations check for PlanRowPoses and CaptureRowSlots.
	poseBuf := make([]reordercore.RowPose, len(items))
	allocsPose := testing.AllocsPerRun(200, func() {
		fr := reordercore.PlanRowPoses(&drag, poseBuf, &items, true, 0, 2, slots, 8, false, now)
		poseBuf = fr.Poses
	})
	if allocsPose != 0 {
		t.Fatalf("steady-state PlanRowPoses allocated %.1f times/op, want 0", allocsPose)
	}

	slotBuf := append([]reordercore.RowSlot(nil), slots...)
	listRect := reordercore.Rect{X: 0, Y: 0, W: 200, H: 200}
	rowRects := []reordercore.Rect{
		{X: 0, Y: 6, W: 200, H: 40},
		{X: 0, Y: 54, W: 200, H: 40},
		{X: 0, Y: 102, W: 200, H: 40},
	}
	itemIDFn := func(i int) string { return items[i].ID }
	rowBoundsFn := func(i int) reordercore.Rect { return rowRects[i] }
	allocsSlots := testing.AllocsPerRun(200, func() {
		slotBuf = reordercore.CaptureRowSlots(slotBuf, true, listRect, len(items), itemIDFn, rowBoundsFn, 6, 8)
	})
	if allocsSlots != 0 {
		t.Fatalf("steady-state CaptureRowSlots allocated %.1f times/op, want 0", allocsSlots)
	}
}
