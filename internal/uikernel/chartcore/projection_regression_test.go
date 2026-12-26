package chartcore

import (
	"math"
	"strconv"
	"testing"
	"time"
)

func TestClippedStackPrecision(t *testing.T) {
	const h = 1 << 53
	for _, sign := range []float64{1, -1} {
		var s TrendState
		_, err := s.Replace(TrendSnapshot{Points: []TrendPoint{{ID: "x"}}, Series: []TrendSeries{{ID: "a", Values: []float64{sign * h}}, {ID: "b", Values: []float64{sign}}, {ID: "c", Values: []float64{sign}}}}, false)
		if err != nil {
			t.Fatal(err)
		}
		g := s.AreaGeometry(AreaStacked)
		y := NewLinear(h, h+2)
		if sign < 0 {
			y = NewLinear(-h-2, -h)
		}
		c := ComputeSegmentedCategory(g, s.Series(), nil, 0, BarStacked, y, 100)
		if c.Visible[0] || !c.Visible[1] || !c.Visible[2] || c.Spans[1].Hi-c.Spans[1].Lo < .48 || g.Total[0] != sign*(h+2) {
			t.Errorf("total %g, segments %+v", g.Total[0], c)
		}
	}
}

func TestProjectionLimits(t *testing.T) {
	for _, v := range []float64{math.SmallestNonzeroFloat64, math.MaxFloat64} {
		if a := Pie([]float64{0, v, v}, .1); a[0] != (Slice{}) || math.Abs(a[2].End-2*math.Pi) > 1e-12 || math.IsInf(a[1].End, 0) {
			t.Errorf("angles %+v", a)
		}
		if a := Stack([][]float64{{v}, {v}}, StackingNormalized); a[0][0].Hi != .5 || a[1][0].Hi != 1 {
			t.Errorf("stack %+v", a)
		}
	}
	var s PieState
	if _, err := s.Replace([]PieItem{{ID: "a", Value: 1e16}, {ID: "b", Value: 1}, {ID: "c", Value: 1}}, false); err != nil {
		t.Fatal(err)
	}
	if x := s.Composition(false).Total; x != 1e16+2 {
		t.Errorf("total %g", x)
	}
	if x := NewLinear(.25, .25).Ticks(4); x[0].Label != "0.25" {
		t.Error(x)
	}
	if _, x := FinishLinearScale(.25, .25, Range{}, false, nil); len(x) != 1 {
		t.Error(x)
	}
	if i := Nearest([]float32{0, .5, .5, 1}, .51); i != 1 {
		t.Errorf("nearest %d", i)
	}
	if i := Nearest([]float32{0, .5, .5}, .8); i != 1 {
		t.Errorf("tail %d", i)
	}
}

func TestReadoutProjection(t *testing.T) {
	nan := float32(math.NaN())
	r := Rect{W: 500, H: 300}
	if v := PlaceTrendReadout(r, nan, 20, 50, nil, nil); v != (Rect{}) {
		t.Error(v)
	}
	if v := PlaceBarFloatingReadout(r, 500, Span{}, true, 200, func(float32) float32 { return nan }, nil); v.Fits {
		t.Error(v)
	}
	if x := ReadoutAccessibleText("", []ReadoutRowMetrics{{Label: "a", Value: "1"}}); x != "a: 1" {
		t.Error(x)
	}
	var m TrendMotionState
	if m.CollectSampledAnchors(nil, 0, .5, 100) == nil {
		t.Error("missing empty animation override")
	}
	var s TrendState
	_, err := s.Replace(TrendSnapshot{Points: []TrendPoint{{ID: "a"}}, Series: []TrendSeries{{ID: "b", Values: []float64{2}}}}, false)
	if err != nil {
		t.Fatal(err)
	}
	var idx TrendReadoutIndex
	xs := []float32{.5}
	for _, clamp := range []bool{false, true} {
		idx.Place(&s, &s, nil, xs, Linear{Hi: 1, Clamp: clamp}, 0, 500, 300, r, 100, 50, 250, nil)
	}
	if len(idx.points) != 1 {
		t.Errorf("stale projected points %v", idx.points)
	}
}

