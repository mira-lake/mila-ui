package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func areaPair(value float64) chart.AreaChartSnapshot {
	return chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{{ID: "p", Label: "Point", X: 0}, {ID: "q", Label: "Next", X: 1}},
		Series: []chart.AreaChartSeries{
			{ID: "a", Label: "A", Values: []float64{value, value}},
			{ID: "b", Label: "B", Values: []float64{value, value}},
		},
	}
}

func TestAreaChartNormalizedExtremeGeometryAndReading(t *testing.T) {
	for _, value := range []float64{1e307, math.SmallestNonzeroFloat64} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			var s chart.AreaChartState
			if err := s.Replace(areaPair(value)); err != nil {
				t.Fatal(err)
			}
			g := s.Geometry(chart.AreaNormalized)
			if !g.Valid || g.Low[0][0] != 0 || g.High[0][0] != .5 || g.Low[1][0] != .5 || g.High[1][0] != 1 {
				t.Errorf("normalized boundaries must be finite halves: %+v", g)
			}
			s.Inspect("p")
			tt := newReducedPlotTester(t, func() {
				chart.AreaChart(&s, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{Label: prop.Str("Usage")}, Mode: chart.AreaNormalized,
				})
			}, 640, 450)
			for _, label := range []string{"A", "B"} {
				if !hasReadoutPair(tt, label, fmt.Sprint(value)+" · 50.0%") {
					t.Errorf("original reading/share missing: %v", tt.Texts())
				}
			}
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
			if !ok || strings.Contains(plot.Value, "Inf") || strings.Contains(plot.Value, "NaN") {
				t.Errorf("nonfinite native reading: %+v", plot)
			}
			// The same composition must paint identically at ordinary magnitude.
			before := tt.Image()
			s.Inspect("")
			tt.Frame()
			unselected := tt.Image()
			if bytes.Equal(before.Pix, unselected.Pix) {
				t.Fatal("inspection did not paint a readout/marker")
			}
			if err := s.Replace(areaPair(1)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !bytes.Equal(unselected.Pix, tt.Image().Pix) {
				t.Error("normalized fill/outline differs with magnitude")
			}
		})
	}
}

func TestAreaChartSignedBoundsCannotHideBehindCancellation(t *testing.T) {
	var s chart.AreaChartState
	data := areaPair(math.MaxFloat64 / 8)
	data.Series = append(data.Series,
		chart.AreaChartSeries{ID: "c", Values: []float64{-math.MaxFloat64 / 8, -math.MaxFloat64 / 8}},
		chart.AreaChartSeries{ID: "d", Values: []float64{-math.MaxFloat64 / 8, -math.MaxFloat64 / 8}},
	)
	// Interleave the signs so every partial signed sum is supported too.
	data.Series[1], data.Series[2] = data.Series[2], data.Series[1]
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	if s.Geometry(chart.AreaStacked).Valid {
		t.Error("unsupported positive/negative boundaries accepted despite zero total")
	}
	if !s.Geometry(chart.AreaOverlay).Valid {
		t.Error("individually supported overlays rejected")
	}
}

func TestAreaChartAllHiddenTotalIsUnknown(t *testing.T) {
	for _, mode := range []chart.AreaChartMode{chart.AreaStacked, chart.AreaNormalized} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			var s chart.AreaChartState
			if err := s.Replace(areaPair(1)); err != nil {
				t.Fatal(err)
			}
			s.Inspect("p")
			s.SetSeriesVisible("a", false)
			s.SetSeriesVisible("b", false)
			if s.Geometry(mode).Complete[0] {
				t.Error("no visible observations became a measured total")
			}
			tt := newReducedPlotTester(t, func() {
				chart.AreaChart(&s, chart.AreaChartOptions{
					Mode: mode,
				})
			}, 640, 450)
			if tt.HasText("合计") || tt.HasText("缺测") {
				t.Fatal("all-hidden plot reported a total or missing reading", tt.Texts())
			}
		})
	}
}

func TestAreaChartSubnormalAutomaticScale(t *testing.T) {
	for _, value := range []float64{1e-310, -1e-310} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			var s chart.AreaChartState
			if err := s.Replace(areaPair(value)); err != nil {
				t.Fatal(err)
			}
			tt := newReducedPlotTester(t, func() {
				chart.AreaChart(&s, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{FormatValue: func(float64) string { return "value" }},
				})
			}, 640, 450)
			before := tt.Image()
			if err := s.Replace(areaPair(math.Copysign(1, value))); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			// Both auto domains must give nonzero areas comparable plot coverage.
			// Compare colored ink, excluding neutral grid, axis and legend text.
			ink := func(pix []byte) int {
				n := 0
				for i := 0; i < len(pix); i += 4 {
					r, g, b := int(pix[i]), int(pix[i+1]), int(pix[i+2])
					if max(r, g, b)-min(r, g, b) > 15 {
						n++
					}
				}
				return n
			}
			tiny, normal := ink(before.Pix), ink(tt.Image().Pix)
			if tiny < normal/2 || tiny > normal*2 {
				t.Fatalf("tiny value lost auto-domain coverage: tiny=%d ordinary=%d", tiny, normal)
			}
			if !tt.HasText("value") {
				t.Fatal("automatic ticks missing")
			}
		})
	}
}

