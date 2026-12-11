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
