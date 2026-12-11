package chart_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func areaPathData(n int) chart.AreaChartSnapshot {
	d := chart.AreaChartSnapshot{Series: []chart.AreaChartSeries{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	for i := range n {
		d.Points = append(d.Points, chart.AreaChartPoint{ID: fmt.Sprint(i), X: float64(i)})
		for k := range d.Series {
			d.Series[k].Values = append(d.Series[k].Values, 30+10*math.Sin(float64(i+k)))
		}
	}
	return d
}

func BenchmarkAreaChartSettled(b *testing.B) {
	for _, n := range []int{36, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for _, operation := range []string{"Frame", "Image", "FrameImage"} {
				b.Run(operation, func(b *testing.B) {
					var s chart.AreaChartState
					if err := s.Replace(areaPathData(n)); err != nil {
						b.Fatal(err)
					}
					tt := newPlotTester(b, func() {
						chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{ReduceMotion: true, HideLegend: true, Curve: native.CurveMonotone}, Mode: chart.AreaStacked})
					}, 800, 400)
					tt.Frame()
					_ = tt.Image()
					b.ReportAllocs()
					b.ResetTimer()
					for range b.N {
						if operation != "Image" {
							tt.Frame()
						}
						if operation != "Frame" {
							_ = tt.Image()
						}
					}
				})
			}
		})
	}
}

func TestAreaChartSettledPathsMatchFreshPlot(t *testing.T) {
	var s chart.AreaChartState
	dark := false
	d := areaPathData(36)
	d.Series[1].Values[8] = math.NaN()
	o := chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{Label: "Composition", HideLegend: true, ReduceMotion: true, Curve: native.CurveMonotone}, Mode: chart.AreaOverlay}
	replace := func() {
		t.Helper()
		if err := s.Replace(d); err != nil {
			t.Fatal(err)
		}
	}
	replace()
	config := ui.NewSignal(0)
	live := o
	live.CurveFunc = func() native.Curve { config.Get(); return o.Curve }
	live.HeightFunc = func() float32 { config.Get(); return o.Height }
	live.ReduceMotionFunc = func() bool { config.Get(); return o.ReduceMotion }
	live.RangeFunc = func() *chart.LineChartRange { config.Get(); return o.Range }
	live.ShowPointsFunc = func() bool { config.Get(); return o.ShowPoints }
	live.ModeFunc = func() chart.AreaChartMode { config.Get(); return o.Mode }
	live.GradientFunc = func() bool { config.Get(); return o.Gradient }
	tt := newPlotTester(t, func() {
		c := ui.Current()
		ui.Effect(func() { config.Get(); c.SetTheme(theme.Theme(dark)) })
		chart.AreaChart(&s, live)
	}, 800, 400)
	check := func(label string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		reference := o
		reference.ReduceMotion = true
		fresh := newPlotTester(t, func() { c := ui.Current(); c.SetTheme(theme.Theme(dark)); chart.AreaChart(&s, reference) }, 800, 400)
		fresh.Frame()
		actual := tt.Image().Pix
		expected := fresh.Image().Pix
		changed, maxDelta := 0, 0
		for i, v := range actual {
			delta := int(v) - int(expected[i])
			if delta < 0 {
				delta = -delta
			}
			if delta > 0 {
				changed++
			}
			maxDelta = max(maxDelta, delta)
		}
		// The uncached baseline also differs slightly at edges between
		// retained and fresh plots. Bound both channel error and affected
		// bytes so the comparison still rejects shifted geometry.
		if maxDelta > 1 || changed > 200 {
			t.Fatalf("%s: retained/fresh pixels differ: bytes=%d maxDelta=%d", label, changed, maxDelta)
		}

		t.Logf("%s: %x", label, sha256.Sum256(actual))
	}
	check("gap overlay")
	o.Curve = native.CurveStepAfter
	config.Set(config.Peek() + 1)
	check("curve")
	o.Height = 180
	config.Set(config.Peek() + 1)
	check("rect")
	o.Range = &chart.LineChartRange{Min: -100, Max: 200}
	config.Set(config.Peek() + 1)
	check("domain")
	o.Mode = chart.AreaStacked
	config.Set(config.Peek() + 1)
	check("stack")
	s.SetSeriesVisible("b", false)
	check("hide missing layer")
	s.SetSeriesVisible("b", true)
	check("show layer")
	o.Mode = chart.AreaNormalized
	config.Set(config.Peek() + 1)
	check("normalize")
	s.Inspect("12")
	check("selection")
	o.Gradient = true
	config.Set(config.Peek() + 1)
	check("gradient")
	dark = true
	config.Set(config.Peek() + 1)
	check("theme")
	d.Series[0].Color = style.RGB(180, 40, 90)
	replace()
	check("color revision")
	d.Series[1].Values[8] = 25
	replace()
	check("fill gap")
	o.Mode = chart.AreaStacked
	config.Set(config.Peek() + 1)
	d.Series[1].Values[9] = -20
	replace()
	check("signed")
	d.Series[0], d.Series[2] = d.Series[2], d.Series[0]
	replace()
	check("reorder")
	o.ReduceMotion = false
	config.Set(config.Peek() + 1)
	d.Series[0].Values[4] = 90
	replace()
	tt.Frame()
	_ = tt.Image()
	tt.Advance(90 * time.Millisecond)
	_ = tt.Image()
	d.Series[1].Values[4] = 70
	replace()
	tt.Frame()
	_ = tt.Image()
	tt.Advance(time.Second)
	check("interrupted natural settle")
	d.Series[1].Values[4] = 20
	replace()
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	o.ReduceMotion = true
	config.Set(config.Peek() + 1)
	check("reduced settle")
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("settled area keeps scheduling animation")
	}
	d = areaPathData(2)
	replace()
	check("smaller snapshot")
}

