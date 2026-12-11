package metercore_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("PlanUsageMeter", func(t *testing.T) {
		segs := []metercore.UsageSegmentInput{
			{ID: "sys", Label: "System", Value: 20},
			{ID: "msg", Label: "Messages", Value: 50},
			{ID: "tools", Label: "Tools", Value: 10},
		}
		buf := make([]metercore.TrackItem, 0, 8)
		seen := make(map[string]struct{}, 8)
		plan := metercore.PlanUsageMeter(buf, seen, 80, 100, 0.9, false, segs, "Used", "Free")
		buf = plan.Items
		allocs := testing.AllocsPerRun(50, func() {
			p := metercore.PlanUsageMeter(buf, seen, 80, 100, 0.9, false, segs, "Used", "Free")
			buf = p.Items
		})
		if allocs != 0 {
			t.Fatalf("PlanUsageMeter steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ProjectTrackLayoutAndSegmentBox", func(t *testing.T) {
		items := []metercore.TrackItem{
			{Key: metercore.ItemKey{ID: "a"}, Value: 25},
			{Key: metercore.ItemKey{ID: "b"}, Value: 45},
			{Key: metercore.ItemKey{Kind: metercore.ItemFree}, Value: 20},
			{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 10},
		}
		rail := metercore.Rect{X: 0, Y: 0, W: 300, H: 8}
		layouts := make([]metercore.TrackSegmentLayout, 0, 8)
		hatch := make([][2][2]float32, 0, 32)
		allocs := testing.AllocsPerRun(50, func() {
			layouts = metercore.ProjectTrackLayout(layouts, items, 100, true, true)
			x := rail.X
			lead := false
			for i := range items {
				w := rail.W * (layouts[i].WidthPercent / 100)
				_, lead, _ = metercore.ResolveSegmentBox(rail, metercore.Rect{X: x, Y: rail.Y, W: w, H: rail.H}, items[i].Value, layouts[i].RestAfter, 1.5, 2, lead)
				x += w
			}
			hatch = metercore.ReserveHatchLines(hatch, metercore.Rect{X: 0, Y: 0, W: 30, H: 8})
		})
		if allocs != 0 {
			t.Fatalf("track projection steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ProjectWindowCellsAndCompactionAffected", func(t *testing.T) {
		items := []metercore.TrackItem{
			{Key: metercore.ItemKey{ID: "a", Kind: metercore.ItemCategory}, Value: 20},
			{Key: metercore.ItemKey{ID: "b", Kind: metercore.ItemCategory}, Value: 40},
			{Key: metercore.ItemKey{Kind: metercore.ItemFree}, Value: 25},
			{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 15},
		}
		win := metercore.Amount{Known: true, Amount: 100}
		targets := []metercore.CompactionTarget{{CategoryID: "b", Amount: 10}}
		var slots [metercore.WindowCells]metercore.WindowCellSlot
		var affected [metercore.WindowCells]bool
		allocs := testing.AllocsPerRun(50, func() {
			metercore.ProjectWindowCells(win, items, &slots)
			metercore.ProjectCompactionAffected(win, items, targets, &affected)
		})
		if allocs != 0 {
			t.Fatalf("grid/compaction projection steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlanContextUsageAndCapacityScratchReuse", func(t *testing.T) {
		// Preformatted snapshot with non-comparable categories exercises zero
		// container/map/slice allocations in steady state.
		zeroSnap := metercore.ContextSnapshotInput{
			Used:   metercore.Amount{Known: true, Amount: 60, Text: "60"},
			Window: metercore.Amount{Known: true, Amount: 100, Text: "100"},
			Categories: []metercore.ContextCategoryInput{
				{ID: "a", Name: "A", Value: metercore.Amount{Known: true, Amount: 20, Text: "20"}},
				{ID: "b", Name: "B", Value: metercore.Amount{Known: true, Amount: 40, Text: "40"}},
			},
		}
		uLabels := metercore.ContextUsageLabels{Used: "Used", Free: "Free", Reserve: "Reserve"}
		cLabels := metercore.CapacityLabels{Used: "Used", Available: "Available", Reserve: "Reserve"}
		var uScratch metercore.ContextUsageScratch
		var cScratch metercore.CapacityScratch
		// Warm up scratch buffers.
		_ = metercore.PlanContextUsage(&uScratch, zeroSnap, nil, uLabels)
		_ = metercore.PlanContextCapacity(&cScratch, zeroSnap, nil, 0.6, true, cLabels)

		zeroAllocs := testing.AllocsPerRun(50, func() {
			_ = metercore.PlanContextUsage(&uScratch, zeroSnap, nil, uLabels)
			_ = metercore.PlanContextCapacity(&cScratch, zeroSnap, nil, 0.6, true, cLabels)
		})
		if zeroAllocs != 0 {
			t.Fatalf("context planning with reused scratch allocs = %v, want 0", zeroAllocs)
		}

		// Comparable snapshot with budget allocates only formatted percent strings
		// (bounded, never growing containers across repeated frames).
		compSnap := zeroSnap
		compSnap.CategoriesComparable = true
		compSnap.Remaining = metercore.Amount{Known: true, Amount: 25, Text: "25"}
		buf := metercore.Amount{Known: true, Amount: 15, Text: "15"}
		_ = metercore.PlanContextUsage(&uScratch, compSnap, &buf, uLabels)
		boundedAllocs := testing.AllocsPerRun(50, func() {
			_ = metercore.PlanContextUsage(&uScratch, compSnap, &buf, uLabels)
		})
		if boundedAllocs > 4 {
			t.Fatalf("PlanContextUsage comparable steady-state allocs = %v, want <= 4", boundedAllocs)
		}
	})

	t.Run("SampleWaveArcAndRingVertices", func(t *testing.T) {
		var samples [metercore.WaveSampleCount][2]float32
		var ringVerts [metercore.RingSweepPieces + 1][2]float32
		arcBuf := make([][2]float32, 0, 128)
		box := metercore.Rect{X: 4, Y: 4, W: 28, H: 28}
		allocs := testing.AllocsPerRun(50, func() {
			metercore.SampleWave(&samples, box, 0.6, 0.55, 1.5)
			arcBuf = metercore.SampleArc(arcBuf, 18, 18, 14, -1.5, 3.0, false)
			metercore.RingSweepVertices(8, 8, 7, 0.5, metercore.RingSweepArcRadians, &ringVerts)
		})
		if allocs != 0 {
			t.Fatalf("wave/arc/ring sampling steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ResolveRailPoolsAndOccurrenceKeys", func(t *testing.T) {
		inputs := []metercore.RailPoolInput{
			{ID: "pool-a"},
			{ID: "pool-b"},
			{ID: "pool-c"},
			{ID: "pool-d"},
		}
		ids := []string{"g1", "g2", "g3", "g4"}
		resolved := make([]metercore.ResolvedRailPool, 0, 8)
		reserved := make(map[string]int, 8)
		occKeys := make([]metercore.OccurrenceKey, 0, 8)
		occSeen := make(map[string]int, 8)
		resolved, reserved = metercore.ResolveRailPools(resolved, reserved, inputs)
		occKeys, occSeen = metercore.ResolveOccurrenceKeys(occKeys, occSeen, ids)

		allocs := testing.AllocsPerRun(50, func() {
			resolved, reserved = metercore.ResolveRailPools(resolved, reserved, inputs)
			occKeys, occSeen = metercore.ResolveOccurrenceKeys(occKeys, occSeen, ids)
		})
		if allocs != 0 {
			t.Fatalf("rail/occurrence resolution steady-state allocs = %v, want 0", allocs)
		}
	})
}
