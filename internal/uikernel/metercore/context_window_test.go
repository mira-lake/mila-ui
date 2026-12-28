package metercore

import (
	"math"
	"testing"
	"time"
)

func TestContextRatioBudgetAndStateCore(t *testing.T) {
	if r, ok := ContextRatio(Amount{Known: true, Amount: 120}, Amount{Known: true, Amount: 100}); !ok || r != 1.2 {
		t.Fatalf("ContextRatio overage = (%v, %v)", r, ok)
	}
	if _, ok := ContextRatio(Amount{Known: true, Amount: math.MaxFloat64}, Amount{Known: true, Amount: 1e-10}); ok {
		t.Fatal("overflow ContextRatio accepted")
	}
	if _, ok := ContextPercentRatio(Amount{Known: true, Amount: math.MaxFloat64 / 10}, Amount{Known: true, Amount: 1}); ok {
		t.Fatal("percent overflow accepted")
	}

	// Budget reconciliation with floating point roundoff (.1 + .2 = .3).
	res := Amount{Known: true, Amount: 0.2}
	rv, comp := BudgetStatus(
		Amount{Known: true, Amount: 0.1},
		Amount{Known: true, Amount: 0.3},
		Amount{Known: true, Amount: 0},
		&res,
	)
	if !rv || !comp {
		t.Fatalf("expected valid roundoff budget, got (%v, %v)", rv, comp)
	}
	badRes := Amount{Known: true, Amount: 50}
	if rv, comp := BudgetStatus(
		Amount{Known: true, Amount: 60},
		Amount{Known: true, Amount: 100},
		Amount{Known: true, Amount: 0},
		&badRes,
	); rv || comp {
		t.Fatalf("overflowing reserve accepted: (%v, %v)", rv, comp)
	}

	ref1 := ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1"}
	ref2 := ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "2"}
	otherWin := ContextRef{Program: "p", Session: "s", Window: "w2", Snapshot: "2"}
	cats := []struct {
		id       string
		readable bool
	}{
		{"files", true},
		{"dup", true},
		{"dup", true},
		{"locked", false},
	}
	catAt := func(i int) (string, bool) { return cats[i].id, cats[i].readable }

	st := ContextStateCore{Ref: ref1}
	if st.CanRead(ContextRead{Ref: ref1}, true, len(cats), catAt) {
		t.Fatal("closed state allowed read")
	}
	st.Open = true
	if !st.CanRead(ContextRead{Ref: ref1}, true, len(cats), catAt) {
		t.Fatal("open readable state rejected full read")
	}
	if st.CanRead(ContextRead{Ref: ref1, Category: "files"}, true, len(cats), catAt) {
		t.Fatal("collapsed state allowed category read")
	}
	st.Expanded = true
	if !st.CanRead(ContextRead{Ref: ref1, Category: "files"}, true, len(cats), catAt) {
		t.Fatal("expanded unique readable category rejected")
	}
	if st.CanRead(ContextRead{Ref: ref1, Category: "dup"}, true, len(cats), catAt) {
		t.Fatal("duplicate category ID allowed read")
	}
	if st.CanRead(ContextRead{Ref: ref1, Category: "locked"}, true, len(cats), catAt) {
		t.Fatal("unreadable category allowed read")
	}
	if st.CanRead(ContextRead{Ref: ref1, Category: "files"}, true, len(cats), nil) {
		t.Fatal("nil categoryAt allowed category read")
	}
	if st.Update(ref2, ref2) {
		t.Fatal("mismatched expected ref succeeded")
	}
	if st.Update(ref1, otherWin) {
		t.Fatal("cross-window update succeeded")
	}
	if !st.Update(ref1, ref2) || st.RefGen != 1 {
		t.Fatalf("valid update failed: refGen=%d", st.RefGen)
	}
	st.Dismiss()
	if st.Open || !st.Expanded {
		t.Fatal("Dismiss must close popover while preserving Expanded")
	}
}