func TestAxisMeasurementRecovery(t *testing.T) {
	var f AxisFitState
	k := AxisMeasureKey{}
	ticks := []Tick{{Label: "one"}, {Label: "two", At: 1}}
	f.FitVerticalCategories(k, ticks, 100, func() float32 { return 12 })
	f.Reset()
	f.FitVerticalCategories(k, ticks, 100, func() float32 { return 24 })
	if f.vertLineH != 24 {
		t.Error("stale height")
	}
	f.FitCategories(k, ticks, 100, nil)
	measure := func(string) float32 { return 10 }
	_, w := f.FitCategories(k, ticks, 100, measure)
	if w[0] != 10 {
		t.Error(w)
	}
	ps := []TrendPoint{{Label: "a"}, {Label: "b"}}
	xs := []float32{0, 1}
	a, _, _ := f.FitTrendX(k, ps, xs, true, 100, measure)
	if a[0].Label != "a" {
		t.Error(a)
	}
	b, _ := f.FitCategories(k, ticks, 100, measure)
	if b[0].Label != "one" {
		t.Error(b)
	}
	f.Reset()
	f.FitTrendX(k, ps, nil, true, 100, measure)
	a, _, _ = f.FitTrendX(k, ps, xs, true, 100, measure)
	if len(a) != 2 {
		t.Error(a)
	}
	a, _, _ = f.FitTrendX(k, ps[:1], nil, true, 100, measure)
	if a[0].At != .5 {
		t.Error(a)
	}
}

func TestSparkNavigationAfterInspect(t *testing.T) {
	st := SparklineSelectState{Last: 2}
	if !StepSparklineSelection(&st, 1, []float32{0, .5, 1}, strconv.Itoa, SparklineSelectInput{Interactive: true, Key: KeyNext}).Announce {
		t.Fatal("missed announcement")
	}
}

func denseAxis() ([]TrendPoint, []float32) {
	ps := make([]TrendPoint, 8192)
	xs := make([]float32, len(ps))
	for i := range ps {
		ps[i].Label = strconv.Itoa(i)
		xs[i] = .4 + .1*float32(i)/8192
	}
	xs[0], xs[len(xs)-1] = 0, 1
	return ps, xs
}

func TestIrregularAxisMeasurements(t *testing.T) {
	ps, xs := denseAxis()
	var f AxisFitState
	for _, w := range []float32{600, 601} {
		calls := 0
		f.FitTrendX(AxisMeasureKey{}, ps, xs, false, w, func(s string) float32 {
			calls++
			if s == "0" || s == "8191" {
				return 10
			}
			return 640
		})
		if calls > 1024 {
			t.Errorf("%d measurements", calls)
		}
	}
}

func TestMotionShrink(t *testing.T) {
	var s SparklineState
	var m SparklineMotionState
	for _, n := range []int{32768, 2} {
		p := make([]SparklinePoint, n)
		xs := make([]float32, n)
		for i := range p {
			p[i].ID = strconv.Itoa(i)
			xs[i] = float32(i) / float32(n-1)
		}
		if _, err := s.Replace(p, false); err != nil {
			t.Fatal(err)
		}
		m.Prepare(time.Now(), 0, &s, xs, NewLinear(0, 1), 0, SparklineBar, CurveLinear, true)
	}
	if cap(m.IDs) > maxRetainedSparklineGridCap || cap(m.From) > maxRetainedSparklineGridCap {
		t.Error(cap(m.IDs), cap(m.From))
	}
}

func TestBarCacheDependencies(t *testing.T) {
	var s BarState
	cats := []BarCategory{{ID: "a"}}
	ss := []TrendSeries{{ID: "x", Values: []float64{0}}}
	s.Replace(cats, ss, nil, false)
	g := s.BarGeometry(BarGrouped)
	var c BarReadoutOrderCache
	c.SeriesIndices(&s, &s, nil, 0, true, false)
	if len(c.SeriesIndices(&s, &s, g, 0, true, false)) != 0 {
		t.Error("incomplete order reused")
	}
	s.Replace(cats, ss, nil, true)
	if s.BarGeometry(BarGrouped) != g {
		t.Error("color discarded geometry")
	}
}

