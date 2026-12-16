package chartcore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
)

func FuzzLinearScale(f *testing.F) {
	f.Add(0.0, 100.0, 42.0, 5)
	f.Add(-1e307, 1e307, 1.0, 4)
	f.Add(1e-320, 1e-310, 5e-315, 4)
	f.Add(math.NaN(), math.Inf(1), math.Inf(-1), -3)
	f.Add(1e307, math.Nextafter(1e307, math.Inf(1)), 1e307, 1000000)
	f.Add(-100.0, -1.0, -10.0, 6)
	f.Add(0.0, 0.0, 0.0, 4)

	f.Fuzz(func(t *testing.T, lo, hi, v float64, count int) {
		lin := chartcore.NewLinear(lo, hi)
		_ = lin.At(v)
		_ = lin.Span(lo, v)
		nice := lin.Nice(count)
		_ = nice.Ticks(count)
		clamped := chartcore.Linear{Lo: lo, Hi: hi, Clamp: true}
		if at := clamped.At(v); !math.IsNaN(float64(at)) && (at < 0 || at > 1) {
			t.Fatalf("clamped Linear.At(%g) out of [0,1]: %g", v, at)
		}
		var rng chartcore.Range
		var hasRange bool
		if chartcore.IsFinite(lo) && chartcore.IsFinite(hi) && lo < hi {
			cand := chartcore.Range{Min: lo, Max: hi}
			if chartcore.ValidRange(cand, true) {
				rng, hasRange = cand, true
			}
		}
		if chartcore.IsFinite(lo) && chartcore.IsFinite(hi) && lo <= hi {
			_, ticks := chartcore.FinishLinearScale(lo, hi, rng, hasRange, nil)
			if len(ticks) == 0 {
				t.Fatalf("FinishLinearScale(%g, %g) returned 0 ticks", lo, hi)
			}
		}
	})
}

func FuzzSegmentedBarLayout(f *testing.F) {
	f.Add(500.0, 2.0, 0.2, 0.0, 0.0, 600.0, float32(200), uint8(1))
	f.Add(1e307, 1.0, 0.0, 0.0, 0.0, 1e307, float32(120), uint8(1))
	f.Add(-100.0, -0.01, 50.0, 0.5, -150.0, 100.0, float32(180), uint8(1))
	f.Add(0.0, 0.0, 0.0, 0.0, -10.0, 10.0, float32(100), uint8(1))
	f.Add(1e-310, 1e-310, 1e-310, 0.0, 0.0, 1.0, float32(80), uint8(2))
	f.Add(math.NaN(), math.Inf(1), -1e307, 1e307, -1.0, 1.0, float32(0), uint8(1))

	f.Fuzz(func(t *testing.T, v0, v1, v2, v3, domLo, domHi float64, extent float32, modeRaw uint8) {
		mode := chartcore.BarMode(modeRaw % 3)
		if mode == chartcore.BarGrouped {
			mode = chartcore.BarStacked
		}
		vals := [4]float64{v0, v1, v2, v3}
		var st chartcore.BarState
		cats := []chartcore.BarCategory{{ID: "c0", Label: "C0"}}
		series := make([]chartcore.TrendSeries, 4)
		for i, v := range vals {
			series[i] = chartcore.TrendSeries{ID: string(rune('a' + i)), Values: []float64{v}}
		}
		if _, err := st.Replace(cats, series, nil, false); err != nil {
			return
		}
		g := st.BarGeometry(mode)
		if !g.Valid {
			return
		}
		scale := chartcore.NewLinear(domLo, domHi)
		if mode == chartcore.BarNormalized {
			scale, _ = chartcore.NormalizedScale()
		}
		res := chartcore.ComputeSegmentedCategory(g, st.Trend.Series(), st.Trend.SeriesHidden, 0, mode, scale, extent)
		for k, vis := range res.Visible {
			if !vis {
				continue
			}
			sp := res.Spans[k]
			if math.IsNaN(float64(sp.Lo)) || math.IsNaN(float64(sp.Hi)) || sp.Lo < 0 || sp.Hi > 1 || sp.Lo > sp.Hi {
				t.Fatalf("invalid segmented span for series %d: %+v", k, sp)
			}
		}
		if res.ZeroSlot {
			sp := res.ZeroSpan
			if math.IsNaN(float64(sp.Lo)) || math.IsNaN(float64(sp.Hi)) || sp.Lo < 0 || sp.Hi > 1 || sp.Lo > sp.Hi {
				t.Fatalf("invalid zero slot span: %+v", sp)
			}
		}
	})
}

