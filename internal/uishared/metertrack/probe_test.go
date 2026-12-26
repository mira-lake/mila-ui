package meter

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestObserveHostDisabledAndThemeWithoutStartingIdleMotion(t *testing.T) {
	ui.TakeTurn(t)
	light, dark := theme.Theme(false), theme.Theme(true)
	scope := ui.NewSignal(light)
	disabled := ui.NewSignal(false)
	var isDisabled func() bool
	var tokens ui.Reader[*theme.Tokens]
	var writes int
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(scope).Children(func() {
			root := ui.Box().Style(s.Size(40)).Disabled(disabled)
			_, isDisabled = observeHostDisabled(root)
			tokens = paintutil.ObserveTheme(root)
			ui.Watch(func() bool { return tokens.Get().Native.Dark }, func(_, _ bool) { writes++ })
		})
	}, 200, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	writes = 0

	disabled.Set(true)
	tt.Frame()
	if !isDisabled() || tt.FrameRequested() {
		t.Fatal("disabling an idle meter scheduled a frame or missed its host state")
	}
	disabled.Set(false)
	scope.Set(dark)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("diverging theme did not queue publication")
	}
	scope.Set(light)
	tt.Frame()
	tt.Frame()
	if writes != 0 || tokens.Peek().Native.Dark {
		t.Fatalf("theme reversal caused stale writes=%d dark=%v", writes, tokens.Peek().Native.Dark)
	}
}

func referenceReserveHatchLines(r ui.Rect) [][2][2]float32 {
	var dst [][2][2]float32
	if !metercore.IsFinite32(r.X) || !metercore.IsFinite32(r.Y) || !metercore.FinitePositive32(r.W) || !metercore.FinitePositive32(r.H) {
		return dst
	}
	left, right, top, bottom := r.X+1, r.X+r.W-1, r.Y+1, r.Y+r.H-1
	height := bottom - top
	if height <= 0 || right <= left {
		return dst
	}
	for x := left - height; x < right; x += 5 {
		from, to := max(float32(0), left-x), min(height, right-x)
		if to > from {
			dst = append(dst, [2][2]float32{{x + from, bottom - from}, {x + to, bottom - to}})
		}
	}
	return dst
}

func referenceCompactionTargetAmount(key metercore.ItemKey, itemValue float64, targets []metercore.CompactionTarget) float64 {
	if key.Kind != metercore.ItemCategory || key.ID == "" || !metercore.FinitePositive(itemValue) {
		return 0
	}
	var amount float64
	for _, t := range targets {
		if t.CategoryID == key.ID && metercore.IsFinite(t.Amount) && t.Amount > 0 && t.Amount <= itemValue {
			amount = max(amount, t.Amount)
		}
	}
	return amount
}

func referenceProjectCompactionAffected(window metercore.Amount, items []metercore.TrackItem, targets []metercore.CompactionTarget, out *[metercore.WindowCells]bool) {
	*out = [metercore.WindowCells]bool{}
	if !metercore.AmountValid(window) || window.Amount <= 0 || len(targets) == 0 {
		return
	}
	winAmt := window.Amount
	start := 0.0
	for _, item := range items {
		if item.Key.Kind != metercore.ItemCategory {
			continue
		}
		val := item.Value
		if !metercore.IsFinite(val) || val < 0 {
			val = 0
		}
		if amount := referenceCompactionTargetAmount(item.Key, val, targets); amount > 0 {
			for i := range out {
				at := (float64(i) + 0.5) / metercore.WindowCells * winAmt
				if at >= start && at < start+amount {
					out[i] = true
				}
			}
		}
		start += val
	}
}

