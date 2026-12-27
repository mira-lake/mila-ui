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
			activated = nil
			tt.Press(p, 0)
			tt.Release(plotPoint(t, tt, .94))
			if len(activated) != 0 {
				t.Error("released on another target", activated)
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
	if s.InspectedID() != "p" {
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
	if s.InspectedID() != "p" {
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
	if s.InspectedID() != "" {
		t.Error("blur retained keyboard selection", s.InspectedID())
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

func TestPlotMovingCategories(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		var s chart.BarChartState
		d := barData()
		d.Targets = nil
		d.Categories = d.Categories[:2]
		d.Series[0].Values = []float64{90, 10}
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		var activated string
		tt := newPlotTester(t, func() {
			chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Graph"), HideLegend: true, Horizontal: horizontal, HideValueAxis: true, Range: staticRange(&chart.LineChartRange{Max: 100}), OnActivate: func(id string) { activated = id }})
		}, 540, 480)
		tt.Advance(time.Second)
		area, _ := tt.AccessByRole(ui.RoleGroup, "Graph")
		r := area.Bounds
		at := func(value float32) ui.Point {
			x, y := float32(.25), 1-value
			if horizontal {
				x, y = value, .25
			}
			return ui.Point{X: r.X + x*r.W, Y: r.Y + y*r.H}
		}
		// Sample the clear strip beside the moving mark, below the readout.
		left, right := at(.48), at(.48)
		if horizontal {
			left.Y, right.Y = r.Y+r.H*.14, r.Y+r.H*.64
		} else {
			left.X, right.X = r.X+r.W*.14, r.X+r.W*.64
		}
		base := tt.Image().RGBAAt(int(right.X), int(right.Y))
		d.Categories[0], d.Categories[1] = d.Categories[1], d.Categories[0]
		d.Series[0].Values = []float64{10, 90}
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		s.Inspect("a")
		tt.Frame()
		img := tt.Image()
		if img.RGBAAt(int(left.X), int(left.Y)) == base || img.RGBAAt(int(right.X), int(right.Y)) != base {
			t.Errorf("horizontal=%v: missing highlight, base=%v left=%v right=%v", horizontal, base, img.RGBAAt(int(left.X), int(left.Y)), img.RGBAAt(int(right.X), int(right.Y)))
		}
		tt.ClickAt(at(.6))
		if activated != "a" {
			t.Errorf("horizontal=%v: moving a activated %q", horizontal, activated)
		}
	}
}

func TestPlotReleaseOnOriginalTarget(t *testing.T) {
	for _, action := range []string{"hole", "other", "zero", "unknown", "value", "keyboard"} {
		t.Run(action, func(t *testing.T) {
			var s chart.PieChartState
			d := pieData()
			if err := s.Replace(d); err != nil {
				t.Fatal(err)
			}
			var hit string
			tt := newReducedPlotTester(t, func() {
				chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Graph"), Donut: true, HideLegend: true, OnActivate: func(id string) { hit = id }})
			}, 500, 440)
			c := plotPoint(t, tt, .5)
			p := ui.Point{X: c.X + 70, Y: c.Y - 70}
			tt.Press(p, 0)
			if s.InspectedID() != "a" {
				t.Fatal(s.InspectedID())
			}
			want := ""
			switch action {
			case "hole":
				p = c
			case "other":
				p.Y = c.Y + 70
			case "keyboard":
				tt.Key(0, ui.KeyEnd)
				want = "a"
			default:
				switch action {
				case "zero":
					d.Items[0].Value = 0
				case "unknown":
					d.Items[1].Value = math.NaN()
				case "value":
					d.Items[0].Value++
					want = "a"
				}
				if err := s.Replace(d); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			tt.Release(p)
			if hit != want {
				t.Errorf("activated %q, want %q", hit, want)
			}
			if action == "keyboard" && s.InspectedID() != "z" {
				t.Error("release displaced keyboard inspection", s.InspectedID())
			}
		})
	}
}

func TestPlotSparkTouchDrag(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	var hits []string
	tt := newReducedPlotTester(t, func() {
		chart.Sparkline(&s, chart.SparklineOptions{Label: prop.Str("Graph"), OnActivate: func(id string) { hits = append(hits, id) }, OnInspect: func(string) {}})
	}, 480, 200)
	tt.UsePointer(ui.PointerTouch, .5)
	a, b := plotPoint(t, tt, .04), plotPoint(t, tt, .93)
	tt.Press(a, 0)
	tt.MoveTo(b)
	if s.InspectedID() != "p3" {
		t.Error("drag did not inspect last point", s.InspectedID())
	}
	tt.Release(b)
	tt.Frame()
	if len(hits) != 0 {
		t.Error("drag activated", hits)
	}
	hits = nil
	tt.Press(a, 0)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	tt.Release(a)
	tt.Frame()
	if len(hits) != 1 || hits[0] != "p3" {
		t.Error("space activated", hits)
	}
}

func TestPlotSparkBeforePaint(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnd, ui.KeyEnter, ui.KeySpace} {
		var s chart.SparklineState
		d := sparklineSample()
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		var hit string
		tt := newReducedPlotTester(t, func() {
			chart.Sparkline(&s, chart.SparklineOptions{Label: prop.Str("Graph"), OnActivate: func(id string) { hit = id }})
		}, 440, 200)
		tt.Key(0, ui.KeyTab)
		d.Points = d.Points[1:]
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		s.Inspect("p2")
		tt.Key(0, key)
		if key == ui.KeyEnd {
			if s.InspectedID() != "p3" {
				t.Error("End selected", s.InspectedID())
			}
		} else if hit != "p2" || s.InspectedID() != "p2" {
			t.Errorf("key %v activated %q with %q inspected", key, hit, s.InspectedID())
		}
	}
}

func TestPlotPieLegendFocus(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Graph"), Donut: true, ShowTotal: true})
	}, 500, 480)
	for range 4 {
		tt.Key(0, ui.KeyTab)
	}
	b, _ := tt.Find("Beta")
	tt.MoveTo(b.Center())
	tt.Key(0, ui.KeyHome)
	check := func(want string) {
		t.Helper()
		p, _ := tt.AccessByRole(ui.RoleGroup, "Graph")
		if !strings.Contains(p.Value, want) {
			t.Errorf("want %s, got %s", want, p.Value)
		}
	}
	tt.HoldModifiers(ui.Shift)
	check("Alpha")
	tt.HoldModifiers(0)
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyTab)
	check("Zero")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.MoveTo(ui.Point{X: b.Center().X + 1, Y: b.Center().Y})
	check("Beta")
	tt.Key(ui.Shift, ui.KeyTab)
	check("Zero")
}

