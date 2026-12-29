package chart_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestChartMidpointDuringValueChange(t *testing.T) {
	for _, kind := range []string{"line", "area", "sparkbar"} {
		t.Run(kind, func(t *testing.T) {
			var s chart.LineChartState
			var sp chart.SparklineState
			var got []string
			o := chart.LineChartOptions{
				Label: prop.Str("Graph"), HideLegend: true,
				FormatValue: func(y float64) string { return fmt.Sprintf("%.1f transactions/s", y) },
				Range:       func() *chart.LineChartRange { return &chart.LineChartRange{Max: 5} },
				OnActivate:  func(id string) { got = append(got, id) },
			}
			width := float32(560)
			inspected := s.InspectedID
			if kind == "sparkbar" {
				width = 300
				inspected = sp.InspectedID
			}
			replace := func(y float64, extra bool) {
				var err error
				if extra && kind == "sparkbar" {
					err = sp.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "l", Value: 1}, {ID: "a", Value: y}, {ID: "b", Value: 2}, {ID: "r", Value: 1}}})
				} else if extra {
					err = s.Replace(chart.LineChartSnapshot{
						Points: []chart.LineChartPoint{{ID: "l"}, {ID: "x", X: 4}, {ID: "a", X: 9}, {ID: "b", X: 29}, {ID: "z", X: 34}, {ID: "r", X: 38}},
						Series: []chart.LineChartSeries{{ID: "s", Values: []float64{1, 1, y, 2, 1, 1}}},
					})
				} else if kind == "sparkbar" {
					err = sp.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "a", Value: y}, {ID: "b", Value: 2}}})
				} else {
					err = s.Replace(chart.LineChartSnapshot{
						Points: []chart.LineChartPoint{{ID: "l"}, {ID: "a", X: 9}, {ID: "b", X: 29}, {ID: "r", X: 38}},
						Series: []chart.LineChartSeries{{ID: "s", Values: []float64{1, y, 2, 1}}},
					})
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			replace(1, false)
			h := testkit.New(t, func() {
				switch kind {
				case "line":
					chart.LineChart(&s, o)
				case "area":
					chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: o})
				case "sparkbar":
					chart.Sparkline(&sp, chart.SparklineOptions{
						Label: o.Label, Kind: chart.SparklineBar, Width: 300, Height: 120, Range: o.Range, OnActivate: o.OnActivate,
					})
				}
			}, testkit.WithSize(width, 400), testkit.WithoutTheme())
			h.SettleFrames(2)
			h.Advance(time.Second)
			plot := func() ui.Rect { return h.MustAccessByRole(ui.RoleGroup, "Graph").Bounds }
			bounds := plot()
			p := ui.Point{X: bounds.Center().X, Y: 80}
			h.MoveTo(p)
			first := inspected()
			replace(3, false)
			h.Frame()
			started := h.Now()
			h.Advance(19 * time.Millisecond)
			elapsed := h.Now().Sub(started)
			before := inspected()
			click := func() {
				if plot() != bounds {
					t.Fatalf("plot moved %v -> %v", bounds, plot())
				}
				h.Press(p, 0)
				h.SettleFrames(3)
				h.Release(p)
			}
			click()
			h.Advance(time.Second)
			click()
			if first != "a" || before != "a" || len(got) != 2 || got[0] != "a" || got[1] != "a" {
				t.Fatalf("p=%v elapsed=%v hover=%q before=%q activated=%q want [a a]", p, elapsed, first, before, got)
			}
			for _, extra := range []bool{true, false} {
				replace(3, extra)
				h.Frame()
				// Let the entering bars pass the existing points first.
				h.Advance(120 * time.Millisecond)
				got = nil
				h.Press(p, 0)
				down := inspected()
				h.Advance(time.Second)
				h.Release(p)
				if down != "a" || len(got) != 1 || got[0] != "a" {
					t.Fatalf("extra=%t pressed=%q activated=%v", extra, down, got)
				}
			}
		})
	}
}
