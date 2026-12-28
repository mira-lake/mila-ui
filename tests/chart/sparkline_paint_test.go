package chart_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestSparklineRangeExcludesStrokeInPadding(t *testing.T) {
	for _, v := range []float64{-.05, -.001, 0, 1, 1.001, 1.05} {
		var state chart.SparklineState
		if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "a", Value: v}, {ID: "b", Value: v}}}); err != nil {
			t.Fatal(err)
		}
		tt := newReducedPlotTester(t, func() {
			chart.Sparkline(&state, chart.SparklineOptions{Inline: true, Width: 200, Height: 40, Static: true, Color: staticColor(style.RGB(230, 25, 85)), Curve: chart.SparklineLinear, Range: staticRange(&chart.LineChartRange{Max: 1})})
		}, 200, 40)
		img := tt.Image()
		visible := false
		for y := range 40 {
			c := img.RGBAAt(100, y)
			visible = visible || c.R > 180 && c.G < 120 && c.B < 160
		}
		if visible != (v >= 0 && v <= 1) {
			t.Errorf("value %g visible=%t", v, visible)
		}
	}
}

func TestSparklineStaticPreservesNewInspection(t *testing.T) {
	for _, id := range []string{"p0", "p1"} {
		var state chart.SparklineState
		if err := state.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		state.Inspect("p0")
		var events []string
		tt := newReducedPlotTester(t, func() {
			ui.Current().Post(func() { state.Inspect(id) })
			chart.Sparkline(&state, chart.SparklineOptions{Static: true, OnInspect: func(v string) { events = append(events, v) }})
		}, 200, 80)
		tt.Frame()
		if state.InspectedID() != id || len(events) > 0 {
			t.Errorf("host selected %q, got %q events %q", id, state.InspectedID(), events)
		}
	}
}

func TestSparklineSinglePointCrossfade(t *testing.T) {
	for _, selected := range []bool{false, true} {
		t.Run(fmt.Sprint(selected), func(t *testing.T) {
			var state chart.SparklineState
			replace := func(v float64) {
				if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "point", Value: v}}}); err != nil {
					t.Fatal(err)
				}
			}
			replace(.5)
			tt := newPlotTester(t, func() {
				chart.Sparkline(&state, chart.SparklineOptions{Inline: true, Width: 200, Height: 40, Color: staticColor(style.RGB(0, 255, 0)), Range: staticRange(&chart.LineChartRange{Max: 1})})
			}, 200, 40)
			if selected {
				state.Inspect("point")
			}
			tt.Advance(time.Second)
			green := func() int {
				c := tt.Image().RGBAAt(100, 20)
				return int(c.G) - int(c.R)
			}
			full := green()
			replace(math.NaN())
			tt.Frame()
			tt.Advance(52 * time.Millisecond)
			out := green()
			tt.Advance(time.Second)
			empty := green()
			replace(.5)
			tt.Frame()
			tt.Advance(52 * time.Millisecond)
			in := green()
			if out >= full || in >= full || in <= empty || (!selected && out <= empty) {
				t.Errorf("green intensity full %d fading out %d empty %d fading in %d", full, out, empty, in)
			}
		})
	}
}
