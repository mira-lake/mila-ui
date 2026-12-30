package chart_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTrendPhysicalTicksRTL(t *testing.T) {
	for _, area := range []bool{false, true} {
		tt, _ := thresholdPlot(t, area, &chart.LineChartOptions{})
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		first, a := tt.Find("10:00")
		last, b := tt.Find("10:15")
		if !a || !b || first.X >= last.X {
			t.Errorf("area=%v: ticks %v %v", area, first, last)
		}
	}
}

func TestBarPhysicalCoordinatesRTL(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(fmt.Sprint(horizontal), func(t *testing.T) {
			var s chart.BarChartState
			if err := s.Replace(barData()); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Graph"), HideLegend: true, Horizontal: horizontal, Range: staticRange(&chart.LineChartRange{Max: 100})})
			}, 640, 420)
			left, right := "First", "Third"
			if horizontal {
				left, right = "0", "100"
			}
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			l, a := tt.Find(left)
			r, b := tt.Find(right)
			if !a || !b || l.X >= r.X {
				t.Errorf("ticks %q %v and %q %v", left, l, right, r)
			}
			s.Inspect("a")
			for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight, ui.RightToLeft} {
				tt.SetDirection(dir)
				tt.Frame()
				plot, _ := tt.AccessByRole(ui.RoleGroup, "Graph")
				label, found := tt.Find("Usage")
				value, v := tt.Find("10")
				if !found || !v || label.X < plot.Bounds.X || label.X+label.W > plot.Bounds.X+plot.Bounds.W || (value.X < label.X) != (dir == ui.RightToLeft) {
					t.Errorf("%v: plot %v label %v value %v", dir, plot.Bounds, label, value)
				}
			}
		})
	}
}

func TestHorizontalBarWideEndpoint(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Horizontal: true, HideLegend: true, Range: staticRange(&chart.LineChartRange{Max: 100}), FormatValue: func(v float64) string {
			if v == 100 {
				return "$123,456"
			}
			return fmt.Sprint(v)
		}})
	}, 640, 400)
	end, ok := tt.AccessNamed("$123,456")
	if !ok || end.UnclippedBounds.X+end.UnclippedBounds.W > 640.5 {
		t.Fatalf("right endpoint: %v", end.UnclippedBounds)
	}
}

func TestLegendRejectedChangeRestoresCheck(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		ui.Text("Toolbar").Style(style.Height(80))
		ui.ScrollView().Style(style.Size(style.Fill, 240)).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Usage"), Donut: true, HideReadout: true})
			ui.Text("Footer").Style(style.Height(100))
		})
	}, 560, 320)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Alpha")
	if !ok || !toggle.Focused || !toggle.Offscreen || !toggle.Checked {
		t.Fatalf("expected offscreen focus: %+v", toggle)
	}
	tt.Key(0, ui.KeySpace)
	toggle, _ = tt.AccessByRole(ui.RoleToggleButton, "Alpha")
	if !toggle.Checked || !s.ItemVisible("a") {
		t.Errorf("checked=%v visible=%v", toggle.Checked, s.ItemVisible("a"))
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if s.ItemVisible("a") {
		t.Error("first visible press was lost")
	}
}

func TestPlotActivationRepeat(t *testing.T) {
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		var s chart.SparklineState
		if err := s.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		var hits []string
		tt := newReducedPlotTester(t, func() {
			chart.Sparkline(&s, chart.SparklineOptions{OnActivate: func(id string) { hits = append(hits, id) }})
		}, 360, 120)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyHome)
		tt.KeyPress(0, k)
		tt.KeyRepeat(0, k)
		tt.KeyRelease(0, k)
		tt.KeyPress(0, ui.KeyRight)
		tt.KeyRepeat(0, ui.KeyRight)
		tt.KeyRelease(0, ui.KeyRight)
		if len(hits) != 1 || hits[0] != "p0" || s.InspectedID() != "p2" {
			t.Errorf("key %v activated %v inspected %q", k, hits, s.InspectedID())
		}
		tt.Key(0, k)
		if len(hits) != 2 || hits[1] != "p2" {
			t.Errorf("fresh %v activated %v", k, hits)
		}
	}
}

func TestPlotEnterWithoutInspection(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	outer := 0
	tt := newReducedPlotTester(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				outer++
				return true
			}
			return false
		}).Children(func() {
			chart.LineChart(&s, chart.LineChartOptions{HideLegend: true, OnActivate: func(string) { t.Error("activated without inspection") }})
		})
	}, 480, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if outer != 1 {
		t.Errorf("parent received %d presses", outer)
	}
}

