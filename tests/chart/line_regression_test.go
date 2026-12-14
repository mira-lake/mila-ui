package chart_test

import (
	"bytes"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLineChartSameKeyFollowsBoundState(t *testing.T) {
	var first, second chart.LineChartState
	a, b := linePathData(8), linePathData(8)
	a.Series[0].Values[2], b.Series[0].Values[2] = 85, 15
	a.Series = append(a.Series, chart.LineChartSeries{ID: "extra", Values: a.Series[0].Values})
	for state, data := range map[*chart.LineChartState]chart.LineChartSnapshot{&first: a, &second: b} {
		if err := state.Replace(data); err != nil {
			t.Fatal(err)
		}
	}
	first.SetSeriesVisible("s", false)
	first.Inspect("1")

	bound := &first
	owner := ui.NewSignal(bound)
	reduced := ui.NewSignal(true)
	options := chart.LineChartOptions{
		Label: prop.Str("Trend"), HideLegend: true, Curve: native.CurveMonotone,
		Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
	}
	view := func() {
		theme.WithReducedMotion(reduced, func() {
			ui.DynamicOn(owner.Get, func(state *chart.LineChartState) { chart.LineChart(state, options) })
		})
	}
	tt := newPlotTester(t, view, 640, 450)
	bound = &second
	owner.Set(bound)
	tt.Frame()
	tt.Frame()
	freshView := func() { chart.LineChart(bound, options) }
	fresh := newReducedPlotTester(t, freshView, 640, 450)
	if bound.SelectedID() != "" || !bound.SeriesVisible("s") || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("settled plot kept the previous state's geometry or presentation")
	}

	bound = &first
	owner.Set(bound)
	tt.Frame()
	tt.Frame()
	reduced.Set(false)
	bound = &second
	owner.Set(bound)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	fresh = newReducedPlotTester(t, freshView, 640, 450)
	fresh.Frame()
	if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) || pending(tt) {
		t.Fatal("animated rebind did not settle on the current state")
	}
}

