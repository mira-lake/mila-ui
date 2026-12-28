package chartcore

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestSegmentedNarrowWindow(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		var s BarState
		_, err := s.Replace([]BarCategory{{ID: "one"}}, []TrendSeries{{ID: "a", Values: []float64{sign * 1e16}}, {ID: "b", Values: []float64{sign}}}, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		a, b := sign*1e16, sign*(1e16+4)
		for _, extent := range []float32{0, 400} {
			out := ComputeSegmentedCategory(s.BarGeometry(BarStacked), s.Trend.Series(), s.Trend.SeriesHidden, 0, BarStacked, NewLinear(min(a, b), max(a, b)), extent)
			if out.Visible[0] || !out.Visible[1] || out.Spans[1].Hi-out.Spans[1].Lo != .25 {
				t.Errorf("sign %g extent %g: %+v", sign, extent, out)
			}
		}
	}
}

func TestSegmentedLargeClippedValues(t *testing.T) {
	for _, values := range [][]float64{{1e40}, {.5, 1e40}} {
		var s BarState
		series := make([]TrendSeries, len(values))
		for i, v := range values {
			series[i] = TrendSeries{ID: fmt.Sprint(i), Values: []float64{v}}
		}
		if _, err := s.Replace([]BarCategory{{ID: "one"}}, series, nil, false); err != nil {
			t.Fatal(err)
		}
		for _, extent := range []float32{0, 400} {
			out := ComputeSegmentedCategory(s.BarGeometry(BarStacked), s.Trend.Series(), s.Trend.SeriesHidden, 0, BarStacked, NewLinear(0, 1), extent)
			last := len(values) - 1
			if !out.Visible[0] || !out.Visible[last] || out.Spans[0].Lo != 0 || out.Spans[last].Hi != 1 ||
				last > 0 && (out.Spans[0].Hi < .48 || out.Spans[last].Lo > .52) {
				t.Errorf("values %v extent %g: %+v", values, extent, out)
			}
		}
	}
}

func TestThresholdInvalidMeasurement(t *testing.T) {
	for i := range 5 {
		args := []float32{300, 120, 60, 20, .5}
		args[i] = float32(math.NaN())
		tops := []float32{0}
		strip, below := LayoutThresholds(tops, []float64{float64(args[4])}, args[2:3], args[3:4], NewLinear(0, 1), args[0], args[1], 2, 4, 100, 4)
		if !below || strip != 0 || math.IsNaN(float64(tops[0])) {
			t.Errorf("invalid input %d: strip %g below %t tops %v", i, strip, below, tops)
		}
	}
}

func TestNormalizedNegativeZeroShare(t *testing.T) {
	var s TrendState
	data := sampleTrendSnapshot()
	data.Series[0].Values[0] = math.Copysign(0, -1)
	if _, err := s.Replace(data, false); err != nil {
		t.Fatal(err)
	}
	g := s.AreaGeometry(AreaNormalized)
	for _, text := range []string{FormatSeriesValue(data.Series[0].Values[0], g, 0, FormatValue, TrendLocale{}), FormatCompositionReading(&s, g, 0, FormatValue, "", TrendLocale{})} {
		if strings.Contains(text, "-0.0%") || !strings.Contains(text, "0.0%") {
			t.Errorf("share: %q", text)
		}
	}
}

func gapSnapshot(n, count int) TrendSnapshot {
	d := TrendSnapshot{Points: make([]TrendPoint, n), Series: make([]TrendSeries, count)}
	for i := range d.Points {
		d.Points[i] = TrendPoint{ID: fmt.Sprint(i), X: float64(i)}
	}
	for k := range d.Series {
		values := make([]float64, n)
		for i := range values {
			values[i] = 1
			if i%2 != 0 {
				values[i] = math.NaN()
			}
		}
		d.Series[k] = TrendSeries{ID: fmt.Sprint(k), Values: values}
	}
	return d
}

func gapReadout(t testing.TB) (*TrendReadoutIndex, func()) {
	var s TrendState
	if _, err := s.Replace(gapSnapshot(4096, 16), false); err != nil {
		t.Fatal(err)
	}
	xs, _ := s.XPositions()
	var idx TrendReadoutIndex
	w := float32(400)
	return &idx, func() {
		w = 801 - w
		idx.Place(&s, &s, nil, xs, NewLinear(0, 2), 0, w, 120, Rect{W: w, H: 120}, 80, 40, 10, nil)
	}
}