func TestPlotReplaceAndInspectTogether(t *testing.T) {
	var s chart.PieChartState
	d := pieData()
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	var events []string
	var ctx *ui.Context
	tt := newReducedPlotTester(t, func() {
		ctx = ui.Current()
		chart.PieChart(&s, chart.PieChartOptions{OnInspect: func(id string) { events = append(events, id) }})
	}, 500, 440)
	ctx.Post(func() {
		d.Items = d.Items[1:]
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
		s.Inspect("b")
	})
	tt.Frame()
	if len(events) > 0 || s.InspectedID() != "b" {
		t.Errorf("inspection=%q events=%q", s.InspectedID(), events)
	}
	events = nil
	s.SetItemVisible("b", false)
	tt.Frame()
	tt.Frame()
	if len(events) != 1 || events[0] != "" {
		t.Errorf("hide notifications=%q", events)
	}
}

func TestPlotStationaryReleaseDuringReorder(t *testing.T) {
	var s chart.BarChartState
	d := barData()
	d.Targets = nil
	d.Series[0].Values = []float64{10, 15, 5}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var hit string
	tt := newPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Graph"), HideLegend: true, HideValueAxis: true, OnActivate: func(id string) { hit = id }})
	}, 520, 450)
	tt.Advance(time.Second)
	d.Categories[0], d.Categories[2] = d.Categories[2], d.Categories[0]
	d.Series[0].Values = []float64{5, 15, 10}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	p := plotPoint(t, tt, .18)
	tt.Press(p, 0)
	first := s.InspectedID()
	if first != "a" {
		t.Fatal("press missed the moving category", first)
	}
	tt.Advance(time.Second)
	tt.Release(p)
	if hit != "" {
		t.Fatalf("moving category %q activated %q after it left the pointer", first, hit)
	}
}

func TestPlotMovingSparseCategory(t *testing.T) {
	var s chart.BarChartState
	d := barData()
	d.Targets = nil
	d.Categories = d.Categories[:2]
	d.Series[0].Values = []float64{math.NaN(), 80}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var hit string
	tt := newPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Graph"), HideLegend: true, OnActivate: func(id string) { hit = id }})
	}, 480, 400)
	tt.Advance(time.Second)
	d.Categories[0], d.Categories[1] = d.Categories[1], d.Categories[0]
	d.Series[0].Values = []float64{80, math.NaN()}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(plotPoint(t, tt, .75))
	if hit != "b" {
		t.Fatalf("empty category intercepted the moving bar, got %q", hit)
	}
}

