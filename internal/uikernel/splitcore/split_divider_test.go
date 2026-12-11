package splitcore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
)

func TestDividerMetrics(t *testing.T) {
	minPane, gutter := splitcore.DividerMetrics(40, 6, 2, 2)
	if minPane != 40 || gutter != 14 {
		t.Fatalf("DividerMetrics(40,6,2,2) = (%v,%v), want (40,14)", minPane, gutter)
	}

	// Gutter is capped at 2*minPane+1.
	minPane, gutter = splitcore.DividerMetrics(4, 20, 5, 5)
	if minPane != 4 || gutter != 9 {
		t.Fatalf("capped gutter = (%v,%v), want (4,9)", minPane, gutter)
	}

	// Non-finite and negative inputs sanitize safely.
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	minPane, gutter = splitcore.DividerMetrics(nan, inf, -3, nan)
	if minPane != 0 || gutter != 0 {
		t.Fatalf("non-finite metrics = (%v,%v), want (0,0)", minPane, gutter)
	}

	// MaxFloat32 inputs do not overflow to +Inf.
	minPane, gutter = splitcore.DividerMetrics(math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, math.MaxFloat32)
	if math.IsInf(float64(minPane), 0) || math.IsInf(float64(gutter), 0) {
		t.Fatalf("MaxFloat32 overflowed: (%v,%v)", minPane, gutter)
	}
}

func TestComputeSplitLayout(t *testing.T) {
	// Normal draggable two-pane split conserves total width.
	plan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:        1000,
		MinPane:      40,
		Gutter:       14,
		Mode:         splitcore.SplitBoth,
		SideWidth:    760,
		HasSideWidth: true,
	})
	if !plan.ShowRail || !plan.FixedPanes || plan.HideMain || plan.HideSide {
		t.Fatalf("unexpected flags: %+v", plan)
	}
	if plan.SideWidth != 753.5 || plan.MainWidth != 232.5 {
		t.Fatalf("widths = main:%v side:%v, want 232.5 / 753.5", plan.MainWidth, plan.SideWidth)
	}
	if sum := plan.MainWidth + plan.Gutter + plan.SideWidth; math.Abs(float64(sum-plan.Width)) > 1e-4 {
		t.Fatalf("width not conserved: sum=%v width=%v", sum, plan.Width)
	}

	// Below minimum drag room: hides rail and splits evenly.
	tight := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:        80,
		MinPane:      40,
		Gutter:       14,
		Mode:         splitcore.SplitBoth,
		SideWidth:    200,
		HasSideWidth: true,
	})
	if tight.ShowRail || tight.MainWidth != 40 || tight.SideWidth != 40 {
		t.Fatalf("compressed split = %+v", tight)
	}

	// Single-pane modes hide opposite pane and disable rail.
	mainOnly := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: splitcore.SplitMain,
	})
	if mainOnly.ShowRail || mainOnly.FixedPanes || mainOnly.HideMain || !mainOnly.HideSide {
		t.Fatalf("SplitMain flags = %+v", mainOnly)
	}
	sideOnly := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: splitcore.SplitSide,
	})
	if sideOnly.ShowRail || sideOnly.FixedPanes || !sideOnly.HideMain || sideOnly.HideSide {
		t.Fatalf("SplitSide flags = %+v", sideOnly)
	}

	// Unknown mode value (e.g., 255) preserves raw non-SplitBoth behavior: both panes visible and flexible, no rail.
	unknownMode := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width: 800, MinPane: 40, Gutter: 14, Mode: splitcore.SplitMode(255),
	})
	if unknownMode.ShowRail || unknownMode.FixedPanes || unknownMode.HideMain || unknownMode.HideSide {
		t.Fatalf("SplitMode(255) flags = %+v", unknownMode)
	}

	// Precision-lost proposed width falls back to valid viewport width.
	fallback := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:         math.MaxFloat32,
		ViewportWidth: 900,
		MinPane:       40,
		Gutter:        14,
		Mode:          splitcore.SplitBoth,
		SideWidth:     float32(math.Inf(1)),
		HasSideWidth:  true,
	})
	if fallback.Width != 900 || !fallback.ShowRail {
		t.Fatalf("fallback width = %+v, want 900 draggable", fallback)
	}
	// +Inf saved width clamps to maxShown = 900 - 1 - 40 = 859, minus inset 6.5 = 852.5.
	if fallback.SideWidth != 852.5 {
		t.Fatalf("+Inf side width = %v, want 852.5", fallback.SideWidth)
	}

	// Invalid proposed width AND invalid viewport fallback resolve cleanly to 0.
	zero := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:         float32(math.Inf(1)),
		ViewportWidth: float32(math.Inf(1)),
		MinPane:       40,
		Gutter:        999,
		Mode:          splitcore.SplitBoth,
	})
	if zero.Width != 0 || zero.ShowRail || zero.Gutter != 81 {
		t.Fatalf("bad fallback split = %+v", zero)
	}

	// NaN proposed width resolves to 0.
	nanPlan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:         float32(math.NaN()),
		ViewportWidth: 600,
		MinPane:       40,
		Gutter:        14,
		Mode:          splitcore.SplitBoth,
	})
	if nanPlan.Width != 0 || nanPlan.ShowRail {
		t.Fatalf("NaN proposed width = %+v", nanPlan)
	}

	// Extreme minPane caps huge gutter without overflowing.
	hugeMin := splitcore.ComputeSplitLayout(splitcore.SplitInput{
		Width:   500,
		MinPane: math.MaxFloat32,
		Gutter:  math.MaxFloat32,
		Mode:    splitcore.SplitBoth,
	})
	if hugeMin.ShowRail || math.IsInf(float64(hugeMin.Gutter), 0) {
		t.Fatalf("huge minPane plan = %+v", hugeMin)
	}
}

