package chart_test

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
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
		bound := &first
		view := func(c *ui.Context) {
			chart.Sparkline(c, bound, chart.SparklineOptions{Kind: kind, Range: &chart.LineChartRange{Min: 0, Max: 10}, Static: true, ReduceMotion: true})
		}
		tt := ui.NewTester(view, 180, 80)
		before := bytes.Clone(tt.Image().Pix)
		bound = &second
		tt.Frame()
		fresh := ui.NewTester(view, 180, 80)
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
		ink := ui.RGB(230, 25, 85)
		tt := ui.NewTester(func(c *ui.Context) {
			chart.Sparkline(c, &state, chart.SparklineOptions{
				Inline: true, Width: 200, Height: 40, Static: true, ReduceMotion: true,
				Color: ink, Curve: chart.SparklineLinear, Range: &chart.LineChartRange{Min: 0, Max: 1},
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
		ink := ui.RGB(230, 25, 85)
		view := func(c *ui.Context) {
			chart.Sparkline(c, &state, chart.SparklineOptions{
				Kind: chart.SparklineBar, Inline: true, Width: 200, Height: 40, Static: true, ReduceMotion: true,
				Color: ink, Range: &bounds,
			})
		}
		if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{
			{ID: "negative", Value: -5}, {ID: "zero", Value: 0}, {ID: "positive", Value: 5},
		}}); err != nil {
			t.Fatal(err)
		}
		img := ui.NewTester(view, 200, 40).Image()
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Scale(.5, .5).Children(func() {
			chart.Sparkline(c, &state, chart.SparklineOptions{Label: "Trend", Width: 240, ReduceMotion: true})
		})
	}, 340, 200)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok {
		t.Fatal("sparkline plot missing")
	}
	r := plot.Bounds
	tt.Move(r.X+r.W*.36, r.Y+r.H/2)
	if got := state.SelectedID(); got != "p1" {
		t.Fatalf("scaled plot inspected %q, want p1", got)
	}
}

func TestSparklineEmptySnapshotsAreImmediatelyIdle(t *testing.T) {
	for _, kind := range []chart.SparklineKind{chart.SparklineLine, chart.SparklineBar} {
		var state chart.SparklineState
		view := func(c *ui.Context) {
			chart.Sparkline(c, &state, chart.SparklineOptions{Kind: kind, Static: true})
		}
		if tt := ui.NewTester(view, 180, 70); tt.FramePending() {
			t.Errorf("empty kind %d requested an entrance frame", kind)
		}
		if err := state.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(view, 180, 70)
		if err := state.Replace(chart.SparklineSnapshot{}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.FramePending() {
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
			tt := ui.NewTester(func(c *ui.Context) {
				switch kind {
				case "line":
					chart.LineChart(c, &trend, chart.LineChartOptions{Label: "Plot", ReduceMotion: true, HideLegend: true, OnActivate: activate})
				case "area":
					chart.AreaChart(c, &trend, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: "Plot", ReduceMotion: true, HideLegend: true, OnActivate: activate}})
				case "bar":
					chart.BarChart(c, &bar, chart.BarChartOptions{Label: "Plot", ReduceMotion: true, HideLegend: true, OnActivate: activate})
				case "pie":
					chart.PieChart(c, &pie, chart.PieChartOptions{Label: "Plot", ReduceMotion: true, HideLegend: true, OnActivate: activate})
				case "sparkline":
					chart.Sparkline(c, &spark, chart.SparklineOptions{Label: "Plot", ReduceMotion: true, OnActivate: activate})
				}
			}, 460, 380)
			selected := map[string]func() string{"line": trend.SelectedID, "area": trend.SelectedID, "bar": bar.SelectedID, "pie": pie.InspectedID, "sparkline": spark.SelectedID}[kind]
			p, ok := tt.AccessByRole(ui.RoleGroup, "Plot")
			if !ok {
				t.Fatal("plot missing")
			}
			tt.Move(p.Bounds.X+p.Bounds.W*.55, p.Bounds.Y+p.Bounds.H*.5)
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
			tt.Move(x, y)
			if selected() == "" {
				t.Error("pointer inspection did not resume on fresh movement")
			}
			tt.Press(x, y)
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
			tt.Release(x, y)
			if activations != 0 {
				t.Errorf("release from before hide activated %d times", activations)
			}
			tt.ClickAt(x, y)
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
		bound, mounted := &previous, true
		tt := ui.NewTester(func(c *ui.Context) {
			if mounted {
				chart.LineChart(c, bound, chart.LineChartOptions{Label: "Trend", HideLegend: true, ReduceMotion: true})
			}
		}, 460, 380)
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		if !ok {
			t.Fatal("plot missing")
		}
		r := plot.Bounds
		tt.Move(r.X+r.W*.3, r.Y+r.H*.5)
		if previous.SelectedID() == "" {
			t.Fatal("pointer did not inspect the previous chart")
		}
		if rebind {
			bound = &next
		} else {
			mounted = false
		}
		tt.Frame()
		tt.Frame()
		if id := previous.SelectedID(); id != "" {
			t.Errorf("retired plot retained inspection %q (rebind = %v)", id, rebind)
		}
		if id := next.SelectedID(); id != "c" {
			t.Errorf("retirement changed another model's inspection to %q (rebind = %v)", id, rebind)
		}
	}
}