func TestMotionInputs(t *testing.T) {
	check := func(t *testing.T) {
		if v := recover(); v != nil {
			t.Fatalf("panic: %v", v)
		}
	}
	var s SparklineState
	s.Replace([]SparklinePoint{{ID: "x", Value: 1}}, false)
	t.Run("short", func(t *testing.T) {
		defer check(t)
		var m SparklineMotionState
		if m.Prepare(time.Now(), 0, &s, nil, Linear{}, 0, SparklineLine, CurveLinear, true) {
			t.Error("accepted inconsistent positions")
		}
	})
	t.Run("nil", func(t *testing.T) {
		defer check(t)
		var g SparklineGeomCache
		g.Compute(nil, SparklineLine, false, Range{}, false)
		SparklineReadoutStrings(nil, SparklineReadoutConfig{}, nil)
		SparklineReadoutStrings(&s, SparklineReadoutConfig{}, nil)
	})
	t.Run("range", func(t *testing.T) {
		defer check(t)
		var g SparklineGeomCache
		g.Compute(&s, SparklineLine, false, Range{Min: 2, Max: 1}, true)
		if g.Valid {
			t.Error("cached invalid domain")
		}
	})
	t.Run("base", func(t *testing.T) {
		defer check(t)
		var sink recordingSink
		ClipAreaPaths(&sink, &sink, Rect{W: 10, H: 10}, []float32{0, 1}, []float32{1, 1}, nil, nil, CurveLinear, 1)
	})
	t.Run("infinite", func(t *testing.T) {
		defer check(t)
		var sink recordingSink
		BuildLinePath(&sink, Rect{W: 10, H: 10}, []float32{0, 1}, []float32{1, float32(math.Inf(1))}, CurveLinear)
		if !sink.allFinite() {
			t.Error("infinite path")
		}
	})
}

func TestTrendMotionInvalidProgressSettles(t *testing.T) {
	const plotH = 100
	var v TrendMotionSeries
	v.reset(1, false)
	v.From[0] = TrendPaintPoint{X: .25, Y: .25}
	v.To[0] = TrendPaintPoint{X: .75, Y: .75}
	m := TrendMotionState{
		FromX:  []float32{v.From[0].X},
		ToX:    []float32{v.To[0].X},
		Series: []*TrendMotionSeries{&v},
	}
	for _, q := range []float32{float32(math.NaN()), -1, float32(math.Inf(-1)), 2, float32(math.Inf(1))} {
		v.Sample(q, plotH, 1)
		if v.Xs[0] != v.To[0].X || v.Ys[0] != v.To[0].Y {
			t.Errorf("Sample(%v) = (%v, %v), want target (%v, %v)", q, v.Xs[0], v.Ys[0], v.To[0].X, v.To[0].Y)
		}
		if x, ok := m.SelectedX(0, q); !ok || x != v.Xs[0] {
			t.Errorf("SelectedX(0, %v) = (%v, %v), want (%v, true)", q, x, ok, v.Xs[0])
		}
		want := (1 - v.Ys[0]) * plotH
		if ys := m.CollectSampledAnchors(nil, 0, q, plotH); len(ys) != 1 || ys[0] != want {
			t.Errorf("anchors at %v = %v, want [%v]", q, ys, want)
		}
	}
}

func TestSeriesReentry(t *testing.T) {
	var s TrendState
	for _, id := range []string{"a", "b", "a"} {
		if _, err := s.Replace(TrendSnapshot{Series: []TrendSeries{{ID: id}}}, false); err != nil {
			t.Fatal(err)
		}
	}
	if s.ColorSlot("a") != 0 {
		t.Error(s.ColorSlot("a"))
	}
}

func TestExtremeWeightDistribution(t *testing.T) {
	parts := make([]SegmentedPart, 10000)
	for i := range parts {
		parts[i].Weight = math.Ldexp(1, i%2000-1000)
	}
	var sum float64
	for _, v := range DistributeSegmentedLengths(nil, parts, 40000, 3) {
		if v < 3 {
			t.Fatalf("short segment %g", v)
		}
		sum += float64(v)
	}
	if math.Abs(sum-40000) > .01 {
		t.Errorf("sum %g", sum)
	}
}

func TestWideFrameReuse(t *testing.T) {
	var v TrendMotionSeries
	v.reset(2, true)
	v.Wide = make([]*WideOrdinates, 2)
	for i := range v.From {
		a, b := -1e100, 2e100
		v.From[i] = ProjectTrendPoint(0, 1e100, &a, NewLinear(0, 1))
		v.To[i] = ProjectTrendPoint(1, 2, &b, NewLinear(0, 1))
	}
	for _, q := range []float32{.25, .5, .75} {
		v.Sample(q, 100, 1)
		want := MixTrendPoint(v.From[0], v.To[0], q)
		if v.Wide[0].Y.Cmp(want.Outside.Y) != 0 || v.Wide[0].Base.Cmp(want.Outside.Base) != 0 {
			t.Error("sample differs")
		}
	}
	if n := testing.AllocsPerRun(50, func() { v.Sample(.25, 100, 1) }); n > 0 {
		t.Errorf("%g allocations", n)
	}
}

