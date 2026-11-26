package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

// The two windows receive the same targets at the same times. Only the second
// host repeats its current target between changes.
func checkRepeatedSnapshot(t *testing.T, window func(float64) (*ui.Tester, func(float64))) {
	t.Helper()
	control, change := window(20)
	polled, repeat := window(20)
	control.Advance(60 * time.Millisecond)
	polled.Advance(60 * time.Millisecond)
	repeat(20)
	control.Frame()
	polled.Frame()
	if !bytes.Equal(control.Image().Pix, polled.Image().Pix) || control.FramePending() != polled.FramePending() {
		t.Fatal("polling changed the entrance")
	}
	control.Advance(time.Second)
	polled.Advance(time.Second)
	repeat(20)
	control.Frame()
	polled.Frame()
	initial := slices.Clone(control.Image().Pix)
	if control.FramePending() || polled.FramePending() || !bytes.Equal(initial, polled.Image().Pix) {
		t.Fatal("repeating a settled snapshot changed the image or requested another frame")
	}

	const target = 80
	change(target)
	repeat(target)
	control.Frame()
	polled.Frame()
	for sample := 1; sample <= 10; sample++ {
		const interval = 40 * time.Millisecond
		control.Advance(interval)
		polled.Advance(interval)
		repeat(target)
		control.Frame()
		polled.Frame()
		if !bytes.Equal(control.Image().Pix, polled.Image().Pix) || control.FramePending() != polled.FramePending() {
			t.Fatalf("polling changed the transition at %v", time.Duration(sample)*interval)
		}
	}
	fresh, _ := window(target)
	fresh.Advance(time.Second)
	if polled.FramePending() || bytes.Equal(initial, fresh.Image().Pix) || !bytes.Equal(polled.Image().Pix, fresh.Image().Pix) {
		t.Fatal("polling did not settle on the new target")
	}

	repeat(20)
	polled.Frame()
	polled.Advance(40 * time.Millisecond)
	polled.SetPreferences(ui.Preferences{ReduceMotion: true})
	repeat(20)
	polled.Frame()
	if polled.FramePending() || !bytes.Equal(polled.Image().Pix, initial) {
		t.Fatal("system reduced motion did not settle on the current snapshot")
	}
}

func checkInterpolatedSnapshots(t *testing.T, window func(float64) (*ui.Tester, func(float64))) {
	t.Helper()
	checkRepeatedSnapshot(t, window)
	view, update := window(20)
	view.Advance(time.Second)
	initial := slices.Clone(view.Image().Pix)
	update(80)
	view.Frame()
	view.Advance(80 * time.Millisecond)
	view.Frame()
	pose := slices.Clone(view.Image().Pix)
	if !view.FramePending() || bytes.Equal(pose, initial) {
		t.Fatal("the changed value did not animate")
	}
	update(40)
	view.Frame()
	if !bytes.Equal(pose, view.Image().Pix) {
		t.Fatal("new target jumped away from the current pose")
	}
	view.Advance(time.Second)
	fresh, _ := window(40)
	fresh.Advance(time.Second)
	if view.FramePending() || !bytes.Equal(view.Image().Pix, fresh.Image().Pix) {
		t.Fatal("interrupted transition did not reach the new target")
	}
}

func TestSparklineRepeatedSnapshotMotion(t *testing.T) {
	for _, kind := range []chart.SparklineKind{chart.SparklineLine, chart.SparklineBar} {
		for _, gap := range []bool{false, true} {
			t.Run(fmt.Sprintf("kind%d/gap%t", kind, gap), func(t *testing.T) {
				checkInterpolatedSnapshots(t, func(initial float64) (*ui.Tester, func(float64)) {
					var state chart.SparklineState
					update := func(value float64) {
						data := sparklineSample()
						data.Points[2].Value = value
						if !gap {
							data.Points[1].Value = 12
						}
						if err := state.Replace(data); err != nil {
							t.Fatal(err)
						}
					}
					update(initial)
					view := ui.NewTester(func(c *ui.Context) {
						chart.Sparkline(c, &state, chart.SparklineOptions{
							Inline: true, Static: true, Kind: kind, Range: &chart.LineChartRange{Min: 0, Max: 100},
						})
					}, 88, 24)
					return view, update
				})
			})
		}
	}
}

func TestTrendRepeatedSnapshotMotion(t *testing.T) {
	for _, kind := range []string{"line", "area"} {
		for _, gap := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/gap%t", kind, gap), func(t *testing.T) {
				checkInterpolatedSnapshots(t, func(initial float64) (*ui.Tester, func(float64)) {
					var state chart.LineChartState
					update := func(value float64) {
						values := []float64{10, 12, value, 90}
						if gap {
							values[1] = math.NaN()
						}
						if err := state.Replace(lineClipData(values)); err != nil {
							t.Fatal(err)
						}
					}
					update(initial)
					view := ui.NewTester(func(c *ui.Context) {
						opts := chart.LineChartOptions{Height: 140, HideLegend: true, Range: &chart.LineChartRange{Min: 0, Max: 100}}
						if kind == "line" {
							chart.LineChart(c, &state, opts)
						} else {
							chart.AreaChart(c, &state, chart.AreaChartOptions{LineChartOptions: opts})
						}
					}, 320, 200)
					return view, update
				})
			})
		}
	}
}

func TestBarChartRepeatedSnapshotMotion(t *testing.T) {
	for _, field := range []string{"observation", "target"} {
		t.Run(field, func(t *testing.T) {
			checkRepeatedSnapshot(t, func(initial float64) (*ui.Tester, func(float64)) {
				var state chart.BarChartState
				data := barData()
				data.Series = append(data.Series, chart.BarChartSeries{ID: "other", Values: []float64{1, 2, 3}})
				measurement := &data.Series[0].Values[1]
				if field == "target" {
					measurement = &data.Targets[0].Value
				}
				update := func(value float64) {
					*measurement = value
					if err := state.Replace(data); err != nil {
						t.Fatal(err)
					}
				}
				update(initial)
				if !state.Inspect("a") || !state.SetSeriesVisible("other", false) {
					t.Fatal("could not configure the inspected category and hidden series")
				}
				view := ui.NewTester(func(c *ui.Context) {
					chart.BarChart(c, &state, chart.BarChartOptions{Height: 180, HideLegend: true, Range: &chart.LineChartRange{Min: 0, Max: 100}})
					if state.SelectedID() != "a" || state.SeriesVisible("other") {
						t.Fatal("refresh lost inspection or legend visibility")
					}
				}, 440, 280)
				return view, update
			})
		})
	}
}

func TestPieChartRepeatedSnapshotMotion(t *testing.T) {
	checkRepeatedSnapshot(t, func(initial float64) (*ui.Tester, func(float64)) {
		var state chart.PieChartState
		update := func(value float64) {
			data := pieData()
			data.Items[1].Value = value
			data.Items[2].Value = math.Float64frombits(0x7ff8000000000042)
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
		}
		update(initial)
		if !state.Inspect("a") || !state.SetItemVisible("z", false) {
			t.Fatal("could not configure the inspected and hidden categories")
		}
		view := ui.NewTester(func(c *ui.Context) {
			chart.PieChart(c, &state, chart.PieChartOptions{Height: 180, HideLegend: true})
			if state.InspectedID() != "a" || state.ItemVisible("z") {
				t.Fatal("refresh lost inspection or legend visibility")
			}
		}, 440, 280)
		return view, update
	})
}