func TestCompactionStatusAndContextPlanners(t *testing.T) {
	if NormalizeCompactionPhase(CompactionIdle, true) != CompactionRunning {
		t.Fatal("idle+compacting did not promote to running")
	}
	if NormalizeCompactionPhase(CompactionDone, true) != CompactionDone {
		t.Fatal("done phase should not be overwritten by compacting flag")
	}

	now := time.Unix(1000, 0)
	var cs CompactionStatus
	if !cs.Observe(now, CompactionFact{ID: "op1", Phase: CompactionRunning}) {
		t.Fatal("expected phase change on running")
	}
	if cs.Observe(now.Add(time.Second), CompactionFact{ID: "op1", Phase: CompactionRunning}) {
		t.Fatal("duplicate running fact reported changed")
	}
	doneAt := now.Add(2 * time.Second)
	if !cs.Observe(doneAt, CompactionFact{
		ID: "op1", Phase: CompactionDone,
		Released: Amount{Known: true, Amount: 5000}, Detail: "ok",
	}) {
		t.Fatal("expected change on done")
	}
	if rem := cs.DoneGlyphRemaining(doneAt.Add(300*time.Millisecond), 850*time.Millisecond); rem != 550*time.Millisecond {
		t.Fatalf("DoneGlyphRemaining = %v, want 550ms", rem)
	}
	if rem := cs.DoneGlyphRemaining(doneAt.Add(time.Second), 850*time.Millisecond); rem != 0 {
		t.Fatalf("expired DoneGlyphRemaining = %v, want 0", rem)
	}
	cs.Observe(doneAt.Add(2*time.Second), CompactionFact{Phase: CompactionIdle})
	if cs.LastReceipt.Phase != CompactionDone {
		t.Fatal("idle transition cleared retained receipt")
	}

	labels := ContextUsageLabels{Used: "Used", Free: "Free", Reserve: "Buffer"}
	buf := Amount{Known: true, Amount: 20}
	var scratch ContextUsageScratch

	// Exact comparable aligned snapshot with complete budget.
	snap := ContextSnapshotInput{
		Used:                 Amount{Known: true, Amount: 50},
		Window:               Amount{Known: true, Amount: 100},
		Remaining:            Amount{Known: true, Amount: 30},
		CategoriesComparable: true,
		Categories: []ContextCategoryInput{
			{ID: "sys", Name: "System", Value: Amount{Known: true, Amount: 20}},
			{ID: "msg", Name: "Messages", Value: Amount{Known: true, Amount: 30}},
		},
	}
	plan := PlanContextUsage(&scratch, snap, &buf, labels)
	if len(plan.Items) != 4 || len(plan.Rows) != 4 || plan.Notices != (ContextUsageNotices{}) || !plan.Known {
		t.Fatalf("exact aligned plan = %+v", plan)
	}

	// Estimated mode with observed overage.
	estSnap := snap
	estSnap.CategoriesEstimated = true
	estSnap.Used.Amount = 120
	estPlan := PlanContextUsage(&scratch, estSnap, &buf, labels)
	if estPlan.Notices.Overflow != NoticeObservedOver || len(estPlan.Items) != 2 || !estPlan.Known {
		t.Fatalf("estimated plan = %+v", estPlan)
	}

	// Estimated mode unavailable when categories exceed window.
	estBad := estSnap
	estBad.Categories = []ContextCategoryInput{{ID: "big", Name: "Big", Value: Amount{Known: true, Amount: 150}}}
	estBadPlan := PlanContextUsage(&scratch, estBad, nil, labels)
	if estBadPlan.Notices.Detail != NoticeReadableUnavailable || len(estBadPlan.Items) != 0 {
		t.Fatalf("estimated unavailable plan = %+v", estBadPlan)
	}

	// Exact overage and mismatch branches.
	overSnap := snap
	overSnap.Used.Amount = 110
	overPlan := PlanContextUsage(&scratch, overSnap, nil, labels)
	if overPlan.Notices.Overflow != NoticeOver || len(overPlan.Items) != 1 {
		t.Fatalf("overage plan = %+v", overPlan)
	}

	mismatchSnap := snap
	mismatchSnap.Used.Amount = 70
	mismatchSnap.Remaining.Known = false
	mismatchPlan := PlanContextUsage(&scratch, mismatchSnap, nil, labels)
	if mismatchPlan.Notices.Detail != NoticeMismatch || !mismatchPlan.Notices.BudgetUnknown {
		t.Fatalf("mismatch plan = %+v", mismatchPlan)
	}

	// Capacity popover planner and track planner.
	var capScratch CapacityScratch
	capLabels := CapacityLabels{Used: "Used", Available: "Available", Reserve: "Reserve"}
	capPlan := PlanContextCapacity(&capScratch, snap, &buf, 0.5, true, capLabels)
	if !capPlan.HasDetails || len(capPlan.Items) != 4 || capPlan.BufRow.TrackIndex != 3 || capPlan.RemRow.TrackIndex != 2 {
		t.Fatalf("capacity plan = %+v", capPlan)
	}
	overCap := PlanContextCapacity(&capScratch, overSnap, nil, 1.1, true, capLabels)
	if len(overCap.Items) != 1 || overCap.Items[0].Value != 100 {
		t.Fatalf("overage capacity plan = %+v", overCap)
	}

	if tp := PlanContextCapacityTrack(snap.Used, snap.Window, true); tp.Mode != CapacityTrackCategories || tp.Notice != 0 {
		t.Fatalf("track plan categories = %+v", tp)
	}
	if tp := PlanContextCapacityTrack(snap.Used, snap.Window, false); tp.Mode != CapacityTrackUsed || tp.Notice != 0 {
		t.Fatalf("track plan used = %+v", tp)
	}
	if tp := PlanContextCapacityTrack(overSnap.Used, overSnap.Window, true); tp.Mode != CapacityTrackOver || tp.Notice != NoticeOver {
		t.Fatalf("track plan over = %+v", tp)
	}
	if tp := PlanContextCapacityTrack(Amount{}, Amount{}, false); tp.Mode != CapacityTrackUnknown || tp.Notice != NoticeContextUnknown {
		t.Fatalf("track plan unknown = %+v", tp)
	}
}

