package chart_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func finitePositiveRect(r ui.Rect) bool {
	return !math.IsNaN(float64(r.X)) && !math.IsInf(float64(r.X), 0) &&
		!math.IsNaN(float64(r.Y)) && !math.IsInf(float64(r.Y), 0) &&
		!math.IsNaN(float64(r.W)) && !math.IsInf(float64(r.W), 0) && r.W > 0 &&
		!math.IsNaN(float64(r.H)) && !math.IsInf(float64(r.H), 0) && r.H > 0
}

func TestChartNonFiniteDimensionsFallbackCleanly(t *testing.T) {
	badVals := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 0, -24}

	t.Run("LineChart", func(t *testing.T) {
		var s chart.LineChartState
		if err := s.Replace(lineData()); err != nil {
			t.Fatal(err)
		}
		for _, bad := range badVals {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				bounds = chart.LineChart(c, &s, chart.LineChartOptions{Height: bad, ReduceMotion: true}).Bounds()
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			if !finitePositiveRect(bounds) || bounds.H < 100 {
				t.Fatalf("LineChart Height=%v produced invalid bounds %+v", bad, bounds)
			}
		}
	})

	t.Run("AreaChart", func(t *testing.T) {
		var s chart.AreaChartState
		if err := s.Replace(chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{{ID: "a", Label: "10:00", X: 0}, {ID: "b", Label: "10:05", X: 5}},
			Series: []chart.AreaChartSeries{{ID: "s", Label: "Load", Values: []float64{10, 25}}},
		}); err != nil {
			t.Fatal(err)
		}
		for _, bad := range badVals {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				bounds = chart.AreaChart(c, &s, chart.AreaChartOptions{Height: bad, ReduceMotion: true}).Bounds()
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			if !finitePositiveRect(bounds) || bounds.H < 100 {
				t.Fatalf("AreaChart Height=%v produced invalid bounds %+v", bad, bounds)
			}
		}
	})

	t.Run("BarChart", func(t *testing.T) {
		var s chart.BarChartState
		if err := s.Replace(barData()); err != nil {
			t.Fatal(err)
		}
		for _, bad := range badVals {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				bounds = chart.BarChart(c, &s, chart.BarChartOptions{Height: bad, ReduceMotion: true}).Bounds()
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			if !finitePositiveRect(bounds) || bounds.H < 100 {
				t.Fatalf("BarChart Height=%v produced invalid bounds %+v", bad, bounds)
			}
		}
	})

	t.Run("PieChart", func(t *testing.T) {
		var s chart.PieChartState
		if err := s.Replace(pieData()); err != nil {
			t.Fatal(err)
		}
		for _, bad := range badVals {
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				bounds = chart.PieChart(c, &s, chart.PieChartOptions{Height: bad, ReduceMotion: true}).Bounds()
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			if !finitePositiveRect(bounds) || bounds.H < 100 {
				t.Fatalf("PieChart Height=%v produced invalid bounds %+v", bad, bounds)
			}
		}
	})

	t.Run("Sparkline", func(t *testing.T) {
		var s chart.SparklineState
		if err := s.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		for _, inline := range []bool{false, true} {
			for _, bad := range badVals {
				var bounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					bounds = chart.Sparkline(c, &s, chart.SparklineOptions{
						Label:        "Throughput",
						Unit:         "tok/s",
						ShowValue:    true,
						Inline:       inline,
						Width:        bad,
						Height:       bad,
						ReadoutWidth: bad,
						ReduceMotion: true,
					}).Bounds()
				}, 420, 200)
				tt.Frame()
				_ = tt.Image()
				if !finitePositiveRect(bounds) {
					t.Fatalf("Sparkline inline=%t bad=%v produced invalid bounds %+v", inline, bad, bounds)
				}
			}
		}
	})
}

func TestChartsDisabledMidAnimationSettleImmediately(t *testing.T) {
	for _, viaAncestor := range []bool{false, true} {
		mode := "option"
		if viaAncestor {
			mode = "ancestor"
		}

		t.Run("LineChart/"+mode, func(t *testing.T) {
			var s chart.LineChartState
			if err := s.Replace(lineData()); err != nil {
				t.Fatal(err)
			}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Disabled(viaAncestor && disabled).Children(func() {
					chart.LineChart(c, &s, chart.LineChartOptions{Disabled: !viaAncestor && disabled})
				})
			}, 500, 360)
			tt.Advance(2 * time.Second)
			next := lineData()
			next.Series[0].Values = []float64{20, 80, 60}
			if err := s.Replace(next); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active transition before disabling LineChart")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("LineChart (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("LineChart (%s) continued painting while disabled", mode)
			}
		})

		t.Run("BarChart/"+mode, func(t *testing.T) {
			var s chart.BarChartState
			if err := s.Replace(barData()); err != nil {
				t.Fatal(err)
			}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Disabled(viaAncestor && disabled).Children(func() {
					chart.BarChart(c, &s, chart.BarChartOptions{Disabled: !viaAncestor && disabled})
				})
			}, 500, 360)
			tt.Advance(2 * time.Second)
			next := barData()
			next.Series[0].Values = []float64{30, 18, 22}
			if err := s.Replace(next); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active transition before disabling BarChart")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("BarChart (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("BarChart (%s) continued painting while disabled", mode)
			}
		})

		t.Run("PieChart/"+mode, func(t *testing.T) {
			var s chart.PieChartState
			if err := s.Replace(pieData()); err != nil {
				t.Fatal(err)
			}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Disabled(viaAncestor && disabled).Children(func() {
					chart.PieChart(c, &s, chart.PieChartOptions{Disabled: !viaAncestor && disabled})
				})
			}, 500, 380)
			tt.Advance(2 * time.Second)
			next := pieData()
			next.Items[0].Value = 45
			if err := s.Replace(next); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active transition before disabling PieChart")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("PieChart (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("PieChart (%s) continued painting while disabled", mode)
			}
		})

		t.Run("Sparkline/"+mode, func(t *testing.T) {
			var s chart.SparklineState
			if err := s.Replace(sparklineSample()); err != nil {
				t.Fatal(err)
			}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Disabled(viaAncestor && disabled).Children(func() {
					chart.Sparkline(c, &s, chart.SparklineOptions{
						Label:     "Rate",
						Unit:      "req/s",
						ShowValue: true,
						Disabled:  !viaAncestor && disabled,
					})
				})
			}, 380, 140)
			tt.Advance(2 * time.Second)
			next := sparklineSample()
			next.Points[3].Value = 98
			if err := s.Replace(next); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active transition before disabling Sparkline")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("Sparkline (%s) kept scheduling frames while disabled", mode)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("Sparkline (%s) continued painting while disabled", mode)
			}
		})
	}
}
