package cardcore

import (
	"fmt"
	"math"
	"testing"
)

func TestOrderFiltersPriorityAndScratchReuse(t *testing.T) {
	// Fast path (no urgency > Completed): preserves input order, drops empty/zero-count.
	in := []GroupFilter{
		{ID: "", Label: "SkipEmpty", Count: 2},
		{ID: "zero", Label: "SkipZero", Count: 0},
		{ID: "read", Label: "Read", Count: 3},
		{ID: "edit", Label: "Edit", Count: 1},
	}
	got := OrderFilters(nil, in, "edit")
	if len(got) != 2 || got[0].ID != "read" || got[0].Checked || got[0].Pinned || got[1].ID != "edit" || !got[1].Checked || !got[1].Pinned {
		t.Fatalf("fast-path OrderFilters = %+v", got)
	}

	// Priority buckets: Pending > Failed > Running > Completed, clamped > Pending, stable within bucket.
	urgent := []GroupFilter{
		{ID: "c1", Label: "C1", Count: 1, Priority: FilterCompleted},
		{ID: "r1", Label: "R1", Count: 2, Priority: FilterRunning},
		{ID: "f1", Label: "F1", Count: 1, Priority: FilterFailed},
		{ID: "p1", Label: "P1", Count: 1, Priority: FilterPending},
		{ID: "p2", Label: "P2", Count: 1, Priority: FilterPriority(99)},
		{ID: "r2", Label: "R2", Count: 1, Priority: FilterRunning},
		{ID: "drop", Label: "Drop", Count: -1, Priority: FilterPending},
	}
	got = OrderFilters(got, urgent, "c1")
	wantIDs := []string{"p1", "p2", "f1", "r1", "r2", "c1"}
	if len(got) != len(wantIDs) {
		t.Fatalf("len = %d, want %d: %+v", len(got), len(wantIDs), got)
	}
	for i, id := range wantIDs {
		if got[i].ID != id || !got[i].Pinned {
			t.Fatalf("index %d = %+v, want ID=%q Pinned=true", i, got[i], id)
		}
	}

	// Large burst followed by shrink clears unused tail and shrinks oversized scratch.
	big := make([]GroupFilter, 80)
	for i := range big {
		big[i] = GroupFilter{ID: fmt.Sprintf("f-%d", i), Label: "L", Count: 1}
	}
	buf := OrderFilters(nil, big, "")
	if len(buf) != 80 {
		t.Fatalf("big len = %d", len(buf))
	}
	buf = OrderFilters(buf, big[:2], "")
	if len(buf) != 2 || cap(buf) > 64 {
		t.Fatalf("expected shrunken buffer, len=%d cap=%d", len(buf), cap(buf))
	}
}

