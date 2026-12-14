package chart_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func lineClipData(values []float64) chart.LineChartSnapshot {
	data := chart.LineChartSnapshot{Series: []chart.LineChartSeries{
		{ID: "signal", Label: "Signal", Color: s.RGB(240, 20, 20), Values: values},
	}}
	for i := range values {
		data.Points = append(data.Points, chart.LineChartPoint{ID: fmt.Sprint(i), X: float64(i)})
	}
	return data
}

func lineClipPlot(t *testing.T, values []float64, curve native.Curve, domain chart.LineChartRange) (*image.RGBA, ui.Rect) {
	t.Helper()
	var state chart.LineChartState
	if err := state.Replace(lineClipData(values)); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&state, chart.LineChartOptions{Label: prop.Str("Range"), Range: staticRange(&domain), Curve: curve, HideLegend: true})
	}, 640, 400)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Range")
	if !ok {
		t.Fatal("missing plot")
	}
	return tt.Image(), plot.Bounds
}

func lineStrokeAtHeight(img *image.RGBA, r ui.Rect, fraction float32) (center float64, count int) {
	y := int(native.Y(r, fraction))
	for x := int(r.X); x < int(r.X+r.W); x++ {
		c := img.RGBAAt(x, y)
		if int(c.R)-int(c.G) > 120 {
			center += float64(x) + .5
			count++
		}
	}
	if count != 0 {
		center /= float64(count)
	}
	return center, count
}

func TestLineChartRangeClipCrossing(t *testing.T) {
	domain := chart.LineChartRange{Min: -1, Max: 1}
	for _, magnitude := range []float64{100, 1e6, 1e307} {
		t.Run(fmt.Sprint(magnitude), func(t *testing.T) {
			img, r := lineClipPlot(t, []float64{-magnitude, magnitude}, native.CurveLinear, domain)
			// At the zero tick the line must cross the midpoint at every magnitude.
			center, count := lineStrokeAtHeight(img, r, .5)
			want := float64(r.X + r.W/2)
			if count == 0 || math.Abs(center-want) > 1.5 {
				t.Fatalf("%d red stroke pixels centered at %g, want crossing at x=%.2f", count, center, want)
			}
			t.Logf("%d red stroke pixels centered at %.2f", count, center)
		})
	}
}

func TestLineChartRangeClipMatchesAreaBoundary(t *testing.T) {
	const a = 1e306
	values := []float64{-a, -a, 3 * a, 3 * a}
	domain := chart.LineChartRange{Min: -1, Max: 1}
	for _, curve := range []native.Curve{native.CurveLinear, native.CurveMonotone, native.CurveStepBefore, native.CurveStep, native.CurveStepAfter} {
		t.Run(fmt.Sprint(curve), func(t *testing.T) {
			line, r := lineClipPlot(t, values, curve, domain)
			area, ar := clippedAreaPlot(t, values, curve, domain)
			for _, height := range []float32{.25, .75} {
				got, hits := lineStrokeAtHeight(line, r, height)
				want, refHits := lineStrokeAtHeight(area, ar, height)
				if hits == 0 || refHits == 0 || math.Abs(got-want) > 1 {
					t.Errorf("at height %g: Line x=%.2f (%d pixels), Area boundary x=%.2f (%d)", height, got, hits, want, refHits)
				}
			}
		})
	}
}

func TestLineChartRangeClipSubnormalAxis(t *testing.T) {
	const unit = math.SmallestNonzeroFloat64
	img, r := lineClipPlot(t, []float64{-2e307, 1e307}, native.CurveLinear, chart.LineChartRange{Min: -unit, Max: 2 * unit})
	want := float64(native.X(r, .025+.95*2/3))
	for _, height := range []float32{.2, .8} {
		center, count := lineStrokeAtHeight(img, r, height)
		if count == 0 || math.Abs(center-want) > 1.5 {
			t.Fatalf("height %g: got %d stroke pixels at x=%.2f, want x=%.2f", height, count, center, want)
		}
	}
}