func TestGridMatchesCurve(t *testing.T) {
	for _, curve := range []Curve{CurveLinear, CurveMonotone, CurveStepAfter} {
		var m SparklineMotionState
		m.Target = SparklineSamples{Xs: []float32{0, .2, .20001, .20013, .5, .9, 1}, Ys: []float32{.2, .4, .7, .3, .1, .2, .6}, Lows: make([]float32, 7)}
		m.previous.CopyFrom(m.Target)
		m.buildResampleGrid(curve, curve, 0, true)
		for i, x := range m.GridXs {
			if i > 0 && x-m.GridXs[i-1] <= 5e-5 {
				t.Fatal("grid not increasing")
			}
			want := SparklineEvalCurve(m.Target.Xs, m.Target.Ys, m.slopes, curve, x)
			if want != m.GridToY[i] || want != m.GridFromY[i] {
				t.Fatalf("curve %d x %g", curve, x)
			}
		}
		if n := testing.AllocsPerRun(10, func() { m.buildResampleGrid(curve, curve, 0, true) }); n > 0 {
			t.Errorf("%g allocations", n)
		}
	}
}

func TestReleaseChecksPaintedID(t *testing.T) {
	var p PlotPointer
	xs := []float32{0, 1}
	in := TrendSelectInput{Interactive: true, Over: true, Pressed: true, PressedInside: true, Held: true, Width: 100, Activatable: true}
	StepTrendSelection(&p, -1, xs, strconv.Itoa, in)
	in.Pressed = false
	in.Key = KeyEnd
	StepTrendSelection(&p, 0, xs, strconv.Itoa, in)
	in.Held = false
	in.Key = KeyNone
	in.Clicked = true
	in.Unordered = true
	if got := StepTrendSelection(&p, 1, []float32{1, 0}, strconv.Itoa, in); got.Activated != "" {
		t.Error(got)
	}
}

func TestReadoutGridBoundary(t *testing.T) {
	var prev Rect
	for _, n := range []int{512, 513} {
		data := TrendSnapshot{Points: make([]TrendPoint, n), Series: []TrendSeries{{ID: "s", Values: make([]float64, n)}}}
		for i := range data.Points {
			data.Points[i] = TrendPoint{ID: strconv.Itoa(i), X: float64(i)}
			data.Series[0].Values[i] = float64(i) / float64(n-1)
		}
		var s TrendState
		if _, err := s.Replace(data, false); err != nil {
			t.Fatal(err)
		}
		xs, _ := s.XPositions()
		var idx TrendReadoutIndex
		got := idx.Place(&s, &s, nil, xs, NewLinear(0, 1), -1, 600, 240, Rect{W: 600, H: 240}, 140, 60, 300, nil)
		if n > 512 && got != prev {
			t.Fatalf("readout moved across indexing threshold: %v -> %v", prev, got)
		}
		prev = got
	}
}

func TestExactSumBudget(t *testing.T) {
	items := make([]PieItem, 1024)
	for i := range items {
		items[i].Value = MaxDrawableValue / 1024
	}
	if PieSumExceedsLimit(items) {
		t.Fatal("rejected exact limit")
	}
	if !PieSumExceedsLimit(append(items, PieItem{Value: math.SmallestNonzeroFloat64})) {
		t.Fatal("lost smallest increment")
	}
	if n := testing.AllocsPerRun(5, func() { PieSumExceedsLimit(items) }); n > 64 {
		t.Fatalf("%g allocations for a single validation", n)
	}
}

func TestSettledCrossfadeReleasesLargeSnapshot(t *testing.T) {
	var m SparklineMotionState
	var s SparklineState
	now := time.Now()
	for _, n := range []int{4096, 2} {
		p := make([]SparklinePoint, n)
		for i := range p {
			p[i].ID = strconv.Itoa(i)
		}
		p[0].Value = math.NaN()
		if _, err := s.Replace(p, false); err != nil {
			t.Fatal(err)
		}
		xs, y, base, _ := m.Geom.Compute(&s, SparklineLine, false, Range{}, false)
		m.Prepare(now, time.Second, &s, xs, y, base, SparklineLine, CurveLinear, false)
		now = now.Add(time.Second)
	}
	if len(m.Outgoing.Xs) != 4096 {
		t.Fatal("lost outgoing line before transition")
	}
	m.StopMotion()
	if cap(m.Outgoing.Xs) > maxRetainedSparklineGridCap || cap(m.Geom.Xs) > maxRetainedSparklineGridCap || cap(s.points) > maxRetainedSparklineGridCap {
		t.Error("large snapshot retained after settling")
	}
}