func TestWindowGridInterpolationAndRing(t *testing.T) {
	now := time.Unix(0, 500_000_000)
	if p := CyclePhase(now, time.Second); math.Abs(p-0.5) > 1e-6 {
		t.Fatalf("CyclePhase = %v, want 0.5", p)
	}
	if p := CyclePhase(now, 0); p != 0 {
		t.Fatalf("CyclePhase(0) = %v, want 0", p)
	}

	buf := Amount{Known: true, Amount: 20}
	m1 := ExtractWindowMetrics(
		Amount{Known: true, Amount: 40},
		Amount{Known: true, Amount: 100},
		Amount{Known: true, Amount: 40},
		&buf,
	)
	m2 := ExtractWindowMetrics(
		Amount{Known: true, Amount: 60},
		Amount{Known: true, Amount: 100},
		Amount{Known: true, Amount: 20},
		&buf,
	)
	if !SameKnownMetrics(m1, m2) {
		t.Fatal("SameKnownMetrics returned false")
	}
	mid := LerpWindowMetrics(m1, m2, 0.5)
	if mid[0].Amount != 50 || mid[2].Amount != 30 {
		t.Fatalf("LerpWindowMetrics = %+v", mid)
	}
	if got := DisplayedWindowAmount(Amount{Known: true, Amount: 60, Text: "sixty"}, mid[0], 0.5); got != "50" {
		t.Fatalf("DisplayedWindowAmount mid = %q, want 50", got)
	}
	iu, iw, clearPct := InterpolatedSnapshotReading(
		Amount{Known: true, Amount: 60, Text: "60"},
		Amount{Known: true, Amount: 100, Text: "100"},
		mid,
	)
	if iu.Amount != 50 || iu.Text != "" || iw.Text != "100" || !clearPct {
		t.Fatalf("InterpolatedSnapshotReading = (%+v, %+v, %v)", iu, iw, clearPct)
	}

	// 20x10 window cell projection.
	items := []TrackItem{
		{Key: ItemKey{ID: "a", Kind: ItemCategory}, Value: 50},
		{Key: ItemKey{Kind: ItemFree}, Value: 30},
		{Key: ItemKey{Kind: ItemReserve}, Value: 20},
	}
	var slots [WindowCells]WindowCellSlot
	ProjectWindowCells(Amount{Known: true, Amount: 100}, items, &slots)
	if slots[0].Key.ID != "a" || slots[99].Key.ID != "a" || slots[100].Key.Kind != ItemFree || slots[160].Key.Kind != ItemReserve {
		t.Fatalf("unexpected cell partition: 0=%+v 99=%+v 100=%+v 160=%+v", slots[0], slots[99], slots[100], slots[160])
	}

	// Grid geometry, hit testing, and threshold markers.
	bounds := Rect{X: 10, Y: 20, W: 320, H: 160}
	geom := ComputeWindowGridGeometry(bounds, 2)
	if geom.Side <= 0 {
		t.Fatalf("invalid grid geometry: %+v", geom)
	}
	cell0 := geom.CellRect(0)
	if idx := geom.CellAt(cell0.X+cell0.W/2, cell0.Y+cell0.H/2); idx != 0 {
		t.Fatalf("CellAt(cell0 center) = %d, want 0", idx)
	}
	if idx := geom.CellAt(0, 0); idx != -1 {
		t.Fatalf("CellAt(outside) = %d, want -1", idx)
	}
	if m := geom.ThresholdMarker(bounds, 0.8); m.Kind != ThresholdMarkerRowDivider {
		t.Fatalf("0.8 threshold marker = %+v, want row divider", m)
	}
	if m := geom.ThresholdMarker(bounds, 0.73); m.Kind != ThresholdMarkerCellTick {
		t.Fatalf("0.73 threshold marker = %+v, want cell tick", m)
	}
	if m := geom.ThresholdMarker(bounds, 0); m.Kind != 0 {
		t.Fatalf("0 threshold marker = %+v, want none", m)
	}

	if p := CompactionPulse(0.3125); p < 0.69 || p > 0.71 {
		t.Fatalf("CompactionPulse peak = %v, want ~0.7", p)
	}
	if p := CompactionCellPulse(0.5, 50); !IsFinite32(p) {
		t.Fatalf("CompactionCellPulse non-finite: %v", p)
	}
	if p := WindowCellProgress(100, 0.5); p <= 0 || p >= 1 {
		t.Fatalf("WindowCellProgress(100, 0.5) = %v", p)
	}

	// Context ring state & geometry.
	var ring RingState
	step1 := ring.Step(now, 0.8, true, false, false)
	if !step1.JumpRatio || step1.ClampedRatio != 0.8 {
		t.Fatalf("ring init step = %+v", step1)
	}
	step2 := ring.Step(now.Add(time.Second), 0.5, true, false, false)
	if !step2.TriggerSettle || ring.SettleAt != now.Add(time.Second) {
		t.Fatalf("ring retraction step = %+v", step2)
	}
	step3 := ring.Step(now.Add(2*time.Second), 0.5, false, false, true)
	if !step3.JumpRatio || !ring.SettleAt.IsZero() {
		t.Fatalf("ring reduced unknown step = %+v", step3)
	}

	cx, cy, rad := RingGeometry(Rect{X: 0, Y: 0, W: 16, H: 16})
	if cx != 8 || cy != 8 || rad != 7 {
		t.Fatalf("RingGeometry = (%v, %v, %v)", cx, cy, rad)
	}
	pulse, head := RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, true)
	if pulse != 0.55 || head != -math.Pi/2 {
		t.Fatalf("reduced RingCompactionAngles = (%v, %v)", pulse, head)
	}
	pulse, head = RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, false)
	if pulse < 0 || pulse > 1 || !IsFinite(head) {
		t.Fatalf("live RingCompactionAngles = (%v, %v)", pulse, head)
	}
	var verts [RingSweepPieces + 1][2]float32
	RingSweepVertices(cx, cy, rad, head, RingSweepArcRadians, &verts)
	if !IsFinite32(verts[0][0]) || !IsFinite32(verts[RingSweepPieces][1]) {
		t.Fatal("non-finite ring sweep vertices")
	}
	if hr, alpha, sw, active := RingSettleRipple(0.5, 1.35, 7); !active || hr <= 7 || alpha <= 0 || sw <= 0 {
		t.Fatalf("RingSettleRipple active = (%v, %v, %v, %v)", hr, alpha, sw, active)
	}
	if _, _, _, active := RingSettleRipple(2.0, 1.35, 7); active {
		t.Fatal("expired RingSettleRipple reported active")
	}
}

