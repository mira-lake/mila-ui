package chart_test

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
)

func TestPlotBarTargetAndHiddenAxis(t *testing.T) {
	var b chart.BarChartState
	d := barData()
	d.Targets[0].Value = math.Nextafter(100, 101)
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	calls := 0
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&b, chart.BarChartOptions{HideValueAxis: true, Range: staticRange(&chart.LineChartRange{Max: 100}), FormatValue: func(v float64) string { calls++; return fmt.Sprint(v) }})
	}, 500, 400)
	if _, ok := tt.AccessNamed("Goal: " + fmt.Sprint(d.Targets[0].Value)); ok {
		t.Error("out-of-range target visible")
	}
	if calls != 2 {
		t.Errorf("formatted %d values for two visible marks", calls)
	}
}

func TestPlotBarShrink(t *testing.T) {
	var b chart.BarChartState
	d := barData()
	d.Targets = nil
	d.Series[0].Values[0] = 80
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.BarChart(&b, chart.BarChartOptions{HideLegend: true, Range: staticRange(&chart.LineChartRange{Max: 100})})
	}, 500, 400)
	tt.Advance(time.Second)
	r, ok := tt.AccessNamed("First, Usage: 80")
	if !ok {
		t.Fatal("missing mark")
	}
	p := r.Bounds.Center()
	col := tt.Image().RGBAAt(int(p.X), int(p.Y))
	d.Series[0].Values[0] = 0
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.Image().RGBAAt(int(p.X), int(p.Y)) != col {
		t.Error("bar collapsed immediately")
	}
}

func TestPlotLongReadout(t *testing.T) {
	var b chart.BarChartState
	label := strings.Repeat("long text ", 15)
	d := barData()
	d.Series[0].Label = label
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	b.Inspect("a")
	tt := newReducedPlotTester(t, func() { chart.BarChart(&b, chart.BarChartOptions{HideLegend: true}) }, 370, 700)
	for _, locale := range []string{"zh", "ja", "ko"} {
		tt.SetLocale(locale)
		tt.Frame()
		r, ok := tt.Find(label)
		if !ok || r.H < 22 {
			t.Errorf("%s: long label clipped %v", locale, r)
		}
	}
}

func TestPlotNoRedundantMotion(t *testing.T) {
	for _, kind := range []string{"bar", "line", "spark"} {
		t.Run(kind, func(t *testing.T) {
			var b chart.BarChartState
			var l chart.LineChartState
			var s chart.SparklineState
			d := barData()
			a := areaPair(1)
			if err := b.Replace(d); err != nil {
				t.Fatal(err)
			}
			if err := l.Replace(a); err != nil {
				t.Fatal(err)
			}
			if err := s.Replace(sparklineSample()); err != nil {
				t.Fatal(err)
			}
			tt := newPlotTester(t, func() {
				switch kind {
				case "bar":
					chart.BarChart(&b, chart.BarChartOptions{HideLegend: true})
				case "line":
					chart.LineChart(&l, chart.LineChartOptions{HideLegend: true})
				case "spark":
					chart.Sparkline(&s, chart.SparklineOptions{Kind: chart.SparklineBar})
				}
			}, 560, 400)
			tt.Advance(time.Second)
			d.Series[0].Label = "changed"
			a.Series[0].Label = "changed"
			if err := b.Replace(d); err != nil {
				t.Fatal(err)
			}
			if err := l.Replace(a); err != nil {
				t.Fatal(err)
			}
			s.Inspect("p0")
			tt.Frame()
			s.Inspect("p3")
			tt.Frame()
			tt.Frame()
			if pending(tt) {
				t.Error("scheduled unnecessary animation")
			}
		})
	}
}

func TestPlotInvalidSparkReleasesPoints(t *testing.T) {
	var s chart.SparklineState
	id := strings.Repeat("x", 16384)
	w := weak.Make(unsafe.StringData(id))
	if err := s.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: id, Value: 12}}}); err != nil {
		t.Fatal(err)
	}
	rng := ui.NewSignal(&chart.LineChartRange{Max: 20})
	tt := newPlotTester(t, func() { chart.Sparkline(&s, chart.SparklineOptions{Range: rng.Get}) }, 300, 120)
	rng.Set(&chart.LineChartRange{})
	tt.Frame()
	if err := s.Replace(chart.SparklineSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	for range 5 {
		runtime.GC()
		if w.Value() == nil {
			return
		}
	}
	runtime.KeepAlive(tt)
	t.Fatal("discarded point retained")
}

func BenchmarkPlotThresholdResize(b *testing.B) {
	var s chart.LineChartState
	if err := s.Replace(areaPair(10)); err != nil {
		b.Fatal(err)
	}
	th := make([]chart.LineChartThreshold, 80)
	for i := range th {
		th[i].Value = float64(i)
	}
	tt := newReducedPlotTester(b, func() { chart.LineChart(&s, chart.LineChartOptions{Thresholds: staticThresholds(th...)}) }, 700, 450)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		tt.Resize(700+float32(i%2), 450)
	}
}

