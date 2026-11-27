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

type motionFixture struct {
	build  func(*ui.Context, bool) ui.Element
	revise func(float64) error
}

func chartMotionFixture(kind string) motionFixture {
	domain := &chart.LineChartRange{Min: 0, Max: 100}
	switch kind {
	case "Sparkline", "SparklineInline":
		var state chart.SparklineState
		data := sparklineSample()
		return motionFixture{func(c *ui.Context, disabled bool) ui.Element {
			return chart.Sparkline(c, &state, chart.SparklineOptions{
				Label: "Plot", ShowValue: true, Inline: kind == "SparklineInline", Height: 48, Range: domain, Disabled: disabled,
			})
		}, func(v float64) error {
			data.Points[3].Value = v
			return state.Replace(data)
		}}
	case "PieChart":
		var state chart.PieChartState
		data := pieData()
		return motionFixture{func(c *ui.Context, disabled bool) ui.Element {
			return chart.PieChart(c, &state, chart.PieChartOptions{Label: "Plot", HideLegend: true, Height: 100, Disabled: disabled})
		}, func(v float64) error {
			data.Items[0].Value = v
			return state.Replace(data)
		}}
	case "BarChart", "BarTarget":
		var state chart.BarChartState
		data := barData()
		value := &data.Series[0].Values[0]
		if kind == "BarTarget" {
			value = &data.Targets[0].Value
		}
		return motionFixture{func(c *ui.Context, disabled bool) ui.Element {
			return chart.BarChart(c, &state, chart.BarChartOptions{Label: "Plot", HideLegend: true, Height: 120, Range: domain, Disabled: disabled})
		}, func(v float64) error {
			*value = v
			return state.Replace(data)
		}}
	default:
		var state chart.LineChartState
		data := lineData()
		return motionFixture{func(c *ui.Context, disabled bool) ui.Element {
			o := chart.LineChartOptions{Label: "Plot", HideLegend: true, Height: 120, Range: domain, Disabled: disabled}
			if kind == "AreaChart" {
				return chart.AreaChart(c, &state, chart.AreaChartOptions{LineChartOptions: o})
			}
			return chart.LineChart(c, &state, o)
		}, func(v float64) error {
			data.Series[0].Values[1] = v
			return state.Replace(data)
		}}
	}
}

func TestChartMotionAvailability(t *testing.T) {
	for _, kind := range []string{"Sparkline", "SparklineInline", "LineChart", "AreaChart", "PieChart", "BarChart", "BarTarget"} {
		for _, pause := range []string{"inactive", "minimized", "clip-margin", "layout-clip", "offscreen", "hidden-route", "option", "ancestor", "late-ancestor", "chained"} {
			t.Run(kind+"/"+pause, func(t *testing.T) {
				plot := chartMotionFixture(kind)
				revise := func(v float64) {
					t.Helper()
					if err := plot.revise(v); err != nil {
						t.Fatal(err)
					}
				}
				revise(20)
				var scroll ui.ScrollState
				var paused bool
				builds := 0
				view := ui.NewTester(func(c *ui.Context) {
					builds++
					ui.Scroll(c).Width(340).Height(178).Scrollbars(false).TrackScroll(&scroll).Children(func() {
						if pause == "layout-clip" {
							spacer := ui.Box(c).Height(0)
							if paused {
								spacer.Height(179)
							}
						}
						parent := ui.Column(c).FillWidth().Hidden(paused && pause == "hidden-route").Disabled(paused && pause == "ancestor")
						parent.Children(func() {
							element := plot.build(c, paused && pause == "option")
							if pause == "chained" {
								element.Disabled(paused)
							}
						})
						if pause == "late-ancestor" {
							parent.Disabled(paused)
						}
						ui.Box(c).Height(400)
					})
				}, 360, 200)
				if kind != "BarChart" && kind != "BarTarget" && !view.FramePending() {
					t.Fatal("newly mounted visible plot skipped its entrance")
				}
				view.Advance(time.Second)
				bounds, ok := view.AccessByRole(ui.RoleGroup, "Plot")
				if !ok || bounds.Bounds.H <= 0 {
					t.Fatal("missing visible plot")
				}
				setPaused := func(on bool) {
					paused = on
					switch pause {
					case "inactive":
						view.SetWindowActive(!on)
					case "minimized":
						view.SetWindowHidden(on)
					case "clip-margin":
						scroll.Y = 0
						if on {
							scroll.Y = bounds.Bounds.Y + bounds.Bounds.H + 1
						}
					case "offscreen":
						scroll.Y = 0
						if on {
							scroll.Y = scroll.MaxY
						}
					}
					view.Frame()
				}
				revise(85)
				view.Frame()
				view.Advance(32 * time.Millisecond)
				if !view.FramePending() {
					t.Fatal("visible revision did not start a transition")
				}
				setPaused(true)
				if view.FramePending() {
					t.Fatal("in-flight transition requested another frame while paused")
				}
				revise(48)
				view.Frame()
				if view.FramePending() {
					t.Fatal("revision while paused requested a frame")
				}
				before := builds
				view.Advance(48 * time.Millisecond)
				if before != builds || view.FramePending() {
					t.Fatal("paused plot scheduled more work")
				}
				setPaused(false)
				if view.FramePending() {
					t.Fatal("restoring the plot replayed a paused transition")
				}
				restored := bytes.Clone(view.Image().Pix)
				revise(16)
				view.Frame()
				start := bytes.Clone(view.Image().Pix)
				view.Advance(64 * time.Millisecond)
				mid := bytes.Clone(view.Image().Pix)
				if !view.FramePending() || bytes.Equal(start, mid) {
					t.Fatal("new data did not move the restored plot")
				}
				view.Advance(time.Second)
				if view.FramePending() || bytes.Equal(mid, view.Image().Pix) {
					t.Fatal("restored transition did not finish at its target")
				}
				revise(48)
				view.Frame()
				view.Advance(time.Second)
				if !bytes.Equal(restored, view.Image().Pix) {
					t.Fatal("restored plot did not show the latest paused revision")
				}
			})
		}
	}
}

