package chart_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHorizontalBarTicksFollowDomainAtFixedWidth(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	domain := chart.LineChartRange{Min: 0, Max: 100}
	limits := ui.NewSignal(&domain)
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label: prop.Str("Values"), Horizontal: true, Range: limits.Get, HideLegend: true,
		})
	}, 640, 360)
	for _, d := range []chart.LineChartRange{domain, {Min: -10, Max: 110}, {Min: -20, Max: 120}} {
		limits.Set(&d)
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Values")
		tick, found := tt.Find("0")
		wantX := plot.Bounds.X + plot.Bounds.W*float32(-d.Min/(d.Max-d.Min))
		if !ok || !found || tick.X+tick.W/2 < wantX-1 || tick.X+tick.W/2 > wantX+1 {
			t.Fatalf("domain %+v: tick at %+v, want center at %g in plot %+v", d, tick, wantX, plot.Bounds)
		}
	}
}

func TestDisabledBarExposesProgrammaticInspection(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label: prop.Str("Values"), HideLegend: true,
		}).Disabled(true)
	}, 480, 360)
	if !s.Inspect("a") {
		t.Fatal("failed to inspect existing category")
	}
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Values")
	if !ok || !strings.Contains(plot.Value, "Goal: 12") || s.InspectedID() != "a" {
		t.Fatalf("disabled plot lost its inspection: selection=%q, value=%q", s.InspectedID(), plot.Value)
	}
}

func TestLineChartReadoutSurface(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			a := theme.NewAppearance(opts)
			tok := a.Tokens()
			if ratio := theme.ContrastRatio(tok.Chart.Axis, tok.Surface.Canvas); ratio < theme.ContrastNormalText {
				t.Fatalf("axis contrast = %.2f", ratio)
			}
			var s chart.LineChartState
			if err := s.Replace(lineData()); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				c := ui.Current()
				c.SetTheme(a.Theme)
				chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true})
			}, 480, 320)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			v, ok := tt.Find("Output") // The legend is hidden.
			if !ok {
				t.Fatal("selected series row missing")
			}
			// Read left from the label through the swatch, padding and perimeter.
			img := tt.Image()
			y := int(v.Y + v.H/2)
			bg, edge := tok.Surface.Overlay, tok.Border.Floating
			background := color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
			foundFill := img.RGBAAt(int(v.X)-4, y) == background
			foundEdge := false
			for x := int(v.X) - 1; x > int(v.X)-35; x-- {
				p := img.RGBAAt(x, y)
				if opts.Mode == theme.AppearanceBlack && p == (color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}) && img.RGBAAt(x+2, y) == background {
					foundEdge = true
				}
			}
			if !foundFill || (opts.Mode == theme.AppearanceBlack && !foundEdge) {
				t.Fatalf("readout at %v: theme fill %v present=%t, perimeter %v present=%t", v, bg, foundFill, edge, foundEdge)
			}
			before := bytes.Clone(img.Pix)
			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Error("ReduceTransparency changed the opaque chart readout")
			}
		})
	}
}

func TestLineChartReadoutFitsLocalizedSeries(t *testing.T) {
	const reading = "123.45 ms"
	for _, tc := range []struct {
		name, label string
		direction   ui.Direction
	}{
		{"LTR", "Durchschnittliche Verarbeitungskosten pro erfolgreichem Auftrag", ui.LeftToRight},
		{"RTL", "متوسط تكلفة المعالجة لكل طلب ناجح خلال فترة التقرير الشهرية", ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.LineChartState
			data := lineData()
			data.Series[0].Label = tc.label
			if err := s.Replace(data); err != nil {
				t.Fatal(err)
			}
			var textWidth float32
			tt := newReducedPlotTester(t, func() {
				c := ui.Current()
				textWidth = c.ShapeText(tc.label, style.FontSize(theme.TokensOf().Peek().Typography.Caption), 0).Width
				chart.LineChart(&s, chart.LineChartOptions{
					Label: prop.Str("Trend"), HideLegend: true,
					FormatValue: func(float64) string { return reading },
				})
			}, 620, 320)
			tt.SetDirection(tc.direction)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			label, ok := tt.Find(tc.label)
			if !ok || label.W < textWidth-1 || label.W <= 184 {
				t.Fatalf("readout label bounds %+v, want full width %g", label, textWidth)
			}
			value, ok := tt.Find(reading)
			if !ok || value.Y != label.Y || (value.X < label.X) != (tc.direction == ui.RightToLeft) {
				t.Fatalf("value %+v and label %+v are out of reading order", value, label)
			}
			tt.Resize(float32(150), float32(320))
			tt.Frame()
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			if !ok || !strings.Contains(plot.Value, tc.label) {
				t.Fatalf("narrow plot lost the selected series: %+v", plot)
			}
			label, ok = tt.Find(tc.label)
			r := plot.Bounds
			if !ok || label.W <= 0 || label.W >= textWidth || label.X < r.X+3 || label.X+label.W > r.X+r.W-3 {
				t.Fatalf("narrow readout label %+v outside plot inset %+v", label, r)
			}
		})
	}
}

