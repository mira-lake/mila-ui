package metercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestContextRatioBudgetAndStateCore(t *testing.T) {
	if r, ok := metercore.ContextRatio(metercore.Amount{Known: true, Amount: 120}, metercore.Amount{Known: true, Amount: 100}); !ok || r != 1.2 {
		t.Fatalf("ContextRatio overage = (%v, %v)", r, ok)
	}
	if _, ok := metercore.ContextRatio(metercore.Amount{Known: true, Amount: math.MaxFloat64}, metercore.Amount{Known: true, Amount: 1e-10}); ok {
		t.Fatal("overflow ContextRatio accepted")
	}
	if _, ok := metercore.ContextPercentRatio(metercore.Amount{Known: true, Amount: math.MaxFloat64 / 10}, metercore.Amount{Known: true, Amount: 1}); ok {
		t.Fatal("percent overflow accepted")
	}

	// Budget reconciliation with floating point roundoff (.1 + .2 = .3).
	res := metercore.Amount{Known: true, Amount: 0.2}
	rv, comp := metercore.BudgetStatus(
		metercore.Amount{Known: true, Amount: 0.1},
		metercore.Amount{Known: true, Amount: 0.3},
		metercore.Amount{Known: true, Amount: 0},
		&res,
	)
	if !rv || !comp {
		t.Fatalf("expected valid roundoff budget, got (%v, %v)", rv, comp)
	}
	badRes := metercore.Amount{Known: true, Amount: 50}
	if rv, comp := metercore.BudgetStatus(
		metercore.Amount{Known: true, Amount: 60},
		metercore.Amount{Known: true, Amount: 100},
		metercore.Amount{Known: true, Amount: 0},
		&badRes,
	); rv || comp {
		t.Fatalf("overflowing reserve accepted: (%v, %v)", rv, comp)
	}

	ref1 := metercore.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "1"}
	ref2 := metercore.ContextRef{Program: "p", Session: "s", Window: "w", Snapshot: "2"}
	otherWin := metercore.ContextRef{Program: "p", Session: "s", Window: "w2", Snapshot: "2"}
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

	st := metercore.ContextStateCore{Ref: ref1}
	if st.CanRead(metercore.ContextRead{Ref: ref1}, true, len(cats), catAt) {
		t.Fatal("closed state allowed read")
	}
	st.Open = true
	if !st.CanRead(metercore.ContextRead{Ref: ref1}, true, len(cats), catAt) {
		t.Fatal("open readable state rejected full read")
	}
	if st.CanRead(metercore.ContextRead{Ref: ref1, Category: "files"}, true, len(cats), catAt) {
		t.Fatal("collapsed state allowed category read")
	}
	st.Expanded = true
	if !st.CanRead(metercore.ContextRead{Ref: ref1, Category: "files"}, true, len(cats), catAt) {
		t.Fatal("expanded unique readable category rejected")
	}
	if st.CanRead(metercore.ContextRead{Ref: ref1, Category: "dup"}, true, len(cats), catAt) {
		t.Fatal("duplicate category ID allowed read")
	}
	if st.CanRead(metercore.ContextRead{Ref: ref1, Category: "locked"}, true, len(cats), catAt) {
		t.Fatal("unreadable category allowed read")
	}
	if st.CanRead(metercore.ContextRead{Ref: ref1, Category: "files"}, true, len(cats), nil) {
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
	if metercore.NormalizeCompactionPhase(metercore.CompactionIdle, true) != metercore.CompactionRunning {
		t.Fatal("idle+compacting did not promote to running")
	}
	if metercore.NormalizeCompactionPhase(metercore.CompactionDone, true) != metercore.CompactionDone {
		t.Fatal("done phase should not be overwritten by compacting flag")
	}

	now := time.Unix(1000, 0)
	var cs metercore.CompactionStatus
	if !cs.Observe(now, metercore.CompactionFact{ID: "op1", Phase: metercore.CompactionRunning}) {
		t.Fatal("expected phase change on running")
	}
	if cs.Observe(now.Add(time.Second), metercore.CompactionFact{ID: "op1", Phase: metercore.CompactionRunning}) {
		t.Fatal("duplicate running fact reported changed")
	}
	doneAt := now.Add(2 * time.Second)
	if !cs.Observe(doneAt, metercore.CompactionFact{
		ID: "op1", Phase: metercore.CompactionDone,
		Released: metercore.Amount{Known: true, Amount: 5000}, Detail: "ok",
	}) {
		t.Fatal("expected change on done")
	}
	if rem := cs.DoneGlyphRemaining(doneAt.Add(300*time.Millisecond), 850*time.Millisecond); rem != 550*time.Millisecond {
		t.Fatalf("DoneGlyphRemaining = %v, want 550ms", rem)
	}
	if rem := cs.DoneGlyphRemaining(doneAt.Add(time.Second), 850*time.Millisecond); rem != 0 {
		t.Fatalf("expired DoneGlyphRemaining = %v, want 0", rem)
	}
	cs.Observe(doneAt.Add(2*time.Second), metercore.CompactionFact{Phase: metercore.CompactionIdle})
	if cs.LastReceipt.Phase != metercore.CompactionDone {
		t.Fatal("idle transition cleared retained receipt")
	}

	labels := metercore.ContextUsageLabels{Used: "Used", Free: "Free", Reserve: "Buffer"}
	buf := metercore.Amount{Known: true, Amount: 20}
	var scratch metercore.ContextUsageScratch

	// Exact comparable aligned snapshot with complete budget.
	snap := metercore.ContextSnapshotInput{
		Used:                 metercore.Amount{Known: true, Amount: 50},
		Window:               metercore.Amount{Known: true, Amount: 100},
		Remaining:            metercore.Amount{Known: true, Amount: 30},
		CategoriesComparable: true,
		Categories: []metercore.ContextCategoryInput{
			{ID: "sys", Name: "System", Value: metercore.Amount{Known: true, Amount: 20}},
			{ID: "msg", Name: "Messages", Value: metercore.Amount{Known: true, Amount: 30}},
		},
	}
	plan := metercore.PlanContextUsage(&scratch, snap, &buf, labels)
	if len(plan.Items) != 4 || len(plan.Rows) != 4 || plan.Notices != (metercore.ContextUsageNotices{}) || !plan.Known {
		t.Fatalf("exact aligned plan = %+v", plan)
	}

	// Estimated mode with observed overage.
	estSnap := snap
	estSnap.CategoriesEstimated = true
	estSnap.Used.Amount = 120
	estPlan := metercore.PlanContextUsage(&scratch, estSnap, &buf, labels)
	if estPlan.Notices.Overflow != metercore.NoticeObservedOver || len(estPlan.Items) != 2 || !estPlan.Known {
		t.Fatalf("estimated plan = %+v", estPlan)
	}

	// Estimated mode unavailable when categories exceed window.
	estBad := estSnap
	estBad.Categories = []metercore.ContextCategoryInput{{ID: "big", Name: "Big", Value: metercore.Amount{Known: true, Amount: 150}}}
	estBadPlan := metercore.PlanContextUsage(&scratch, estBad, nil, labels)
	if estBadPlan.Notices.Detail != metercore.NoticeReadableUnavailable || len(estBadPlan.Items) != 0 {
		t.Fatalf("estimated unavailable plan = %+v", estBadPlan)
	}

	// Exact overage and mismatch branches.
	overSnap := snap
	overSnap.Used.Amount = 110
	overPlan := metercore.PlanContextUsage(&scratch, overSnap, nil, labels)
	if overPlan.Notices.Overflow != metercore.NoticeOver || len(overPlan.Items) != 1 {
		t.Fatalf("overage plan = %+v", overPlan)
	}

	mismatchSnap := snap
	mismatchSnap.Used.Amount = 70
	mismatchSnap.Remaining.Known = false
	mismatchPlan := metercore.PlanContextUsage(&scratch, mismatchSnap, nil, labels)
	if mismatchPlan.Notices.Detail != metercore.NoticeMismatch || !mismatchPlan.Notices.BudgetUnknown {
		t.Fatalf("mismatch plan = %+v", mismatchPlan)
	}

	// Capacity popover planner and track planner.
	var capScratch metercore.CapacityScratch
	capLabels := metercore.CapacityLabels{Used: "Used", Available: "Available", Reserve: "Reserve"}
	capPlan := metercore.PlanContextCapacity(&capScratch, snap, &buf, 0.5, true, capLabels)
	if !capPlan.HasDetails || len(capPlan.Items) != 4 || capPlan.BufRow.TrackIndex != 3 || capPlan.RemRow.TrackIndex != 2 {
		t.Fatalf("capacity plan = %+v", capPlan)
	}
	overCap := metercore.PlanContextCapacity(&capScratch, overSnap, nil, 1.1, true, capLabels)
	if len(overCap.Items) != 1 || overCap.Items[0].Value != 100 {
		t.Fatalf("overage capacity plan = %+v", overCap)
	}

	if tp := metercore.PlanContextCapacityTrack(snap.Used, snap.Window, true); tp.Mode != metercore.CapacityTrackCategories || tp.Notice != metercore.NoticeNone {
		t.Fatalf("track plan categories = %+v", tp)
	}
	if tp := metercore.PlanContextCapacityTrack(snap.Used, snap.Window, false); tp.Mode != metercore.CapacityTrackUsed || tp.Notice != metercore.NoticeNone {
		t.Fatalf("track plan used = %+v", tp)
	}
	if tp := metercore.PlanContextCapacityTrack(overSnap.Used, overSnap.Window, true); tp.Mode != metercore.CapacityTrackOver || tp.Notice != metercore.NoticeOver {
		t.Fatalf("track plan over = %+v", tp)
	}
	if tp := metercore.PlanContextCapacityTrack(metercore.Amount{}, metercore.Amount{}, false); tp.Mode != metercore.CapacityTrackUnknown || tp.Notice != metercore.NoticeContextUnknown {
		t.Fatalf("track plan unknown = %+v", tp)
	}
}

