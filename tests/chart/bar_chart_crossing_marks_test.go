package chart_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBarChartCrossingMarks(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(map[bool]string{false: "vertical", true: "horizontal"}[horizontal], func(t *testing.T) {
			var s chart.BarChartState
			d := chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{{ID: "a"}, {ID: "b"}, {ID: "c"}},
				Series:     []chart.BarChartSeries{{ID: "s", Color: style.RGB(255, 0, 0), Values: []float64{95, 10, 15}}},
			}
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			var hits []string
			h := testkit.New(t, func() {
				chart.BarChart(&s, chart.BarChartOptions{
					Label: prop.Str("Graph"), Horizontal: horizontal, Height: 320, HideLegend: true, HideValueAxis: true,
					Range:      func() *chart.LineChartRange { return &chart.LineChartRange{Max: 100} },
					OnActivate: func(id string) { hits = append(hits, id) },
				})
			}, testkit.WithSize(610, 510), testkit.WithoutTheme())
			h.SettleFrames(2)
			h.Advance(time.Second)
			d.Categories[0], d.Categories[2] = d.Categories[2], d.Categories[0]
			d.Series[0].Values = []float64{15, 10, 95}
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			h.SettleFrames(3)
			p := h.MustAccessByRole(ui.RoleGroup, "Graph").Bounds.Center()
			p.X, p.Y = float32(int(p.X)), float32(int(p.Y))
			red := func() [3]uint8 {
				c := h.Image().RGBAAt(int(p.X), int(p.Y))
				if c.R < 200 || c.G > 100 || c.B > 100 {
					t.Fatalf("no red bar at %v: %v", p, c)
				}
				return [3]uint8{c.R, c.G, c.B}
			}
			down := red()
			h.Press(p, 0)
			inspected := s.InspectedID()
			for range 2 {
				red()
				h.Frame()
			}
			up := red()
			h.Release(p)
			if inspected != "a" || len(hits) != 1 || hits[0] != "a" {
				t.Fatalf("p=%v RGB=%v/%v inspected=%q activated=%q want [a]", p, down, up, inspected, hits)
			}
		})
	}
}

func TestBarChartMovingMidpoint(t *testing.T) {
	var s chart.BarChartState
	replace := func(ids ...string) {
		var d chart.BarChartSnapshot
		series := chart.BarChartSeries{ID: "s"}
		for _, id := range ids {
			d.Categories = append(d.Categories, chart.BarChartCategory{ID: id})
			series.Values = append(series.Values, 10)
		}
		d.Series = []chart.BarChartSeries{series}
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
	}
	replace("a", "b")
	var activated string
	h := newPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label: prop.Str("Graph"), HideLegend: true, HideValueAxis: true,
			Range:      func() *chart.LineChartRange { return &chart.LineChartRange{Max: 100} },
			OnActivate: func(id string) { activated = id },
		})
	}, 610, 510)
	h.Advance(time.Second)
	p := plotPoint(t, h, 0.5)
	for _, ids := range [][]string{{"x", "a", "b", "y"}, {"a", "b"}} {
		replace(ids...)
		h.Frame()
		activated = ""
		h.Press(p, 0)
		down := s.InspectedID()
		h.Advance(time.Second)
		h.Release(p)
		if down != "a" || activated != "a" {
			t.Errorf("categories=%v pressed=%q activated=%q, want a", ids, down, activated)
		}
	}
}

func TestBarChartCrossingZeroSlot(t *testing.T) {
	var s chart.BarChartState
	d := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "a"}, {ID: "zero"}, {ID: "b"}},
		Series:     []chart.BarChartSeries{{ID: "s", Values: []float64{95, 0, 95}}},
	}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label: prop.Str("Graph"), Mode: chart.BarStacked, Segmented: true,
			Height: 320, HideLegend: true, HideValueAxis: true,
		})
	}, testkit.WithSize(610, 510), testkit.WithoutTheme())
	h.Advance(time.Second)
	d.Categories[0], d.Categories[2] = d.Categories[2], d.Categories[0]
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	h.SettleFrames(3)
	r := h.MustAccessByRole(ui.RoleGroup, "Graph").Bounds
	p := ui.Point{X: r.Center().X, Y: r.Y + r.H - 1}
	h.Press(p, 0)
	if got := s.InspectedID(); got != "zero" {
		t.Fatalf("pressed %q through the zero slot", got)
	}
}
