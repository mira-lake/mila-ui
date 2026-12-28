package chart_test

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSparklineSameRevisionStateSwapUsesCurrentGeometry(t *testing.T) {
	for _, kind := range []chart.SparklineKind{chart.SparklineLine, chart.SparklineBar} {
		var first, second chart.SparklineState
		for _, fixture := range []struct {
			state *chart.SparklineState
			value float64
		}{{&first, 8}, {&second, 2}} {
			if err := fixture.state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{
				{ID: "start", Value: 1}, {ID: "middle", Value: fixture.value}, {ID: "end", Value: 10},
			}}); err != nil {
				t.Fatal(err)
			}
		}
		bound := ui.NewSignal(&first)
		view := func() {
			ui.DynamicOn(bound.Get, func(bound *chart.SparklineState) {
				chart.Sparkline(bound, chart.SparklineOptions{Kind: kind, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 10}), Static: true})
			})
		}
		tt := newReducedPlotTester(t, view, 180, 80)
		before := bytes.Clone(tt.Image().Pix)
		bound.Set(&second)
		tt.Frame()
		fresh := newReducedPlotTester(t, view, 180, 80)
		if bytes.Equal(before, tt.Image().Pix) || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
			t.Errorf("sparkline kind %d did not paint the newly bound snapshot", kind)
		}
	}
}

func TestSparklineExplicitRangeClipsAtProportionalCrossing(t *testing.T) {
	for _, outside := range []float64{10, math.MaxFloat64 / 8} {
		var state chart.SparklineState
		if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{
			{ID: "first", Value: .25}, {ID: "last", Value: outside},
		}}); err != nil {
			t.Fatal(err)
		}
		ink := s.RGB(230, 25, 85)
		tt := newReducedPlotTester(t, func() {
			chart.Sparkline(&state, chart.SparklineOptions{
				Inline: true, Width: 200, Height: 40, Static: true,
				Color: staticColor(ink), Curve: chart.SparklineLinear, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 1}),
			})
		}, 200, 40)
		img := tt.Image()
		left, right := 0, 0
		for y := range 38 {
			for x := range 200 {
				c := img.RGBAAt(x, y)
				if c.R < 180 || c.G > 120 || c.B > 160 {
					continue
				}
				if x < 32 {
					left++
				} else {
					right++
				}
			}
		}
		if left == 0 || right != 0 {
			t.Errorf("out-of-range value %g painted %d pixels near the true crossing and %d across the rest of the plot", outside, left, right)
		}
	}
}

func TestSparklineBarExplicitRangeSkipsDisjointIntervals(t *testing.T) {
	for _, bounds := range []chart.LineChartRange{{Min: 10, Max: 20}, {Min: -20, Max: -10}} {
		var state chart.SparklineState
		ink := s.RGB(230, 25, 85)
		view := func() {
			chart.Sparkline(&state, chart.SparklineOptions{
				Kind: chart.SparklineBar, Inline: true, Width: 200, Height: 40, Static: true,
				Color: staticColor(ink), Range: staticRange(&bounds),
			})
		}
		if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{
			{ID: "negative", Value: -5}, {ID: "zero", Value: 0}, {ID: "positive", Value: 5},
		}}); err != nil {
			t.Fatal(err)
		}
		img := newReducedPlotTester(t, view, 200, 40).Image()
	pixels:
		for y := range 40 {
			for x := range 200 {
				c := img.RGBAAt(x, y)
				if c.R > 170 && c.G < 135 && c.B < 165 {
					t.Errorf("range %+v painted a bar entirely outside the interval at %d,%d", bounds, x, y)
					break pixels
				}
			}
		}
	}
}

func TestSparklineScaledPointerUsesPlotLocalCoordinates(t *testing.T) {
	var state chart.SparklineState
	if err := state.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Style(s.Scale(.5)).Children(func() {
			chart.Sparkline(&state, chart.SparklineOptions{Label: prop.Str("Trend"), Width: 240})
		})
	}, 340, 200)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok {
		t.Fatal("sparkline plot missing")
	}
	r := plot.Bounds
	tt.MoveTo(ui.Point{X: r.X + r.W*.36, Y: r.Y + r.H/2})
	if got := state.InspectedID(); got != "p1" {
		t.Fatalf("scaled plot inspected %q, want p1", got)
	}
}

func TestSparklineEmptySnapshotsAreImmediatelyIdle(t *testing.T) {
	for _, kind := range []chart.SparklineKind{chart.SparklineLine, chart.SparklineBar} {
		var state chart.SparklineState
		view := func() {
			chart.Sparkline(&state, chart.SparklineOptions{Kind: kind, Static: true})
		}
		if tt := newPlotTester(t, view, 180, 70); pending(tt) {
			t.Errorf("empty kind %d requested an entrance frame", kind)
		}
		if err := state.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, view, 180, 70)
		if err := state.Replace(chart.SparklineSnapshot{}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if pending(tt) {
			t.Errorf("cleared kind %d kept its animation running", kind)
		}
	}
}