func TestCyclePhaseExtremeYearsNoOverflow(t *testing.T) {
	if got := CyclePhase(time.Unix(10, 0), 0); got != 0 {
		t.Fatalf("zero period = %v, want 0", got)
	}
	period := 4 * time.Second
	// Timestamps outside time.UnixNano's [1677, 2262] int64 range must remain exact.
	farFuture := time.Date(2500, time.January, 1, 0, 0, 1, 0, time.UTC)
	if got := CyclePhase(farFuture, period); math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("year 2500 CyclePhase = %v, want 0.25", got)
	}
	farPast := time.Date(1500, time.January, 1, 0, 0, 3, 0, time.UTC)
	if got := CyclePhase(farPast, period); math.Abs(got-0.75) > 1e-9 {
		t.Fatalf("year 1500 CyclePhase = %v, want 0.75", got)
	}
	// Very long period (> 2^53 ns) stays strictly in [0, 1).
	longPeriod := time.Duration(1<<62 - 1)
	if got := CyclePhase(farFuture, longPeriod); !IsFinite(got) || got < 0 || got >= 1 {
		t.Fatalf("long-period CyclePhase = %v, want [0, 1)", got)
	}
}

func TestThresholdMarkerRightBoundaryRowDivider(t *testing.T) {
	bounds := Rect{X: 0, Y: 0, W: 240, H: 120}
	g := ComputeWindowGridGeometry(bounds, 1)
	// 0.699999998 * 200 = 139.9999996 -> strictly within 1e-6 of row 7 boundary (140).
	m := g.ThresholdMarker(bounds, 0.699999998)
	if m.Kind != ThresholdMarkerRowDivider {
		t.Fatalf("ThresholdMarker(0.699999998) Kind = %v, want ThresholdMarkerRowDivider", m.Kind)
	}
	exact := g.ThresholdMarker(bounds, 0.7)
	if exact.Kind != ThresholdMarkerRowDivider || math.Abs(float64(m.Y-exact.Y)) > 1e-4 {
		t.Fatalf("right-edge rollover Y=%v mismatch exact 0.7 Y=%v", m.Y, exact.Y)
	}
}