func FuzzTrendClipAndArea(f *testing.F) {
	f.Add(0.0, 100.0, 1e307, -1e307, 50.0, float32(200), float32(100), float32(2), uint8(1))
	f.Add(0.0, 1e-310, 100.0, 0.0, -50.0, float32(100), float32(50), float32(1), uint8(0))
	f.Add(-10.0, 10.0, math.NaN(), 5.0, math.Inf(1), float32(300), float32(150), float32(2), uint8(2))
	f.Add(0.0, 1.0, 0.5, 0.5, 0.5, float32(0), float32(0), float32(0), uint8(3))

	f.Fuzz(func(t *testing.T, lo, hi, y0, y1, y2 float64, w, h, scale float32, curveRaw uint8) {
		curve := chartcore.Curve(curveRaw % 5)
		sc := chartcore.NewLinear(lo, hi)
		xs := []float32{0.05, 0.5, 0.95}
		base0 := 0.0
		pts := [3]chartcore.TrendPaintPoint{
			chartcore.ProjectTrendPoint(xs[0], y0, &base0, sc),
			chartcore.ProjectTrendPoint(xs[1], y1, &base0, sc),
			chartcore.ProjectTrendPoint(xs[2], y2, &base0, sc),
		}
		ys := []float32{pts[0].Y, pts[1].Y, pts[2].Y}
		lows := []float32{pts[0].Base, pts[1].Base, pts[2].Base}
		wide := []*chartcore.WideOrdinates{pts[0].Outside, pts[1].Outside, pts[2].Outside}
		r := chartcore.Rect{X: 0, Y: 0, W: w, H: h}
		if !chartcore.IsFinite(float64(w)) || !chartcore.IsFinite(float64(h)) || math.Abs(float64(w)) > 1e6 || math.Abs(float64(h)) > 1e6 {
			return
		}

		var lineSink, fillSink, strokeSink recordingSink
		chartcore.ClipLinePath(&lineSink, r, xs, ys, wide, curve, scale)
		if !lineSink.allFinite() {
			t.Fatalf("ClipLinePath emitted non-finite coordinate")
		}
		gt, gb := chartcore.ClipAreaPaths(&fillSink, &strokeSink, r, xs, ys, lows, wide, curve, scale)
		if !fillSink.allFinite() || !strokeSink.allFinite() {
			t.Fatalf("ClipAreaPaths emitted non-finite coordinate")
		}
		if math.IsNaN(float64(gt)) || math.IsNaN(float64(gb)) {
			t.Fatalf("ClipAreaPaths emitted NaN gradient bounds: %g, %g", gt, gb)
		}
	})
}

func FuzzPieAndSector(f *testing.F) {
	f.Add(10.0, 20.0, 30.0, 0.02, true, float32(80))
	f.Add(1e308, 1e308, 1.0, 0.05, true, float32(50))
	f.Add(-5.0, math.NaN(), math.Inf(1), math.NaN(), false, float32(40))
	f.Add(0.0, 0.0, 0.0, 100.0, true, float32(100))

	f.Fuzz(func(t *testing.T, v0, v1, v2, pad float64, donut bool, radius float32) {
		slices := chartcore.Pie([]float64{v0, v1, v2}, pad)
		for i, sl := range slices {
			if math.IsNaN(sl.Start) || math.IsNaN(sl.End) || sl.Start > sl.End+1e-9 || sl.Start < -1e-9 || sl.End > 2*math.Pi+1e-5 {
				t.Fatalf("invalid pie slice %d: %+v", i, sl)
			}
			inner := float32(0)
			if donut {
				inner = radius * 0.63
			}
			if chartcore.FinitePositive(radius) && radius <= 1e5 {
				var sink recordingSink
				chartcore.BuildSectorPath(&sink, 0, 0, inner, radius, sl)
				if !sink.allFinite() {
					t.Fatalf("BuildSectorPath emitted non-finite coordinate")
				}
			}
		}
	})
}

