package chart_test

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func pending(t *ui.Tester) bool { return t.FrameRequested() || t.Animating() || t.Timers() != 0 }

// Include the layout feedback frame for axes and anchored readouts.
func newPlotTester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := testkit.New(t, view, testkit.WithSize(w, h), testkit.WithoutTheme()).Tester
	tt.Frame()
	tt.Frame()
	return tt
}

func newReducedPlotTester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := testkit.New(t, view, testkit.WithSize(w, h), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()
	return tt
}

func staticRange(r *chart.LineChartRange) func() *chart.LineChartRange {
	return func() *chart.LineChartRange { return r }
}

func staticThresholds(th ...chart.LineChartThreshold) func() []chart.LineChartThreshold {
	return func() []chart.LineChartThreshold { return th }
}

func staticTone(tone chart.SparklineTone) func() chart.SparklineTone {
	return func() chart.SparklineTone { return tone }
}

func staticColor(c style.Color) func() style.Color {
	return func() style.Color { return c }
}

func TestBarChartStationaryPointerWaitsForNewMarks(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode chart.BarChartMode
	}{
		{"grouped", chart.BarGrouped}, {"stacked", chart.BarStacked}, {"normalized", chart.BarNormalized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state chart.BarChartState
			data := chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}},
				Series: []chart.BarChartSeries{
					{ID: "low", Label: "Low", Values: []float64{40, 20}},
					{ID: "high", Label: "High", Values: []float64{60, 80}},
				},
			}
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view := newPlotTester(t, func() {
				chart.BarChart(&state, chart.BarChartOptions{Mode: tc.mode, HideLegend: true, HideValueAxis: true, HideHelp: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})})
			}, 560, 400)
			mark, ok := view.AccessNamed("First, Low: 40")
			if !ok {
				t.Fatal("missing initial column")
			}
			view.MoveTo(mark.Bounds.Center())
			rowBackground := func(label string) color.RGBA {
				t.Helper()
				r, ok := view.Find(label)
				if !ok || r.W <= 0 {
					t.Fatalf("missing %s readout", label)
				}
				return view.Image().RGBAAt(int(r.X)-2, int(r.Y+r.H/2))
			}
			emphasized, plain := rowBackground("Low"), rowBackground("High")
			if emphasized == plain {
				t.Fatal("initial pointer did not emphasize Low")
			}
			// The same position will belong to High after the columns move.
			if tc.mode == chart.BarGrouped {
				data.Series[0], data.Series[1] = data.Series[1], data.Series[0]
			} else {
				data.Series[0].Values[0], data.Series[1].Values[0] = 10, 90
			}
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if !pending(view) || rowBackground("Low") != plain || rowBackground("High") != plain {
				t.Error("readout must omit emphasis during the transition")
			}
			view.Advance(400 * time.Millisecond)
			if pending(view) || rowBackground("Low") != plain || rowBackground("High") != emphasized {
				t.Error("stationary pointer did not recover emphasis on High after settling")
			}
		})
	}
}

