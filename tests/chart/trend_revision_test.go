package chart_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Three series share the same 256 sample positions. Only the most recent
// value changes, as it would between readings of a streaming chart.
type trendStream struct {
	data  chart.LineChartSnapshot
	state chart.LineChartState
	view  *ui.Tester
}

func (s *trendStream) revise(tb testing.TB) {
	values := s.data.Series[0].Values
	values[len(values)-1] = 100 - values[len(values)-1]
	if err := s.state.Replace(s.data); err != nil {
		tb.Fatal(err)
	}
}

func newTrendStream(tb testing.TB, area bool) *trendStream {
	tb.Helper()
	s := &trendStream{data: areaPathData(256)}
	s.revise(tb)
	options := chart.LineChartOptions{Height: 120, HideLegend: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})}
	s.view = newPlotTester(tb, func() {
		motion.Adopt(motion.Policy{MaxFPS: 120})
		if area {
			chart.AreaChart(&s.state, chart.AreaChartOptions{LineChartOptions: options})
		} else {
			chart.LineChart(&s.state, options)
		}
	}, 360, 160)
	s.view.Advance(time.Second)
	s.revise(tb)
	s.view.Frame()
	return s
}

func BenchmarkTrendRevision(b *testing.B) {
	for _, name := range []string{"LineChart", "AreaChart"} {
		b.Run(name, func(b *testing.B) {
			s := newTrendStream(b, name == "AreaChart")
			b.ReportAllocs()
			for b.Loop() {
				s.revise(b)

				s.view.Advance(time.Second / 60)
			}
		})
	}
}

func TestTrendRevisionAllocations(t *testing.T) {
	for _, name := range []string{"LineChart", "AreaChart"} {
		t.Run(name, func(t *testing.T) {
			area := name == "AreaChart"
			s := newTrendStream(t, area)
			update := func() {
				s.revise(t)
				if area {
					// Charge composition and its detached copy to both updates.
					s.state.Geometry(chart.AreaOverlay)
				}
			}
			// Hold the clock inside a transition so both frames perform the
			// same native paint work. Measure snapshot ownership separately.
			replace := testing.AllocsPerRun(20, update)
			s.view.Frame()
			// A refresh advances 16 ms. Keep the baseline inside the 280 ms motion.
			frame := testing.AllocsPerRun(12, s.view.Frame)
			stream := testing.AllocsPerRun(20, func() {
				update()
				s.view.Frame()
			})
			if stream > replace+frame+1 {
				t.Fatalf("retargeting allocated beyond the snapshot and repaint: update=%g frame=%g combined=%g", replace, frame, stream)
			}
		})
	}
}

func TestTrendRevisionMatchesSeriesAndPointIDs(t *testing.T) {
	for _, name := range []string{"LineChart", "AreaChart"} {
		t.Run(name, func(t *testing.T) {
			var state chart.LineChartState
			data := lineClipData([]float64{10, 30, 50})
			red, blue := data.Series[0].Color, style.RGB(20, 50, 240)
			data.Series = append(data.Series, chart.LineChartSeries{ID: "other", Color: blue, Values: []float64{90, 80, 75}})
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view := newPlotTester(t, func() {
				o := chart.LineChartOptions{Label: prop.Str("Trend"), Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100}), ShowPoints: true, HideLegend: true}
				if name == "LineChart" {
					chart.LineChart(&state, o)
				} else {
					chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: o})
				}
			}, 400, 300)
			view.Advance(time.Second)
			plot, ok := view.AccessByRole(ui.RoleGroup, "Trend")
			if !ok {
				t.Fatal("missing plot")
			}
			// Move the middle sample to the first slot, insert two new points
			// and reverse the drawing order. Only that middle ID survives.
			data.Points[0].ID, data.Points[1].ID, data.Points[2].ID = "1", "new", "last"
			data.Series[0], data.Series[1] = data.Series[1], data.Series[0]
			data.Series[0].Values = []float64{72, 62, 56}
			data.Series[1].Values = []float64{37, 22, 16}
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			check := func(x, y float32, ink style.Color) {
				t.Helper()
				got := view.Image().RGBAAt(int(native.X(plot.Bounds, x)), int(native.Y(plot.Bounds, y)))
				if colorDiff(got, ink) > 24 {
					t.Fatalf("marker at (%g,%g) = %v, want %v", x, y, got, ink)
				}
			}
			check(.5, .30, red)
			check(.5, .80, blue)
			check(.5, .22, red)
			check(.5, .62, blue)
			view.Advance(time.Second)
			check(.025, .37, red)
			check(.025, .72, blue)
		})
	}
}

func TestTrendMarkerAtScrollEdge(t *testing.T) {
	for _, name := range []string{"LineChart", "AreaChart"} {
		t.Run(name, func(t *testing.T) {
			var state chart.LineChartState
			scroll := ui.NewScrollState()
			data := lineClipData([]float64{60, 0, 50})
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view := newPlotTester(t, func() {
				ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					o := chart.LineChartOptions{Label: prop.Str("Trend"), Height: 120, HideLegend: true, ShowPoints: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})}
					if name == "AreaChart" {
						chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: o})
					} else {
						chart.LineChart(&state, o)
					}
					ui.Box().Style(style.Height(400))
				})
			}, 360, 180)
			view.Advance(time.Second)
			plot, ok := view.AccessByRole(ui.RoleGroup, "Trend")
			if !ok {
				t.Fatal("missing plot")
			}
			scroll.ScrollTo(0, plot.Bounds.Y+plot.Bounds.H+1)
			view.Frame()
			view.Frame()
			got := view.Image().RGBAAt(int(native.X(plot.Bounds, .5)), 0)
			if colorDiff(got, data.Series[0].Color) > 70 || pending(view) {
				t.Fatalf("clipped plot lost the visible edge of its settled marker: %v", got)
			}
		})
	}
}

func TestTrendMarkersRequirePlotWidth(t *testing.T) {
	for _, name := range []string{"LineChart", "AreaChart"} {
		t.Run(name, func(t *testing.T) {
			var state chart.LineChartState
			data := lineClipData([]float64{10, 50, 90})
			if err := state.Replace(data); err != nil {
				t.Fatal(err)
			}
			view := newPlotTester(t, func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Box().Style(style.Width(44))
					ui.Column().Style(style.Width(32), style.MinWidth(0)).Children(func() {
						o := chart.LineChartOptions{Label: prop.Str("Trend"), Height: 115, HideLegend: true, ShowPoints: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})}
						if name == "AreaChart" {
							chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: o})
						} else {
							chart.LineChart(&state, o)
						}
					})
				})
			}, 280, 180)
			view.Advance(time.Second)
			// AccessByRole clips both dimensions of an empty box. Inspect the layout box.
			var plot ui.Rect
			for _, node := range view.Access().Nodes {
				if node.Label == "Trend" && node.Bounds.W == 0 {
					plot = ui.Rect{X: float32(node.Bounds.X), Y: float32(node.Bounds.Y), W: float32(node.Bounds.W), H: float32(node.Bounds.H)}
				}
			}
			if plot.W != 0 || plot.H <= 0 {
				t.Fatalf("expected a zero-width plot, got %v", plot)
			}
			got := view.Image().RGBAAt(int(plot.X), int(native.Y(plot, .5)))
			if colorDiff(got, data.Series[0].Color) < 24 {
				t.Fatalf("zero-width plot painted a marker: %v", got)
			}
		})
	}
}
