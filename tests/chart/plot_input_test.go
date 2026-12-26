package chart_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func plotPoint(t testing.TB, tt *ui.Tester, x float32) ui.Point {
	t.Helper()
	p, ok := tt.AccessByRole(ui.RoleGroup, "Graph")
	if !ok {
		t.Fatal("plot missing")
	}
	return ui.Point{X: p.Bounds.X + x*p.Bounds.W, Y: p.Bounds.Center().Y}
}

func TestPlotCapture(t *testing.T) {
	for _, kind := range []string{"bar", "spark", "area"} {
		t.Run(kind, func(t *testing.T) {
			var b chart.BarChartState
			var s chart.SparklineState
			var a chart.AreaChartState
			var activated []string
			hit := func(id string) { activated = append(activated, id) }
			var replace func(string, float64) error
			var view func()
			label := prop.Str("Graph")
			switch kind {
			case "bar":
				replace = func(id string, n float64) error {
					d := barData()
					d.Categories[0].ID = id
					d.Targets = nil
					d.Series[0].Values[0] = n
					return b.Replace(d)
				}
				view = func() {
					chart.BarChart(&b, chart.BarChartOptions{Label: label, HideLegend: true, OnActivate: hit, HideValueAxis: true})
				}
			case "spark":
				replace = func(id string, n float64) error {
					d := sparklineSample()
					d.Points[0].ID = id
					d.Points[0].Value = n
					return s.Replace(d)
				}
				view = func() { chart.Sparkline(&s, chart.SparklineOptions{Label: label, OnActivate: hit}) }
			case "area":
				replace = func(id string, n float64) error { d := areaPair(n); d.Points[0].ID = id; return a.Replace(d) }
				view = func() {
					chart.AreaChart(&a, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: label, HideLegend: true, OnActivate: hit}})
				}
			}
			if err := replace("first", 10); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, view, 600, 460)
			p := plotPoint(t, tt, .04)
			tt.Press(p, 0)
			tt.Key(0, ui.KeyEnd)
			tt.Release(p)
			if len(activated) != 1 || activated[0] != "first" {
				t.Errorf("navigation changed press target %v", activated)
			}
			for _, k := range []ui.Key{ui.KeyEscape, ui.KeyEnter} {
				activated = nil
				tt.Press(p, 0)
				tt.Key(0, k)
				tt.Release(p)
				if k == ui.KeyEscape && len(activated) != 0 || k == ui.KeyEnter && len(activated) != 1 {
					t.Errorf("key %v activated %v", k, activated)
				}
			}
			activated = nil
			tt.Press(p, 0)
			if err := replace("new", 10); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Release(p)
			if len(activated) != 0 {
				t.Errorf("replacement activated %v", activated)
			}
			activated = nil
			tt.Press(p, 0)
			if err := replace("new", 11); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Release(p)
			if len(activated) != 1 || activated[0] != "new" {
				t.Errorf("value refresh activated %v", activated)
			}
		})
	}
}

func TestPlotOwnership(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(10)); err != nil {
		t.Fatal(err)
	}
	off := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: prop.Str("Graph"), HideLegend: true}}).Disabled(off)
	}, 500, 400)
	p := plotPoint(t, tt, .1)
	tt.MoveTo(p)
	s.Inspect("q")
	s.Inspect("p")
	tt.MoveTo(ui.Point{})
	if s.SelectedID() != "p" {
		t.Error("pointer cleared host selection")
	}
	tt.MoveTo(p)
	off.Set(true)
	tt.Frame()
	tt.Frame()
	tt.MoveTo(ui.Point{})
	off.Set(false)
	tt.Frame()
	tt.Frame()
	tt.MoveTo(p)
	if s.SelectedID() != "p" {
		t.Error("pointer did not resume at same position")
	}
}

func TestPlotPaintedPoints(t *testing.T) {
	for _, kind := range []string{"line", "spark"} {
		t.Run(kind, func(t *testing.T) {
			var s chart.LineChartState
			var sp chart.SparklineState
			d := chart.LineChartSnapshot{Points: []chart.LineChartPoint{{ID: "a"}, {ID: "b", X: 1}, {ID: "c", X: 10}}, Series: []chart.LineChartSeries{{ID: "s", Values: []float64{1, 3, 2}}}}
			sd := chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "b", Value: 90}, {ID: "a", Value: 10}}}
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			if err := sp.Replace(sd); err != nil {
				t.Fatal(err)
			}
			var activated string
			hit := func(id string) { activated = id }
			tt := newPlotTester(t, func() {
				if kind == "line" {
					chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Graph"), HideLegend: true, ShowPoints: true, OnActivate: hit})
				} else {
					chart.Sparkline(&sp, chart.SparklineOptions{Label: prop.Str("Graph"), Kind: chart.SparklineBar, Height: 90, OnActivate: hit})
				}
			}, 540, 400)
			tt.Advance(time.Second)
			d.Points[1].X = 9
			sd.Points[0], sd.Points[1] = sd.Points[1], sd.Points[0]
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			if err := sp.Replace(sd); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.ClickAt(plotPoint(t, tt, .22))
			if activated != "b" {
				t.Errorf("clicked moving b, activated %q", activated)
			}
		})
	}
}