func TestBarChartEmptyTransition(t *testing.T) {
	for _, tc := range []struct {
		name              string
		mode              chart.BarChartMode
		segmented, target bool
	}{
		{"grouped", chart.BarGrouped, false, false},
		{"stacked", chart.BarStacked, false, false},
		{"normalized", chart.BarNormalized, false, false},
		{"segmented", chart.BarStacked, true, false},
		{"target", chart.BarStacked, false, true},
	} {
		for _, empty := range []string{"hidden", "missing"} {
			t.Run(tc.name+"/"+empty, func(t *testing.T) {
				var state chart.BarChartState
				data := barData()
				if !tc.target {
					data.Targets = nil
				}
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				view := newPlotTester(t, func() {
					chart.BarChart(&state, chart.BarChartOptions{Mode: tc.mode, Segmented: tc.segmented, HideLegend: true, HideValueAxis: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})})
				}, 540, 360)
				data.Series[0].Values[0] = 50
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				view.Frame()
				if !pending(view) {
					t.Fatal("visible update did not start a transition")
				}
				if empty == "hidden" {
					if !state.SetSeriesVisible("s", false) {
						t.Fatal("missing series")
					}
				} else {
					for i := range data.Series[0].Values {
						data.Series[0].Values[i] = math.NaN()
					}
					if err := state.Replace(data); err != nil {
						t.Fatal(err)
					}
				}
				view.Frame()
				view.Frame()
				if !tc.target {
					if pending(view) {
						t.Fatalf("no marks left but frame=%t animating=%t timers=%d", view.FrameRequested(), view.Animating(), view.Timers())
					}
					return
				}
				view.Advance(400 * time.Millisecond)
				line, ok := view.AccessNamed("Goal: 12")
				if !ok || line.Bounds.W <= 0 || line.Bounds.H <= 0 {
					t.Fatal("target-only plot lost its line")
				}
				p := line.Bounds.Center()
				img := view.Image()
				if img.RGBAAt(int(p.X), int(p.Y)) == img.RGBAAt(int(p.X), int(p.Y)-5) {
					t.Fatal("accessible target was not painted")
				}
			})
		}
	}
}

func TestPlotCaptureReplacement(t *testing.T) {
	for _, kind := range []string{"line", "area", "pie", "bar", "sparkline"} {
		t.Run(kind, func(t *testing.T) {
			var trend chart.LineChartState
			var pie chart.PieChartState
			var bars chart.BarChartState
			var samples chart.SparklineState
			for _, err := range []error{trend.Replace(lineData()), pie.Replace(pieData()), bars.Replace(barData()), samples.Replace(sparklineSample())} {
				if err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			hit := func(string) { calls++ }
			tester := newReducedPlotTester(t, func() {
				switch kind {
				case "line", "area":
					opt := chart.LineChartOptions{Label: prop.Str("Chart"), HideLegend: true, OnActivate: hit}
					if kind == "area" {
						chart.AreaChart(&trend, chart.AreaChartOptions{LineChartOptions: opt})
					} else {
						chart.LineChart(&trend, opt)
					}
				case "pie":
					chart.PieChart(&pie, chart.PieChartOptions{Label: prop.Str("Chart"), HideLegend: true, OnActivate: hit})
				case "bar":
					chart.BarChart(&bars, chart.BarChartOptions{Label: prop.Str("Chart"), HideLegend: true, OnActivate: hit})
				case "sparkline":
					chart.Sparkline(&samples, chart.SparklineOptions{Label: prop.Str("Chart"), OnActivate: hit})
				}
				ui.ButtonBase().Label("Next").Style(style.Height(40), style.Width(120))
			}, 480, 540)
			node, ok := tester.AccessByRole(ui.RoleGroup, "Chart")
			if !ok {
				t.Fatal("missing chart")
			}
			a := node.Bounds.Center()
			if kind == "pie" {
				a.X += 45
				a.Y -= 45
			}
			b, ok := tester.Find("Next")
			if !ok {
				t.Fatal("missing second target")
			}
			for _, button := range []int{1, 2} {
				for _, release := range []ui.Point{b.Center(), a} {
					tester.PressButton(a, 0, 1)
					tester.PressButton(b.Center(), button, 1)
					tester.ReleaseButton(release, 0)
					tester.ReleaseButton(b.Center(), button)
					if calls != 0 {
						t.Fatalf("button %d left the plot armed", button)
					}
					tester.ClickAt(a)
					if calls != 1 {
						t.Fatalf("fresh click after button %d activated %d times", button, calls)
					}
					calls = 0
				}
			}
		})
	}
}

func TestChartStopsScheduledPaint(t *testing.T) {
	for _, kind := range []string{"LineChart", "AreaChart", "PieChart", "BarChart", "Sparkline"} {
		t.Run(kind, func(t *testing.T) {
			f := chartMotionFixture(kind)
			if err := f.revise(10); err != nil {
				t.Fatal(err)
			}
			visible := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			tester := newPlotTester(t, func() {
				ui.Show(visible.Get, func() { f.build().Disabled(disabled) })
			}, 420, 360)
			tester.Advance(time.Second)
			for seq, stop := range []string{"inactive", "disabled", "detach"} {
				if err := f.revise(float64(40 + seq*15)); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				if !pending(tester) {
					t.Fatalf("no transition before %s", stop)
				}
				switch stop {
				case "inactive":
					tester.SetWindowActive(false)
				case "disabled":
					disabled.Set(true)
					tester.Frame()
				case "detach":
					visible.Set(false)
				}
				if n := tester.Timers(); n != 0 {
					t.Fatalf("%s retained %d timers", stop, n)
				}
				tester.Frame()
				tester.Frame()
				if pending(tester) {
					t.Fatalf("%s kept drawing", stop)
				}
				tester.SetWindowActive(true)
				disabled.Set(false)
				tester.Frame()
			}
		})
	}
}

func TestWideSparklineBaseline(t *testing.T) {
	var state chart.SparklineState
	if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "missing", Value: math.NaN()}}}); err != nil {
		t.Fatal(err)
	}
	view := newReducedPlotTester(t, func() {
		ui.ScrollView().Style(style.Overflow(style.ScrollX), style.Width(300)).Children(func() {
			chart.Sparkline(&state, chart.SparklineOptions{Width: 1 << 29, Height: 50, Static: true})
		})
	}, 340, 100)
	view.Frame()
	if pending(view) {
		t.Fatal("wide missing data keeps requesting frames")
	}
}