func TestAreaChartNormalizedIgnoresRange(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(2)); err != nil {
		t.Fatal(err)
	}
	var domain *chart.LineChartRange
	var formatted []float64
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{
			Mode: chart.AreaNormalized,
			LineChartOptions: chart.LineChartOptions{
				Label: prop.Str("Usage"), Range: func() *chart.LineChartRange { return domain },
				FormatValue: func(v float64) string {
					formatted = append(formatted, v)
					return fmt.Sprint(v)
				},
			},
		})
	}, 640, 450)
	before := tt.Image()
	for _, candidate := range []chart.LineChartRange{{Min: 30, Max: 40}, {Min: 40, Max: 30}} {
		domain = &candidate
		tt.Frame()
		if !bytes.Equal(before.Pix, tt.Image().Pix) || !tt.HasText("100%") {
			t.Errorf("normalized plot changed with unused range %+v", candidate)
		}
	}
	if len(formatted) != 0 {
		t.Errorf("uninspected percentage axes invoked the original-value formatter: %v", formatted)
	}
}

func TestAreaChartHeldPointerDoesNotRetakeInspection(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			Label: prop.Str("Usage"), HideLegend: true,
		}})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	x, y := plot.Bounds.X+10, plot.Bounds.Y+plot.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	if s.InspectedID() != "p" {
		t.Fatal("press did not inspect the first point")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if s.InspectedID() != "q" {
		t.Fatalf("held pointer retook keyboard inspection: %q", s.InspectedID())
	}
	tt.Release(ui.Point{X: x, Y: y})
	tt.Press(ui.Point{X: x, Y: y}, 0)
	if s.InspectedID() != "p" {
		t.Fatalf("fresh press did not retake inspection: %q", s.InspectedID())
	}
	tt.Release(ui.Point{X: x, Y: y})
}

func TestAreaChartScaledPlotInspectsLocalX(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	var activated string
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Style(style.Scale(.5)).Children(func() {
			chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
				Label: prop.Str("Usage"), HideLegend: true,
				OnActivate: func(id string) { activated = id },
			}})
		})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	r := plot.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W*.35, Y: r.Y + r.H*.5})
	if s.InspectedID() != "p" || activated != "p" {
		t.Fatalf("press in the left half selected %q and activated %q", s.InspectedID(), activated)
	}
}

func TestAreaChartPointerPressRetakesInspection(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			Label: prop.Str("Usage"), HideLegend: true,
			OnActivate: func(id string) { activated = append(activated, id) },
		}})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	x, y := plot.Bounds.X+10, plot.Bounds.Y+plot.Bounds.H/2
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.Key(0, ui.KeyEnd)
	tt.ClickAt(ui.Point{X: x, Y: y})
	if len(activated) != 2 || activated[1] != "p" {
		t.Fatalf("stationary pointer press activated keyboard point: %v", activated)
	}
}

func TestAreaChartSpaceDoesNotActivate(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	s.Inspect("p")
	var activated []string
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			HideLegend: true,
			OnActivate: func(id string) { activated = append(activated, id) },
		}})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	activated = nil
	tt.Key(0, ui.KeySpace)
	if len(activated) != 0 {
		t.Fatalf("Space became undocumented activation: %v", activated)
	}
	tt.Key(0, ui.KeyEnter)
	if !reflect.DeepEqual(activated, []string{"p"}) {
		t.Fatalf("Enter lost host activation: %v", activated)
	}
}

func TestAreaChartEscapeYieldsAfterClearingInspection(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	escapes := 0
	tt := newReducedPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			HideLegend: true,
		}})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "p" {
		t.Fatal("keyboard did not inspect the first point")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if s.InspectedID() != "" || escapes != 0 {
		t.Fatalf("Escape failed to clear inspection locally: selected %q, host calls %d", s.InspectedID(), escapes)
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatalf("plot intercepted Escape with nothing selected: host calls %d", escapes)
	}
}