func TestWindowMetricsExactTarget(t *testing.T) {
	target := Amount{Known: true, Amount: .1, Text: "one tenth"}
	b := ExtractWindowMetrics(target, target, target, &target)
	for _, start := range []float64{10, 1e18} {
		v := Amount{Known: true, Amount: start}
		a := ExtractWindowMetrics(v, v, v, &v)
		for _, p := range []float32{1, float32(math.NaN()), float32(math.Inf(1))} {
			got := LerpWindowMetrics(a, b, p)
			used, window, clearPercent := InterpolatedSnapshotReading(target, target, got)
			if got != b || used != target || window != target || clearPercent {
				t.Errorf("start=%g p=%g: metrics=%v readings=%v %v clear=%v", start, p, got, used, window, clearPercent)
			}
		}
	}
}

func TestGridBoundaryOwnership(t *testing.T) {
	var out [WindowCells]WindowCellSlot
	for _, tc := range []struct {
		total, cut float64
		index      int
	}{{128000, 64320, 100}, {400, 29, 14}} {
		for _, offset := range []float64{-1, 0, 1} {
			for _, reserve := range []bool{false, true} {
				items := []TrackItem{{Key: ItemKey{Kind: ItemFree}}}
				want := ItemFree
				if reserve {
					items = append(items, TrackItem{Key: ItemKey{Kind: ItemReserve}, Value: tc.total - tc.cut - offset})
					if offset <= 0 {
						want = ItemReserve
					}
				} else {
					items = append(items, TrackItem{Key: ItemKey{Kind: ItemUsed}, Value: tc.cut + offset})
					if offset > 0 {
						want = ItemUsed
					}
				}
				ProjectWindowCells(Amount{Known: true, Amount: tc.total}, items, &out)
				if got := out[tc.index].Key.Kind; got != want {
					t.Errorf("cell %d offset=%v reserve=%v: got %v want %v", tc.index, offset, reserve, got, want)
				}
			}
		}
	}
	tiny := Amount{Known: true, Amount: math.SmallestNonzeroFloat64}
	ProjectWindowCells(tiny, []TrackItem{{Key: ItemKey{Kind: ItemUsed}, Value: tiny.Amount}, {Key: ItemKey{Kind: ItemFree}}}, &out)
	if out[WindowCells-1].Key.Kind != ItemUsed {
		t.Error("full window left a free cell")
	}
	bounds := Rect{W: 240, H: 120}
	grid := ComputeWindowGridGeometry(bounds, 1)
	if m := grid.ThresholdMarker(bounds, .29); m.Kind != ThresholdMarkerCellTick || m.Tick.X != grid.CellRect(58).X {
		t.Errorf("tick=%+v want start of cell 58", m)
	}
}