// Compare equal polls with a changed sample at the same viewport and cadence.
func BenchmarkChartStream(b *testing.B) {
	for _, n := range []int{256, 4096} {
		for _, work := range []string{"idle", "repeat", "change"} {
			b.Run(fmt.Sprintf("%d/%s", n, work), func(b *testing.B) {
				data := areaPathData(n)
				var state chart.LineChartState
				if err := state.Replace(data); err != nil {
					b.Fatal(err)
				}
				view := newPlotTester(b, func() {
					chart.LineChart(&state, chart.LineChartOptions{Height: 180, HideLegend: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})})
				}, 640, 260)
				view.Advance(time.Second)
				values := data.Series[0].Values
				b.ReportAllocs()
				for b.Loop() {
					if work == "change" {
						values[n-1] = 100 - values[n-1]
					}
					if work != "idle" {
						if err := state.Replace(data); err != nil {
							b.Fatal(err)
						}
					}
					view.Frame()
				}
			})
		}
	}
}

func BenchmarkChartStreamSlidingWindow(b *testing.B) {
	for _, n := range []int{36, 4096} {
		for _, mode := range []string{"shiftX", "slide"} {
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) {
				makeData := func(offset int) chart.LineChartSnapshot {
					d := chart.LineChartSnapshot{
						Points: make([]chart.LineChartPoint, n),
						Series: []chart.LineChartSeries{
							{ID: "a", Label: "Alpha", Values: make([]float64, n)},
							{ID: "b", Label: "Beta", Values: make([]float64, n)},
							{ID: "c", Label: "Gamma", Values: make([]float64, n)},
						},
					}
					for i := range n {
						idx := i
						if mode == "slide" {
							idx = offset + i
						}
						d.Points[i] = chart.LineChartPoint{
							ID:    fmt.Sprintf("p%d", idx),
							Label: fmt.Sprintf("%02d:%02d", (idx/60)%24, idx%60),
							X:     float64(offset + i),
						}
						for k := range d.Series {
							d.Series[k].Values[i] = 40 + 20*math.Sin(float64(idx+k)*0.05)
						}
					}
					return d
				}
				var state chart.LineChartState
				if err := state.Replace(makeData(0)); err != nil {
					b.Fatal(err)
				}
				view := newReducedPlotTester(b, func() {
					chart.LineChart(&state, chart.LineChartOptions{
						Height:     180,
						HideLegend: true,
						Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
					})
				}, 640, 260)
				view.Frame()
				step := 0
				b.ReportAllocs()
				for b.Loop() {
					step++
					if err := state.Replace(makeData(step)); err != nil {
						b.Fatal(err)
					}
					view.Frame()
				}
			})
		}
	}
}