func TestAreaChartLayoutMovementKeepsKeyboardInspection(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	wide := ui.NewSignal(false)
	loading := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			Label: prop.Str("Usage"), HideLegend: true, Loading: loading.Get,
			FormatValue: func(v float64) string {
				if wide.Get() {
					return fmt.Sprintf("long axis reading %.1f", v)
				}
				return fmt.Sprint(v)
			},
		}})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok {
		t.Fatal("plot missing")
	}
	tt.ClickAt(ui.Point{X: plot.Bounds.X + plot.Bounds.W*.4, Y: plot.Bounds.Y + plot.Bounds.H*.6})
	tt.Key(0, ui.KeyEnd)
	wide.Set(true)
	loading.Set(true)
	tt.Frame()
	tt.Frame() // native pointer coordinates now use the committed moved plot
	if s.InspectedID() != "q" {
		t.Fatalf("layout motion stole keyboard inspection: %q", s.InspectedID())
	}
	tt.Key(0, ui.KeyLeft)
	if s.InspectedID() != "p" {
		t.Fatal("status insertion lost native focus")
	}
}

func TestAreaChartSnapshotRefreshAndCacheOwnership(t *testing.T) {
	var s chart.AreaChartState
	data := areaPair(2)
	data.Series[1].Color = style.RGB(220, 50, 40)
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("q")
	s.SetSeriesVisible("a", false)
	before := s.Geometry(chart.AreaStacked)
	data.Points[1].ID = "changed"
	data.Series[1].Values[1] = 900
	bad := []chart.AreaChartSnapshot{areaPair(1), areaPair(1), areaPair(1), areaPair(1)}
	bad[0].Points[1].ID = "p"
	bad[1].Points[1].X = math.NaN()
	bad[2].Series[1].Values = nil
	bad[3].Series[1].Values[0] = math.Inf(1)
	for _, snapshot := range bad {
		if s.Replace(snapshot) == nil || s.InspectedID() != "q" || s.SeriesVisible("a") || !s.HasCachedGeometry() ||
			!reflect.DeepEqual(s.Geometry(chart.AreaStacked), before) {
			t.Fatal("rejected refresh changed accepted observations/presentation/cache")
		}
	}
	mounted := ui.NewSignal(true)
	tt := newReducedPlotTester(t, func() {
		ui.Show(mounted.Get, func() {
			chart.AreaChart(&s, chart.AreaChartOptions{
				LineChartOptions: chart.LineChartOptions{Loading: prop.True, Error: prop.Str("Refresh failed")},
				Mode:             chart.AreaStacked,
			})
		})
	}, 640, 450)
	if !hasReadoutPair(tt, "B", "2") || tt.HasText("900") || !tt.HasText("Refresh failed") {
		t.Fatal("refresh facts replaced accepted readings", tt.Texts())
	}
	// Detach the consumer before inspecting invalidation. A live plot
	// immediately materializes the replacement geometry.
	mounted.Set(false)
	tt.Frame()
	next := areaPair(3)
	next.Points[0], next.Points[1] = next.Points[1], next.Points[0]
	next.Points[0].X, next.Points[1].X = 0, 1
	next.Series[0], next.Series[1] = next.Series[1], next.Series[0]
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	if s.HasCachedGeometry() || s.InspectedID() != "q" || s.SeriesVisible("a") || !s.SeriesVisible("b") {
		t.Fatal("accepted reorder retained old geometry or lost original IDs")
	}
	if g := s.Geometry(chart.AreaNormalized); g.High[0][0] != 1 || g.Total[0] != 3 {
		t.Fatal("mode/revision/visibility cache stale", g)
	}
	if err := s.Replace(chart.AreaChartSnapshot{}); err != nil || s.HasCachedGeometry() || s.InspectedID() != "" || s.SeriesVisible("a") {
		t.Fatal("removed identities/derived data retained", err)
	}
	// A callback may remove the entire snapshot after the native build.
	if err := s.Replace(areaPair(4)); err != nil {
		t.Fatal(err)
	}
	callback := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			HideLegend: true,
			OnInspect: func(id string) {
				if id != "" {
					if err := s.Replace(chart.AreaChartSnapshot{}); err != nil {
						t.Fatal(err)
					}
				}
			},
		}})
	}, 640, 450)
	callback.Key(0, ui.KeyTab)
	callback.Key(0, ui.KeyHome)
	callback.Frame()
	_ = callback.Image()
	if s.InspectedID() != "" {
		t.Fatal("reentrant host replacement not adopted")
	}
}