func TestRingCancelsStaleRipple(t *testing.T) {
	now := time.Unix(1, 0)
	for _, compacting := range []bool{false, true} {
		var s RingState
		s.Step(now, .8, true, false, false)
		s.Step(now, .6, true, false, false)
		if s.SettleAt.IsZero() {
			t.Fatal("missing retraction")
		}
		s.Step(now.Add(50*time.Millisecond), .6, compacting, compacting, false)
		if !s.SettleAt.IsZero() {
			t.Errorf("old ripple survived transition: %+v", s)
		}
		if compacting && !s.Step(now.Add(time.Second), .59, true, false, false).TriggerSettle {
			t.Error("missing fresh retraction")
		}
	}
}

func TestInvalidCapacityWindowStable(t *testing.T) {
	invalid := Amount{Known: true, Amount: math.NaN()}
	a := PlanContextCapacityTrack(Amount{}, invalid, true)
	if a != PlanContextCapacityTrack(Amount{}, invalid, true) || a.Total != 0 || a.Mode != CapacityTrackUnknown {
		t.Errorf("unstable plan: %+v", a)
	}
}

func TestContextScratchDropsOldLabels(t *testing.T) {
	v := fallbackSnapshot(4, true)
	v.Used.Amount = 4 * 12345
	v.Window.Amount = v.Used.Amount
	var u ContextUsageScratch
	var c CapacityScratch
	PlanContextUsage(&u, v, nil, ContextUsageLabels{})
	PlanContextCapacity(&c, v, nil, 1, true, CapacityLabels{})
	oldRows, oldCats, oldItems, oldCapacity := u.Rows, c.CatRows, u.Items, c.Items
	v.CategoriesComparable = false
	PlanContextUsage(&u, v, nil, ContextUsageLabels{})
	PlanContextCapacity(&c, v, nil, 1, true, CapacityLabels{})
	if oldItems[3] != (TrackItem{}) || oldCapacity[3] != (TrackItem{}) {
		t.Error("aggregate fallback retained category")
	}
	PlanContextUsage(&u, ContextSnapshotInput{}, nil, ContextUsageLabels{})
	PlanContextCapacity(&c, ContextSnapshotInput{}, nil, 0, false, CapacityLabels{})
	if oldRows[3] != (ContextUsageRow{}) || oldCats[3] != (CapacityCategoryRow{}) || oldItems[0] != (TrackItem{}) || oldCapacity[0] != (TrackItem{}) {
		t.Error("empty snapshot retained labels")
	}
}