func TestChartScopedPalette(t *testing.T) {
	first, second := ui.LightTheme(), ui.LightTheme()
	first.Accent = style.RGB(194, 43, 72)
	second.Accent = style.RGB(31, 101, 198)
	palette := ui.NewSignal(first)
	build := func(color style.Color) *ui.Tester {
		var state chart.LineChartState
		data := lineData()
		data.Series[0].Color = color
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
		return newReducedPlotTester(t, func() {
			ui.Themed(palette).Children(func() {
				chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{HideLegend: true, Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Limit", Value: 10, Color: color})}})
			})
		}, 420, 340)
	}
	live := build(style.Palette.Accent)
	for _, p := range []*ui.Theme{first, second, first} {
		palette.Set(p)
		live.Frame()
		if !bytes.Equal(live.Image().Pix, build(p.Accent).Image().Pix) {
			t.Fatal("scoped accent differed from explicit chart colors")
		}
	}
}

func TestPlotDisabledLayersAndTransform(t *testing.T) {
	var state chart.LineChartState
	if err := state.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	parent, chain := ui.NewSignal(false), ui.NewSignal(true)
	calls := 0
	tester := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Disabled(style.Pose(style.Transform{SkewX: 45, SkewY: 45}))).Disabled(parent).Children(func() {
			chart.LineChart(&state, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true, OnActivate: func(string) { calls++ }}).Disabled(chain)
		})
	}, 480, 400)
	plot, ok := tester.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || !plot.Disabled {
		t.Fatal("chained disable did not disable plot")
	}
	at := plot.Bounds.Center()
	tester.ClickAt(at)
	chain.Set(false)
	tester.Frame()
	for _, gate := range []*ui.Signal[bool]{parent, chain} {
		tester.PressButton(at, 0, 1)
		gate.Set(true)
		tester.Frame()
		tester.ReleaseButton(at, 0)
		tester.Key(0, ui.KeyEnter)
		if calls != 0 {
			t.Fatal("disabled plot activated")
		}
		gate.Set(false)
		tester.Frame()
	}
	tester.ClickAt(at)
	if calls != 1 {
		t.Fatalf("restored click count = %d", calls)
	}
}

func TestSparklineTouchReentrantReplacement(t *testing.T) {
	var state chart.SparklineState
	if err := state.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	calls := 0
	tester := newReducedPlotTester(t, func() {
		chart.Sparkline(&state, chart.SparklineOptions{Label: prop.Str("Metric"), OnInspect: func(id string) {
			if id == "" {
				if err := state.Replace(chart.SparklineSnapshot{}); err != nil {
					t.Fatal(err)
				}
			}
		}, OnActivate: func(string) { calls++ }})
	}, 380, 200)
	tester.UsePointer(ui.PointerTouch, .5)
	area, ok := tester.AccessByRole(ui.RoleGroup, "Metric")
	if !ok {
		t.Fatal("missing plot")
	}
	tester.Press(area.Bounds.Center(), 0)
	if state.InspectedID() == "" {
		t.Fatal("press never inspected a sample")
	}
	tester.Release(area.Bounds.Center())
	tester.Frame()
	if calls != 0 || state.InspectedID() != "" || state.Inspect("p2") {
		t.Fatal("release activated an obsolete sample after replacement")
	}
}