func TestGroupStateSyncRevealFilterFoldAndLiveAction(t *testing.T) {
	var nilState *GroupState
	if nilState.Filter() != "" || !nilState.Includes("x", "cat") || nilState.ApplyFilterAction("x") {
		t.Fatal("nil GroupState contract violated")
	}

	var st GroupState
	filters := []GroupFilter{
		{ID: "read", Label: "Read", Count: 2},
		{ID: "edit", Label: "Edit", Count: 1},
	}
	// Initial mount without FollowingText starts open.
	res := st.Sync(GroupSyncInput{Filters: filters})
	if !st.Open || res.CloseOverflow {
		t.Fatalf("initial sync: open=%v res=%+v", st.Open, res)
	}

	// User manually closes: CloseOverflow requested.
	st.Open = false
	res = st.Sync(GroupSyncInput{Filters: filters})
	if st.Open || !res.CloseOverflow {
		t.Fatalf("manual close: open=%v res=%+v", st.Open, res)
	}

	// Live-validated filter action opens group and selects filter.
	if !st.ApplyFilterAction("read") || st.Filter() != "read" || !st.Open {
		t.Fatalf("ApplyFilterAction(read) failed: filter=%q open=%v", st.Filter(), st.Open)
	}
	// Unpopulated or unknown ID is rejected.
	if st.ApplyFilterAction("missing") || st.ApplyFilterAction("") {
		t.Fatal("stale/empty filter ID should be rejected")
	}

	// Reveal arrival passes temporary exception through active filter.
	res = st.Sync(GroupSyncInput{Filters: filters, RevealIDs: []string{"", "req-1"}})
	if !st.Open || !res.CloseOverflow || !st.Includes("req-1", "approval") || st.Includes("req-2", "approval") || !st.Includes("x", "read") {
		t.Fatalf("reveal arrival failed: open=%v res=%+v", st.Open, res)
	}

	// Large (>8) reveal set exercises map reconciliation path + shrink.
	large := make([]string, 70)
	for i := range large {
		large[i] = fmt.Sprintf("r-%d", i)
	}
	_ = st.Sync(GroupSyncInput{Filters: filters, RevealIDs: large})
	// Reorder with identical set must NOT trigger arrival.
	st.Open = false
	_ = st.Sync(GroupSyncInput{Filters: filters, RevealIDs: large})
	rev := make([]string, len(large))
	for i := range large {
		rev[i] = large[len(large)-1-i]
	}
	res = st.Sync(GroupSyncInput{Filters: filters, RevealIDs: rev})
	if st.Open {
		t.Fatal("reordered identical RevealIDs must not reopen closed group")
	}
	// Shrink RevealIDs back to empty releases scratch.
	_ = st.Sync(GroupSyncInput{Filters: filters})

	// Unavailable blocks ApplyFilterAction.
	_ = st.Sync(GroupSyncInput{Filters: filters, Unavailable: true})
	if st.ApplyFilterAction("edit") {
		t.Fatal("unavailable group should reject ApplyFilterAction")
	}
	_ = st.Sync(GroupSyncInput{Filters: filters, Unavailable: false})
	// Toggling same filter off clears filter and temporary exceptions.
	if !st.ApplyFilterAction("read") || st.Filter() != "" {
		t.Fatalf("toggling active filter off failed: filter=%q", st.Filter())
	}

	// Prose boundary auto-fold when not manualOpen/Reading/Reveal/MoreOpen.
	var auto GroupState
	_ = auto.Sync(GroupSyncInput{Filters: filters})
	_ = auto.ApplyFilterAction("edit")
	// Reset manualOpen by testing a fresh group that folds automatically.
	var auto2 GroupState
	_ = auto2.Sync(GroupSyncInput{Filters: filters})
	_ = auto2.Sync(GroupSyncInput{Filters: filters, FollowingText: true})
	if auto2.Open {
		t.Fatal("unprotected prose boundary should fold group")
	}
	// SettleFold keeps filter while progress > 0, clears at progress == 0.
	auto.Open = false
	auto.SettleFold(0.5)
	if auto.Filter() != "edit" {
		t.Fatal("SettleFold cleared filter mid-fold")
	}
	auto.SettleFold(0)
	if auto.Filter() != "" {
		t.Fatal("SettleFold did not clear filter at progress 0")
	}

	// Active filter disappears from live filters -> cleared automatically.
	_ = auto.Sync(GroupSyncInput{Filters: filters})
	_ = auto.ApplyFilterAction("edit")
	_ = auto.Sync(GroupSyncInput{Filters: filters[:1]})
	if auto.Filter() != "" {
		t.Fatalf("removed filter was not cleared: %q", auto.Filter())
	}

	// Shrink liveFilters after >64 categories.
	manyFilters := make([]GroupFilter, 72)
	for i := range manyFilters {
		manyFilters[i] = GroupFilter{ID: fmt.Sprintf("cat-%d", i), Count: 1}
	}
	_ = auto.Sync(GroupSyncInput{Filters: manyFilters})
	_ = auto.Sync(GroupSyncInput{Filters: filters})
	if cap(auto.liveFilters) > 64 {
		t.Fatalf("liveFilters did not shrink: cap=%d", cap(auto.liveFilters))
	}
}

