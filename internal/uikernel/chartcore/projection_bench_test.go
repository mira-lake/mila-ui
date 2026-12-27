package chartcore

import (
	"strconv"
	"testing"
)

func BenchmarkChartProjection(b *testing.B) {
	const n = 4096
	cats := make([]BarCategory, n)
	series := make([]TrendSeries, 8)
	for i := range cats {
		cats[i].ID = strconv.Itoa(i)
	}
	for k := range series {
		series[k] = TrendSeries{ID: strconv.Itoa(k), Values: make([]float64, n)}
		for i := range cats {
			series[k].Values[i] = 1
		}
	}
	var s BarState
	if _, err := s.Replace(cats, series, nil, false); err != nil {
		b.Fatal(err)
	}
	b.Run("Area", func(b *testing.B) {
		for b.Loop() {
			s.Trend.area = nil
			s.BarGeometry(BarStacked)
		}
	})
	b.Run("Color", func(b *testing.B) {
		for b.Loop() {
			s.Replace(cats, series, nil, true)
			s.BarGeometry(BarStacked)
		}
	})
	b.Run("Segments", func(b *testing.B) {
		var l BarSegmentedLayout
		g := s.BarGeometry(BarStacked)
		for b.Loop() {
			l.CacheValid = false
			l.Categories(&s, &s, g, BarStacked, false, NewLinear(0, 8))
		}
	})
	b.Run("Axis", func(b *testing.B) {
		ps, xs := denseAxis()
		var f AxisFitState
		w := float32(600)
		for b.Loop() {
			f.FitTrendX(AxisMeasureKey{}, ps, xs, false, w, func(s string) float32 {
				if s == "0" || s == "8191" {
					return 10
				}
				return 640
			})
			w = 1201 - w
		}
	})
	b.Run("Wide", func(b *testing.B) {
		var v TrendMotionSeries
		v.reset(n, false)
		v.Wide = make([]*WideOrdinates, n)
		for i := range n {
			v.From[i] = ProjectTrendPoint(0, 1e100, nil, NewLinear(0, 1))
			v.To[i] = ProjectTrendPoint(1, 2e100, nil, NewLinear(0, 1))
		}
		for b.Loop() {
			v.Sample(.25, 300, 1)
		}
	})
	b.Run("Resample", func(b *testing.B) {
		var m SparklineMotionState
		m.previous.Resize(n)
		m.Target.Resize(n)
		for i := range n {
			m.previous.Xs[i] = float32(i) / n
			m.Target.Xs[i] = float32(i) / (n - 1)
		}
		for b.Loop() {
			m.buildResampleGrid(CurveStepAfter, CurveMonotone, 0, true)
		}
	})
	items := make([]PieItem, 1024)
	for i := range items {
		items[i] = PieItem{ID: strconv.Itoa(i), Value: MaxDrawableValue / 1024}
	}
	b.Run("ExactSum", func(b *testing.B) {
		for b.Loop() {
			PieSumExceedsLimit(items)
		}
	})
	b.Run("Pie", func(b *testing.B) {
		var p PieState
		for b.Loop() {
			p.Replace(items, true)
			p.Composition(true)
		}
	})
}
