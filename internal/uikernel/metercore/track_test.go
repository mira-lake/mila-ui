package metercore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestInspectionStateTransitions(t *testing.T) {
	items := []metercore.TrackItem{
		{Key: metercore.ItemKey{ID: "a"}, Value: 30},
		{Key: metercore.ItemKey{ID: "b"}, Value: 70},
	}
	var st metercore.InspectionState
	if st.HasPinned() || st.IsPinned(items[0].Key) {
		t.Fatal("initial state should not be pinned")
	}
	if idx := st.Active(items, -1, -1); idx != -1 {
		t.Fatalf("idle active = %d, want -1", idx)
	}

	// Toggle pin on/off and check pinned fallback.
	st.Toggle(items[1].Key)
	if k, ok := st.Pinned(); !ok || k != items[1].Key || !st.IsPinned(items[1].Key) {
		t.Fatalf("expected item b pinned, got (%+v, %v)", k, ok)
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
	if got := metercore.TrackRadius(16, 4); got != 4 {
		t.Fatalf("TrackRadius(16, 4) = %v", got)
	}
	if got := metercore.TrackRadius(6, 8); got != 3 {
		t.Fatalf("TrackRadius(6, 8) = %v", got)
	}
	if got := metercore.TrackRadius(0, 4); got != 0 {
		t.Fatalf("TrackRadius(0, 4) = %v", got)
	}
	if got := metercore.TrackRadius(10, -2); got != 0 {
		t.Fatalf("TrackRadius(10, -2) = %v", got)
	}
	if got := metercore.MarkHeight(0); got != 0 {
		t.Fatalf("MarkHeight(0) = %v", got)
	}
	compact := metercore.BarGeometry(true, 6, 16)
	regular := metercore.BarGeometry(false, 6, 16)
	if compact.Track != 6 || compact.Lane != 14 || compact.Mark != 12 {
		t.Fatalf("compact BarGeometry = %+v", compact)
	}
	if regular.Track != 16 || regular.Lane != 28 || regular.Mark != 24 {
		t.Fatalf("regular BarGeometry = %+v", regular)
	}

	rail := metercore.Rect{X: 10, Y: 20, W: 200, H: 8}
	for _, share := range []float64{0, 0.5, 1} {
		cut, mark, ok := metercore.ComputeReferenceMark(rail, share, 16, 2)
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
	if _, _, ok := metercore.ComputeReferenceMark(metercore.Rect{W: 0, H: 8}, 0.5, 16, 1); ok {
		t.Fatal("zero-width rail accepted")
	}
	if _, _, ok := metercore.ComputeReferenceMark(rail, math.NaN(), 16, 1); ok {
		t.Fatal("NaN share accepted")
	}
	if _, _, ok := metercore.ComputeReferenceMark(rail, 0.5, 16, 0); !ok {
		t.Fatal("zero scale should fallback to 1")
	}
}

func TestProjectTrackLayoutAndSegmentGutter(t *testing.T) {
	items := []metercore.TrackItem{
		{Key: metercore.ItemKey{ID: "a", Kind: metercore.ItemCategory}, Value: 20},
		{Key: metercore.ItemKey{ID: "zero", Kind: metercore.ItemCategory}, Value: 0},
		{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 15},
	}
	layouts := metercore.ProjectTrackLayout(nil, items, 100, true, true)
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
		got := metercore.ProjectTrackLayout(layouts, items, badDenom, false, true)
		if len(got) != len(items) {
			t.Fatalf("ProjectTrackLayout(denom=%v) len = %d, want %d", badDenom, len(got), len(items))
		}
		for i, entry := range got {
			if entry != (metercore.TrackSegmentLayout{}) {
				t.Fatalf("ProjectTrackLayout(denom=%v)[%d] = %+v, want zero", badDenom, i, entry)
			}
		}
	}

	// Narrow segment preserves its pixel and hands leading gutter to neighbor.
	rail := metercore.Rect{X: 0, Y: 0, W: 200, H: 8}
	box1, lead1, vis1 := metercore.ResolveSegmentBox(rail, metercore.Rect{X: 0, Y: 0, W: 1, H: 8}, 1, 99, 2, 1, false)
	if !vis1 || box1.W != 1 || !lead1 {
		t.Fatalf("narrow segment box = (%+v, lead=%v, vis=%v)", box1, lead1, vis1)
	}
	box2, lead2, vis2 := metercore.ResolveSegmentBox(rail, metercore.Rect{X: 1, Y: 0, W: 50, H: 8}, 50, 49, 2, 1, lead1)
	if !vis2 || box2.X != 3 || box2.W != 46 || lead2 {
		t.Fatalf("neighbor segment box = (%+v, lead=%v, vis=%v)", box2, lead2, vis2)
	}
	if _, _, vis := metercore.ResolveSegmentBox(rail, metercore.Rect{X: 0, Y: 0, W: 0, H: 8}, 10, 10, 2, 1, false); vis {
		t.Fatal("zero-width span should not be visible")
	}

	// Zero gapDIP enforces a 1-device-pixel gutter floor matching 0.10 semantics.
	for _, scale := range []float32{1, 1.5, 2} {
		span := metercore.Rect{X: 0, Y: 0, W: 20, H: 8}
		box, lead, vis := metercore.ResolveSegmentBox(rail, span, 20, 80, 0, scale, false)
		wantW := (float32(math.Round(float64(20*scale))) - 1) / scale
		if !vis || lead || math.Abs(float64(box.W-wantW)) > 1e-5 {
			t.Fatalf("zero-gap floor at scale %v: box=%+v lead=%v vis=%v, want W=%v", scale, box, lead, vis, wantW)
		}
	}

	// Reserve hatch lines.
	lines := metercore.ReserveHatchLines(nil, metercore.Rect{X: 0, Y: 0, W: 20, H: 10})
	if len(lines) == 0 {
		t.Fatal("expected non-empty hatch lines")
	}
	if empty := metercore.ReserveHatchLines(lines, metercore.Rect{X: 0, Y: 0, W: 1, H: 1}); len(empty) != 0 {
		t.Fatalf("tiny rect produced %d hatch lines", len(empty))
	}
}

func TestPlanUsageMeter(t *testing.T) {
	seen := make(map[string]struct{})
	segs := []metercore.UsageSegmentInput{
		{ID: "a", Label: "A", Value: 40},
		{ID: "b", Label: "B", Value: 60},
	}
	plan := metercore.PlanUsageMeter(nil, seen, 100, 120, 0.8, false, segs, "Used", "Free")
	if !plan.Classification.Valid || plan.Classification.Severity != metercore.UsageNear || !plan.Validation.Comparable {
		t.Fatalf("unexpected valid plan: %+v", plan)
	}
	if len(plan.Items) != 3 || plan.Denominator != 120 {
		t.Fatalf("unexpected items/denom: len=%d denom=%v", len(plan.Items), plan.Denominator)
	}

	// Duplicate ID keeps aligned=true, comparable=false, falls back to aggregate Used+Free.
	dupSegs := []metercore.UsageSegmentInput{
		{ID: "a", Label: "A1", Value: 40},
		{ID: "a", Label: "A2", Value: 60},
	}
	dupPlan := metercore.PlanUsageMeter(plan.Items, seen, 100, 120, 0.9, false, dupSegs, "Used", "Free")
	if !dupPlan.Validation.Aligned || dupPlan.Validation.IDsValid || dupPlan.Validation.Comparable || len(dupPlan.Items) != 2 {
		t.Fatalf("unexpected duplicate-ID plan: %+v", dupPlan)
	}

	// Negative segment value invalidates alignment.
	badSegs := []metercore.UsageSegmentInput{{ID: "a", Value: -5}}
	badVal := metercore.ValidateUsageSegments(badSegs, 10, nil)
	if badVal.Aligned || badVal.Comparable {
		t.Fatalf("negative segment accepted: %+v", badVal)
	}
	if v := metercore.ValidateUsageSegments(segs, -1, nil); v.Aligned || v.Comparable {
		t.Fatalf("negative used accepted: %+v", v)
	}

	// Unknown returns empty items.
	unk := metercore.PlanUsageMeter(dupPlan.Items, seen, 10, 100, 0.9, true, segs, "Used", "Free")
	if unk.Classification.Valid || len(unk.Items) != 0 {
		t.Fatalf("unknown usage plan = %+v", unk)
	}
}