func TestPlotPieKeyboard(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	var hit string
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Graph"), ShowTotal: true, Donut: true, OnActivate: func(id string) { hit = id }})
	}, 500, 480)
	for range 4 {
		tt.Key(0, ui.KeyTab)
	}
	b, ok := tt.Find("Beta")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.MoveTo(b.Center())
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	p, _ := tt.AccessByRole(ui.RoleGroup, "Graph")
	if hit != "a" || !strings.Contains(p.Value, "Alpha") || !tt.HasText("25.0%") {
		t.Fatal(hit, p.Value, tt.Texts())
	}
}

func TestPlotPieStatus(t *testing.T) {
	var s chart.PieChartState
	tt := newReducedPlotTester(t, func() { chart.PieChart(&s, chart.PieChartOptions{HideLegend: true, HideReadout: true}) }, 500, 400)
	seen := map[string]bool{}
	for _, v := range []float64{0, math.NaN(), 1} {
		if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Value: v}}}); err != nil {
			t.Fatal(err)
		}
		if v == 1 {
			s.SetItemVisible("a", false)
		}
		tt.Frame()
		msg := strings.Join(tt.Texts(), "")
		if msg == "" || seen[msg] {
			t.Errorf("indistinguishable status %q", msg)
		}
		seen[msg] = true
	}
}

func TestPlotSparkFocus(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	var next ui.Element
	tt := newReducedPlotTester(t, func() {
		chart.Sparkline(&s, chart.SparklineOptions{Label: prop.Str("Graph")})
		next = ui.Text("next").Focusable()
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.MoveTo(plotPoint(t, tt, .1))
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyTab)
	tt.MoveTo(ui.Point{})
	if s.SelectedID() != "" {
		t.Error("blur retained keyboard selection", s.SelectedID())
	}
	if err := s.Replace(chart.SparklineSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !next.Focused() {
		t.Error("empty sparkline took focus")
	}
}

func TestPlotTouchRetirement(t *testing.T) {
	for _, hide := range []bool{true, false} {
		var s chart.SparklineState
		if err := s.Replace(sparklineSample()); err != nil {
			t.Fatal(err)
		}
		off := ui.NewSignal(false)
		show := ui.NewSignal(true)
		hits := 0
		tt := newReducedPlotTester(t, func() {
			ui.Show(show.Get, func() {
				chart.Sparkline(&s, chart.SparklineOptions{Label: prop.Str("Graph"), OnActivate: func(string) { hits++ }, OnInspect: func(id string) {
					if id == "" {
						if hide {
							show.Set(false)
						} else {
							off.Set(true)
						}
					}
				}}).Disabled(off)
			})
		}, 400, 200)
		tt.UsePointer(ui.PointerTouch, .5)
		p := plotPoint(t, tt, .1)
		tt.Press(p, 0)
		tt.Release(p)
		tt.Frame()
		tt.Frame()
		if hits != 0 {
			t.Errorf("activation after retirement, unmount=%v", hide)
		}
	}
}

func TestPlotStream(t *testing.T) {
	var s chart.PieChartState
	d := pieData()
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() { chart.PieChart(&s, chart.PieChartOptions{HideLegend: true, HideReadout: true}) }, 500, 400)
	tt.Advance(time.Second)
	var prev []byte
	for i := range 9 {
		d.Items[0].Value += 10
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		pix := tt.Image().Pix
		if bytes.Equal(prev, pix) {
			t.Errorf("frame %d stalled", i)
		}
		prev = append(prev[:0], pix...)
	}
}

func TestPlotNotifyRemoval(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	var events []string
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{HideLegend: true, OnInspect: func(id string) { events = append(events, id) }}})
	}, 500, 400)
	s.Inspect("p")
	tt.Frame()
	if len(events) != 0 {
		t.Fatal("echoed programmatic inspection")
	}
	if err := s.Replace(chart.AreaChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(events) != 1 || events[0] != "" {
		t.Fatal("missing removal notification", events)
	}
}

func TestPlotPassiveSparkReading(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.Sparkline(&s, chart.SparklineOptions{Static: true, ShowValue: true, Label: prop.Str("Graph")})
	}, 320, 180)
	s.Inspect("p2")
	tt.Frame()
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleImage && strings.Contains(node.Name, "36") {
			return
		}
	}
	t.Fatal("image label ignored programmatic reading", tt.Texts())
}
