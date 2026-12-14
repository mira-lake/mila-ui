package chart_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			var element ui.Element
			tt := newReducedPlotTester(t, func() {
				element = chart.LineChart(&s, chart.LineChartOptions{Height: bad})
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			bounds := element.Bounds()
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
			var element ui.Element
			tt := newReducedPlotTester(t, func() {
				element = chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Height: bad}})
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			bounds := element.Bounds()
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
			var element ui.Element
			tt := newReducedPlotTester(t, func() {
				element = chart.BarChart(&s, chart.BarChartOptions{Height: bad})
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			bounds := element.Bounds()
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
			var element ui.Element
			tt := newReducedPlotTester(t, func() {
				element = chart.PieChart(&s, chart.PieChartOptions{Height: bad})
			}, 480, 360)
			tt.Frame()
			_ = tt.Image()
			bounds := element.Bounds()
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
				var element ui.Element
				tt := newReducedPlotTester(t, func() {
					element = chart.Sparkline(&s, chart.SparklineOptions{
						Label:        prop.Str("Throughput"),
						Unit:         prop.Str("tok/s"),
						ShowValue:    true,
						Inline:       inline,
						Width:        bad,
						Height:       bad,
						ReadoutWidth: bad,
					})
				}, 420, 200)
				tt.Frame()
				_ = tt.Image()
				bounds := element.Bounds()
				if !finitePositiveRect(bounds) {
					t.Fatalf("Sparkline inline=%t bad=%v produced invalid bounds %+v", inline, bad, bounds)
				}
			}
		}
	})
}

type motionFixture struct {
	build  func() ui.Element
	revise func(float64) error
}

func chartMotionFixture(kind string) motionFixture {
	domain := staticRange(&chart.LineChartRange{Min: 0, Max: 100})
	switch kind {
	case "Sparkline", "SparklineInline":
		var state chart.SparklineState
		data := sparklineSample()
		return motionFixture{func() ui.Element {
			return chart.Sparkline(&state, chart.SparklineOptions{
				Label: prop.Str("Plot"), ShowValue: true, Inline: kind == "SparklineInline", Height: 48, Range: domain,
			})
		}, func(v float64) error {
			data.Points[3].Value = v
			return state.Replace(data)
		}}
	case "PieChart":
		var state chart.PieChartState
		data := pieData()
		return motionFixture{func() ui.Element {
			return chart.PieChart(&state, chart.PieChartOptions{Label: prop.Str("Plot"), HideLegend: true, Height: 100})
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
		return motionFixture{func() ui.Element {
			return chart.BarChart(&state, chart.BarChartOptions{Label: prop.Str("Plot"), HideLegend: true, Height: 120, Range: domain})
		}, func(v float64) error {
			*value = v
			return state.Replace(data)
		}}
	default:
		var state chart.LineChartState
		data := lineData()
		return motionFixture{func() ui.Element {
			o := chart.LineChartOptions{Label: prop.Str("Plot"), HideLegend: true, Height: 120, Range: domain}
			if kind == "AreaChart" {
				return chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: o})
			}
			return chart.LineChart(&state, o)
		}, func(v float64) error {
			data.Series[0].Values[1] = v
			return state.Replace(data)
		}}
	}
}