func TestAreaChartSettledPathsFollowHostState(t *testing.T) {
	var first, second chart.AreaChartState
	data := areaPair(1)
	if err := first.Replace(data); err != nil {
		t.Fatal(err)
	}
	data.Series[0].Values[0] = 3
	if err := second.Replace(data); err != nil {
		t.Fatal(err)
	}
	current := ui.NewSignal(&first)
	view := func() {
		ui.DynamicOn(current.Get, func(current *chart.AreaChartState) {
			chart.AreaChart(current, chart.AreaChartOptions{
				Mode: chart.AreaNormalized,
				LineChartOptions: chart.LineChartOptions{
					HideLegend: true, ReduceMotion: true, Curve: native.CurveMonotone,
				},
			})
		})
	}
	tt := newPlotTester(t, view, 640, 450)
	before := tt.Image()
	current.Set(&second)
	tt.Frame()
	tt.Frame()
	got := tt.Image()
	if bytes.Equal(got.Pix, before.Pix) {
		t.Fatal("replacing the host state painted the previous state's paths")
	}
	if want := newPlotTester(t, view, 640, 450).Image(); !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("rebinding a chart did not paint the new state's geometry")
	}
}

func TestAreaChartSettledPathsAllocationBudget(t *testing.T) {
	// Both steady-state frames reuse geometry, so monotone interpolation must
	// not add allocations over the same three-series linear chart. Image export
	// is deliberately excluded from this relative geometry regression.
	allocs := func(curve native.Curve) float64 {
		var s chart.AreaChartState
		if err := s.Replace(areaPathData(1024)); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{HideLegend: true, ReduceMotion: true, Curve: curve}, Mode: chart.AreaStacked})
		}, 800, 400)
		return testing.AllocsPerRun(20, func() { tt.Frame() })
	}
	linear, smooth := allocs(native.CurveLinear), allocs(native.CurveMonotone)
	if smooth > linear+1 {
		t.Fatalf("settled area reconstructs smooth geometry: linear=%g smooth=%g", linear, smooth)
	}
}

func TestAreaChartSettledHighlightRemainsLive(t *testing.T) {
	var s chart.AreaChartState
	d := areaPathData(36)
	for k := range d.Series {
		d.Series[k].Label = d.Series[k].ID
	}
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: chart.LineChartOptions{ReduceMotion: true, Curve: native.CurveMonotone}, Mode: chart.AreaStacked, Gradient: true})
	}, 800, 400)
	tt.Frame()
	before := sha256.Sum256(tt.Image().Pix)
	legend, ok := tt.Find("a")
	if !ok {
		t.Fatal("legend missing")
	}
	tt.MoveTo(ui.Point{X: legend.X + legend.W/2, Y: legend.Y + legend.H/2})
	highlighted := sha256.Sum256(tt.Image().Pix)
	if before == highlighted {
		t.Fatal("settled fill did not react to legend hover")
	}
	tt.MoveTo(ui.Point{X: -10, Y: -10})
	tt.Frame()
	after := sha256.Sum256(tt.Image().Pix)
	if before != after {
		t.Fatal("leaving legend retained stale emphasis")
	}
	t.Logf("rest=%x hover=%x", before, highlighted)
}
