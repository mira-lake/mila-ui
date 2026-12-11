package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func linePathData(n int) chart.LineChartSnapshot {
	d := chart.LineChartSnapshot{Series: []chart.LineChartSeries{{ID: "s", Values: make([]float64, n)}}}
	for i := range n {
		d.Points = append(d.Points, chart.LineChartPoint{ID: fmt.Sprint(i), X: float64(i)})
		d.Series[0].Values[i] = 40 + 10*math.Sin(float64(i)*.2)
	}
	return d
}

func TestLineChartSettledPathMatchesFreshPlot(t *testing.T) {
	var s chart.LineChartState
	d := linePathData(36)
	d.Series[0].Values[8] = math.NaN()
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	o := chart.LineChartOptions{HideLegend: true, ReduceMotion: true, Curve: native.CurveMonotone}
	config := ui.NewSignal(0)
	live := o
	live.CurveFunc = func() native.Curve { config.Get(); return o.Curve }
	live.HeightFunc = func() float32 { config.Get(); return o.Height }
	live.ReduceMotionFunc = func() bool { config.Get(); return o.ReduceMotion }
	live.RangeFunc = func() *chart.LineChartRange { config.Get(); return o.Range }
	live.ShowPointsFunc = func() bool { config.Get(); return o.ShowPoints }
	tt := newPlotTester(t, func() { chart.LineChart(&s, live) }, 640, 400)
	check := func() {
		t.Helper()
		tt.Frame()
		tt.Frame()
		var reference chart.LineChartState
		if err := reference.Replace(d); err != nil {
			t.Fatal(err)
		}
		reference.SetSeriesVisible("s", s.SeriesVisible("s"))
		reference.Inspect(s.SelectedID())
		freshOptions := o
		freshOptions.ReduceMotion = true
		fresh := newPlotTester(t, func() { chart.LineChart(&reference, freshOptions) }, 640, 400)
		if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
			t.Fatal("retained path differs from fresh plot")
		}
	}
	check()
	o.Curve = native.CurveStepAfter
	config.Set(config.Peek() + 1)
	check()
	o.Height = 160
	config.Set(config.Peek() + 1)
	check()
	o.Range = &chart.LineChartRange{Min: 0, Max: 100}
	config.Set(config.Peek() + 1)
	check()
	s.SetSeriesVisible("s", false)
	check()
	s.SetSeriesVisible("s", true)
	check()
	d.Points[8].X, d.Points[8].Label = 7.2, "Updated position"
	d.Series[0].Values[7] = math.NaN()
	d.Series[0].Values[8] = 70
	d.Series[0].Values[9] = math.NaN()
	o.Range = nil
	config.Set(config.Peek() + 1)
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	s.Inspect(d.Points[8].ID)
	check()
	s.Inspect(d.Points[6].ID)
	check()
	o.ShowPoints = true
	config.Set(config.Peek() + 1)
	check()
	o.ShowPoints = false
	config.Set(config.Peek() + 1)
	check()
	o.ReduceMotion = false
	config.Set(config.Peek() + 1)
	d.Series[0].Values[3] = 65
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_ = tt.Image()
	tt.Advance(90 * time.Millisecond)
	_ = tt.Image()
	d.Series[0].Values[4] = 75
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_ = tt.Image()
	tt.Advance(time.Second)
	check()
	if pending(tt) {
		t.Fatal("settled path kept animation scheduled")
	}
}

func BenchmarkLineChartSettledMonotone(b *testing.B) {
	for _, n := range []int{36, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var s chart.LineChartState
			if err := s.Replace(linePathData(n)); err != nil {
				b.Fatal(err)
			}
			tt := newPlotTester(b, func() {
				chart.LineChart(&s, chart.LineChartOptions{HideLegend: true, ReduceMotion: true, Curve: native.CurveMonotone})
			}, 800, 400)
			tt.Frame()
			_ = tt.Image()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
				_ = tt.Image()
			}
		})
	}
}

func TestLineChartSettledCurveAllocationBudget(t *testing.T) {
	allocs := func(curve native.Curve) float64 {
		var s chart.LineChartState
		if err := s.Replace(linePathData(1024)); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.LineChart(&s, chart.LineChartOptions{HideLegend: true, ReduceMotion: true, Curve: curve})
		}, 800, 400)
		return testing.AllocsPerRun(20, func() { tt.Frame(); _ = tt.Image() })
	}
	linear, smooth := allocs(native.CurveLinear), allocs(native.CurveMonotone)
	// Smooth geometry needs temporary native interpolation buffers only when
	// it changes. Settled repaints should cost no more than a straight line.
	if smooth > linear+1 {
		t.Fatalf("settled smooth path allocates each repaint: linear=%g smooth=%g", linear, smooth)
	}
}