func TestComputeDividerGeometry(t *testing.T) {
	ltr := splitcore.ComputeDividerGeometry(200, true, 240, 40, 600, 6, false)
	rtl := splitcore.ComputeDividerGeometry(200, true, 240, 40, 600, 6, true)

	if ltr.Shown != 200 || ltr.MaxShown != 559 || ltr.Sign != 1 || ltr.LineX != 200 || ltr.HandleLeft != 197.5 {
		t.Fatalf("unexpected LTR geom: %+v", ltr)
	}
	if rtl.Shown != 200 || rtl.MaxShown != 559 || rtl.Sign != -1 || rtl.LineX != 399 || rtl.HandleLeft != 396.5 {
		t.Fatalf("unexpected RTL geom: %+v", rtl)
	}
	if ltr.LineX+rtl.LineX+1 != 600 {
		t.Fatalf("RTL symmetry violated: LTR=%v RTL=%v", ltr.LineX, rtl.LineX)
	}

	// Non-finite reset falls back to minPane; missing saved width falls back to minPane.
	fallback := splitcore.ComputeDividerGeometry(0, false, float32(math.NaN()), 40, 600, 6, false)
	if fallback.Shown != 40 || fallback.Reset != 40 {
		t.Fatalf("fallback geom = %+v", fallback)
	}
}