func TestClippedReserveHatchLinesBoundedAndExact(t *testing.T) {
	// 1. Bit-for-bit parity with the naive hatch geometry on normal visible rects.
	normal := ui.Rect{X: 12, Y: 8, W: 140, H: 12}
	vis := ui.Rect{X: 0, Y: 0, W: 320, H: 100}
	want := referenceReserveHatchLines(normal)
	got := clippedReserveHatchLines(nil, normal, vis)
	if len(got) != len(want) {
		t.Fatalf("normal rect parity len=%d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normal rect seg[%d]=%v, want %v", i, got[i], want[i])
		}
	}

	// 2. Ultra-wide 2^28 rect inside 320px viewport must complete with strictly viewport-bounded steps.
	ultraWide := ui.Rect{X: 0, Y: 4, W: float32(1 << 28), H: 6}
	smallVis := ui.Rect{X: 0, Y: 0, W: 320, H: 20}
	wideSegs := clippedReserveHatchLines(nil, ultraWide, smallVis)
	if len(wideSegs) == 0 || len(wideSegs) > 80 {
		t.Fatalf("ultra-wide clipped hatch produced %d segs (want 1..80)", len(wideSegs))
	}

	// 3. Extreme positive/negative coordinates and NaN/±Inf degrade safely with bounded work.
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	extremes := []struct {
		name string
		r, v ui.Rect
	}{
		{"huge_pos", ui.Rect{X: 1e20, Y: 0, W: 1e20, H: 12}, ui.Rect{X: 1e20, Y: 0, W: 320, H: 20}},
		{"huge_neg", ui.Rect{X: -1e20, Y: 0, W: 1e20, H: 12}, ui.Rect{X: -1e20, Y: 0, W: 320, H: 20}},
		{"nan_w", ui.Rect{X: 0, Y: 0, W: nan, H: 12}, smallVis},
		{"pos_inf_w", ui.Rect{X: 0, Y: 0, W: posInf, H: 12}, smallVis},
		{"neg_inf_x", ui.Rect{X: negInf, Y: 0, W: 100, H: 12}, smallVis},
		{"nan_vis", normal, ui.Rect{X: 0, Y: 0, W: nan, H: 20}},
		{"huge_viewport", ui.Rect{X: 0, Y: 0, W: float32(1 << 28), H: 6}, ui.Rect{X: 0, Y: 0, W: float32(1 << 28), H: 20}},
	}
	for _, tc := range extremes {
		segs := clippedReserveHatchLines(nil, tc.r, tc.v)
		if len(segs) > maxPatternSteps+2 {
			t.Fatalf("%s exceeded maxPatternSteps: got %d", tc.name, len(segs))
		}
	}
}

func TestClippedThresholdDashesBoundedAndExact(t *testing.T) {
	smallVis := ui.Rect{X: 0, Y: 0, W: 320, H: 200}
	// Ultra-wide full-row threshold divider (Right = 2^28) inside 320px viewport.
	m := metercore.WindowThresholdMarker{
		Kind:  metercore.ThresholdMarkerRowDivider,
		Y:     50,
		Left:  0,
		Right: float32(1 << 28),
	}
	dashes := clippedThresholdDashes(nil, m, smallVis)
	if len(dashes) == 0 || len(dashes) > 80 {
		t.Fatalf("ultra-wide threshold dashes produced %d rects (want 1..80)", len(dashes))
	}

	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	for _, tc := range []struct {
		name string
		m    metercore.WindowThresholdMarker
		v    ui.Rect
	}{
		{"huge_pos", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 10, Left: 1e20, Right: 2e20}, ui.Rect{X: 1e20, Y: 0, W: 320, H: 20}},
		{"huge_neg", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 10, Left: -2e20, Right: -1e20}, ui.Rect{X: -2e20, Y: 0, W: 320, H: 20}},
		{"nan_right", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 10, Left: 0, Right: nan}, smallVis},
		{"inf_right", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 10, Left: 0, Right: posInf}, smallVis},
		{"neg_inf_left", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 10, Left: negInf, Right: 100}, smallVis},
		{"offscreen_y", metercore.WindowThresholdMarker{Kind: metercore.ThresholdMarkerRowDivider, Y: 500, Left: 0, Right: 300}, smallVis},
		{"huge_viewport", m, ui.Rect{X: 0, Y: 0, W: float32(1 << 28), H: 200}},
	} {
		out := clippedThresholdDashes(nil, tc.m, tc.v)
		if len(out) > maxPatternSteps+4 {
			t.Fatalf("%s exceeded cap: got %d", tc.name, len(out))
		}
	}
}