func TestPlotNewMarkDuringReorder(t *testing.T) {
	var s chart.BarChartState
	d := barData()
	d.Targets = nil
	d.Categories = d.Categories[:2]
	d.Series[0].Values = []float64{80, math.NaN()}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Graph"), HideLegend: true, HideValueAxis: true})
	}, 480, 400)
	tt.Advance(time.Second)
	p := plotPoint(t, tt, .75)
	before := tt.Image().RGBAAt(int(p.X), int(p.Y))
	d.Categories[0], d.Categories[1] = d.Categories[1], d.Categories[0]
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := tt.Image().RGBAAt(int(p.X), int(p.Y)); got == before {
		t.Error("new mark did not follow its moving category")
	}
}

func TestPlotClickAfterKeyActivation(t *testing.T) {
	for _, kind := range []string{"bar", "line", "area", "pie", "spark", "spark-space"} {
		t.Run(kind, func(t *testing.T) {
			var hits []string
			hit := func(id string) { hits = append(hits, id) }
			label := prop.Str("Graph")
			key := ui.KeyEnter
			first, next := "a", "b"
			var view, change func()
			var err error
			switch kind {
			case "bar":
				var s chart.BarChartState
				d := barData()
				d.Series = append(d.Series, chart.BarChartSeries{ID: "extra", Values: []float64{1, 2, 3}})
				err = s.Replace(d)
				view = func() {
					chart.BarChart(&s, chart.BarChartOptions{Label: label, HideLegend: true, HideValueAxis: true, OnActivate: hit})
				}
				change = func() {
					if !s.SetSeriesVisible("extra", false) {
						t.Fatal("failed to hide series")
					}
					// Press sends a move first. Put the next category under
					// the same coordinates so no hover can consume stale capture.
					d.Categories[0], d.Categories[1] = d.Categories[1], d.Categories[0]
					err = s.Replace(d)
				}
			case "line", "area":
				var s chart.LineChartState
				err = s.Replace(areaPair(10))
				o := chart.LineChartOptions{Label: label, HideLegend: true, OnActivate: hit}
				view = func() {
					if kind == "area" {
						chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: o})
					} else {
						chart.LineChart(&s, o)
					}
				}
				change = func() { s.SetSeriesVisible("b", false) }
				first, next = "p", "q"
			case "pie":
				var s chart.PieChartState
				err = s.Replace(pieData())
				view = func() {
					chart.PieChart(&s, chart.PieChartOptions{Label: label, HideLegend: true, OnActivate: hit})
				}
				change = func() { s.SetItemVisible("z", false) }
			case "spark", "spark-space":
				var s chart.SparklineState
				d := sparklineSample()
				err = s.Replace(d)
				view = func() { chart.Sparkline(&s, chart.SparklineOptions{Label: label, OnActivate: hit}) }
				change = func() { d.Points = d.Points[:3]; err = s.Replace(d) }
				first, next = "p0", "p2"
				if kind == "spark-space" {
					key = ui.KeySpace
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, view, 600, 460)
			p, q := plotPoint(t, tt, .1), plotPoint(t, tt, .9)
			switch kind {
			case "bar":
				q = p
			case "pie":
				c := plotPoint(t, tt, .5)
				p, q = ui.Point{X: c.X + 70, Y: c.Y - 70}, ui.Point{X: c.X + 70, Y: c.Y + 70}
			case "spark-space":
				tt.UsePointer(ui.PointerTouch, .5)
			}
			tt.Press(p, 0)
			tt.Key(0, key)
			tt.Release(p)
			if len(hits) != 1 || hits[0] != first {
				t.Fatalf("key activation %v, want %s", hits, first)
			}
			change()
			if err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Press(q, 0)
			tt.Release(q)
			if len(hits) != 2 || hits[1] != next {
				t.Fatalf("activations %v, want %s then %s", hits, first, next)
			}
		})
	}
}

func TestPlotSparkTouchReleaseBeforePaint(t *testing.T) {
	var s chart.SparklineState
	d := sparklineSample()
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var inspected []string
	tt := newReducedPlotTester(t, func() {
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:      prop.Str("Graph"),
			OnInspect:  func(id string) { inspected = append(inspected, id) },
			OnActivate: func(id string) { t.Error("stale touch activated", id) },
		})
	}, 480, 200)
	tt.UsePointer(ui.PointerTouch, .5)
	p := plotPoint(t, tt, .04)
	tt.Press(p, 0)
	d.Points = d.Points[:3]
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Release(p)
	tt.Frame()
	if s.InspectedID() != "" || len(inspected) != 2 || inspected[0] != "p0" || inspected[1] != "" {
		t.Errorf("touch release left %q, inspections %q", s.InspectedID(), inspected)
	}
	tt.UsePointer(ui.PointerMouse, 0)
	tt.MoveTo(plotPoint(t, tt, .95))
	if s.InspectedID() != "p2" {
		t.Errorf("first hover selected %q", s.InspectedID())
	}
}
