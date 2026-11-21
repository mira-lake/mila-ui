package chart_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"math"
	"strings"
	"testing"
	"time"
)

func barData() chart.BarChartSnapshot {
	return chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}, Series: []chart.BarChartSeries{{ID: "s", Label: "Usage", Values: []float64{10, 0, math.NaN()}}}, Targets: []chart.BarChartTarget{{CategoryID: "a", Label: "Goal", Value: 12}}}
}
func TestBarChartDetachedAtomicSnapshotsAndRankIdentity(t *testing.T) {
	var s chart.BarChartState
	data := barData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	data.Categories[0].ID = "changed"
	data.Series[0].Values[0] = 999
	data.Targets[0].Value = 999
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &s, chart.BarChartOptions{Label: "Usage plot", ReduceMotion: true})
	}, 640, 450)
	if s.SelectedID() != "a" || !hasReadoutPair(tt, "Usage", "10") || !hasReadoutPair(tt, "Goal", "12") {
		t.Fatal("snapshot aliases host data", tt.Texts())
	}
	bad := barData()
	bad.Targets = append(bad.Targets, chart.BarChartTarget{CategoryID: "absent", Value: 20})
	if s.Replace(bad) == nil || s.SelectedID() != "a" {
		t.Fatal("bad target partly adopted")
	}
	bad = barData()
	bad.Targets = append(bad.Targets, bad.Targets[0])
	if s.Replace(bad) == nil {
		t.Fatal("duplicate target adopted")
	}
	data = barData()
	data.Categories[0], data.Categories[2] = data.Categories[2], data.Categories[0]
	data.Series[0].Values[0], data.Series[0].Values[2] = data.Series[0].Values[2], data.Series[0].Values[0]
	if err := s.Replace(data); err != nil || s.SelectedID() != "a" {
		t.Fatal("rank replaced original category", err)
	}
	tt.Frame()
	if !hasReadoutPair(tt, "Goal", "12") {
		t.Fatal("reordering moved target to another category")
	}
}
func TestBarChartNativeHorizontalKeysAndStatusFocus(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	loading := false
	failure := ""
	disabled := false
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &s, chart.BarChartOptions{Label: "Ranking", Horizontal: true, ReduceMotion: true, Loading: loading, Error: failure, Disabled: disabled, OnActivate: func(id string) { activated = id }})
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Ranking")
	if !ok {
		t.Fatal("native plot missing")
	}
	r := plot.Bounds
	tt.ClickAt(r.X+r.W*.6, r.Y+8)
	tt.Key(0, ui.KeyEnd)
	if s.SelectedID() != "c" || !hasReadoutPair(tt, "Usage", "缺测") {
		t.Fatal("End did not read missing last category", s.SelectedID(), tt.Texts())
	}
	loading = true
	failure = "Refresh failed"
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if s.SelectedID() != "b" || !hasReadoutPair(tt, "Usage", "0") {
		t.Fatal("refresh lost focus or resting pointer stole keyboard selection", s.SelectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if activated != "b" {
		t.Fatal("activation used rank instead of original ID", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.SelectedID() != "" {
		t.Fatal("Escape did not clear")
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "" {
		t.Fatal("disabled chart accepted input")
	}
}
func TestBarChartNormalizedMissingAndLegend(t *testing.T) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, Series: []chart.BarChartSeries{{ID: "first", Label: "Input", Values: []float64{10, math.NaN()}}, {ID: "second", Label: "Output", Values: []float64{30, 5}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chart.BarChart(c, &s, chart.BarChartOptions{Label: "Shares", Mode: chart.BarNormalized, ReduceMotion: true})
	}, 640, 450)
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	if !hasReadoutPair(tt, "Input", "10 · 25.0%") || !hasReadoutPair(tt, "Output", "30 · 75.0%") {
		t.Fatal("shares disagree with values", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Shares")
	if !strings.Contains(plot.Value, "占比未知") || !hasReadoutPair(tt, "合计", "缺测") {
		t.Fatal("missing share became zero", tt.Texts())
	}
	if err := tt.Click("Input"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt.Frame()
	if !hasReadoutPair(tt, "Output", "5 · 100.0%") {
		t.Fatal("hidden source remained in denominator", tt.Texts())
	}
}
func TestBarChartTransitionsSettleAndActivationCanReplaceData(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	builds := 0
	reduced := false
	activated := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		chart.BarChart(c, &s, chart.BarChartOptions{ReduceMotion: reduced, OnActivate: func(id string) {
			activated = id
			if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
				t.Fatal(err)
			}
		}})
	}, 640, 450)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("idle chart keeps rebuilding")
	}
	data := barData()
	data.Series[0].Values[0] = 20
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced transition did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if activated != "a" {
		t.Fatal("activation lost original ID", activated)
	}
}

func BenchmarkBarChartGrouped(b *testing.B) {
	benchmarkBarChart(b, chart.BarGrouped)
}

func BenchmarkBarChartStacked(b *testing.B) {
	benchmarkBarChart(b, chart.BarStacked)
}

func benchmarkBarChart(b *testing.B, mode chart.BarChartMode) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{Series: []chart.BarChartSeries{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}}
	for i := range 12 {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: fmt.Sprint(i), Label: fmt.Sprint(i)})
		for k := range data.Series {
			v := float64(i + k + 1)
			if mode == chart.BarStacked && k == 1 {
				v = -v
			}
			data.Series[k].Values = append(data.Series[k].Values, v)
		}
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { chart.BarChart(c, &s, chart.BarChartOptions{Mode: mode, ReduceMotion: true}) }, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