func TestAreaChartInterruptedMotionAndHiddenSettling(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1)); err != nil {
		t.Fatal(err)
	}
	mode, gradient := chart.AreaOverlay, false
	reduced := ui.NewSignal(false)
	change := ui.NewSignal(false)
	builds := 0
	tt := newPlotTester(t, func() {
		builds++
		theme.WithReducedMotion(reduced, func() {
			ui.DynamicOn(change.Get, func(bool) {
				chart.AreaChart(&s, chart.AreaChartOptions{
					LineChartOptions: chart.LineChartOptions{Curve: chart.CurveMonotone},
					Mode:             mode, Gradient: gradient,
				})
			})
		})
	}, 640, 450)
	tt.Advance(70 * time.Millisecond)
	if err := s.Replace(areaPair(4)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	mode, gradient = chart.AreaStacked, true
	change.Set(true)
	s.SetSeriesVisible("a", false)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if pending(tt) || builds != before {
		t.Fatal("hidden/interrupted geometry never settled")
	}
	reduced.Set(true)
	tt.Frame()
	settled := tt.Image()
	control := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{Curve: chart.CurveMonotone},
			Mode:             mode, Gradient: gradient,
		})
	}, 640, 450)
	if !bytes.Equal(settled.Pix, control.Image().Pix) {
		t.Fatal("interruption/visibility motion did not reach current geometry")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := s.Replace(areaPair(2)); err != nil {
		t.Fatal(err)
	}
	reduced.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("system reduced motion did not settle")
	}
}

func TestAreaChartReorderKeepsSeriesColor(t *testing.T) {
	var s chart.AreaChartState
	data := areaPair(2)
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.SetSeriesVisible("a", false)
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{HideLegend: true}})
	}, 640, 450)
	before := tt.Image()
	data.Series[0], data.Series[1] = data.Series[1], data.Series[0]
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatal("series color/visibility followed index through reorder")
	}
}

func TestAreaChartDisabledAndCurrentActivation(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(2)); err != nil {
		t.Fatal(err)
	}
	disabled := ui.NewSignal(true)
	generation := 0
	called := -1
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{
			Label: prop.Str("Usage"),
			OnActivate: func(id string) {
				called = generation
				if id != "q" {
					t.Errorf("activation lost original ID: %q", id)
				}
				if err := s.Replace(chart.AreaChartSnapshot{}); err != nil {
					t.Fatal(err)
				}
			},
		}}).Disabled(disabled)
	}, 640, 450)
	s.Inspect("q")
	tt.Frame()
	if !hasReadoutPair(tt, "A", "2") {
		t.Fatal("disabled chart lost readings")
	}
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Usage")
	if !ok || !plot.Disabled || !strings.Contains(plot.Value, "Next, A: 2") {
		t.Fatalf("disabled plot lost its selected reading: %+v", plot)
	}
	tt.ClickAt(ui.Point{X: plot.Bounds.X + 8, Y: plot.Bounds.Y + 20})
	if called != -1 || !s.SeriesVisible("a") || s.InspectedID() != "q" {
		t.Fatal("disabled chart accepted plot/legend input")
	}
	disabled.Set(false)
	generation = 1
	tt.Frame()
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	_ = tt.Image()
	if called != 1 || s.InspectedID() != "" {
		t.Fatal("activation retained obsolete callback or could not remove data", called)
	}
}

func BenchmarkAreaChartCaptured(b *testing.B) {
	var s chart.AreaChartState
	data := chart.AreaChartSnapshot{Series: []chart.AreaChartSeries{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	for i := range 36 {
		data.Points = append(data.Points, chart.AreaChartPoint{ID: fmt.Sprint(i), X: float64(i)})
		for k := range data.Series {
			data.Series[k].Values = append(data.Series[k].Values, 30+10*math.Sin(float64(i+k)))
		}
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := newReducedPlotTester(b, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{HideLegend: true, Curve: chart.CurveMonotone},
			Mode:             chart.AreaStacked,
		})
	}, 800, 400)
	_ = tt.Image()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
		_ = tt.Image()
	}
}

func TestAreaChartSettlesInsideExplicitRange(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaPair(1e20)); err != nil {
		t.Fatal(err)
	}
	o := chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{HideLegend: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 100})}, Mode: chart.AreaStacked}
	view := func() { chart.AreaChart(&s, o) }
	tt := newPlotTester(t, view, 640, 450)
	tt.Advance(time.Second)
	if err := s.Replace(areaPair(25)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	fresh := newReducedPlotTester(t, view, 640, 450)
	if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
		t.Fatal("settled stack differs from the current snapshot after off-scale values")
	}
}

func TestHiddenSeriesLeaveNoClippedShapeOnRestore(t *testing.T) {
	var s chart.AreaChartState
	data := lineData()
	data.Series[0].Values = []float64{12, 45, 18}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: prop.Str("Load"), HideLegend: true}})
	}, 560, 340)
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Load")
	if !ok {
		t.Fatal("missing plot")
	}
	r := plot.Bounds
	probe := func() [3]byte {
		pixel := tt.Image().RGBAAt(int(r.X+r.W*.1), int(r.Y+r.H*.25))
		return [3]byte{pixel.R, pixel.G, pixel.B}
	}
	want := probe()
	s.SetSeriesVisible("s", false)
	tt.Frame()
	s.SetSeriesVisible("s", true)
	tt.Frame()
	if got := probe(); got != want {
		t.Fatalf("restoring the series filled the space above its curve: %v, want %v", got, want)
	}
}