func TestAreaChartConstrainedReadoutAndFocus(t *testing.T) {
	var activated string
	var s chart.AreaChartState
	data := chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{{ID: "a", Label: "Start"}, {ID: "b", Label: "End", X: 1}},
	}
	const digits = "37.25000000000000000000000000001"
	for i := range 12 {
		name := fmt.Sprintf("series %d", i)
		data.Series = append(data.Series, chart.AreaChartSeries{ID: name, Label: name, Values: []float64{37.25, 38}})
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Hex("#683565"))).Children(func() {
			chart.AreaChart(&s, chart.AreaChartOptions{Mode: chart.AreaNormalized, LineChartOptions: chart.LineChartOptions{
				Label: prop.Str("Usage"), Description: prop.Str("Daily usage"), Height: 148,
				HideLegend: true,
				OnActivate: func(id string) { activated = id },
				FormatValue: func(v float64) string {
					if v == 37.25 {
						return digits
					}
					return fmt.Sprint(v)
				},
			}})
		})
	}, 150, 360)
	tt.Key(0, ui.KeyTab)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok || !plot.Focused || plot.Bounds.W <= 0 || plot.Bounds.W >= 120 {
		t.Fatalf("fixture plot %+v", plot)
	}
	before := tt.Image()
	tt.Key(0, ui.KeyHome)
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Usage")
	r := plot.Bounds
	if !plot.Focused || !strings.Contains(plot.Value, "series 11: "+digits+" · 8.3%") || !strings.Contains(plot.Value, "447") {
		t.Fatalf("full original reading with shares/total missing at focus: %+v", plot)
	}
	if (!tt.HasText("Home") && !strings.Contains(plot.Description, "Home")) || !strings.Contains(plot.Description, "Daily usage") {
		t.Errorf("keyboard hint or caller description missing: %q, %v", plot.Description, tt.Texts())
	}
	v, ok := tt.Find(digits + " · 8.3%")
	if !ok || v.W <= 0 || v.X < r.X || v.X+v.W > r.X+r.W+1 || v.Y+v.H > r.Y+r.H+1 {
		t.Errorf("first series value %+v outside plot %+v", v, r)
	}
	after := tt.Image()
	// The selected halos may extend 7 DIPs at the ends of the stack.
	inside := image.Rect(int(r.X)-1, int(r.Y)-1, int(r.X+r.W)+2, int(r.Y+r.H)+2)
	markX := int(r.X + .025*r.W)
	halos := image.Rect(markX-8, int(r.Y)-8, markX+9, int(r.Y+r.H)+9)
	for y := after.Rect.Min.Y; y < after.Rect.Max.Y; y++ {
		for x := after.Rect.Min.X; x < after.Rect.Max.X; x++ {
			p := image.Pt(x, y)
			if !p.In(inside) && !p.In(halos) && before.RGBAAt(p.X, p.Y) != after.RGBAAt(p.X, p.Y) {
				t.Fatalf("inspection painted outside %+v at %v", r, p)
			}
		}
	}
	x, y := r.X+r.W*.24, r.Y+r.H*.5
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 1000)
	total, ok := tt.Find("447")
	if !ok || total.H <= 0 || total.Y < r.Y || total.Y+total.H > r.Y+r.H+1 {
		t.Fatalf("scrolling the panel did not reveal its total: %+v in %+v", total, r)
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if activated != "a" {
		t.Fatalf("click through readout activated %q", activated)
	}
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "b" {
		t.Fatal("constrained readout took plot focus")
	}
}

func TestLineChartPointerReadsThroughFloatingPanel(t *testing.T) {
	var s chart.LineChartState
	d := lineData()
	d.Points[1].X = 1
	d.Points[2].X = 2
	d.Series[0].Values[0] = 11
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var activated string
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true, OnActivate: func(id string) { activated = id }})
	}, 400, 320)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || !strings.Contains(plot.Description, "Home") {
		t.Fatalf("plot lacks its default inspection hint: %q", plot.Description)
	}
	r := plot.Bounds
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	v, ok := tt.Find("Output")
	if !ok || s.InspectedID() != "a" {
		t.Fatal("first point did not open its readout", v, s.InspectedID())
	}
	// This point sits over the first readout, across the midpoint to b.
	x, y := r.X+r.W*.35, v.Y+v.H/2
	value, ok := tt.Find("11")
	if !ok || x < v.X || x > value.X+value.W {
		t.Fatalf("pointer x %g must cross the readout row from %+v to %+v", x, v, value)
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	if s.InspectedID() != "b" {
		t.Fatalf("moving through the readout at (%g,%g) kept %q", x, y, s.InspectedID())
	}
	v, _ = tt.Find("Output")
	value, ok = tt.Find("42")
	x = v.X + v.W/2
	if !ok || x < v.X || x > value.X+value.W {
		t.Fatalf("click x %g must fall inside the moved readout row from %+v to %+v", x, v, value)
	}
	y = value.Y + value.H/2
	tt.ClickAt(ui.Point{X: x, Y: y})
	if activated != "b" {
		t.Fatalf("click over the readout activated %q", activated)
	}
	tt.MoveTo(ui.Point{X: r.X + r.W - 2, Y: y})
	if s.InspectedID() != "c" {
		t.Fatalf("leaving the readout selected %q", s.InspectedID())
	}
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" {
		t.Fatalf("resting pointer retook keyboard inspection: %q", s.InspectedID())
	}
}