func TestLineChartScaledPointerAndKeyboardOwnership(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	var activated []string
	escapes := 0
	wide := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		ui.Column().Style(style.Width(style.Fill)).Style(style.Scale(.5)).Children(func() {
			chart.LineChart(&s, chart.LineChartOptions{
				Label: prop.Str("Trend"), HideLegend: true,
				FormatValue: func(v float64) string {
					if wide.Get() {
						return "long axis label"
					}
					return "reading"
				},
				OnActivate: func(id string) { activated = append(activated, id) },
			})
		})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok {
		t.Fatal("plot missing")
	}
	r := plot.Bounds
	x, y := r.X+.12*r.W, r.Y+.65*r.H
	tt.ClickAt(ui.Point{X: x, Y: y})
	if s.SelectedID() != "a" || !reflect.DeepEqual(activated, []string{"a"}) {
		t.Fatalf("scaled pointer chose %q and activated %v", s.SelectedID(), activated)
	}
	tt.MoveTo(ui.Point{X: r.X + .22*r.W, Y: y})
	if s.SelectedID() != "b" {
		t.Fatalf("irregular X spacing selected %q, want b", s.SelectedID())
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if s.SelectedID() != "c" {
		t.Fatal("held pointer retook keyboard inspection")
	}
	tt.Release(ui.Point{X: x, Y: y})
	tt.Key(0, ui.KeySpace)
	if len(activated) != 2 {
		t.Fatalf("Space activated the plot: %v", activated)
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if s.SelectedID() != "a" || activated[len(activated)-1] != "a" {
		t.Fatalf("fresh press did not retake inspection: %q, %v", s.SelectedID(), activated)
	}
	tt.Key(0, ui.KeyEnd)
	wide.Set(true)
	tt.Frame()
	tt.Frame()
	if s.SelectedID() != "c" {
		t.Fatal("layout movement retook keyboard inspection")
	}
	tt.Key(0, ui.KeyEnter)
	if activated[len(activated)-1] != "c" {
		t.Fatal("Enter did not activate the inspected point", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.SelectedID() != "" || escapes != 0 {
		t.Fatalf("first Escape did not clear locally: %q, host calls %d", s.SelectedID(), escapes)
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatalf("second Escape did not reach the host: %d", escapes)
	}
}

func TestLineChartTinyDomainsKeepAxisAndMarks(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "automatic"
		if explicit {
			name = "explicit"
		}
		t.Run(name, func(t *testing.T) {
			var s chart.LineChartState
			data := lineData()
			data.Series[0].Values = []float64{-1e-310, 0, 1e-310}
			data.Series[0].Color = style.RGB(239, 1, 213)
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			o := chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true}
			if explicit {
				o.Range = staticRange(&chart.LineChartRange{Min: -1e-310, Max: 1e-310})
			}
			var labels []float64
			o.FormatValue = func(v float64) string {
				labels = append(labels, v)
				return "tick"
			}
			tt := newReducedPlotTester(t, func() { chart.LineChart(&s, o) }, 640, 450)
			if len(labels) < 2 || !(labels[0] < 0 && labels[1] > 0) {
				t.Fatalf("tiny domain lost endpoint ticks: %v", labels)
			}
			image := tt.Image()
			lo, hi := image.Bounds().Max.Y, 0
			for y := range image.Bounds().Max.Y {
				for x := range image.Bounds().Max.X {
					p := image.RGBAAt(x, y)
					if p.R == 239 && p.G == 1 && p.B == 213 {
						lo, hi = min(lo, y), max(hi, y)
					}
				}
			}
			if hi-lo < 120 {
				t.Fatalf("marks occupied %d vertical DIPs in a 240 DIP chart", hi-lo)
			}
		})
	}
}

func TestLineChartUnpaintedDataSettles(t *testing.T) {
	for _, missing := range []bool{false, true} {
		name := "hidden"
		if missing {
			name = "missing"
		}
		t.Run(name, func(t *testing.T) {
			var s chart.LineChartState
			data := lineData()
			if missing {
				data.Series[0].Values = []float64{math.NaN(), math.NaN(), math.NaN()}
			}
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			s.SetSeriesVisible("s", missing)
			s.Inspect("b")
			tt := newPlotTester(t, func() {
				chart.LineChart(&s, chart.LineChartOptions{HideLegend: true})
			}, 640, 450)
			if pending(tt) || s.SelectedID() != "b" {
				t.Fatal("unpainted observations requested a motion frame or lost inspection")
			}
			known := lineData()
			if err := s.Replace(known); err != nil {
				t.Fatal(err)
			}
			s.SetSeriesVisible("s", true)
			tt.Frame()
			tt.Advance(time.Second)
			if pending(tt) || !hasReadoutPair(tt, "Output", "42") {
				t.Fatal("restored geometry did not settle or lost its readout", tt.Texts())
			}
		})
	}
}

func TestTrendExtremeDefaultLabelsLeaveRoomForPlot(t *testing.T) {
	for _, magnitude := range []float64{1e307, 1e-300} {
		var s chart.LineChartState
		data := lineData()
		data.Series[0].Values = []float64{-magnitude, magnitude, math.NaN()}
		if err := s.Replace(data); err != nil {
			t.Fatal(err)
		}
		for _, area := range []bool{false, true} {
			tt := newReducedPlotTester(t, func() {
				o := chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true}
				if area {
					chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: o})
				} else {
					chart.LineChart(&s, o)
				}
			}, 390, 450)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			if !ok || plot.Bounds.W < 180 {
				t.Errorf("area=%t: default labels for ±%g left %g DIPs for the plot", area, magnitude, plot.Bounds.W)
			}
		}
	}
}

func TestLineChartSettledMotionUsesExactTarget(t *testing.T) {
	var s chart.LineChartState
	data := lineData()
	data.Series[0].Values = []float64{1e20, 1e20, math.NaN()}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	o := chart.LineChartOptions{
		HideLegend: true,
		Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
	}
	view := func() { chart.LineChart(&s, o) }
	tt := newPlotTester(t, view, 640, 450)
	tt.Advance(time.Second)
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)

	fresh := newReducedPlotTester(t, view, 640, 450)
	if pending(tt) || !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("settled motion did not reach the visible target after an out-of-range value")
	}
}

func TestLineChartThresholdOutsideExplicitRange(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	domain := chart.LineChartRange{Min: 0, Max: 1}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Range: staticRange(&domain), HideLegend: true, Thresholds: staticThresholds(
			chart.LineChartThreshold{Label: "Boundary", Value: 1},
			chart.LineChartThreshold{Label: "Above", Value: math.Nextafter(1, 2)},
		)})
	}, 640, 450)
	if !tt.HasText("Boundary ·") || tt.HasText("Above ·") {
		t.Fatalf("threshold badges escaped their explicit range: %v", tt.Texts())
	}
}
