package metercore

import (
	"math"
	"testing"
)

func TestInspectionStateTransitions(t *testing.T) {
	items := []TrackItem{
		{Key: ItemKey{ID: "a"}, Value: 30},
		{Key: ItemKey{ID: "b"}, Value: 70},
	}
	var st InspectionState
	if st.HasPinned() || st.IsPinned(items[0].Key) {
		t.Fatal("initial state should not be pinned")
	}
	if idx := st.Active(items, -1, -1); idx != -1 {
		t.Fatalf("idle active = %d, want -1", idx)
	}

	// Toggle pin on/off and check pinned fallback.
	st.Toggle(items[1].Key)
	if !st.HasPinned() || !st.IsPinned(items[1].Key) {
		t.Fatal("expected item b pinned")
	}
	if idx := st.Active(items, -1, -1); idx != 1 {
		t.Fatalf("pinned active = %d, want 1", idx)
	}
	// Hover overrides pin and focus.
	if idx := st.Active(items, 0, 1); idx != 0 {
		t.Fatalf("hover precedence active = %d, want 0", idx)
	}
	// ClearPinned suppresses current focus until focus moves.
	st.ClearPinned()
	if idx := st.Active(items, -1, 1); idx != -1 {
		t.Fatalf("suppressed focus active = %d, want -1", idx)
	}
	if idx := st.Active(items, -1, 0); idx != 0 {
		t.Fatalf("moved focus active = %d, want 0", idx)
	}
	// Out-of-bounds hovered/focused safely clamped to -1.
	if idx := st.Active(items, 99, 99); idx != -1 {
		t.Fatalf("out-of-bounds active = %d, want -1", idx)
	}

	// Reconcile drops removed pinned key.
	st.Toggle(items[0].Key)
	st.Reconcile(items)
	if !st.HasPinned() {
		t.Fatal("reconcile dropped existing pinned key")
	}
	st.Reconcile(items[1:])
	if st.HasPinned() {
		t.Fatal("reconcile kept removed pinned key")
	}

	// Toggle same key unpins, Reset clears everything.
	st.Toggle(items[1].Key)
	st.Toggle(items[1].Key)
	if st.HasPinned() {
		t.Fatal("second toggle did not unpin")
	}
	st.Toggle(items[0].Key)
	st.Reset()
	if st.HasPinned() {
		t.Fatal("Reset did not clear pinned state")
	}
}

func TestGeometryAndReferenceMark(t *testing.T) {
	if got := TrackRadius(16, 4); got != 4 {
		t.Fatalf("TrackRadius(16, 4) = %v", got)
	}
	if got := TrackRadius(6, 8); got != 3 {
		t.Fatalf("TrackRadius(6, 8) = %v", got)
	}
	if got := TrackRadius(0, 4); got != 0 {
		t.Fatalf("TrackRadius(0, 4) = %v", got)
	}
	if got := TrackRadius(10, -2); got != 0 {
		t.Fatalf("TrackRadius(10, -2) = %v", got)
	}
	if got := MarkHeight(0); got != 0 {
		t.Fatalf("MarkHeight(0) = %v", got)
	}
	compact := BarGeometry(true, 6, 16)
	regular := BarGeometry(false, 6, 16)
	if compact.Track != 6 || compact.Lane != 14 || compact.Mark != 12 {
		t.Fatalf("compact BarGeometry = %+v", compact)
	}
	if regular.Track != 16 || regular.Lane != 28 || regular.Mark != 24 {
		t.Fatalf("regular BarGeometry = %+v", regular)
	}

	rail := Rect{X: 10, Y: 20, W: 200, H: 8}
	for _, share := range []float64{0, 0.5, 1} {
		cut, mark, ok := ComputeReferenceMark(rail, share, 16, 2)
		if !ok {
			t.Fatalf("ComputeReferenceMark(%v) failed", share)
		}
		if mark.X < rail.X || mark.X+mark.W > rail.X+rail.W {
			t.Fatalf("mark outside rail: mark=%+v rail=%+v", mark, rail)
		}
		if cut.X < rail.X || cut.X+cut.W > rail.X+rail.W {
			t.Fatalf("cutout outside rail: cut=%+v rail=%+v", cut, rail)
		}
	}
	if _, _, ok := ComputeReferenceMark(Rect{W: 0, H: 8}, 0.5, 16, 1); ok {
		t.Fatal("zero-width rail accepted")
	}
	if _, _, ok := ComputeReferenceMark(rail, math.NaN(), 16, 1); ok {
		t.Fatal("NaN share accepted")
	}
	if _, _, ok := ComputeReferenceMark(rail, 0.5, 16, 0); !ok {
		t.Fatal("zero scale should fallback to 1")
	}
}

