package chart_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"testing"
	"time"
)

func hasReadoutPair(tt *ui.Tester, label, value string) bool {
	texts := tt.Texts()
	for i := 0; i+1 < len(texts); i++ {
		if texts[i] == label && texts[i+1] == value {
			return true
		}
	}
	return false
}

func lineData() chart.LineChartSnapshot {
	return chart.LineChartSnapshot{Points: []chart.LineChartPoint{{ID: "a", Label: "10:00", X: 0}, {ID: "b", Label: "10:05", X: 5}, {ID: "c", Label: "10:15", X: 15}}, Series: []chart.LineChartSeries{{ID: "s", Label: "Output", Values: []float64{0, 42, math.NaN()}}}}
}
func TestLineChartSnapshotsAreDetachedAndAtomic(t *testing.T) {
	var s chart.LineChartState
	data := lineData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	s.SetSeriesVisible("s", false)
	data.Points[1].ID = "mutated"
	data.Series[0].Values[1] = 999
	if s.SelectedID() != "b" {
		t.Fatal("snapshot aliases host points")
	}
	invalid := []chart.LineChartSnapshot{lineData(), lineData(), lineData(), lineData(), lineData()}
	invalid[0].Points[1].X = 0
	invalid[1].Series[0].Values = invalid[1].Series[0].Values[:2]
	invalid[2].Series[0].Values[0] = math.Inf(1)
	invalid[3].Points[0].ID = "b"
	invalid[4].Points[1].X = math.NaN()
	for _, bad := range invalid {
		if s.Replace(bad) == nil || s.SelectedID() != "b" || s.SeriesVisible("s") {
			t.Fatal("invalid update changed accepted state")
		}
	}
	s.SetSeriesVisible("s", true)
	tt := ui.NewTester(func(c *ui.Context) {
		chart.LineChart(c, &s, chart.LineChartOptions{HideLegend: true, ReduceMotion: true})
	}, 600, 400)
	if !hasReadoutPair(tt, "Output", "42") || tt.HasText("999") {
		t.Fatal("snapshot aliases host values", tt.Texts())
	}
	next := lineData()
	next.Points = next.Points[1:]
	next.Series[0].Values = next.Series[0].Values[1:]
	if err := s.Replace(next); err != nil || s.SelectedID() != "b" {
		t.Fatal("selection followed index instead of ID", err)
	}
	if err := s.Replace(chart.LineChartSnapshot{}); err != nil || s.SelectedID() != "" || s.SeriesVisible("s") {
		t.Fatal("empty snapshot retained removed state")
	}
}
func TestLineChartNativeInspectionActivationAndVisibility(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	var activated, inspected []string
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		chart.LineChart(c, &s, chart.LineChartOptions{Label: "Trend", Disabled: disabled, ReduceMotion: true, OnInspect: func(id string) { inspected = append(inspected, id) }, OnActivate: func(id string) { activated = append(activated, id) }})
	}, 640, 450)
	tt.Key(0, ui.KeyTab) // native legend
	tt.Key(0, ui.KeySpace)
	if s.SeriesVisible("s") {
		t.Fatal("native legend did not hide series")
	}
	tt.Key(0, ui.KeySpace)
	if !s.SeriesVisible("s") {
		t.Fatal("native legend did not restore series")
	}
	tt.Key(0, ui.KeyTab) // native chart.Select focus stop
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "a" || !hasReadoutPair(tt, "Output", "0") || len(activated) != 0 {
		t.Fatal("inspection applied an action or zero disappeared", s.SelectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	if s.SelectedID() != "c" || !tt.HasText("缺测") {
		t.Fatal("missing sample became zero", s.SelectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "c" {
		t.Fatal("activation lost original point", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.SelectedID() != "" || len(inspected) == 0 || inspected[len(inspected)-1] != "" {
		t.Fatal("Escape did not clear inspection", inspected)
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if s.SelectedID() != "" || len(activated) != 1 {
		t.Fatal("disabled plot accepted input")
	}
}
func TestLineChartFiniteMotionAndStates(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	builds := 0
	reduced := false
	loading := false
	failure := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		chart.LineChart(c, &s, chart.LineChartOptions{ReduceMotion: reduced, Loading: loading, Error: failure})
	}, 600, 400)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("settled plot kept rebuilding")
	}
	next := lineData()
	next.Series[0].Values[1] = 60
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("reduced motion kept frames alive")
	}
	reduced = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("system reduced motion requested another frame")
	}
	tt.SetPreferences(ui.Preferences{})
	next.Series[0].Values[1] = 70
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("hidden update kept frames alive after the window returned")
	}
	loading = true
	failure = "Host refresh failed"
	s.Inspect("b")
	tt.Frame()
	if !tt.HasText(failure) || !hasReadoutPair(tt, "Output", "70") {
		t.Fatal("refresh states cleared accepted observations")
	}
}

func BenchmarkLineChart36(b *testing.B) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{Series: []chart.LineChartSeries{{ID: "s", Label: "Output"}}}
	for i := range 36 {
		data.Points = append(data.Points, chart.LineChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprint(i), X: float64(i)})
		data.Series[0].Values = append(data.Series[0].Values, 40+10*math.Sin(float64(i)))
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { chart.LineChart(c, &s, chart.LineChartOptions{ReduceMotion: true}) }, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestLineChartRefreshKeepsPlotFocusAndOriginalSelection(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	loading := false
	failure := ""
	tt := ui.NewTester(func(c *ui.Context) {
		chart.LineChart(c, &s, chart.LineChartOptions{Label: "Refresh trend", HideLegend: true, Loading: loading, Error: failure, ReduceMotion: true})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if s.SelectedID() != "c" {
		t.Fatal("plot did not receive native focus")
	}
	loading = true
	failure = "Refresh failed"
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if s.SelectedID() != "b" {
		t.Fatal("status insertion replaced the native plot or lost focus")
	}
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Refresh trend")
	if !ok || !plot.Focused || !strings.Contains(plot.Value, "42") {
		t.Fatal("native reading metadata lost", plot)
	}
}

func TestLineChartOriginalActivationCanReplaceHostData(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	fired := ""
	tt := ui.NewTester(func(c *ui.Context) {
		chart.LineChart(c, &s, chart.LineChartOptions{HideLegend: true, ReduceMotion: true, OnActivate: func(id string) {
			fired = id
			if err := s.Replace(chart.LineChartSnapshot{Points: []chart.LineChartPoint{{ID: "replacement", X: 0}}, Series: []chart.LineChartSeries{{ID: "next", Values: []float64{8}}}}); err != nil {
				t.Fatal(err)
			}
		}})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if fired != "c" {
		t.Fatal("activation lost the original snapshot target", fired)
	}
}

func TestLineChartAxesKeepWindowEndpoints(t *testing.T) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{Series: []chart.LineChartSeries{{ID: "s", Label: "Output"}}}
	for i := range 36 {
		data.Points = append(data.Points, chart.LineChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprintf("sample-%d", i), X: float64(i)})
		data.Series[0].Values = append(data.Series[0].Values, float64(i))
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chart.LineChart(c, &s, chart.LineChartOptions{HideLegend: true, ReduceMotion: true})
	}, 390, 400)
	if !tt.HasText("sample-0") || !tt.HasText("sample-35") {
		t.Fatal("axis hid an actual window endpoint")
	}
}