func TestLineChartRangeClipGapsMarkersAndInput(t *testing.T) {
	data := lineClipData([]float64{-2e307, 1e307, math.NaN(), .4, math.NaN(), .1, .1})
	var state chart.LineChartState
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	var inspected, activated string
	opts := chart.LineChartOptions{Label: prop.Str("Range"), Range: staticRange(&chart.LineChartRange{Min: -1, Max: 1}), HideLegend: true,
		OnInspect: func(id string) { inspected = id }, OnActivate: func(id string) { activated = id }}
	markers := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(markers.Get, func(show bool) {
			o := opts
			o.ShowPoints = show
			chart.LineChart(&state, o)
		})
	}, 640, 400)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Range")
	if !ok {
		t.Fatal("plot missing")
	}
	r := plot.Bounds
	x := func(index float32) int { return int(native.X(r, .025+.95*index/6)) }
	y := func(v float32) int { return int(native.Y(r, (1+v)/2)) }
	img := tt.Image()
	isolated := img.RGBAAt(x(3), y(.4))
	if int(isolated.R)-int(isolated.G) < 120 {
		t.Errorf("missing isolated point: %v", isolated)
	}
	for yy := int(r.Y) + 1; yy < int(r.Y+r.H)-1; yy++ {
		c := img.RGBAAt(x(2), yy)
		if int(c.R)-int(c.G) > 16 {
			t.Fatalf("gap painted at y=%d", yy)
		}
		c = img.RGBAAt(x(.25), yy)
		if int(c.R)-int(c.G) > 16 {
			t.Fatalf("off-screen line filled the plot at y=%d", yy)
		}
	}
	markers.Set(true)
	tt.Frame()
	marked := tt.Image()
	different := false
	for yy := y(.1) - 3; yy <= y(.1)+3; yy++ {
		for xx := x(5) - 3; xx <= x(5)+3; xx++ {
			different = different || img.RGBAAt(xx, yy) != marked.RGBAAt(xx, yy)
		}
	}
	if !different {
		t.Error("ShowPoints did not mark the in-range connected sample")
	}
	tt.ClickAt(ui.Point{X: float32(x(0)), Y: r.Y + r.H*.6})
	plot, ok = tt.AccessByRole(ui.RoleGroup, "Range")
	if !ok || inspected != "0" || activated != "0" || state.SelectedID() != "0" || !strings.Contains(plot.Value, "-2e+307") {
		t.Fatalf("inspect=%q activate=%q selection=%q reading=%q", inspected, activated, state.SelectedID(), plot.Value)
	}
	activated = ""
	tt.Key(0, ui.KeyEnter)
	if activated != "0" {
		t.Errorf("Enter activated %q, want original point 0", activated)
	}
}

func TestLineChartRangeClipInterruptedMotion(t *testing.T) {
	const a = 1e306
	var state chart.LineChartState
	replace := func(first, second float64) {
		t.Helper()
		if err := state.Replace(lineClipData([]float64{first, second})); err != nil {
			t.Fatal(err)
		}
	}
	replace(-a, 3*a)
	opts := chart.LineChartOptions{Label: prop.Str("Range"), Range: staticRange(&chart.LineChartRange{Min: -1, Max: 1}), HideLegend: true}
	view := func() { chart.LineChart(&state, opts) }
	tt := newPlotTester(t, view, 640, 400)
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Range")
	if !ok {
		t.Fatal("plot missing")
	}
	crossing := func() float64 {
		t.Helper()
		x, hits := lineStrokeAtHeight(tt.Image(), plot.Bounds, .5)
		if hits == 0 {
			t.Fatal("no stroke during transition")
		}
		return ((x-float64(plot.Bounds.X))/float64(plot.Bounds.W) - .025) / .95
	}
	replace(-3*a, a)
	tt.Frame()
	// Advance includes one 16 ms refresh. Interrupt at exactly 70 ms.
	tt.Advance(54 * time.Millisecond)
	mid := crossing()
	const wantMid = .25 + .5*(1-.75*.75*.75)
	if math.Abs(mid-wantMid) > .005 {
		t.Fatalf("moving crossing fraction %g, want %g", mid, wantMid)
	}
	replace(-2*a, a)
	tt.Frame()
	if got := crossing(); math.Abs(got-mid) > .005 {
		t.Errorf("interruption jumped from %g to %g", mid, got)
	}
	tt.Advance(time.Second)
	if got := crossing(); math.Abs(got-2./3) > .005 || pending(tt) {
		t.Errorf("unsettled crossing %g, frame pending %t", got, pending(tt))
	}
}