func TestProjectTrackLayoutAndSegmentGutter(t *testing.T) {
	items := []TrackItem{
		{Key: ItemKey{ID: "a", Kind: ItemCategory}, Value: 20},
		{Key: ItemKey{ID: "zero", Kind: ItemCategory}, Value: 0},
		{Key: ItemKey{Kind: ItemReserve}, Value: 15},
	}
	layouts := ProjectTrackLayout(nil, items, 100, true, true)
	if len(layouts) != 3 {
		t.Fatalf("len(layouts) = %d, want 3", len(layouts))
	}
	if layouts[0].WidthPercent != 20 || !layouts[0].Actionable || layouts[0].RestAfter != 80 {
		t.Fatalf("layout[0] = %+v", layouts[0])
	}
	if layouts[1].Actionable {
		t.Fatal("zero-value segment should not be actionable")
	}
	if layouts[2].UnclaimedBeforePercent != 65 || layouts[2].RestAfter != 0 {
		t.Fatalf("reserve layout[2] = %+v", layouts[2])
	}

	// Non-positive or non-finite denominators always emit len(items) zero entries.
	for _, badDenom := range []float64{0, -10, math.NaN(), math.Inf(1), math.Inf(-1)} {
		got := ProjectTrackLayout(layouts, items, badDenom, false, true)
		if len(got) != len(items) {
			t.Fatalf("ProjectTrackLayout(denom=%v) len = %d, want %d", badDenom, len(got), len(items))
		}
		for i, entry := range got {
			if entry != (TrackSegmentLayout{}) {
				t.Fatalf("ProjectTrackLayout(denom=%v)[%d] = %+v, want zero", badDenom, i, entry)
			}
		}
	}

	// Narrow segment preserves its pixel and hands leading gutter to neighbor.
	rail := Rect{X: 0, Y: 0, W: 200, H: 8}
	box1, lead1, vis1 := ResolveSegmentBox(rail, Rect{X: 0, Y: 0, W: 1, H: 8}, 1, 99, 2, 1, false)
	if !vis1 || box1.W != 1 || !lead1 {
		t.Fatalf("narrow segment box = (%+v, lead=%v, vis=%v)", box1, lead1, vis1)
	}
	box2, lead2, vis2 := ResolveSegmentBox(rail, Rect{X: 1, Y: 0, W: 50, H: 8}, 50, 49, 2, 1, lead1)
	if !vis2 || box2.X != 3 || box2.W != 46 || lead2 {
		t.Fatalf("neighbor segment box = (%+v, lead=%v, vis=%v)", box2, lead2, vis2)
	}
	if _, _, vis := ResolveSegmentBox(rail, Rect{X: 0, Y: 0, W: 0, H: 8}, 10, 10, 2, 1, false); vis {
		t.Fatal("zero-width span should not be visible")
	}

	// Zero gapDIP enforces a 1-device-pixel gutter floor matching 0.10 semantics.
	for _, scale := range []float32{1, 1.5, 2} {
		span := Rect{X: 0, Y: 0, W: 20, H: 8}
		box, lead, vis := ResolveSegmentBox(rail, span, 20, 80, 0, scale, false)
		wantW := (float32(math.Round(float64(20*scale))) - 1) / scale
		if !vis || lead || math.Abs(float64(box.W-wantW)) > 1e-5 {
			t.Fatalf("zero-gap floor at scale %v: box=%+v lead=%v vis=%v, want W=%v", scale, box, lead, vis, wantW)
		}
	}
}

func TestPlanUsageMeter(t *testing.T) {
	seen := make(map[string]struct{})
	segs := []UsageSegmentInput{
		{ID: "a", Label: "A", Value: 40},
		{ID: "b", Label: "B", Value: 60},
	}
	plan := PlanUsageMeter(nil, seen, 100, 120, 0.8, false, segs, "Used", "Free")
	if !plan.Classification.Valid || plan.Classification.Severity != UsageNear || !plan.Validation.Comparable {
		t.Fatalf("unexpected valid plan: %+v", plan)
	}
	if len(plan.Items) != 3 || plan.Denominator != 120 {
		t.Fatalf("unexpected items/denom: len=%d denom=%v", len(plan.Items), plan.Denominator)
	}

	// Duplicate ID keeps aligned=true, comparable=false, falls back to aggregate Used+Free.
	dupSegs := []UsageSegmentInput{
		{ID: "a", Label: "A1", Value: 40},
		{ID: "a", Label: "A2", Value: 60},
	}
	dupPlan := PlanUsageMeter(plan.Items, seen, 100, 120, 0.9, false, dupSegs, "Used", "Free")
	if !dupPlan.Validation.Aligned || dupPlan.Validation.IDsValid || dupPlan.Validation.Comparable || len(dupPlan.Items) != 2 {
		t.Fatalf("unexpected duplicate-ID plan: %+v", dupPlan)
	}

	// Negative segment value invalidates alignment.
	badSegs := []UsageSegmentInput{{ID: "a", Value: -5}}
	badVal := ValidateUsageSegments(badSegs, 10, nil)
	if badVal.Aligned || badVal.Comparable {
		t.Fatalf("negative segment accepted: %+v", badVal)
	}
	if v := ValidateUsageSegments(segs, -1, nil); v.Aligned || v.Comparable {
		t.Fatalf("negative used accepted: %+v", v)
	}

	// Unknown returns empty items.
	unk := PlanUsageMeter(dupPlan.Items, seen, 10, 100, 0.9, true, segs, "Used", "Free")
	if unk.Classification.Valid || len(unk.Items) != 0 {
		t.Fatalf("unknown usage plan = %+v", unk)
	}
}