func TestDividerStateLifecycleKeyboardAndPointer(t *testing.T) {
	var st splitcore.DividerState
	geom := splitcore.ComputeDividerGeometry(200, true, 240, 40, 600, 6, true)

	// Disabled getter/setter.
	st.SetDisabled(true)
	if !st.Disabled() {
		t.Fatal("expected Disabled() == true")
	}
	st.SetDisabled(false)
	if st.Disabled() {
		t.Fatal("expected Disabled() == false")
	}

	// Initial Sync activates target without bumping generation.
	if val, ok := st.Sync(true, true, false); ok || val != 0 || st.Generation() != 0 {
		t.Fatalf("initial sync: val=%v ok=%v gen=%d", val, ok, st.Generation())
	}

	// Start pointer drag, move into overshoot, move back inside overshoot, then commit.
	cur := float32(200)
	r1 := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -500, Current: cur, Geometry: geom, MinPane: 40,
	})
	if !r1.Focus || !r1.WriteWidth || r1.NextWidth != 559 || !st.Dragging() {
		t.Fatalf("clamp drag result = %+v dragging=%v", r1, st.Dragging())
	}
	cur = r1.NextWidth
	geom = splitcore.ComputeDividerGeometry(cur, true, 240, 40, 600, 6, true)

	// Moving back 50 DIP while still inside overshoot (+141) keeps clamped at 559.
	r2 := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: 50, Current: cur, Geometry: geom, MinPane: 40,
	})
	if r2.WriteWidth {
		t.Fatalf("expected overshoot hold at maxShown, got %+v", r2)
	}

	// Release commits 559.
	r3 := st.StepPointer(splitcore.DividerPointerInput{
		Ended: true, Current: cur, Geometry: geom, MinPane: 40,
	})
	if !r3.Commit || r3.CommitWidth != 559 || st.Dragging() {
		t.Fatalf("end commit result = %+v", r3)
	}

	// Drag down past minPane then return to dragStart -> no commit on End.
	geom = splitcore.ComputeDividerGeometry(cur, true, 240, 40, 600, 6, true)
	rMin := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: 1000, Current: cur, Geometry: geom, MinPane: 40,
	})
	if !rMin.WriteWidth || rMin.NextWidth != 40 {
		t.Fatalf("min clamp drag = %+v", rMin)
	}
	cur = 559 // Simulate returning to dragStart before release.
	rNoCommit := st.StepPointer(splitcore.DividerPointerInput{
		Ended: true, Current: cur, Geometry: geom, MinPane: 40,
	})
	if rNoCommit.Commit {
		t.Fatalf("returning to dragStart should not commit: %+v", rNoCommit)
	}

	// Escape while idle is a no-op.
	if val, ok := st.CancelByEscape(); ok || val != 0 {
		t.Fatalf("idle escape = (%v,%v), want (0,false)", val, ok)
	}

	// Drag then Escape rolls back and suppresses held events until pointer releases.
	cur = 200
	geom = splitcore.ComputeDividerGeometry(cur, true, 240, 40, 600, 6, true)
	rDrag := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -30, Current: cur, Geometry: geom, MinPane: 40,
	})
	cur = rDrag.NextWidth // 230
	if val, ok := st.CancelByEscape(); !ok || val != 200 {
		t.Fatalf("escape rollback = (%v,%v), want (200,true)", val, ok)
	}
	cur = 200
	// Held events after Escape are ignored.
	rIgnored := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -40, Current: cur, Geometry: geom, MinPane: 40,
	})
	if rIgnored.Focus || rIgnored.WriteWidth || rIgnored.Commit {
		t.Fatalf("post-escape held should be ignored: %+v", rIgnored)
	}
	// Release clears dragCanceled.
	_ = st.StepPointer(splitcore.DividerPointerInput{
		Ended: true, Current: cur, Geometry: geom, MinPane: 40,
	})

	// Cancel event rolls back active drag.
	rDrag = st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -25, Current: cur, Geometry: geom, MinPane: 40,
	})
	cur = rDrag.NextWidth
	rCancel := st.StepPointer(splitcore.DividerPointerInput{
		Canceled: true, Current: cur, Geometry: geom, MinPane: 40,
	})
	if !rCancel.WriteWidth || rCancel.NextWidth != 200 {
		t.Fatalf("canceled rollback = %+v", rCancel)
	}
	// Cancel when idle is no-op.
	if rIdleCancel := st.StepPointer(splitcore.DividerPointerInput{Canceled: true, Current: 200, Geometry: geom, MinPane: 40}); rIdleCancel.WriteWidth {
		t.Fatalf("idle cancel unexpectedly wrote: %+v", rIdleCancel)
	}

	// Unexpected default (no held/ended/canceled) rolls back active drag.
	_ = st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -20, Current: 200, Geometry: geom, MinPane: 40,
	})
	rDefault := st.StepPointer(splitcore.DividerPointerInput{
		Current: 220, Geometry: geom, MinPane: 40,
	})
	if !rDefault.WriteWidth || rDefault.NextWidth != 200 {
		t.Fatalf("default rollback = %+v", rDefault)
	}
	// Default when idle is no-op.
	if rIdleDef := st.StepPointer(splitcore.DividerPointerInput{Current: 200, Geometry: geom, MinPane: 40}); rIdleDef.WriteWidth {
		t.Fatalf("idle default unexpectedly wrote: %+v", rIdleDef)
	}

	// DoubleClickReset while dragging back to dragStart==reset writes without commit.
	_ = st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -20, Current: 240, Geometry: geom, MinPane: 40,
	})
	w, shouldWrite, shouldCommit := st.DoubleClickReset(260, 40, 240)
	if w != 240 || !shouldWrite || shouldCommit {
		t.Fatalf("double-click rollback to start==reset: (%v,%v,%v), want (240,true,false)", w, shouldWrite, shouldCommit)
	}
	// DoubleClickReset with non-finite reset falls back to minPane.
	w, shouldWrite, shouldCommit = st.DoubleClickReset(240, 40, float32(math.NaN()))
	if w != 40 || !shouldWrite || !shouldCommit {
		t.Fatalf("double-click non-finite reset: (%v,%v,%v), want (40,true,true)", w, shouldWrite, shouldCommit)
	}

	// Sync retirement on binding swap rolls back and bumps generation.
	_ = st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -30, Current: 200, Geometry: geom, MinPane: 40,
	})
	if val, ok := st.Sync(true, true, true); !ok || val != 200 || st.Generation() != 1 {
		t.Fatalf("binding swap sync = (%v,%v) gen=%d, want (200,true) gen=1", val, ok, st.Generation())
	}

	// CancelDrag (unmount) while dragging restores dragStart.
	_ = st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: -15, Current: 250, Geometry: geom, MinPane: 40,
	})
	if val, ok := st.CancelDrag(); !ok || val != 250 {
		t.Fatalf("CancelDrag = (%v,%v), want (250,true)", val, ok)
	}
	if _, ok := st.CancelDrag(); ok {
		t.Fatal("second CancelDrag should be no-op")
	}

	// Keyboard steps (Left, Right, Home, End, Enter, unknown, non-finite sign/reset).
	geom = splitcore.ComputeDividerGeometry(200, true, 240, 40, 600, 6, true)
	for _, tc := range []struct {
		action  splitcore.DividerKeyAction
		want    float32
		changed bool
	}{
		{splitcore.DividerKeyLeft, 210, true},
		{splitcore.DividerKeyRight, 190, true},
		{splitcore.DividerKeyHome, 40, true},
		{splitcore.DividerKeyEnd, 559, true},
		{splitcore.DividerKeyEnter, 240, true},
		{splitcore.DividerKeyAction(99), 200, false},
	} {
		got, changed := st.StepKey(tc.action, 200, 40, 10, geom)
		if got != tc.want || changed != tc.changed {
			t.Fatalf("StepKey(%v) = (%v,%v), want (%v,%v)", tc.action, got, changed, tc.want, tc.changed)
		}
	}
	// Non-finite sign and reset inside StepKey sanitize safely.
	badGeom := splitcore.DividerGeometry{
		Shown: 200, MaxShown: 559, Sign: float32(math.NaN()), Reset: float32(math.Inf(1)),
	}
	if got, ok := st.StepKey(splitcore.DividerKeyRight, 200, 40, 10, badGeom); !ok || got != 210 {
		t.Fatalf("StepKey non-finite sign = (%v,%v), want (210,true)", got, ok)
	}
	if got, ok := st.StepKey(splitcore.DividerKeyEnter, 200, 40, 10, badGeom); !ok || got != 40 {
		t.Fatalf("StepKey non-finite reset = (%v,%v), want (40,true)", got, ok)
	}

	// StepPointer with non-finite sign does not produce NaN.
	resBadSign := st.StepPointer(splitcore.DividerPointerInput{
		Held: true, DX: 10, Current: 200, Geometry: badGeom, MinPane: 40,
	})
	if !resBadSign.WriteWidth || resBadSign.NextWidth != 210 {
		t.Fatalf("StepPointer non-finite sign = %+v", resBadSign)
	}
}
