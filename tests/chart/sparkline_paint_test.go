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

func TestSparklineRangeExcludesDisconnectedStroke(t *testing.T) {
	for _, v := range []float64{-.001, 1.001} {
		for _, area := range []bool{false, true} {
			var state chart.SparklineState
			points := []chart.SparklinePoint{{ID: "a", Value: .5}, {ID: "b", Value: .5}, {ID: "gap", Value: math.NaN()}, {ID: "c", Value: v}, {ID: "d", Value: v}}
			if err := state.Replace(chart.SparklineSnapshot{Points: points}); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				chart.Sparkline(&state, chart.SparklineOptions{Inline: true, Width: 200, Height: 40, Static: true, Area: area, Color: staticColor(style.RGB(230, 25, 85)), Curve: chart.SparklineLinear, Range: staticRange(&chart.LineChartRange{Max: 1})})
			}, 200, 40)
			img := tt.Image()
			visible := func(x int) bool {
				for y := range 40 {
					c := img.RGBAAt(x, y)
					if c.R > 180 && c.G < 120 && c.B < 160 {
						return true
					}
				}
				return false
			}
			if !visible(25) || visible(175) {
				t.Errorf("value %g area=%t: on-screen %t, outside %t", v, area, visible(25), visible(175))
			}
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
				img := tt.Image()
				// Sample symmetric pixel centers clear of the cursor stroke.
				left, right := img.RGBAAt(98, 20), img.RGBAAt(101, 20)
				l, r := int(left.G)-int(left.R), int(right.G)-int(right.R)
				if l != r {
					t.Errorf("split dot: green left %d right %d", l, r)
				}
				return l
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
			if out >= full || in >= full || in <= empty || out <= empty {
				t.Errorf("green intensity full %d fading out %d empty %d fading in %d", full, out, empty, in)
			}
		})
	}
}