func BenchmarkPlotBarHover(b *testing.B) {
	var s chart.BarChartState
	d := barData()
	d.Targets = nil
	d.Series = nil
	for i := range 16 {
		id := fmt.Sprint(i)
		d.Series = append(d.Series, chart.BarChartSeries{ID: id, Label: id, Values: []float64{10, 20, 30}})
	}
	if err := s.Replace(d); err != nil {
		b.Fatal(err)
	}
	tt := newReducedPlotTester(b, func() { chart.BarChart(&s, chart.BarChartOptions{HideLegend: true}) }, 840, 700)
	a, _ := tt.AccessNamed("First, 0: 10")
	z, _ := tt.AccessNamed("First, 1: 10")
	p := [2]ui.Point{a.Bounds.Center(), z.Bounds.Center()}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		tt.MoveTo(p[i%2])
	}
}

func TestPlotSegmentedResize(t *testing.T) {
	var b chart.BarChartState
	d := barData()
	d.Targets = nil
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	calls := 0
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&b, chart.BarChartOptions{Mode: chart.BarStacked, Segmented: true, HideValueAxis: true, FormatValue: func(v float64) string { calls++; return fmt.Sprint(v) }})
	}, 520, 460)
	calls = 0
	tt.Resize(580, 460)
	tt.Frame()
	if calls != 0 {
		t.Errorf("width change rebuilt vertical marks %d times", calls)
	}
}

func TestPlotReadoutLocale(t *testing.T) {
	var b chart.BarChartState
	d := barData()
	d.Series[0].Label = "骨画直令返"
	if err := b.Replace(d); err != nil {
		t.Fatal(err)
	}
	b.Inspect("a")
	view := func() { chart.BarChart(&b, chart.BarChartOptions{HideLegend: true}) }
	tt := newReducedPlotTester(t, view, 490, 500)
	for _, loc := range []string{"zh", "ja", "ko"} {
		tt.SetLocale(loc)
		tt.Frame()
		r, _ := tt.Find(d.Series[0].Label)
		other := newReducedPlotTester(t, view, 490, 500)
		other.SetLocale(loc)
		other.Frame()
		want, _ := other.Find(d.Series[0].Label)
		if r != want {
			t.Errorf("%s: switched %v fresh %v", loc, r, want)
		}
	}
}

func TestPlotRetiredLabel(t *testing.T) {
	var s chart.LineChartState
	d := areaPair(1)
	backing := strings.Repeat("m", 1<<20)
	w := weak.Make(unsafe.StringData(backing))
	d.Series[0].Label = backing[:13]
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	s.Inspect("p")
	tt := newReducedPlotTester(t, func() { chart.LineChart(&s, chart.LineChartOptions{HideLegend: true}) }, 540, 400)
	d.Series[0].Label = "replacement"
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for range 5 {
		runtime.GC()
		if w.Value() == nil {
			return
		}
	}
	runtime.KeepAlive(tt)
	t.Error("replaced label retained")
}

func BenchmarkPlotEntrance(b *testing.B) {
	var s chart.LineChartState
	if err := s.Replace(areaPathData(4096)); err != nil {
		b.Fatal(err)
	}
	tt := newPlotTester(b, func() { chart.LineChart(&s, chart.LineChartOptions{HideLegend: true}) }, 800, 400)
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestPlotResumeStream(t *testing.T) {
	for _, kind := range []string{"pie", "spark"} {
		t.Run(kind, func(t *testing.T) {
			var p chart.PieChartState
			var s chart.SparklineState
			d, sp := pieData(), sparklineSample()
			replace := func(value float64) {
				d.Items[0].Value = value
				sp.Points[0].Value = value
				if err := p.Replace(d); err != nil {
					t.Fatal(err)
				}
				if err := s.Replace(sp); err != nil {
					t.Fatal(err)
				}
			}
			replace(10)
			tt := newPlotTester(t, func() {
				if kind == "pie" {
					chart.PieChart(&p, chart.PieChartOptions{HideLegend: true, HideReadout: true})
				} else {
					chart.Sparkline(&s, chart.SparklineOptions{Kind: chart.SparklineBar, Height: 100})
				}
			}, 500, 400)
			tt.Advance(time.Second)
			for _, v := range []float64{20, 30, 40} {
				replace(v)
				tt.Frame()
			}
			tt.SetWindowHidden(true)
			tt.Advance(time.Second)
			tt.SetWindowHidden(false)
			replace(5)
			tt.Frame()
			first := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if bytes.Equal(first, tt.Image().Pix) {
				t.Error("first transition after resume was skipped")
			}
		})
	}
}

func TestPlotRetiredThreshold(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(areaPair(10)); err != nil {
		t.Fatal(err)
	}
	backing := strings.Repeat("t", 1<<20)
	w := weak.Make(unsafe.StringData(backing))
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{HideLegend: true, Thresholds: func() []chart.LineChartThreshold { return []chart.LineChartThreshold{{Value: 5, Label: backing[:14]}} }})
	}, 540, 400)
	backing = strings.Repeat("s", 14)
	if err := s.Replace(chart.LineChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	for range 5 {
		runtime.GC()
		if w.Value() == nil {
			return
		}
	}
	runtime.KeepAlive(tt)
	t.Error("empty chart retained threshold label")
}