func TestChartsWindowHideClearsPointerInspection(t *testing.T) {
	for _, kind := range []string{"line", "area", "bar", "pie", "sparkline"} {
		t.Run(kind, func(t *testing.T) {
			var trend chart.LineChartState
			var bar chart.BarChartState
			var pie chart.PieChartState
			var spark chart.SparklineState
			for _, err := range []error{
				trend.Replace(lineData()),
				bar.Replace(chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a"}}, Series: []chart.BarChartSeries{{ID: "series", Values: []float64{1}}}}),
				pie.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Value: 1}}}),
				spark.Replace(sparklineSample()),
			} {
				if err != nil {
					t.Fatal(err)
				}
			}
			var activations int
			activate := func(string) { activations++ }
			tt := newReducedPlotTester(t, func() {
				switch kind {
				case "line":
					chart.LineChart(&trend, chart.LineChartOptions{Label: prop.Str("Plot"), HideLegend: true, OnActivate: activate})
				case "area":
					chart.AreaChart(&trend, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: prop.Str("Plot"), HideLegend: true, OnActivate: activate}})
				case "bar":
					chart.BarChart(&bar, chart.BarChartOptions{Label: prop.Str("Plot"), HideLegend: true, OnActivate: activate})
				case "pie":
					chart.PieChart(&pie, chart.PieChartOptions{Label: prop.Str("Plot"), HideLegend: true, OnActivate: activate})
				case "sparkline":
					chart.Sparkline(&spark, chart.SparklineOptions{Label: prop.Str("Plot"), OnActivate: activate})
				}
			}, 460, 380)
			selected := map[string]func() string{"line": trend.InspectedID, "area": trend.InspectedID, "bar": bar.InspectedID, "pie": pie.InspectedID, "sparkline": spark.InspectedID}[kind]
			p, ok := tt.AccessByRole(ui.RoleGroup, "Plot")
			if !ok {
				t.Fatal("plot missing")
			}
			tt.MoveTo(ui.Point{X: p.Bounds.X + p.Bounds.W*.55, Y: p.Bounds.Y + p.Bounds.H*.5})
			if selected() == "" {
				t.Fatal("pointer did not inspect a sample")
			}
			tt.SetWindowHidden(true)
			if id := selected(); id != "" {
				t.Errorf("window hide retained pointer inspection %q", id)
			}
			tt.SetWindowHidden(false)
			if id := selected(); id != "" {
				t.Errorf("stationary pointer restored inspection %q on show", id)
			}
			x, y := p.Bounds.X+p.Bounds.W*.6, p.Bounds.Y+p.Bounds.H*.5
			tt.MoveTo(ui.Point{X: x, Y: y})
			if selected() == "" {
				t.Error("pointer inspection did not resume on fresh movement")
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
			tt.Release(ui.Point{X: x, Y: y})
			if activations != 0 {
				t.Errorf("release from before hide activated %d times", activations)
			}
			tt.ClickAt(ui.Point{X: x, Y: y})
			if activations != 1 {
				t.Errorf("fresh click left %d activations, want 1", activations)
			}
		})
	}
}

func TestLineChartRetiringPlotClearsOnlyPointerInspection(t *testing.T) {
	for _, rebind := range []bool{false, true} {
		var previous, next chart.LineChartState
		for _, state := range []*chart.LineChartState{&previous, &next} {
			if err := state.Replace(lineData()); err != nil {
				t.Fatal(err)
			}
		}
		next.Inspect("c")
		bound := ui.NewSignal(&previous)
		tt := newReducedPlotTester(t, func() {
			ui.DynamicOn(bound.Get, func(bound *chart.LineChartState) {
				if bound != nil {
					chart.LineChart(bound, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true})
				}
			})
		}, 460, 380)
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		if !ok {
			t.Fatal("plot missing")
		}
		r := plot.Bounds
		tt.MoveTo(ui.Point{X: r.X + r.W*.3, Y: r.Y + r.H*.5})
		if previous.InspectedID() == "" {
			t.Fatal("pointer did not inspect the previous chart")
		}
		if rebind {
			bound.Set(&next)
		} else {
			bound.Set(nil)
		}
		tt.Frame()
		tt.Frame()
		if id := previous.InspectedID(); id != "" {
			t.Errorf("retired plot retained inspection %q (rebind = %v)", id, rebind)
		}
		if id := next.InspectedID(); id != "c" {
			t.Errorf("retirement changed another model's inspection to %q (rebind = %v)", id, rebind)
		}
	}
}
