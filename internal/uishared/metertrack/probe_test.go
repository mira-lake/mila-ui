package metertrack

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
			_, isDisabled = mount.ObserveHostDisabled(root)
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
		if len(segs) > MaxPatternSteps+2 {
			t.Fatalf("%s exceeded MaxPatternSteps: got %d", tc.name, len(segs))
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
			data:      &Data{Items: items, Denominator: sum},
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
			cache.resolve(proj, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, .375, trackW, 1, 1.5, false)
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
		offCache.resolve(proj, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, .375, trackW, 1, 2, false)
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
			reorderCache.resolve(p1, i, metercore.Rect{X: x, Y: 0, W: w, H: 8}, .375, 200, 1, scale, false)
		}
		// Now resolve reordered p2 with same length=4: must match fresh cache bit-for-bit!
		var fresh trackGeomCache
		for i := range 4 {
			x := float32(0.375) + 200*p2.prefixPct[i]/100
			w := 200 * p2.layouts[i].WidthPercent / 100
			rect := metercore.Rect{X: x, Y: 0, W: w, H: 8}
			gotBox, gotVis := reorderCache.resolve(p2, i, rect, .375, 200, 1, scale, false)
			wantBox, wantVis := fresh.resolve(p2, i, rect, .375, 200, 1, scale, false)
			if gotBox != wantBox || gotVis != wantVis {
				t.Fatalf("scale=%v idx=%d: reorder cache reused stale rect: got=(%v,%v) want=(%v,%v)",
					scale, i, gotBox, gotVis, wantBox, wantVis)
			}
		}
	}
}

func TestTrackGeomPartialPaint(t *testing.T) {
	items := []metercore.TrackItem{{Value: 1.4}, {Value: 8.6}}
	p := &usageTrackProj{geomGen: 1, data: &Data{Items: items}, layouts: metercore.ProjectTrackLayout(nil, items, 10, false, true), prefixPct: []float32{0, 14}}
	for _, rtl := range []bool{false, true} {
		for _, scale := range []float32{1, 1.25} {
			draw := func(g *trackGeomCache, i int, offset, w float32) metercore.Rect {
				x := offset
				if i == 1 {
					x += 1.4
				}
				if rtl {
					x = 10 - x - w
				}
				origin := offset / scale
				if rtl {
					origin = -origin
				}
				r, _ := g.resolve(p, i, metercore.Rect{X: x / scale, W: w / scale, H: 8}, origin, 10/scale, 1/scale, scale, rtl)
				return r
			}
			var g, fresh trackGeomCache
			draw(&g, 0, 0, 1.4)
			draw(&g, 1, 0, 8.6)
			if got, want := draw(&g, 1, .2, 8.6), draw(&fresh, 1, .2, 8.6); got != want {
				t.Errorf("rtl=%v scale=%v shifted %v want %v", rtl, scale, got, want)
			}
			var late, ordered trackGeomCache
			draw(&late, 1, 0, 8.6)
			draw(&late, 0, 0, 1.8)
			draw(&ordered, 0, 0, 1.8)
			if got, want := draw(&late, 1, 0, 8.6), draw(&ordered, 1, 0, 8.6); got != want {
				t.Errorf("rtl=%v scale=%v late %v want %v", rtl, scale, got, want)
			}
		}
	}
}
