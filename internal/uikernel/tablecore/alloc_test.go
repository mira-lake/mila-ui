package tablecore

import (
	"testing"
	"time"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("ColumnOrderStable", func(t *testing.T) {
		cols := []testCol{
			{id: "sel", fixed: true},
			{id: "name"},
			{id: "owner"},
			{id: "due"},
			{id: "score"},
		}
		var order ColumnOrder
		cur, _ := reconcileCols(&order, nil, cols)
		allocs := testing.AllocsPerRun(100, func() {
			if next, changed := reconcileCols(&order, cur, cols); changed || next != nil {
				t.Fatalf("unexpected change: %v %v", next, changed)
			}
		})
		if allocs != 0 {
			t.Fatalf("ColumnOrder stable Reconcile allocs = %v, want 0", allocs)
		}
	})

	t.Run("PaginationAndNotice", func(t *testing.T) {
		in := PaginationInput{Page: 3, Total: 100, HasMore: true, HasPreviousCB: true, HasNextCB: true}
		navIn := PageNavInput{Page: 5, PageCount: 50, HasOnChange: true}
		var transit [PageNavMaxTransit]PageNavTransitSlot
		var window [PageNavMaxWindow]PageNavWindowSlot
		allocs := testing.AllocsPerRun(100, func() {
			_ = ResolveCollectionNotice(10, false, false, "")
			_ = ResolvePagination(in)
			plan := ResolvePageNav(navIn, PageNavMaxWindow)
			_, _ = ResolvePageNavAction(plan, PageNavNext, 0)
			step := PlanPageNavBeltStep(3, plan.WindowStart, plan.MaxStart)
			_ = RebasePageNavBelt(12, step)
			_, _ = LayoutPageNavSlots(plan, 0, false, &transit, &window)
			_, _ = LayoutPageNavSlots(plan, -24, false, &transit, &window)
		})
		if allocs != 0 {
			t.Fatalf("pagination hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("ValueBarScaleLayoutAndRatio", func(t *testing.T) {
		values := [6]float64{10, 42.5, 0, 88, 12.2, 65}
		bounds := Rect{X: 0, Y: 0, W: 180, H: 28}
		var ratioState ValueBarRatioState
		_, _ = ratioState.Step(true, 0.5, 1, "k1", false, true)
		allocs := testing.AllocsPerRun(100, func() {
			scale := ValueBarScale(len(values), func(i int) (float64, bool) { return values[i], true })
			plan := ResolveValueBar(ValueBarInput{
				Value: 42.5, Scale: scale, AnchorEnd: true, MinHeight: 26,
			})
			_, _ = ratioState.Step(plan.HasPositiveBar, plan.TargetRatio, 1, "k1", false, true)
			track, _ := ResolveValueBarTrack(bounds, 8, false)
			_, _ = ResolveValueBarRect(track, plan, plan.TargetRatio, 1, 6)
			_ = ValueBarEase(0.45)
		})
		if allocs != 0 {
			t.Fatalf("value-bar hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("EntranceSamplingAndTemplateParse", func(t *testing.T) {
		var clock EntranceClock
		var cell EntranceCellState
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		in := EntranceSampleInput{
			RowIndex:    3,
			EntranceKey: "v1",
			Duration:    2100 * time.Millisecond,
			Stagger:     200 * time.Millisecond,
		}
		// Warm up initial generation.
		_, _ = SampleEntrance(&clock, true, &cell, base, in)

		allocs := testing.AllocsPerRun(100, func() {
			_, _ = SampleEntrance(&clock, true, &cell, base.Add(900*time.Millisecond), in)
			if _, ok := parseNumberTemplate("142.6", 142.6); !ok {
				t.Fatal("plain template rejected")
			}
			if _, ok := parseNumberTemplate("$1,234,567.89 USD", 1234567.89); !ok {
				t.Fatal("grouped template rejected")
			}
		})
		if allocs != 0 {
			t.Fatalf("entrance sampling / template parse allocs = %v, want 0", allocs)
		}

		// Settled fast path is also 0 allocs.
		_, _ = SampleEntrance(&clock, true, &cell, base.Add(5*time.Second), in)
		settledAllocs := testing.AllocsPerRun(100, func() {
			p, d := SampleEntrance(&clock, true, &cell, base.Add(6*time.Second), in)
			if p != 1 || d != 0 {
				t.Fatalf("settled sample = (%v, %v)", p, d)
			}
		})
		if settledAllocs != 0 {
			t.Fatalf("settled entrance sample allocs = %v, want 0", settledAllocs)
		}
	})
}