func TestTrackRemainderPreservesRealNeighbors(t *testing.T) {
	segments := []UsageSegmentInput{{ID: "a", Value: .01}, {ID: "b", Value: .06}, {ID: "c"}}
	for _, limit := range []float64{.07, .07 + 1e-12} {
		plan := PlanUsageMeter(nil, nil, .07, limit, 0, false, segments, "", "")
		layouts := ProjectTrackLayout(nil, plan.Items, plan.Denominator, true, true)
		if (layouts[1].RestAfter > 0) != (limit > .07) {
			t.Errorf("limit=%v rest=%v", limit, layouts[1].RestAfter)
		}
	}
}

func TestUsageBuffersShrink(t *testing.T) {
	seen := make(map[string]struct{})
	p := PlanUsageMeter(nil, seen, 3, 4, 0, false, []UsageSegmentInput{{ID: "a", Value: 1}, {ID: "b", Value: 2}}, "", "free")
	old := p.Items
	p = PlanUsageMeter(p.Items, seen, 3, 4, 0, false, nil, "used", "free")
	if len(seen) != 0 || old[2] != (TrackItem{}) {
		t.Error("shorter plan retained labels or IDs")
	}
	seen["x"] = struct{}{}
	PlanUsageMeter(p.Items, seen, 3, 4, 0, true, nil, "", "")
	if len(seen) != 0 || old[0] != (TrackItem{}) {
		t.Error("unknown plan retained labels or IDs")
	}
	seen["x"] = struct{}{}
	ValidateUsageSegments(nil, math.NaN(), seen)
	if len(seen) != 0 {
		t.Error("invalid usage retained IDs")
	}
}

func TestResolveSegmentBoxOverflowAndNonPositiveHeight(t *testing.T) {
	rail := Rect{X: 0, Y: 0, W: 2e38, H: 8}
	box, _, vis := ResolveSegmentBox(rail, Rect{X: 0, Y: 0, W: 2e38, H: 8}, 10, 0, 2, 2, false)
	if !vis || !IsFinite32(box.X) || !IsFinite32(box.Y) || !FinitePositive32(box.W) || !FinitePositive32(box.H) || box.W != 2e38 {
		t.Fatalf("large representable ResolveSegmentBox = (%+v, vis=%v), want finite visible box with W=2e38", box, vis)
	}
	if _, _, vis := ResolveSegmentBox(Rect{X: 0, Y: 0, W: 100, H: 0}, Rect{X: 0, Y: 0, W: 50, H: 0}, 50, 50, 2, 1, false); vis {
		t.Fatal("zero-height rail should not produce visible segment")
	}
	if _, _, vis := ResolveSegmentBox(Rect{X: 0, Y: 0, W: 100, H: -4}, Rect{X: 0, Y: 0, W: 50, H: 8}, 50, 50, 2, 1, false); vis {
		t.Fatal("negative-height rail should not produce visible segment")
	}
}

func TestResolveSegmentBoxAdjacentFloat32BoundaryPreservesNarrowSegment(t *testing.T) {
	rail := Rect{X: 0, Y: 0, W: 100, H: 8}
	span1 := Rect{X: 10.2, Y: 0, W: 0.3, H: 8}
	box1, nextGap, vis1 := ResolveSegmentBox(rail, span1, 0.3, 10, 2, 1, false)
	if !vis1 || box1 != (Rect{X: 10, Y: 0, W: 1, H: 8}) || !nextGap {
		t.Fatalf("narrow segment = (%+v, nextGap=%v, vis=%v), want ({10 0 1 8}, true, true)", box1, nextGap, vis1)
	}
	span2 := Rect{X: span1.X + span1.W, Y: 0, W: 10, H: 8}
	box2, nextGap2, vis2 := ResolveSegmentBox(rail, span2, 10, 0, 2, 1, nextGap)
	if !vis2 || nextGap2 || box2.X != 13 || box2.W != 8 {
		t.Fatalf("following segment = (%+v, nextGap=%v, vis=%v), want X=13 W=8 nextGap=false vis=true", box2, nextGap2, vis2)
	}
}