func TestTrendWideEndpointAndReadout(t *testing.T) {
	var s chart.LineChartState
	d := linePathData(2)
	label := strings.Repeat("长标签", 60)
	d.Points[0].Label = label
	d.Series[0].Label = strings.Repeat("Throughput", 40)
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true, FormatValue: func(float64) string { return strings.Repeat("123", 80) }})
	}, 320, 360)
	if r, ok := tt.Find(label); ok && (r.X < 0 || r.X+r.W > 320) {
		t.Errorf("axis endpoint outside chart %v", r)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	r, found := tt.Find(d.Series[0].Label)
	if !ok || !found || r.X < plot.Bounds.X || r.X+r.W > plot.Bounds.X+plot.Bounds.W || r.H > 30 {
		t.Errorf("readout label %v outside %v", r, plot.Bounds)
	}
}

func TestBarEndpointWithinCompactPadding(t *testing.T) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{
		Categories: make([]chart.BarChartCategory, 20),
		Series:     []chart.BarChartSeries{{ID: "s", Values: make([]float64, 20)}},
	}
	for i := range data.Categories {
		data.Categories[i] = chart.BarChartCategory{ID: fmt.Sprint(i), Label: fmt.Sprint(i)}
		data.Series[0].Values[i] = 1
	}
	data.Categories[0].Label = "September"
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{HideValueAxis: true, HideLegend: true})
	}, 640, 320)
	if r, ok := tt.Find(data.Categories[0].Label); !ok || r.X < -.5 {
		t.Fatalf("first label bounds %v, found %t", r, ok)
	}
}

func TestTrendEndpointsStayCenteredWhenTheyFit(t *testing.T) {
	var s chart.LineChartState
	d := linePathData(2)
	d.Points[0].Label, d.Points[1].Label = "08:00:00", "18:00:00"
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true})
	}, 320, 320)
	for _, width := range []float32{320, 800, 320} {
		tt.Resize(width, 320)
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
		if !ok {
			t.Fatal("missing plot")
		}
		for i, at := range []float32{.025, .975} {
			label := d.Points[i].Label
			r, found := tt.Find(label)
			if !found || r.X < -.5 || r.X+r.W > width+.5 {
				t.Fatalf("%q at width %g: bounds %v, found %t", label, width, r, found)
			}
			if width == 800 {
				want := plot.Bounds.X + at*plot.Bounds.W
				if x := r.X + r.W/2; x < want-1 || x > want+1 {
					t.Errorf("%q centered at %g, want %g", label, x, want)
				}
			}
		}
	}
}

func TestTrendLongLastLabel(t *testing.T) {
	var s chart.LineChartState
	d := linePathData(3)
	label := strings.Repeat("September", 3)
	d.Points[2].Label = label
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() { chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true}) }, 360, 320)
	if r, ok := tt.Find(label); !ok || r.X+r.W > 360.5 {
		t.Errorf("last axis label %v, found %t", r, ok)
	}
}

func TestNarrowTrendCardClearsCenterMarker(t *testing.T) {
	data := lineData()
	data.Points[2].X = 10
	data.Series[0].Values = []float64{1, 2, 1}
	var s chart.AreaChartState
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: prop.Str("Load"), HideLegend: true}})
	}, 320, 340)
	s.Inspect("b")
	for _, width := range []float32{320, 420} {
		tt.Resize(width, 340)
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Load")
		if !ok {
			t.Fatal("missing plot")
		}
		title, ok := tt.Find(data.Points[1].Label)
		if !ok || !tt.HasText("Output") {
			t.Fatal(tt.Texts())
		}
		const titleInset = 1 + 12 // border and horizontal padding
		if gap := title.X - titleInset - plot.Bounds.Center().X; gap < 9.5 {
			t.Errorf("width %g: card clears marker by %g, want 10", width, gap)
		}
	}
}