func TestWindowGridInterpolationAndRing(t *testing.T) {
	now := time.Unix(0, 500_000_000)
	if p := metercore.CyclePhase(now, time.Second); math.Abs(p-0.5) > 1e-6 {
		t.Fatalf("CyclePhase = %v, want 0.5", p)
	}
	if p := metercore.CyclePhase(now, 0); p != 0 {
		t.Fatalf("CyclePhase(0) = %v, want 0", p)
	}

	buf := metercore.Amount{Known: true, Amount: 20}
	m1 := metercore.ExtractWindowMetrics(
		metercore.Amount{Known: true, Amount: 40},
		metercore.Amount{Known: true, Amount: 100},
		metercore.Amount{Known: true, Amount: 40},
		&buf,
	)
	m2 := metercore.ExtractWindowMetrics(
		metercore.Amount{Known: true, Amount: 60},
		metercore.Amount{Known: true, Amount: 100},
		metercore.Amount{Known: true, Amount: 20},
		&buf,
	)
	if !metercore.SameKnownMetrics(m1, m2) {
		t.Fatal("SameKnownMetrics returned false")
	}
	mid := metercore.LerpWindowMetrics(m1, m2, 0.5)
	if mid[0].Amount != 50 || mid[2].Amount != 30 {
		t.Fatalf("LerpWindowMetrics = %+v", mid)
	}
	if got := metercore.DisplayedWindowAmount(metercore.Amount{Known: true, Amount: 60, Text: "sixty"}, mid[0], 0.5); got != "50" {
		t.Fatalf("DisplayedWindowAmount mid = %q, want 50", got)
	}
	iu, iw, clearPct := metercore.InterpolatedSnapshotReading(
		metercore.Amount{Known: true, Amount: 60, Text: "60"},
		metercore.Amount{Known: true, Amount: 100, Text: "100"},
		mid,
	)
	if iu.Amount != 50 || iu.Text != "" || iw.Text != "100" || !clearPct {
		t.Fatalf("InterpolatedSnapshotReading = (%+v, %+v, %v)", iu, iw, clearPct)
	}

	// 20x10 window cell projection.
	items := []metercore.TrackItem{
		{Key: metercore.ItemKey{ID: "a", Kind: metercore.ItemCategory}, Value: 50},
		{Key: metercore.ItemKey{Kind: metercore.ItemFree}, Value: 30},
		{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 20},
	}
	var slots [metercore.WindowCells]metercore.WindowCellSlot
	metercore.ProjectWindowCells(metercore.Amount{Known: true, Amount: 100}, items, &slots)
	if slots[0].Key.ID != "a" || slots[99].Key.ID != "a" || slots[100].Key.Kind != metercore.ItemFree || slots[160].Key.Kind != metercore.ItemReserve {
		t.Fatalf("unexpected cell partition: 0=%+v 99=%+v 100=%+v 160=%+v", slots[0], slots[99], slots[100], slots[160])
	}

	// Grid geometry, hit testing, and threshold markers.
	bounds := metercore.Rect{X: 10, Y: 20, W: 320, H: 160}
	geom := metercore.ComputeWindowGridGeometry(bounds, 2)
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
	if m := geom.ThresholdMarker(bounds, 0.8); m.Kind != metercore.ThresholdMarkerRowDivider {
		t.Fatalf("0.8 threshold marker = %+v, want row divider", m)
	}
	if m := geom.ThresholdMarker(bounds, 0.73); m.Kind != metercore.ThresholdMarkerCellTick {
		t.Fatalf("0.73 threshold marker = %+v, want cell tick", m)
	}
	if m := geom.ThresholdMarker(bounds, 0); m.Kind != metercore.ThresholdMarkerNone {
		t.Fatalf("0 threshold marker = %+v, want none", m)
	}

	// Compaction targets & affected cells.
	targets := []metercore.CompactionTarget{{CategoryID: "a", Amount: 25}}
	var affected [metercore.WindowCells]bool
	metercore.ProjectCompactionAffected(metercore.Amount{Known: true, Amount: 100}, items, targets, &affected)
	if !affected[0] || !affected[49] || affected[50] {
		t.Fatalf("unexpected compaction affected cells: 0=%v 49=%v 50=%v", affected[0], affected[49], affected[50])
	}
	if p := metercore.CompactionPulse(0.3125); p < 0.69 || p > 0.71 {
		t.Fatalf("CompactionPulse peak = %v, want ~0.7", p)
	}
	if p := metercore.CompactionCellPulse(0.5, 50); !metercore.IsFinite32(p) {
		t.Fatalf("CompactionCellPulse non-finite: %v", p)
	}
	if p := metercore.WindowCellProgress(100, 0.5); p <= 0 || p >= 1 {
		t.Fatalf("WindowCellProgress(100, 0.5) = %v", p)
	}

	// Context ring state & geometry.
	var ring metercore.RingState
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

	cx, cy, rad := metercore.RingGeometry(metercore.Rect{X: 0, Y: 0, W: 16, H: 16})
	if cx != 8 || cy != 8 || rad != 7 {
		t.Fatalf("RingGeometry = (%v, %v, %v)", cx, cy, rad)
	}
	pulse, head := metercore.RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, true)
	if pulse != 0.55 || head != -math.Pi/2 {
		t.Fatalf("reduced RingCompactionAngles = (%v, %v)", pulse, head)
	}
	pulse, head = metercore.RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, false)
	if pulse < 0 || pulse > 1 || !metercore.IsFinite(head) {
		t.Fatalf("live RingCompactionAngles = (%v, %v)", pulse, head)
	}
	var verts [metercore.RingSweepPieces + 1][2]float32
	metercore.RingSweepVertices(cx, cy, rad, head, metercore.RingSweepArcRadians, &verts)
	if !metercore.IsFinite32(verts[0][0]) || !metercore.IsFinite32(verts[metercore.RingSweepPieces][1]) {
		t.Fatal("non-finite ring sweep vertices")
	}
	if hr, alpha, sw, active := metercore.RingSettleRipple(0.5, 1.35, 7); !active || hr <= 7 || alpha <= 0 || sw <= 0 {
		t.Fatalf("RingSettleRipple active = (%v, %v, %v, %v)", hr, alpha, sw, active)
	}
	if _, _, _, active := metercore.RingSettleRipple(2.0, 1.35, 7); active {
		t.Fatal("expired RingSettleRipple reported active")
	}
}

func TestCyclePhaseExtremeYearsNoOverflow(t *testing.T) {
	if got := metercore.CyclePhase(time.Unix(10, 0), 0); got != 0 {
		t.Fatalf("zero period = %v, want 0", got)
	}
	period := 4 * time.Second
	// Timestamps outside time.UnixNano's [1677, 2262] int64 range must remain exact.
	farFuture := time.Date(2500, time.January, 1, 0, 0, 1, 0, time.UTC)
	if got := metercore.CyclePhase(farFuture, period); math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("year 2500 CyclePhase = %v, want 0.25", got)
	}
	farPast := time.Date(1500, time.January, 1, 0, 0, 3, 0, time.UTC)
	if got := metercore.CyclePhase(farPast, period); math.Abs(got-0.75) > 1e-9 {
		t.Fatalf("year 1500 CyclePhase = %v, want 0.75", got)
	}
	// Very long period (> 2^53 ns) stays strictly in [0, 1).
	longPeriod := time.Duration(1<<62 - 1)
	if got := metercore.CyclePhase(farFuture, longPeriod); !metercore.IsFinite(got) || got < 0 || got >= 1 {
		t.Fatalf("long-period CyclePhase = %v, want [0, 1)", got)
	}
}