func FuzzSparklineAndReadout(f *testing.F) {
	f.Add(10.0, 20.0, -5.0, 0.0, float32(160), float32(48), float32(80), uint8(0), uint8(0))
	f.Add(1e307, math.Nextafter(1e307, math.Inf(1)), math.NaN(), -1e307, float32(120), float32(24), float32(60), uint8(1), uint8(2))
	f.Add(0.0, 0.0, 0.0, 0.0, float32(300), float32(180), float32(150), uint8(0), uint8(1))

	f.Fuzz(func(t *testing.T, v0, v1, v2, v3 float64, w, h, anchorX float32, kindRaw, curveRaw uint8) {
		var st chartcore.SparklineState
		pts := []chartcore.SparklinePoint{
			{ID: "p0", Value: v0},
			{ID: "p1", Value: v1},
			{ID: "p2", Value: v2},
			{ID: "p3", Value: v3},
		}
		if _, err := st.Replace(pts); err == nil {
			kind := chartcore.SparklineKind(kindRaw % 2)
			curve := chartcore.SparklineCurveToCore(chartcore.SparklineCurve(curveRaw % 3))
			m := chartcore.NewSparklineMotionState()
			xs, ySc, base, _ := m.Geom.Compute(&st, kind, true, chartcore.Range{}, false)
			t0 := time.Unix(6000, 0)
			m.Prepare(t0, 240*time.Millisecond, &st, xs, ySc, base, kind, curve, false)
			if chartcore.FinitePositive(w) && chartcore.FinitePositive(h) && w <= 1e5 && h <= 1e5 {
				r := chartcore.Rect{W: w, H: h}
				plot := chartcore.SparklinePlotRect(r, kind, false)
				layout := chartcore.ProjectSparklineBars(nil, &m, r, plot, 1, 1)
				for _, mk := range layout.Marks {
					if !chartcore.IsFinite(float64(mk.Rect.W)) || !chartcore.IsFinite(float64(mk.Rect.H)) || mk.Rect.W < 0 || mk.Rect.H < 0 {
						t.Fatalf("invalid sparkline bar mark: %+v", mk)
					}
				}
			}
		}

		if chartcore.FinitePositive(w) && chartcore.FinitePositive(h) && chartcore.IsFinite(float64(anchorX)) && w <= 1e5 && h <= 1e5 {
			avail := chartcore.Rect{X: 0, Y: 0, W: w, H: h}
			pos := chartcore.PlaceTrendReadout(avail, min(w, 120), min(h, 60), anchorX, []float32{h * 0.5}, nil)
			if pos.X < avail.X-1e-3 || pos.Y < avail.Y-1e-3 || pos.X+pos.W > avail.X+avail.W+1e-3 || pos.Y+pos.H > avail.Y+avail.H+1e-3 {
				t.Fatalf("PlaceTrendReadout escaped avail %+v: got %+v", avail, pos)
			}
		}
	})
}

func assertOrderedTickLabelSubsequence(t *testing.T, name string, got []chartcore.Tick, wantLabels []string) {
	t.Helper()
	j := 0
	for i, tk := range got {
		for j < len(wantLabels) && wantLabels[j] != tk.Label {
			j++
		}
		if j >= len(wantLabels) {
			t.Fatalf("%s[%d] label %q is not an ordered subsequence of %v (got=%+v)", name, i, tk.Label, wantLabels, got)
		}
		j++
	}
}