func TestTrackGeomCacheLinearScalingAndReorder(t *testing.T) {
	makeProj := func(gen uint64, n int, reverse bool) *usageTrackProj {
		items := make([]metercore.TrackItem, n)
		for i := range n {
			idx := i
			if reverse {
				idx = n - 1 - i
			}
			items[i] = metercore.TrackItem{
				Key:   metercore.ItemKey{Kind: metercore.ItemCategory, ID: fmt.Sprintf("cat-%d", idx)},
				Value: float64(idx%7 + 1),
			}
		}
		var sum float64
		for _, it := range items {
			sum += it.Value
		}
		layouts := metercore.ProjectTrackLayout(nil, items, sum, false, true)
		prefixPct := make([]float32, n)
		var acc float32
		for i := range n {
			acc += layouts[i].UnclaimedBeforePercent
			prefixPct[i] = acc
			acc += layouts[i].WidthPercent
		}
		return &usageTrackProj{
			geomGen:   gen,
			data:      &usageTrackData{items: items, denominator: sum},
			layouts:   layouts,
			prefixPct: prefixPct,
		}
	}

	// Verify strictly O(N) step counts across 1k, 2k, 4k segments (not O(N^2)).
	for _, n := range []int{1000, 2000, 4000} {
		proj := makeProj(1, n, false)
		var cache trackGeomCache
		trackW := float32(400)
		for i := range n {
			x := float32(0.375) + trackW*proj.prefixPct[i]/100
			w := trackW * proj.layouts[i].WidthPercent / 100
			cache.resolve(proj, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, trackW, 1, 1.5, false)
		}
		if cache.stepCount != n {
			t.Fatalf("N=%d: expected linear stepCount=%d, got %d", n, n, cache.stepCount)
		}
	}

	// Verify offscreen leading prefix (starting draw at mid-track) still stays O(N) total.
	proj := makeProj(1, 1000, false)
	var offCache trackGeomCache
	trackW := float32(400)
	for i := 500; i < 1000; i++ {
		x := float32(0.375) + trackW*proj.prefixPct[i]/100
		w := trackW * proj.layouts[i].WidthPercent / 100
		offCache.resolve(proj, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, trackW, 1, 2, false)
	}
	if offCache.stepCount != 1000 {
		t.Fatalf("offscreen prefix: expected total stepCount=1000, got %d", offCache.stepCount)
	}

	// Verify same-length reorder (new geomGen) discards stale cellRects instead of reusing them.
	p1 := makeProj(1, 4, false)
	p2 := makeProj(2, 4, true)
	var reorderCache trackGeomCache
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		for i := range 4 {
			x := float32(0.375) + 200*p1.prefixPct[i]/100
			w := 200 * p1.layouts[i].WidthPercent / 100
			reorderCache.resolve(p1, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, 200, 1, scale, false)
		}
		// Now resolve reordered p2 with same length=4: must match fresh cache bit-for-bit!
		var fresh trackGeomCache
		for i := range 4 {
			x := float32(0.375) + 200*p2.prefixPct[i]/100
			w := 200 * p2.layouts[i].WidthPercent / 100
			rect := metercore.Rect{X: x, Y: 0, W: w, H: 8}
			gotBox, gotVis := reorderCache.resolve(p2, i, rect, 200, 1, scale, false)
			wantBox, wantVis := fresh.resolve(p2, i, rect, 200, 1, scale, false)
			if gotBox != wantBox || gotVis != wantVis {
				t.Fatalf("scale=%v idx=%d: reorder cache reused stale rect: got=(%v,%v) want=(%v,%v)",
					scale, i, gotBox, gotVis, wantBox, wantVis)
			}
		}
	}
}