func TestChartEnabledWithNewRevision(t *testing.T) {
	for _, kind := range []string{"Sparkline", "LineChart", "AreaChart", "PieChart", "BarChart", "BarTarget"} {
		for _, gate := range []string{"option", "ancestor", "late-ancestor", "chained"} {
			t.Run(kind+"/"+gate, func(t *testing.T) {
				plot := chartMotionFixture(kind)
				disabled := true
				if err := plot.revise(20); err != nil {
					t.Fatal(err)
				}
				view := ui.NewTester(func(c *ui.Context) {
					parent := ui.Column(c).FillWidth().Disabled(disabled && gate == "ancestor")
					parent.Children(func() {
						e := plot.build(c, disabled && gate == "option")
						if gate == "chained" {
							e.Disabled(disabled)
						}
					})
					if gate == "late-ancestor" {
						parent.Disabled(disabled)
					}
				}, 360, 200)
				view.Advance(time.Second)
				if view.FramePending() {
					t.Fatal("disabled plot did not settle")
				}
				disabled = false
				if err := plot.revise(85); err != nil {
					t.Fatal(err)
				}
				view.Frame()
				start := bytes.Clone(view.Image().Pix)
				view.Advance(64 * time.Millisecond)
				if !view.FramePending() || bytes.Equal(start, view.Image().Pix) {
					t.Fatal("enabling the plot skipped the new transition")
				}
				view.Advance(time.Second)
				if view.FramePending() {
					t.Fatal("transition after enabling the plot did not settle")
				}
			})
		}
	}
}

func TestSparklineClippedNumericReadout(t *testing.T) {
	var state chart.SparklineState
	var scroll ui.ScrollState
	data := sparklineSample()
	update := func(value float64) {
		t.Helper()
		data.Points[3].Value = value
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	update(20)
	view := ui.NewTester(func(c *ui.Context) {
		ui.ScrollHorizontal(c).Width(230).Height(60).Scrollbars(false).TrackScroll(&scroll).Children(func() {
			ui.Row(c).Children(func() {
				chart.Sparkline(c, &state, chart.SparklineOptions{Inline: true, ShowValue: true, Static: true, Change: "Change"})
				ui.Box(c).Width(400)
			})
		})
	}, 240, 70)
	view.Advance(time.Second)
	update(80)
	view.Frame()
	number, ok := view.Find("80")
	if !ok || !view.FramePending() {
		t.Fatal("missing rolling number")
	}
	// Leave the secondary text on screen and only the primary number in
	// the native paint margin. The plot is farther to the left.
	scroll.X = number.X + number.W + 1
	view.Frame()
	aside, ok := view.Find("Change")
	if !ok || aside.X < 0 || aside.X >= 230 {
		t.Fatalf("secondary reading is outside the viewport: %+v", aside)
	}
	if view.FramePending() {
		t.Fatal("clipped number kept rolling beside its visible secondary text")
	}
}

func TestSparklineRestoredNumericReadout(t *testing.T) {
	var state chart.SparklineState
	data := sparklineSample()
	update := func(value float64) {
		t.Helper()
		data.Points[3].Value = value
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	update(20)
	hidden := false
	view := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Hidden(hidden).Children(func() {
			chart.Sparkline(c, &state, chart.SparklineOptions{Inline: true, Static: true, ShowValue: true})
		})
	}, 240, 70)
	view.Advance(time.Second)
	hidden = true
	update(48)
	view.Frame()
	hidden = false
	view.Frame()
	number, ok := view.Find("48")
	if !ok || view.FramePending() {
		t.Fatal("restored value did not settle")
	}
	digits := func() []byte {
		img := view.Image()
		var pixels []byte
		for y := int(number.Y); y < int(number.Y+number.H); y++ {
			left, right := img.PixOffset(int(number.X), y), img.PixOffset(int(number.X+number.W), y)
			pixels = append(pixels, img.Pix[left:right]...)
		}
		return pixels
	}
	start := digits()
	update(86)
	view.Frame()
	view.Advance(64 * time.Millisecond)
	mid := digits()
	view.Advance(time.Second)
	if bytes.Equal(start, mid) || bytes.Equal(mid, digits()) {
		t.Fatal("first restored number did not roll through an intermediate value")
	}
}