func TestCompactionDoneGlyphRemainingClockGuards(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	var cs CompactionStatus
	cs.Observe(t0, CompactionFact{ID: "op1", Phase: CompactionDone})
	if rem := cs.DoneGlyphRemaining(t0.Add(-5*time.Minute), 850*time.Millisecond); rem != 0 {
		t.Fatalf("clock rollback DoneGlyphRemaining = %v, want 0", rem)
	}

	zeroPhase := CompactionStatus{Phase: CompactionDone}
	if rem := zeroPhase.DoneGlyphRemaining(time.Time{}, 850*time.Millisecond); rem != 0 {
		t.Fatalf("zero PhaseAt DoneGlyphRemaining = %v, want 0", rem)
	}
}

func TestPlanContextUsageEstimatedExtremeRatioAndQualityDedup(t *testing.T) {
	snap := ContextSnapshotInput{
		Used:                 Amount{Known: true, Amount: math.MaxFloat64 / 10},
		Window:               Amount{Known: true, Amount: 1},
		CategoriesEstimated:  true,
		CategoriesComparable: true,
		Categories: []ContextCategoryInput{
			{ID: "a", Name: "A", Value: Amount{Known: true, Amount: 0.5, Text: "≈100"}},
		},
	}
	plan := PlanContextUsage(nil, snap, nil, ContextUsageLabels{Used: "Used", Free: "Free", Reserve: "Reserve"})
	if plan.Notices.Overflow != 0 || plan.Notices.Detail != NoticeContextUnknown {
		t.Fatalf("extreme estimated ratio notices = %+v, want Overflow=0 Detail=NoticeContextUnknown", plan.Notices)
	}
	if len(plan.Items) != 1 || plan.Items[0].AmountLabel != "≈100" {
		t.Fatalf("estimated category AmountLabel = %+v, want ≈100 without duplicate prefix", plan.Items)
	}
}

func TestWindowGridAndRingFiniteDegenerateGuards(t *testing.T) {
	g := ComputeWindowGridGeometry(Rect{X: 1e38, Y: 0, W: 1e38, H: 100}, 2)
	if !IsFinite32(g.X) || !IsFinite32(g.Y) || !IsFinite32(g.Side) || !IsFinite32(g.Gap) {
		t.Fatalf("overflowing ComputeWindowGridGeometry produced non-finite values: %+v", g)
	}
	gOverflow := ComputeWindowGridGeometry(Rect{X: 3e38, Y: 0, W: 3e38, H: 100}, 2)
	if gOverflow != (WindowGridGeometry{}) {
		t.Fatalf("out-of-range float32 ComputeWindowGridGeometry = %+v, want zero", gOverflow)
	}

	nanOrigin := WindowGridGeometry{X: float32(math.NaN()), Y: 0, Side: 10, Gap: 2}
	if idx := nanOrigin.CellAt(5, 5); idx != -1 {
		t.Fatalf("CellAt with NaN origin = %d, want -1", idx)
	}

	cx, cy, rad := RingGeometry(Rect{X: 0, Y: 0, W: 24, H: 12})
	if cx != 12 || cy != 6 || rad != 5 {
		t.Fatalf("non-square RingGeometry(24x12) = (%v, %v, %v), want (12, 6, 5)", cx, cy, rad)
	}
	if _, _, rad := RingGeometry(Rect{X: 0, Y: 0, W: 1, H: 1}); rad != 0 {
		t.Fatalf("tiny RingGeometry(1x1) radius = %v, want 0", rad)
	}
	if cx, cy, rad := RingGeometry(Rect{X: float32(math.NaN()), Y: 0, W: 16, H: 16}); cx != 0 || cy != 0 || rad != 0 {
		t.Fatalf("NaN RingGeometry = (%v, %v, %v), want (0, 0, 0)", cx, cy, rad)
	}
}