func TestPlotResizeKeepsUnchangedNodes(t *testing.T) {
	t.Run("threshold", func(t *testing.T) {
		tt, _ := thresholdPlot(t, false, &chart.LineChartOptions{Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Limit", Value: 85})})
		before, ok := tt.AccessNamed("Limit · 85")
		tt.Resize(720, 450)
		tt.Frame()
		after, found := tt.AccessNamed("Limit · 85")
		if !ok || !found || before.ID != after.ID {
			t.Errorf("threshold %d -> %d, %v -> %v", before.ID, after.ID, before.Bounds, after.Bounds)
		}
	})
	t.Run("bar", func(t *testing.T) {
		var s chart.BarChartState
		if err := s.Replace(barData()); err != nil {
			t.Fatal(err)
		}
		s.Inspect("a")
		tt := newReducedPlotTester(t, func() { chart.BarChart(&s, chart.BarChartOptions{HideLegend: true, Height: 240}) }, 640, 400)
		before, ok := tt.AccessNamed("Usage")
		tt.Resize(640, 480)
		tt.Frame()
		after, found := tt.AccessNamed("Usage")
		if !ok || !found || before.ID != after.ID {
			t.Errorf("readout %d -> %d, %v -> %v", before.ID, after.ID, before.Bounds, after.Bounds)
		}
	})
}

func TestTrendBatchReadout(t *testing.T) {
	var s chart.LineChartState
	d := lineData()
	d.Series[0].Values[2] = 12
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	mode := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false))
	var c *ui.Context
	tt := newPlotTester(t, func() {
		c = ui.Current()
		theme.AdoptTokens(mode)
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Graph"), HideLegend: true, Range: staticRange(&chart.LineChartRange{Max: 100})})
	}, 740, 400)
	tt.Advance(time.Second)
	d.Series[0].Values[0] = 20
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	c.Post(func() {
		mode.Set(theme.Resolve(theme.AppearanceDark, false))
		d.Points = []chart.LineChartPoint{d.Points[0], {ID: "new", X: 2}, d.Points[1], d.Points[2]}
		d.Series[0].Values = []float64{20, 20, 42, 12}
		if err := s.Replace(d); err != nil {
			t.Error(err)
		}
	})
	tt.Frame()
	tt.Frame()
	before, ok := tt.AccessByRole(ui.RoleScroll, "")
	tt.Advance(time.Second)
	s.Inspect("")
	tt.Frame()
	s.Inspect("b")
	tt.Frame()
	after, found := tt.AccessByRole(ui.RoleScroll, "")
	if !ok || !found || before.Bounds != after.Bounds {
		t.Fatalf("fixed point readout moved from %v to %v", before.Bounds, after.Bounds)
	}
}

func BenchmarkPlotResize(b *testing.B) {
	for _, bar := range []bool{false, true} {
		b.Run(fmt.Sprintf("bar=%t", bar), func(b *testing.B) {
			var s chart.BarChartState
			if err := s.Replace(barData()); err != nil {
				b.Fatal(err)
			}
			s.Inspect("a")
			var trend chart.LineChartState
			if err := trend.Replace(lineData()); err != nil {
				b.Fatal(err)
			}
			tt := newReducedPlotTester(b, func() {
				if bar {
					chart.BarChart(&s, chart.BarChartOptions{Height: 240, HideLegend: true})
					return
				}
				chart.LineChart(&trend, chart.LineChartOptions{HideLegend: true, Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Limit", Value: 37})})
			}, 640, 400)
			w, h := float32(640), float32(400)
			for b.Loop() {
				if bar {
					h = 801 - h
				} else {
					w = 1281 - w
				}
				tt.Resize(w, h)
				tt.Frame()
			}
		})
	}
}

func TestPieEnterOnHighlightedLegend(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	outer := 0
	var hits []string
	tt := newReducedPlotTester(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				outer++
				return true
			}
			return false
		}).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Composition"), Donut: true, SelectedID: prop.Str("a"), OnActivate: func(id string) { hits = append(hits, id) }})
		})
	}, 520, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	legend, found := tt.AccessByRole(ui.RoleToggleButton, "Beta")
	if !ok || !found {
		t.Fatal("missing plot or legend")
	}
	// Click the donut hole to focus the plot without inspecting a sector.
	tt.ClickAt(ui.Point{X: plot.Bounds.X + plot.Bounds.W/2, Y: plot.Bounds.Y + plot.Bounds.H/2})
	tt.Key(0, ui.KeyEnter)
	if outer != 1 || len(hits) != 0 {
		t.Fatalf("host selection consumed Enter, outer=%d hits=%v", outer, hits)
	}
	tt.MoveTo(ui.Point{X: legend.Bounds.X + legend.Bounds.W/2, Y: legend.Bounds.Y + legend.Bounds.H/2})
	tt.Frame()
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Composition")
	if !plot.Focused || s.InspectedID() != "" || !hasReadoutPair(tt, "Beta", "30") {
		t.Fatalf("expected highlighted legend alone: %+v, inspected %q, text %v", plot, s.InspectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if outer != 1 || len(hits) != 1 || hits[0] != "b" {
		t.Errorf("legend Enter outer=%d hits=%v", outer, hits)
	}
}

func TestPieEnterWhileHoldingEmptyCenter(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	outer := 0
	tt := newReducedPlotTester(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				outer++
				return true
			}
			return false
		}).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Graph"), Donut: true, OnActivate: func(string) { t.Error("activated without inspection") }})
		})
	}, 520, 480)
	p := plotPoint(t, tt, 0.5)
	tt.Press(p, 0)
	tt.Key(0, ui.KeyEnter)
	tt.Release(p)
	if outer != 1 {
		t.Errorf("parent received %d presses", outer)
	}
}
