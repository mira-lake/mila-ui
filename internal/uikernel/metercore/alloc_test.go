package metercore

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("PlanUsageMeter", func(t *testing.T) {
		segs := []UsageSegmentInput{
			{ID: "sys", Label: "System", Value: 20},
			{ID: "msg", Label: "Messages", Value: 50},
			{ID: "tools", Label: "Tools", Value: 10},
		}
		buf := make([]TrackItem, 0, 8)
		seen := make(map[string]struct{}, 8)
		plan := PlanUsageMeter(buf, seen, 80, 100, 0.9, false, segs, "Used", "Free")
		buf = plan.Items
		allocs := testing.AllocsPerRun(50, func() {
			p := PlanUsageMeter(buf, seen, 80, 100, 0.9, false, segs, "Used", "Free")
			buf = p.Items
		})
		if allocs != 0 {
			t.Fatalf("PlanUsageMeter steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ProjectTrackLayoutAndSegmentBox", func(t *testing.T) {
		items := []TrackItem{
			{Key: ItemKey{ID: "a"}, Value: 25},
			{Key: ItemKey{ID: "b"}, Value: 45},
			{Key: ItemKey{Kind: ItemFree}, Value: 20},
			{Key: ItemKey{Kind: ItemReserve}, Value: 10},
		}
		rail := Rect{X: 0, Y: 0, W: 300, H: 8}
		layouts := make([]TrackSegmentLayout, 0, 8)
		allocs := testing.AllocsPerRun(50, func() {
			layouts = ProjectTrackLayout(layouts, items, 100, true, true)
			x := rail.X
			lead := false
			for i := range items {
				w := rail.W * (layouts[i].WidthPercent / 100)
				_, lead, _ = ResolveSegmentBox(rail, Rect{X: x, Y: rail.Y, W: w, H: rail.H}, items[i].Value, layouts[i].RestAfter, 1.5, 2, lead)
				x += w
			}
		})
		if allocs != 0 {
			t.Fatalf("track projection steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ProjectWindowCells", func(t *testing.T) {
		items := []TrackItem{
			{Key: ItemKey{ID: "a", Kind: ItemCategory}, Value: 20},
			{Key: ItemKey{ID: "b", Kind: ItemCategory}, Value: 40},
			{Key: ItemKey{Kind: ItemFree}, Value: 25},
			{Key: ItemKey{Kind: ItemReserve}, Value: 15},
		}
		win := Amount{Known: true, Amount: 100}
		var slots [WindowCells]WindowCellSlot
		allocs := testing.AllocsPerRun(50, func() {
			ProjectWindowCells(win, items, &slots)
		})
		if allocs != 0 {
			t.Fatalf("grid projection steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlanContextUsageAndCapacityScratchReuse", func(t *testing.T) {
		// Preformatted snapshot with non-comparable categories exercises zero
		// container/map/slice allocations in steady state.
		zeroSnap := ContextSnapshotInput{
			Used:   Amount{Known: true, Amount: 60, Text: "60"},
			Window: Amount{Known: true, Amount: 100, Text: "100"},
			Categories: []ContextCategoryInput{
				{ID: "a", Name: "A", Value: Amount{Known: true, Amount: 20, Text: "20"}},
				{ID: "b", Name: "B", Value: Amount{Known: true, Amount: 40, Text: "40"}},
			},
		}
		uLabels := ContextUsageLabels{Used: "Used", Free: "Free", Reserve: "Reserve"}
		cLabels := CapacityLabels{Used: "Used", Available: "Available", Reserve: "Reserve"}
		var uScratch ContextUsageScratch
		var cScratch CapacityScratch
		// Warm up scratch buffers.
		_ = PlanContextUsage(&uScratch, zeroSnap, nil, uLabels)
		_ = PlanContextCapacity(&cScratch, zeroSnap, nil, 0.6, true, cLabels)

		zeroAllocs := testing.AllocsPerRun(50, func() {
			_ = PlanContextUsage(&uScratch, zeroSnap, nil, uLabels)
			_ = PlanContextCapacity(&cScratch, zeroSnap, nil, 0.6, true, cLabels)
		})
		if zeroAllocs != 0 {
			t.Fatalf("context planning with reused scratch allocs = %v, want 0", zeroAllocs)
		}

		// Comparable snapshot with budget allocates only formatted percent strings
		// (bounded, never growing containers across repeated frames).
		compSnap := zeroSnap
		compSnap.CategoriesComparable = true
		compSnap.Remaining = Amount{Known: true, Amount: 25, Text: "25"}
		buf := Amount{Known: true, Amount: 15, Text: "15"}
		_ = PlanContextUsage(&uScratch, compSnap, &buf, uLabels)
		boundedAllocs := testing.AllocsPerRun(50, func() {
			_ = PlanContextUsage(&uScratch, compSnap, &buf, uLabels)
		})
		if boundedAllocs > 4 {
			t.Fatalf("PlanContextUsage comparable steady-state allocs = %v, want <= 4", boundedAllocs)
		}
	})

	t.Run("SampleWaveArcAndRingVertices", func(t *testing.T) {
		var samples [WaveSampleCount][2]float32
		var ringVerts [RingSweepPieces + 1][2]float32
		arcBuf := make([][2]float32, 0, 128)
		box := Rect{X: 4, Y: 4, W: 28, H: 28}
		allocs := testing.AllocsPerRun(50, func() {
			SampleWave(&samples, box, 0.6, 0.55, 1.5)
			arcBuf = SampleArc(arcBuf, 18, 18, 14, -1.5, 3.0, false)
			RingSweepVertices(8, 8, 7, 0.5, RingSweepArcRadians, &ringVerts)
		})
		if allocs != 0 {
			t.Fatalf("wave/arc/ring sampling steady-state allocs = %v, want 0", allocs)
		}
	})

	t.Run("ResolveRailPoolsAndOccurrenceKeys", func(t *testing.T) {
		inputs := []RailPoolInput{
			{ID: "pool-a"},
			{ID: "pool-b"},
			{ID: "pool-c"},
			{ID: "pool-d"},
		}
		ids := []string{"g1", "g2", "g3", "g4"}
		resolved := make([]ResolvedRailPool, 0, 8)
		reserved := make(map[string]int, 8)
		occKeys := make([]OccurrenceKey, 0, 8)
		occSeen := make(map[string]int, 8)
		resolved, reserved = ResolveRailPools(resolved, reserved, inputs)
		occKeys, occSeen = ResolveOccurrenceKeys(occKeys, occSeen, ids)

		allocs := testing.AllocsPerRun(50, func() {
			resolved, reserved = ResolveRailPools(resolved, reserved, inputs)
			occKeys, occSeen = ResolveOccurrenceKeys(occKeys, occSeen, ids)
		})
		if allocs != 0 {
			t.Fatalf("rail/occurrence resolution steady-state allocs = %v, want 0", allocs)
		}
	})
}

func fallbackSnapshot(n int, comparable bool) ContextSnapshotInput {
	v := ContextSnapshotInput{Used: Amount{Known: true, Amount: 50, Text: "50"}, Window: Amount{Known: true, Amount: 100}, CategoriesComparable: comparable, Categories: make([]ContextCategoryInput, n)}
	for i := range v.Categories {
		v.Categories[i] = ContextCategoryInput{ID: strconv.Itoa(i), Name: "Category", Percent: "10%", Value: Amount{Known: true, Amount: 12345}}
	}
	return v
}

func TestFallbackTrackCosts(t *testing.T) {
	for _, comparable := range []bool{false, true} {
		v := fallbackSnapshot(8, comparable)
		var s ContextUsageScratch
		if n := testing.AllocsPerRun(20, func() { PlanContextUsage(&s, v, nil, ContextUsageLabels{}) }); n != 0 {
			t.Errorf("comparable=%v: discarded amounts cost %v allocations", comparable, n)
		}
		for _, items := range [][]TrackItem{s.Items, PlanContextCapacity(nil, v, nil, 0.5, true, CapacityLabels{}).Items} {
			if len(items) != 1 || cap(items) > 3 {
				t.Errorf("aggregate items len=%d cap=%d", len(items), cap(items))
			}
		}
	}
}

func TestCompactLabelsAllocations(t *testing.T) {
	long := "  " + strings.Repeat("x", 1<<20) + "  "
	if n := testing.AllocsPerRun(5, func() {
		if ShortBadgeText(long) != "xx" {
			t.Fatal("wrong prefix")
		}
	}); n > 1 {
		t.Errorf("long badge allocations = %v", n)
	}
	if n := testing.AllocsPerRun(10, func() { ProjectWindow(WindowInput{Remaining: 65}, 0, 0, DisplayUsed) }); n > 2 {
		t.Errorf("window allocations = %v", n)
	}
}

func BenchmarkProjection(b *testing.B) {
	for _, comparable := range []bool{false, true} {
		b.Run("UsageComparable="+strconv.FormatBool(comparable), func(b *testing.B) {
			v := fallbackSnapshot(1000, comparable)
			var s ContextUsageScratch
			PlanContextUsage(&s, v, nil, ContextUsageLabels{})
			for b.Loop() {
				PlanContextUsage(&s, v, nil, ContextUsageLabels{})
			}
		})
	}
	b.Run("Capacity", func(b *testing.B) {
		v := fallbackSnapshot(10000, false)
		for i := range v.Categories {
			v.Categories[i].Value.Text = "12345"
		}
		v.Remaining = Amount{Known: true, Amount: 40, Text: "40"}
		buf := Amount{Known: true, Amount: 10, Text: "10"}
		for b.Loop() {
			PlanContextCapacity(nil, v, &buf, .5, true, CapacityLabels{})
		}
	})
	b.Run("Window", func(b *testing.B) {
		for b.Loop() {
			ProjectWindow(WindowInput{Remaining: 65}, 0, 0, DisplayUsed)
		}
	})
	b.Run("Badge", func(b *testing.B) {
		long := strings.Repeat("x", 1<<20)
		for b.Loop() {
			ShortBadgeText(long)
		}
	})
	b.Run("ReuseKeys", func(b *testing.B) {
		ids := []string{"a", "b", "c", "d"}
		keys, seen := ResolveOccurrenceKeys(nil, nil, ids)
		for b.Loop() {
			keys, seen = ResolveOccurrenceKeys(keys, seen, ids[:1])
			keys, seen = ResolveOccurrenceKeys(keys, seen, ids)
		}
	})
	b.Run("UnknownRipple", func(b *testing.B) {
		now := time.Unix(1, 0)
		var r RippleState
		secondary := float32(.4)
		frames := 0
		for b.Loop() {
			secondary = 1 - secondary
			if _, _, active := r.Step(now, 720*time.Millisecond, 0, secondary, false, true); active {
				frames++
			}
		}
		b.ReportMetric(float64(frames)/float64(b.N), "requests/op")
	})
}
