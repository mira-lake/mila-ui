package chart_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func clippedAreaPlot(t *testing.T, values []float64, curve native.Curve, domain chart.LineChartRange) (*image.RGBA, ui.Rect) {
	t.Helper()
	opts := chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Curve: curve, Range: staticRange(&domain)}}
	tt, _, r := rangeArea(t, opts, chart.AreaChartSeries{ID: "red", Color: s.RGB(240, 20, 20), Values: values})
	return tt.Image(), r
}

func rangeArea(t *testing.T, opts chart.AreaChartOptions, series ...chart.AreaChartSeries) (*ui.Tester, *chart.AreaChartState, ui.Rect) {
	t.Helper()
	data := chart.AreaChartSnapshot{Series: series}
	for i := range series[0].Values {
		data.Points = append(data.Points, chart.AreaChartPoint{ID: fmt.Sprint(i), X: float64(i)})
	}
	var state chart.AreaChartState
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	opts.Label, opts.HideLegend = prop.Str("Range"), true
	tt := newReducedPlotTester(t, func() { chart.AreaChart(&state, opts) }, 640, 400)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Range")
	if !ok {
		t.Fatal("missing plot")
	}
	return tt, &state, plot.Bounds
}

// Only the series has red ink. Count inside the plot so axes and readouts
// cannot stand in for the fill.
func redAreaPixels(img *image.RGBA, r ui.Rect) int {
	count := 0
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			c := img.RGBAAt(x, y)
			if int(c.R)-int(c.G) > 16 {
				count++
			}
		}
	}
	return count
}

func TestAreaChartRangeClipConstantFill(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		t.Run(fmt.Sprint(sign), func(t *testing.T) {
			domain := chart.LineChartRange{Min: -1, Max: 1}
			ordinary, r := clippedAreaPlot(t, []float64{100 * sign, 100 * sign}, native.CurveLinear, domain)
			extreme, _ := clippedAreaPlot(t, []float64{1e307 * sign, 1e307 * sign}, native.CurveLinear, domain)
			want, got := redAreaPixels(ordinary, r), redAreaPixels(extreme, r)
			if want < int(r.W*r.H/3) || got != want {
				t.Fatalf("filled pixels for %g: got %d, ordinary clipped band covers %d", sign*1e307, got, want)
			}
			t.Logf("filled pixels %d (ordinary %d)", got, want)
		})
	}
}

func TestAreaChartRangeClipCrossing(t *testing.T) {
	// Between two plateaus the straight line crosses zero one quarter
	// of the way across the rising interval.
	// Both monotone tangents there are zero, giving 3t²-2t³ = 1/4.
	for _, test := range []struct {
		name  string
		curve native.Curve
		cross float64
	}{
		{"linear", native.CurveLinear, .25},
		{"monotone", native.CurveMonotone, .3263518223},
		{"step-before", native.CurveStepBefore, 0},
		{"step", native.CurveStep, .5},
		{"step-after", native.CurveStepAfter, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			const a = 1e306
			img, r := clippedAreaPlot(t, []float64{-a, -a, 3 * a, 3 * a}, test.curve, chart.LineChartRange{Min: -1, Max: 1})
			// Read the center of the stroke halfway up the positive band.
			// The two range intersections are less than a pixel apart.
			y := int(r.Y + r.H*.25)
			center, hits := 0, 0
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				if int(c.R)-int(c.G) > 120 {
					center += x
					hits++
				}
			}
			want := float64(r.X) + float64(r.W)*(.025+.95*(1+test.cross)/3)
			if hits == 0 || math.Abs(float64(center)/float64(hits)+.5-want) > 1.5 {
				t.Fatalf("crossing stroke: sum of x=%d, pixels=%d, want x %.2f", center, hits, want)
			}
		})
	}
}

func TestAreaChartRangeClipScaleAndCurve(t *testing.T) {
	for _, test := range []struct {
		name   string
		height float64
		domain chart.LineChartRange
	}{
		{"finite native coordinate beyond mask", 1e6, chart.LineChartRange{Min: -1, Max: 2}},
		{"projection exceeds float64", 1e307, chart.LineChartRange{Min: -math.SmallestNonzeroFloat64, Max: math.SmallestNonzeroFloat64}},
	} {
		t.Run(test.name, func(t *testing.T) {
			img, r := clippedAreaPlot(t, []float64{-2 * test.height, test.height}, native.CurveLinear, test.domain)
			// The crossing is two thirds of the way across the plot. At
			// the midpoint only the negative side should be filled.
			zero := float32(-test.domain.Min / (test.domain.Max - test.domain.Min))
			x := int(r.X + r.W/2)
			for _, tt := range []struct {
				y    float32
				want bool
			}{{zero / 2, true}, {(1 + zero) / 2, false}} {
				c := img.RGBAAt(x, int(native.Y(r, tt.y)))
				if got := int(c.R)-int(c.G) > 16; got != tt.want {
					t.Errorf("midpoint at height %g: red fill = %t, want %t", tt.y, got, tt.want)
				}
			}
		})
	}
	t.Run("in-range monotone tangent", func(t *testing.T) {
		img, r := clippedAreaPlot(t, []float64{-1e307, .25, 1.75}, native.CurveMonotone, chart.LineChartRange{Min: -1, Max: 2})
		// The off-screen left neighbor sets the tangent at .25. Halfway
		// along the last interval Steffen's cubic is at 1.28125.
		x := int(native.X(r, .025+.95*.75))
		for _, tt := range []struct {
			y    float32
			fill bool
		}{{1.15, true}, {1.40, false}} {
			c := img.RGBAAt(x, int(native.Y(r, (tt.y+1)/3)))
			if got := int(c.R)-int(c.G) > 16; got != tt.fill {
				t.Errorf("y=%g: red fill = %t, want %t", tt.y, got, tt.fill)
			}
		}
	})
}

