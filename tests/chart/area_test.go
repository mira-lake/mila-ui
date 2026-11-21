package chart_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	chartui "github.com/mira-lake/mila-ui/ui/chart"
	"math"
	"strings"
	"testing"
	"time"
)

func TestAreaChartNativeSharesAndLegend(t *testing.T) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "day", Label: "Today", X: 0}, {ID: "zero", Label: "Zero day", X: 1}, {ID: "gap", Label: "Missing day", X: 2}}, Series: []chartui.AreaChartSeries{{ID: "a", Label: "A", Values: []float64{10, 0, math.NaN()}}, {ID: "b", Label: "B", Values: []float64{30, 0, 5}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{Label: "Composition", ReduceMotion: true}, Mode: chartui.AreaNormalized})
	}, 640, 450)
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "day" || !hasReadoutPair(tt, "A", "10 · 25.0%") || !hasReadoutPair(tt, "B", "30 · 75.0%") || !hasReadoutPair(tt, "合计", "40") {
		t.Fatal("raw values and shares disagree", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if !hasReadoutPair(tt, "A", "0 · —") || !hasReadoutPair(tt, "合计", "0") {
		t.Fatal("all-zero day became 100 percent", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok || !strings.Contains(plot.Value, "占比未知") || !hasReadoutPair(tt, "合计", "缺测") {
		t.Fatal("incomplete total presented as known", plot, tt.Texts())
	}
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("gap")
	tt.Frame()
	if !hasReadoutPair(tt, "B", "5 · 100.0%") || !hasReadoutPair(tt, "合计", "5") {
		t.Fatal("legend did not recompute visible composition", tt.Texts())
	}
	s.SetSeriesVisible("b", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatal("all-hidden state not explained")
	}
}
func TestAreaChartInvalidCompositionCanRecover(t *testing.T) {
	var s chartui.AreaChartState
	if err := s.Replace(chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "day", X: 0}}, Series: []chartui.AreaChartSeries{{ID: "bad", Label: "Negative", Values: []float64{-2}}, {ID: "good", Label: "Positive", Values: []float64{4}}}}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { chartui.AreaChart(c, &s, chartui.AreaChartOptions{Mode: chartui.AreaNormalized}) }, 640, 450)
	if !tt.HasText("百分比组成须为非负值") {
		t.Fatal("negative composition not rejected")
	}
	if err := tt.Click("Negative"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("day")
	tt.Frame()
	if !hasReadoutPair(tt, "Positive", "4 · 100.0%") || tt.HasText("百分比组成须为非负值") {
		t.Fatal("legend could not recover from invalid visible component", tt.Texts())
	}
}
func TestAreaChartMotionSettlesAndPreservesActivation(t *testing.T) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Points: []chartui.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}}, Series: []chartui.AreaChartSeries{{ID: "s", Label: "A", Values: []float64{10, 20}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	reduced := false
	builds := 0
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{Curve: chart.CurveMonotone, ReduceMotion: reduced, OnActivate: func(id string) { activated = id }}, Gradient: true})
	}, 640, 450)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != before {
		t.Fatal("settled area keeps rebuilding")
	}
	data.Series[0].Values[0] = 30
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced motion did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if activated != "b" {
		t.Fatal("activation did not retain original point ID", activated)
	}
}

func BenchmarkAreaChart36(b *testing.B) {
	var s chartui.AreaChartState
	data := chartui.AreaChartSnapshot{Series: []chartui.AreaChartSeries{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}}
	for i := range 36 {
		data.Points = append(data.Points, chartui.AreaChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprint(i), X: float64(i)})
		for k := range data.Series {
			data.Series[k].Values = append(data.Series[k].Values, 30+10*math.Sin(float64(i)*.3+float64(k)))
		}
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chartui.AreaChart(c, &s, chartui.AreaChartOptions{LineChartOptions: chartui.LineChartOptions{ReduceMotion: true, Curve: chart.CurveMonotone}, Mode: chartui.AreaStacked})
	}, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