func TestChartMotionAvailability(t *testing.T) {
	for _, kind := range []string{"Sparkline", "SparklineInline", "LineChart", "AreaChart", "PieChart", "BarChart", "BarTarget"} {
		for _, pause := range []string{"inactive", "minimized", "clip-margin", "layout-clip", "offscreen", "hidden-route", "ancestor", "late-ancestor", "chained"} {
			t.Run(kind+"/"+pause, func(t *testing.T) {
				plot := chartMotionFixture(kind)
				revise := func(v float64) {
					t.Helper()
					if err := plot.revise(v); err != nil {
						t.Fatal(err)
					}
				}
				revise(20)
				scroll := ui.NewScrollState()
				paused := ui.NewSignal(false)
				builds := 0
				view := newPlotTester(t, func() {
					builds++
					ui.ScrollView().Style(style.Width(340), style.Height(178)).Scrollbars(false).TrackScroll(scroll).Children(func() {
						if pause == "layout-clip" {
							ui.Box().Style(style.Height(func() float32 {
								if paused.Get() {
									return 179
								}
								return 0
							}))
						}
						parent := ui.Column().Style(style.Width(style.Fill)).Hidden(func() bool { return paused.Get() && pause == "hidden-route" }).Disabled(func() bool { return paused.Get() && pause == "ancestor" })
						parent.Children(func() {
							element := plot.build()
							if pause == "chained" {
								element.Disabled(paused)
							}
						})
						if pause == "late-ancestor" {
							parent.Disabled(paused)
						}
						ui.Box().Style(style.Height(400))
					})
				}, 360, 200)
				if kind != "BarChart" && kind != "BarTarget" && !pending(view) {
					t.Fatal("newly mounted visible plot skipped its entrance")
				}
				view.Advance(time.Second)
				bounds, ok := view.AccessByRole(ui.RoleGroup, "Plot")
				if !ok || bounds.Bounds.H <= 0 {
					t.Fatal("missing visible plot")
				}
				setPaused := func(on bool) {
					paused.Set(on)
					switch pause {
					case "inactive":
						view.SetWindowActive(!on)
					case "minimized":
						view.SetWindowHidden(on)
					case "clip-margin":
						scroll.ScrollTo(0, 0)
						if on {
							scroll.ScrollTo(0, bounds.Bounds.Y+bounds.Bounds.H+1)
						}
					case "offscreen":
						scroll.ScrollTo(0, 0)
						if on {
							scroll.ScrollTo(0, scroll.MaxY())
						}
					}
					view.Frame()
					view.Frame()
				}
				revise(85)
				view.Frame()
				view.Advance(32 * time.Millisecond)
				if !pending(view) {
					t.Fatal("visible revision did not start a transition")
				}
				setPaused(true)
				if pending(view) {
					t.Fatal("in-flight transition requested another frame while paused")
				}
				revise(48)
				view.Frame()
				if pending(view) {
					t.Fatal("revision while paused requested a frame")
				}
				before := builds
				view.Advance(48 * time.Millisecond)
				if before != builds || pending(view) {
					t.Fatal("paused plot scheduled more work")
				}
				setPaused(false)
				if pending(view) {
					t.Fatal("restoring the plot replayed a paused transition")
				}
				restored := bytes.Clone(view.Image().Pix)
				revise(16)
				view.Frame()
				start := bytes.Clone(view.Image().Pix)
				view.Advance(64 * time.Millisecond)
				mid := bytes.Clone(view.Image().Pix)
				if !pending(view) || bytes.Equal(start, mid) {
					t.Fatal("new data did not move the restored plot")
				}
				view.Advance(time.Second)
				if pending(view) || bytes.Equal(mid, view.Image().Pix) {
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
		for _, gate := range []string{"ancestor", "late-ancestor", "chained"} {
			t.Run(kind+"/"+gate, func(t *testing.T) {
				plot := chartMotionFixture(kind)
				disabled := ui.NewSignal(true)
				if err := plot.revise(20); err != nil {
					t.Fatal(err)
				}
				view := newPlotTester(t, func() {
					parent := ui.Column().Style(style.Width(style.Fill)).Disabled(func() bool { return disabled.Get() && gate == "ancestor" })
					parent.Children(func() {
						e := plot.build()
						if gate == "chained" {
							e.Disabled(disabled)
						}
					})
					if gate == "late-ancestor" {
						parent.Disabled(disabled)
					}
				}, 360, 200)
				view.Advance(time.Second)
				if pending(view) {
					t.Fatal("disabled plot did not settle")
				}
				disabled.Set(false)
				if err := plot.revise(85); err != nil {
					t.Fatal(err)
				}
				view.Frame()
				start := bytes.Clone(view.Image().Pix)
				view.Advance(64 * time.Millisecond)
				if !pending(view) || bytes.Equal(start, view.Image().Pix) {
					t.Fatal("enabling the plot skipped the new transition")
				}
				view.Advance(time.Second)
				if pending(view) {
					t.Fatal("transition after enabling the plot did not settle")
				}
			})
		}
	}
}

func TestSparklineClippedNumericReadout(t *testing.T) {
	var state chart.SparklineState
	scroll := ui.NewScrollState()
	data := sparklineSample()
	update := func(value float64) {
		t.Helper()
		data.Points[3].Value = value
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	update(20)
	view := newPlotTester(t, func() {
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(230), style.Height(60)).Scrollbars(false).TrackScroll(scroll).Children(func() {
			ui.Row().Children(func() {
				chart.Sparkline(&state, chart.SparklineOptions{Inline: true, ShowValue: true, Static: true, Change: prop.Str("Change")})
				ui.Box().Style(style.Width(400))
			})
		})
	}, 240, 70)
	view.Advance(time.Second)
	update(80)
	view.Frame()
	number, ok := view.Find("80")
	if !ok || !pending(view) {
		t.Fatal("missing rolling number")
	}
	// Leave the secondary text on screen and only the primary number in
	// the native paint margin. The plot is farther to the left.
	scroll.ScrollTo(number.X+number.W+1, 0)
	view.Frame()
	view.Frame()
	aside, ok := view.Find("Change")
	if !ok || aside.X < 0 || aside.X >= 230 {
		t.Fatalf("secondary reading is outside the viewport: %+v", aside)
	}
	if pending(view) {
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
	hidden := ui.NewSignal(false)
	view := newPlotTester(t, func() {
		ui.Row().Hidden(hidden).Children(func() {
			chart.Sparkline(&state, chart.SparklineOptions{Inline: true, Static: true, ShowValue: true})
		})
	}, 240, 70)
	view.Advance(time.Second)
	hidden.Set(true)
	update(48)
	view.Frame()
	hidden.Set(false)
	view.Frame()
	view.Frame()
	number, ok := view.Find("48")
	if !ok || pending(view) {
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

func TestChartDisabledContracts(t *testing.T) {
	for _, kind := range []string{"LineChart", "AreaChart", "BarChart", "PieChart", "Sparkline"} {
		t.Run(kind, func(t *testing.T) {
			fires := 0
			testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
				Build: func() ui.Element {
					hit := func(string) { fires++ }
					switch kind {
					case "LineChart":
						var st chart.LineChartState
						if err := st.Replace(lineData()); err != nil {
							t.Fatal(err)
						}
						return chart.LineChart(&st, chart.LineChartOptions{
							Label: prop.Str("ContractPlot"), Height: 120, HideLegend: true, OnActivate: hit,
						})
					case "AreaChart":
						var st chart.AreaChartState
						if err := st.Replace(lineData()); err != nil {
							t.Fatal(err)
						}
						return chart.AreaChart(&st, chart.AreaChartOptions{
							LineChartOptions: chart.LineChartOptions{
								Label: prop.Str("ContractPlot"), Height: 120, HideLegend: true, OnActivate: hit,
							},
						})
					case "BarChart":
						var st chart.BarChartState
						if err := st.Replace(barData()); err != nil {
							t.Fatal(err)
						}
						return chart.BarChart(&st, chart.BarChartOptions{
							Label: prop.Str("ContractPlot"), Height: 120, HideLegend: true, OnActivate: hit,
						})
					case "PieChart":
						var st chart.PieChartState
						if err := st.Replace(pieData()); err != nil {
							t.Fatal(err)
						}
						return chart.PieChart(&st, chart.PieChartOptions{
							Label: prop.Str("ContractPlot"), Height: 120, HideLegend: true, HideReadout: true, OnActivate: hit,
						})
					default:
						var st chart.SparklineState
						if err := st.Replace(sparklineSample()); err != nil {
							t.Fatal(err)
						}
						return chart.Sparkline(&st, chart.SparklineOptions{
							Label: prop.Str("ContractPlot"), Width: 200, Height: 60, OnActivate: hit,
						})
					}
				},
				Trigger: func(h *testkit.Harness) {
					if plot, ok := h.AccessByRole(ui.RoleGroup, "ContractPlot"); ok && plot.Bounds.W > 0 && plot.Bounds.H > 0 {
						pt := testkit.AccessCenter(plot)
						if kind == "PieChart" {
							pt.X += 20
							pt.Y -= 20
						}
						h.ClickAt(pt)
					}
				},
				Fires: func() int { return fires },
			})
		})
	}
}