func TestAreaChartRangeClipSignedStackAndGap(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		t.Run(fmt.Sprint(sign), func(t *testing.T) {
			domain := chart.LineChartRange{Min: .25, Max: 2}
			if sign < 0 {
				domain = chart.LineChartRange{Min: -2, Max: -.25}
			}
			opts := chart.AreaChartOptions{Mode: chart.AreaStacked, LineChartOptions: chart.LineChartOptions{
				Range: staticRange(&domain), FormatValue: func(v float64) string { return fmt.Sprint(v) },
			}}
			inner := chart.AreaChartSeries{ID: "inner", Label: "Inner", Color: s.RGB(20, 20, 240), Values: []float64{sign * .5, sign * 1e307, math.NaN(), sign * .5, sign * .5}}
			outer := chart.AreaChartSeries{ID: "outer", Label: "Outer", Color: s.RGB(240, 20, 20), Values: []float64{sign * .5, sign * 1e307, sign, sign * 1.5, sign * 1.5}}
			tt, state, r := rangeArea(t, opts, inner, outer)
			img := tt.Image()
			for _, sample := range []struct {
				x, y  float64
				color string
			}{
				{.125, 1.7, "blue"}, {.50, 1.7, "none"}, {.875, .4, "blue"}, {.875, 1.7, "red"},
			} {
				x := int(native.X(r, float32(.025+.95*sample.x)))
				y := int(native.Y(r, float32((sign*sample.y-domain.Min)/(domain.Max-domain.Min))))
				c := img.RGBAAt(x, y)
				got := "none"
				if int(c.R)-int(c.B) > 20 {
					got = "red"
				}
				if int(c.B)-int(c.R) > 20 {
					got = "blue"
				}
				if got != sample.color {
					t.Errorf("at (%g, %g) saw %s, want %s", sample.x, sign*sample.y, got, sample.color)
				}
			}
			g := state.Geometry(chart.AreaStacked)
			if !g.Valid || g.Low[1][1] != sign*1e307 || g.High[1][1] != sign*2e307 || g.Complete[2] {
				t.Fatalf("stack bounds or gap changed: %+v", g)
			}
			state.Inspect("1")
			tt.Frame()
			if state.SelectedID() != "1" || !hasReadoutPair(tt, "Outer", fmt.Sprint(sign*1e307)) || !hasReadoutPair(tt, "合计", fmt.Sprint(sign*2e307)) {
				t.Errorf("original readings missing: %v", tt.Texts())
			}
		})
	}
}

func TestAreaChartRangeClipGradient(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		t.Run(fmt.Sprint(sign), func(t *testing.T) {
			opts := chart.AreaChartOptions{Gradient: true, LineChartOptions: chart.LineChartOptions{Range: staticRange(&chart.LineChartRange{Min: -1, Max: 1})}}
			draw := func(v float64) (*image.RGBA, ui.Rect) {
				tt, _, r := rangeArea(t, opts, chart.AreaChartSeries{ID: "red", Color: s.RGB(240, 20, 20), Values: []float64{v, v}})
				return tt.Image(), r
			}
			ordinary, r := draw(sign * 1000)
			extreme, _ := draw(sign * 1e307)
			// These bands put the visible pixels near one endpoint of the
			// original ramp. A gradient restarted at the crop is much darker
			// or lighter at these points.
			for _, f := range []float64{.2, .8} {
				x, y := int(r.X+r.W/2), int(native.Y(r, float32((1+sign*f)/2)))
				a, b := ordinary.RGBAAt(x, y), extreme.RGBAAt(x, y)
				if math.Abs(float64(a.G)-float64(b.G)) > 2 || int(b.R)-int(b.G) < 2 {
					t.Errorf("gradient at %g: got %v, native reference %v", sign*f, b, a)
				}
			}
		})
	}
}

func TestAreaChartRangeClipMotionAfterLine(t *testing.T) {
	var state chart.AreaChartState
	data := areaPair(1e307)
	data.Series = data.Series[:1]
	data.Series[0].Values[1] = -1e307
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	asArea := ui.NewSignal(false)
	limits := ui.NewSignal(&chart.LineChartRange{Min: -1, Max: 2})
	opts := chart.LineChartOptions{Range: limits.Get, HideLegend: true}
	view := func() {
		ui.DynamicOn(asArea.Get, func(area bool) {
			if area {
				chart.AreaChart(&state, chart.AreaChartOptions{LineChartOptions: opts})
			} else {
				chart.LineChart(&state, opts)
			}
		})
	}
	tt := newPlotTester(t, view, 640, 400)
	tt.Advance(time.Second)
	asArea.Set(true)
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	_ = tt.Image()
	// Interrupt the Area transition with a different range and source,
	// then check the final cached paths against a fresh reduced-motion plot.
	limits.Set(&chart.LineChartRange{Min: -2, Max: 1})
	data.Series[0].Values[0] = -.5
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	got := tt.Image()
	fresh := newReducedPlotTester(t, view, 640, 400).Image()
	if !bytes.Equal(got.Pix, fresh.Pix) || pending(tt) {
		t.Error("settled Area geometry differs from a fresh chart or keeps animating")
	}
}