func FuzzAxisTickSelection(f *testing.F) {
	f.Add(0.0, 1.0, 2.0, 3.0, float32(24), float32(30), float32(280), true)
	f.Add(0.0, 0.0, 0.0, 0.0, float32(40), float32(40), float32(0), true)
	f.Add(-1e6, 0.0, 10.0, 1e6, float32(math.NaN()), float32(50), float32(math.NaN()), false)
	f.Add(1.0, 2.0, 5.0, 100.0, float32(120), float32(120), float32(40), false)

	wantLabels := []string{"P0", "P1", "P2", "P3"}

	f.Fuzz(func(t *testing.T, x0, x1, x2, x3 float64, w0, w1, plotW float32, regular bool) {
		pts := []chartcore.TrendPoint{
			{ID: "p0", Label: "P0", X: x0},
			{ID: "p1", Label: "P1", X: x1},
			{ID: "p2", Label: "P2", X: x2},
			{ID: "p3", Label: "P3", X: x3},
		}
		xs := chartcore.LineXPositions(pts)
		if len(xs) != len(pts) {
			t.Fatalf("LineXPositions len = %d, want %d", len(xs), len(pts))
		}
		widths := []float32{w0, w1, w0, w1}
		maxW := max(w0, w1)
		ticks := chartcore.SelectTrendXTicks(pts, xs, widths, maxW, regular, plotW)
		if len(ticks) == 0 || len(ticks) > len(pts) {
			t.Fatalf("SelectTrendXTicks invalid len = %d", len(ticks))
		}
		assertOrderedTickLabelSubsequence(t, "SelectTrendXTicks", ticks, wantLabels)
		catTicks := make([]chartcore.Tick, len(pts))
		for i, p := range pts {
			catTicks[i] = chartcore.Tick{At: xs[i], Value: float64(i), Label: p.Label}
		}
		sel := chartcore.SelectCategoryTicks(catTicks, widths, plotW)
		if len(sel) == 0 || len(sel) > len(catTicks) {
			t.Fatalf("SelectCategoryTicks invalid len = %d", len(sel))
		}
		assertOrderedTickLabelSubsequence(t, "SelectCategoryTicks", sel, wantLabels)
	})
}

func FuzzReadoutAndInteraction(f *testing.F) {
	f.Add(float32(320), float32(180), float32(0.2), float32(0.4), float32(160), float32(60), false, uint8(1), true, true)
	f.Add(float32(0), float32(0), float32(0.5), float32(0.6), float32(200), float32(80), true, uint8(7), false, false)
	f.Add(float32(math.NaN()), float32(100), float32(0.1), float32(0.9), float32(math.NaN()), float32(40), true, uint8(3), true, false)

	f.Fuzz(func(t *testing.T, plotW, plotH, bandLo, bandHi, prefW, localX float32, horiz bool, keyRaw uint8, over, clicked bool) {
		if bandLo > bandHi {
			bandLo, bandHi = bandHi, bandLo
		}
		plot := chartcore.Rect{W: plotW, H: plotH}
		if chartcore.IsFinite(float64(plotW)) && chartcore.IsFinite(float64(plotH)) && chartcore.IsFinite(float64(prefW)) &&
			chartcore.IsFinite(float64(bandLo)) && chartcore.IsFinite(float64(bandHi)) {
			pl := chartcore.PlaceBarFloatingReadout(
				plot, plotW, chartcore.Span{Lo: bandLo, Hi: bandHi}, horiz, prefW,
				func(float32) float32 { return 48 },
				[]chartcore.BarFootprint{{XLo: 0.1, XHi: 0.3, YHi: 0.8}, {XLo: 0.7, XHi: 0.9, YHi: 0.6}},
			)
			if pl.Fits && (!chartcore.FinitePositive(pl.Width) || !chartcore.IsFinite(float64(pl.X)) || !chartcore.IsFinite(float64(pl.Y))) {
				t.Fatalf("PlaceBarFloatingReadout invalid fit: %+v", pl)
			}
		}

		xs := []float32{0.05, 0.35, 0.65, 0.95}
		idAt := func(i int) string { return string(rune('a' + i)) }
		key := chartcore.KeyAction(keyRaw % 8)

		var tPtr chartcore.PlotPointer
		tRes := chartcore.StepTrendSelection(&tPtr, int(keyRaw%6)-1, xs, idAt, chartcore.TrendSelectInput{
			Interactive: true, Over: over, Moved: true, Clicked: clicked, PressedInside: over,
			LocalX: localX, Width: plotW, Key: key, SelectClick: true, Activatable: true,
		})
		if tRes.Selected < -1 || tRes.Selected >= len(xs) {
			t.Fatalf("StepTrendSelection out of bounds: %+v", tRes)
		}

		var bSt chartcore.BarSelectState
		bRes := chartcore.StepBarSelection(&bSt, int(keyRaw%6)-1, xs, idAt, chartcore.BarSelectInput{
			Horizontal: horiz, Interactive: true, Over: over, Moved: true, Clicked: clicked,
			LocalX: localX, LocalY: localX, BoundsW: plotW, BoundsH: plotH, Key: key, Activatable: true,
		})
		if bRes.Selected < -1 || bRes.Selected >= len(xs) {
			t.Fatalf("StepBarSelection out of bounds: %+v", bRes)
		}

		sSt := chartcore.NewSparklineSelectState()
		sRes := chartcore.StepSparklineSelection(&sSt, int(keyRaw%6)-1, xs, idAt, chartcore.SparklineSelectInput{
			Interactive: true, Over: over, Moved: true, Clicked: clicked,
			LocalX: localX, BoundsW: plotW, BoundsH: plotH, Key: key, Activatable: true,
		})
		if sRes.Selected < -1 || sRes.Selected >= len(xs) {
			t.Fatalf("StepSparklineSelection out of bounds: %+v", sRes)
		}
	})
}