func TestReadoutGapReuse(t *testing.T) {
	idx, rebuild := gapReadout(t)
	rebuild()
	rebuild()
	first := &idx.gapXs[0]
	rebuild()
	if len(idx.gapXs) != 32768 || &idx.gapXs[0] != first {
		t.Errorf("gap storage replaced, gaps %d", len(idx.gapXs))
	}
}

func BenchmarkReadoutGapReuse(b *testing.B) {
	_, rebuild := gapReadout(b)
	rebuild()
	for b.Loop() {
		rebuild()
	}
}

func TestIdleReadoutReleasesSnapshot(t *testing.T) {
	var s TrendState
	var idx TrendReadoutIndex
	place := func() {
		xs, _ := s.XPositions()
		idx.Place(&s, &s, s.AreaGeometry(AreaStacked), xs, NewLinear(0, 2), 0, 400, 120, Rect{W: 400, H: 120}, 80, 40, 10, nil)
	}
	if _, err := s.Replace(gapSnapshot(4096, 2), false); err != nil {
		t.Fatal(err)
	}
	place()
	idx.DiscardStale(&s, s.AreaGeometry(AreaStacked))
	if !idx.valid {
		t.Fatal("discarded current snapshot")
	}
	if _, err := s.Replace(sampleTrendSnapshot(), false); err != nil {
		t.Fatal(err)
	}
	idx.DiscardStale(&s, s.AreaGeometry(AreaStacked))
	if idx.valid || idx.key.geometry != nil || idx.key.firstX != nil {
		t.Error("retained old snapshot")
	}
	place()
	if !idx.valid || idx.key.count != 3 {
		t.Error("failed to rebuild")
	}
}

func TestTrendMotionShrinksAfterFiltering(t *testing.T) {
	var m TrendMotionState
	for _, n := range []int{8192, 8} {
		d := gapSnapshot(n, 1)
		xs := make([]float32, n)
		xs[0] = float32(n)
		m.retarget(d, xs, NewLinear(0, 2), nil, 1, false)
	}
	v := m.Series[0]
	if m.FromX[0] != 8192 {
		t.Error("lost outgoing position")
	}
	if cap(v.From) > 512 || cap(v.To) > 512 || cap(v.Ys) > 512 || cap(m.FromX) > 512 || cap(m.prevX) > 512 || cap(m.previous) > 512 {
		t.Fatalf("retained point capacities %d %d %d", cap(v.To), cap(m.prevX), cap(m.previous))
	}
}

func BenchmarkTrendMotionShrink(b *testing.B) {
	large, small := gapSnapshot(8192, 1), gapSnapshot(8, 1)
	xs := make([]float32, 8192)
	var m TrendMotionState
	for b.Loop() {
		m = TrendMotionState{}
		m.retarget(large, xs, NewLinear(0, 2), nil, 1, false)
		m.retarget(small, xs[:8], NewLinear(0, 2), nil, 1, false)
	}
	b.ReportMetric(float64(cap(m.Series[0].To)+cap(m.Series[0].From)+cap(m.previous)), "retained-points")
}

func BenchmarkIdleReadout(b *testing.B) {
	var s, next TrendState
	if _, err := s.Replace(gapSnapshot(4096, 2), false); err != nil {
		b.Fatal(err)
	}
	if _, err := next.Replace(sampleTrendSnapshot(), false); err != nil {
		b.Fatal(err)
	}
	xs, _ := s.XPositions()
	g, g2 := s.AreaGeometry(AreaStacked), next.AreaGeometry(AreaStacked)
	var idx TrendReadoutIndex
	for b.Loop() {
		idx.Place(&s, &s, g, xs, NewLinear(0, 2), 0, 400, 120, Rect{W: 400, H: 120}, 80, 40, 10, nil)
		idx.DiscardStale(&next, g2)
	}
	var bytes int
	if old := idx.key.geometry; old != nil {
		for i := range old.Low {
			bytes += 8 * (len(old.Low[i]) + len(old.High[i]))
		}
	}
	b.ReportMetric(float64(bytes), "retained-matrix-bytes")
}