func TestGroupGeometryMetricsAndHitTest(t *testing.T) {
	if FilterStripHitTest(10, 10, 0, 0, 100, 30) || FilterStripHitTest(float32(math.NaN()), 0, 0, 0, 0, 0) {
		t.Fatal("FilterStripHitTest must always pass through")
	}
	if got := FilterStripWidth(500); got != 320 {
		t.Fatalf("FilterStripWidth(500) = %v, want 320", got)
	}
	if got := FilterStripWidth(180); got != 180 {
		t.Fatalf("FilterStripWidth(180) = %v, want 180", got)
	}
	if got := FilterStripWidth(float32(math.NaN())); got != 0 {
		t.Fatalf("FilterStripWidth(NaN) = %v, want 0", got)
	}
	if FilterStripMarginStart(true) != 2 || FilterStripMarginStart(false) != 6 {
		t.Fatal("FilterStripMarginStart mismatch")
	}

	m1 := ResolveGroupSummaryMetrics(false, false, false)
	if m1.OverrideFacePad || m1.MaxNamePct != 34 || m1.CountMaxPct != 36 {
		t.Fatalf("m1 = %+v", m1)
	}
	m2 := ResolveGroupSummaryMetrics(true, true, true)
	if !m2.OverrideFacePad || m2.PadEnd != 6 || m2.PadStart != 8 || m2.MaxNamePct != 23 || m2.CountMaxPct != 34 {
		t.Fatalf("m2 = %+v", m2)
	}
	m3 := ResolveGroupSummaryMetrics(true, false, false)
	if m3.PadEnd != 8 || m3.PadStart != 10 || m3.CountMaxPct != 24 {
		t.Fatalf("m3 = %+v", m3)
	}
	m4 := ResolveGroupSummaryMetrics(false, true, false)
	if m4.CountMaxPct != 42 {
		t.Fatalf("m4 = %+v", m4)
	}

	for _, tc := range []struct {
		contained, compact        bool
		top, end, bot, start, gap float32
	}{
		{true, true, 6, 5, 6, 14, 4},
		{true, false, 6, 7, 7, 27, 4},
		{false, true, 6, 0, 0, 12, 5},
		{false, false, 6, 0, 0, 27, 5},
	} {
		top, end, bot, start, gap := GroupRowsPadding(tc.contained, tc.compact)
		if top != tc.top || end != tc.end || bot != tc.bot || start != tc.start || gap != tc.gap {
			t.Fatalf("GroupRowsPadding(%v,%v) = (%v,%v,%v,%v,%v)", tc.contained, tc.compact, top, end, bot, start, gap)
		}
	}

	for _, contained := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				rx, ry, rw, rh, ok := GroupRailRect(10, 20, 300, 100, contained, compact, rtl)
				if !ok || rw != 1 || rx < 10 || rx >= 310 || ry <= 20 || rh <= 0 {
					t.Fatalf("GroupRailRect(%v,%v,%v) = (%v,%v,%v,%v,%v)", contained, compact, rtl, rx, ry, rw, rh, ok)
				}
			}
		}
	}
	if _, _, _, _, ok := GroupRailRect(0, 0, 200, 14, false, false, false); ok {
		t.Fatal("height <= 14 should hide rail")
	}
	if _, _, _, _, ok := GroupRailRect(0, 0, 200, 18, true, false, false); ok {
		t.Fatal("contained height <= 18 should hide rail")
	}
	if _, _, _, _, ok := GroupRailRect(float32(math.NaN()), 0, 200, 100, false, false, false); ok {
		t.Fatal("NaN rail rect should be hidden")
	}

	if target, jump := GroupPanelHeightTarget(true, 0.5, 120); target != 120 || jump {
		t.Fatalf("open height target = (%v, %v)", target, jump)
	}
	if target, jump := GroupPanelHeightTarget(false, 1, 120); target != 0 || !jump {
		t.Fatalf("closing progress=1 target = (%v, %v)", target, jump)
	}
	if target, jump := GroupPanelHeightTarget(false, 0.4, 120); target != 0 || jump {
		t.Fatalf("closing mid target = (%v, %v)", target, jump)
	}
	if op, apply := GroupPanelOpacity(0); !apply || math.Abs(float64(op-.68)) > 1e-5 {
		t.Fatalf("GroupPanelOpacity(0) = (%v, %v)", op, apply)
	}
	if op, apply := GroupPanelOpacity(0.55); apply || op != 1 {
		t.Fatalf("GroupPanelOpacity(0.55) = (%v, %v)", op, apply)
	}
}