func sanitizeDrawable(v float64) float64 {
	if math.IsNaN(v) {
		return v
	}
	if math.IsInf(v, 1) || v > chartcore.MaxDrawableValue {
		return chartcore.MaxDrawableValue
	}
	if math.IsInf(v, -1) || v < -chartcore.MaxDrawableValue {
		return -chartcore.MaxDrawableValue
	}
	return v
}

func FuzzTrendMotionAndSparklineMorph(f *testing.F) {
	f.Add(10.0, 20.0, 30.0, 15.0, -5.0, 25.0, float32(0.5), uint8(0), uint8(1))
	f.Add(math.NaN(), 1e307, -1e307, 0.0, math.NaN(), 1.0, float32(0.25), uint8(6), uint8(2))
	f.Add(0.0, 0.0, 0.0, 1.0, 2.0, 3.0, float32(1.0), uint8(5), uint8(0))
	f.Add(math.Inf(1), math.Inf(-1), 42.0, -10.0, 0.0, 10.0, float32(0.4), uint8(3), uint8(4))

	f.Fuzz(func(t *testing.T, a0, a1, a2, b0, b1, b2 float64, q float32, modeRaw, curveRaw uint8) {
		if !chartcore.IsFinite(float64(q)) {
			q = 0.5
		}
		q = chartcore.Clamp01(q)
		va0, va1, va2 := sanitizeDrawable(a0), sanitizeDrawable(a1), sanitizeDrawable(a2)
		vb0, vb1, vb2 := sanitizeDrawable(b0), sanitizeDrawable(b1), sanitizeDrawable(b2)
		t0 := time.Unix(7000, 0)
		curve1 := chartcore.Curve(curveRaw % 5)
		curve2 := chartcore.Curve((curveRaw + 1) % 5)

		// 1. TrendMotionState: always construct a valid non-empty single series so sampling,
		// isolated detection, and line/area clipping always execute.
		var ts chartcore.TrendState
		snap1 := chartcore.TrendSnapshot{
			Points: []chartcore.TrendPoint{{ID: "p0", X: 0}, {ID: "p1", X: 1}, {ID: "p2", X: 2}},
			Series: []chartcore.TrendSeries{{ID: "s0", Values: []float64{va0, va1, va2}}},
		}
		if _, err := ts.Replace(snap1, false); err != nil {
			t.Fatalf("TrendState.Replace(snap1) unexpected error: %v", err)
		}
		xs1, _ := ts.XPositions()
		mode := chartcore.AreaMode(modeRaw % 3)
		g1 := ts.AreaGeometry(mode)
		y1, _ := g1.Scale(mode, chartcore.Range{}, false, nil, nil)
		var tm chartcore.TrendMotionState
		tm.Prepare(t0, 200*time.Millisecond, "o", &ts, xs1, y1, false, g1)

		snap2 := chartcore.TrendSnapshot{
			Points: []chartcore.TrendPoint{{ID: "p1", X: 1}, {ID: "p2", X: 2}, {ID: "p3", X: 3}},
			Series: []chartcore.TrendSeries{{ID: "s0", Values: []float64{vb0, vb1, vb2}}},
		}
		if _, err := ts.Replace(snap2, false); err != nil {
			t.Fatalf("TrendState.Replace(snap2) unexpected error: %v", err)
		}
		xs2, _ := ts.XPositions()
		g2 := ts.AreaGeometry(mode)
		y2, _ := g2.Scale(mode, chartcore.Range{}, false, nil, nil)
		tm.Prepare(t0.Add(60*time.Millisecond), 200*time.Millisecond, "o", &ts, xs2, y2, false, g2)
		if len(tm.Series) != 1 {
			t.Fatalf("TrendMotionState.Series len = %d, want 1", len(tm.Series))
		}
		_ = tm.Series[0].Sample(q, 120, 1)
		tm.Series[0].UpdateIsolated()
		var trendSink recordingSink
		chartcore.ClipLinePath(&trendSink, chartcore.Rect{W: 200, H: 120}, tm.Series[0].Xs, tm.Series[0].Ys, tm.Series[0].Wide, curve1, 1)
		if !trendSink.allFinite() {
			t.Fatal("TrendMotionState ClipLinePath emitted non-finite coords")
		}
		if tm.Series[0].Lows != nil {
			var fillSink, strokeSink recordingSink
			gt, gb := chartcore.ClipAreaPaths(&fillSink, &strokeSink, chartcore.Rect{W: 200, H: 120}, tm.Series[0].Xs, tm.Series[0].Ys, tm.Series[0].Lows, tm.Series[0].Wide, curve1, 1)
			if !fillSink.allFinite() || !strokeSink.allFinite() || math.IsNaN(float64(gt)) || math.IsNaN(float64(gb)) {
				t.Fatalf("TrendMotionState ClipAreaPaths emitted non-finite output (gt=%v gb=%v)", gt, gb)
			}
		}

		// 2. SparklineMotionState: exercise Points, Resample, and Crossfade morph transitions,
		// cursor gliding, and clipped sparkline path emission.
		var sp chartcore.SparklineState
		sm := chartcore.NewSparklineMotionState()
		kind1 := chartcore.SparklineKind(modeRaw & 1)
		kind2 := chartcore.SparklineKind((modeRaw >> 1) & 1)
		includeZero := modeRaw&8 != 0

		pts1 := []chartcore.SparklinePoint{
			{ID: "p0", Label: "P0", Value: va0},
			{ID: "p1", Label: "P1", Value: va1},
			{ID: "p2", Label: "P2", Value: va2},
		}
		if _, err := sp.Replace(pts1); err != nil {
			t.Fatalf("SparklineState.Replace(pts1) unexpected error: %v", err)
		}
		sxs1, sy1, base1, _ := sm.Geom.Compute(&sp, kind1, includeZero, chartcore.Range{}, false)
		sm.Prepare(t0, 200*time.Millisecond, &sp, sxs1, sy1, base1, kind1, curve1, false)
		sm.SyncCursor(t0, 120*time.Millisecond, 1, false)

		var pts2 []chartcore.SparklinePoint
		if modeRaw&4 == 0 {
			pts2 = []chartcore.SparklinePoint{
				{ID: "p0", Label: "P0", Value: vb0},
				{ID: "p1", Label: "P1", Value: vb1},
				{ID: "p2", Label: "P2", Value: vb2},
			}
		} else {
			pts2 = []chartcore.SparklinePoint{
				{ID: "p1", Label: "P1", Value: vb0},
				{ID: "p2", Label: "P2", Value: vb1},
				{ID: "p3", Label: "P3", Value: vb2},
				{ID: "p4", Label: "P4", Value: va0},
			}
		}
		if _, err := sp.Replace(pts2); err != nil {
			t.Fatalf("SparklineState.Replace(pts2) unexpected error: %v", err)
		}
		sxs2, sy2, base2, _ := sm.Geom.Compute(&sp, kind2, includeZero, chartcore.Range{}, false)
		sm.Prepare(t0.Add(60*time.Millisecond), 200*time.Millisecond, &sp, sxs2, sy2, base2, kind2, curve2, false)
		sm.SyncCursor(t0.Add(60*time.Millisecond), 120*time.Millisecond, len(pts2)-1, false)

		if sm.Mode == chartcore.SparklineMorphResample {
			sm.SampleResampled(q)
		} else {
			sm.MorphPoints(&sm.Samples, q)
		}
		curX, curY := sm.CursorPosition(len(pts2)-1, q, q)
		if !chartcore.IsFinite(float64(curX)) || !chartcore.IsFinite(float64(curY)) {
			t.Fatalf("SparklineMotionState.CursorPosition non-finite: (%v, %v)", curX, curY)
		}
		var spSink recordingSink
		chartcore.ClipLinePath(&spSink, chartcore.Rect{W: 160, H: 48}, sm.Samples.Xs, sm.Samples.Ys, sm.Samples.Wide, curve2, 1)
		if !spSink.allFinite() {
			t.Fatal("SparklineMotionState ClipLinePath emitted non-finite coords")
		}
	})
}