func TestCompactionTargetIndexLinearScalingAndParity(t *testing.T) {
	// 1. Exact parity with metercore.CompactionTargetAmount & ProjectCompactionAffected
	// including duplicates, out-of-bounds, non-finite values, and duplicate IDs.
	items := []metercore.TrackItem{
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "a"}, Value: 30},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "b"}, Value: 40},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "dup", Fallback: 1}, Value: 10},
		{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "dup", Fallback: 2}, Value: 25},
		{Key: metercore.ItemKey{Kind: metercore.ItemReserve}, Value: 15},
	}
	targets := []ContextCompactionTarget{
		{CategoryID: "a", Amount: 5},
		{CategoryID: "a", Amount: 20},
		{CategoryID: "a", Amount: 999}, // out of bounds -> must be ignored
		{CategoryID: "a", Amount: math.NaN()},
		{CategoryID: "b", Amount: math.Inf(1)},
		{CategoryID: "b", Amount: -4},
		{CategoryID: "b", Amount: 12},
		{CategoryID: "dup", Amount: 8},
		{CategoryID: "dup", Amount: 18}, // valid for ordinal 1 (25), out-of-bounds for ordinal 0 (10)
		{CategoryID: "missing", Amount: 10},
	}
	coreTargets := make([]metercore.CompactionTarget, len(targets))
	for i, target := range targets {
		coreTargets[i] = metercore.CompactionTarget(target)
	}
	ix := buildCompactionTargetIndex(items, targets)
	for _, it := range items {
		got := ix.amountFor(it)
		want := referenceCompactionTargetAmount(it.Key, it.Value, coreTargets)
		if got != want {
			t.Fatalf("item %+v: amountFor=%v, want %v", it.Key, got, want)
		}
	}
	var gotAff, wantAff [metercore.WindowCells]bool
	win := metercore.Amount{Known: true, Amount: 120}
	projectCompactionAffectedLinear(win, items, ix, &gotAff)
	referenceProjectCompactionAffected(win, items, coreTargets, &wantAff)
	if gotAff != wantAff {
		t.Fatalf("projectCompactionAffectedLinear mismatch with metercore")
	}

	// 2. Large-scale 1k / 2k / 4k categories & targets must complete linearly with zero per-lookup allocs.
	for _, n := range []int{1000, 2000, 4000} {
		bigItems := make([]metercore.TrackItem, n)
		bigTargets := make([]ContextCompactionTarget, n)
		for i := range n {
			id := fmt.Sprintf("c%d", i)
			bigItems[i] = metercore.TrackItem{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: id}, Value: 10}
			bigTargets[i] = ContextCompactionTarget{CategoryID: id, Amount: 5}
		}
		bigIx := buildCompactionTargetIndex(bigItems, bigTargets)
		var aff [metercore.WindowCells]bool
		projectCompactionAffectedLinear(metercore.Amount{Known: true, Amount: float64(n * 10)}, bigItems, bigIx, &aff)
		allocs := testing.AllocsPerRun(100, func() {
			_ = bigIx.amountFor(bigItems[n/2])
		})
		if allocs != 0 {
			t.Fatalf("N=%d: amountFor allocated %.1f times per call, want 0", n, allocs)
		}
	}
}

func TestCompactionMatchesCellOwnershipAtCategoryBoundary(t *testing.T) {
	for _, tc := range []struct{ total, cut float64 }{{128000, 64320}, {400, 29}} {
		window := metercore.Amount{Known: true, Amount: tc.total}
		items := []metercore.TrackItem{
			{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "a"}, Value: tc.cut},
			{Key: metercore.ItemKey{Kind: metercore.ItemCategory, ID: "b"}, Value: tc.total - tc.cut},
		}
		var slots [metercore.WindowCells]metercore.WindowCellSlot
		metercore.ProjectWindowCells(window, items, &slots)
		for _, item := range items {
			targets := []ContextCompactionTarget{{CategoryID: item.Key.ID, Amount: item.Value}}
			var affected [metercore.WindowCells]bool
			projectCompactionAffectedLinear(window, items, buildCompactionTargetIndex(items, targets), &affected)
			for i, slot := range slots {
				if affected[i] != (slot.Key == item.Key) {
					t.Errorf("window %g cell %d owned by %q, compacting %q: affected=%v", tc.total, i, slot.Key.ID, item.Key.ID, affected[i])
				}
			}
		}
	}
}
