package chart_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"math"
	"testing"
	"time"
)

func pieData() chart.PieChartSnapshot {
	return chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Label: "Alpha", Value: 10}, {ID: "b", Label: "Beta", Value: 30}, {ID: "z", Label: "Zero", Value: 0}}}
}
func TestPieChartAtomicDetachedSnapshotAndIdentity(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	data.Items[0].Value = 999
	data.Items[0].ID = "changed"
	tt := ui.NewTester(func(c *ui.Context) { chart.PieChart(c, &s, chart.PieChartOptions{ReduceMotion: true}) }, 500, 480)
	if !tt.HasText("Alpha  10  · 25.0%") {
		t.Fatal("snapshot aliases host data", tt.Texts())
	}
	for _, items := range [][]chart.PieChartItem{
		{{ID: "bad", Value: -1}}, {{ID: "bad", Value: math.Inf(1)}},
		{{ID: "same", Value: 1}, {ID: "same", Value: 2}}, {{Value: 1}},
		{{ID: "big", Value: math.MaxFloat64 / 8}, {ID: "extra", Value: math.MaxFloat64 / 8}},
	} {
		if err := s.Replace(chart.PieChartSnapshot{Items: items}); err == nil || s.InspectedID() != "a" {
			t.Fatal("invalid update adopted", items)
		}
	}
	data = pieData()
	data.Items[0], data.Items[1] = data.Items[1], data.Items[0]
	if err := s.Replace(data); err != nil || s.InspectedID() != "a" {
		t.Fatal("reordering lost original identity", err)
	}
	s.SetItemVisible("b", false)
	tt.Frame()
	if !tt.HasText("100.0%") || s.ItemVisible("b") {
		t.Fatal("hidden item remains in denominator", tt.Texts())
	}
	if err := s.Replace(chart.PieChartSnapshot{}); err != nil || s.InspectedID() != "" {
		t.Fatal("empty snapshot retained removed identity", err)
	}
}

func TestPieChartMissingZeroAndVisibilityAreDistinct(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	data.Items[1].Value = math.NaN()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	tt := ui.NewTester(func(c *ui.Context) {
		chart.PieChart(c, &s, chart.PieChartOptions{Donut: true, ShowTotal: true, ReduceMotion: true})
	}, 500, 480)
	if !tt.HasText("比例未知") || tt.HasText("100.0%") {
		t.Fatal("unknown category became zero", tt.Texts())
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if s.ItemVisible("b") || !tt.HasText("100.0%") {
		t.Fatal("native legend did not restore known composition", tt.Texts())
	}
	s.Inspect("z")
	tt.Frame()
	if !tt.HasText("Zero  0  · 0.0%") {
		t.Fatal("known zero lost", tt.Texts())
	}
	data.Items[0].Value = 0
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("总量为 0") || tt.HasText("0.0%") || tt.HasText("100.0%") {
		t.Fatal("zero denominator acquired a share", tt.Texts())
	}
	s.SetItemVisible("a", false)
	s.SetItemVisible("z", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatal("all-hidden state missing", tt.Texts())
	}
}

func TestPieChartSubnormalValuesKeepDrawableShares(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Label: "A", Value: math.SmallestNonzeroFloat64}, {ID: "b", Label: "B", Value: math.SmallestNonzeroFloat64}}}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { chart.PieChart(c, &s, chart.PieChartOptions{Label: "Tiny", ReduceMotion: true}) }, 500, 480)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Tiny")
	r := plot.Bounds
	outer := min(r.W, r.H)/2 - 8
	tt.ClickAt(r.X+r.W/2-outer*.6, r.Y+r.H/2+outer*.3)
	if s.InspectedID() != "b" || !tt.HasText("50.0%") {
		t.Fatal("native pie reciprocal overflowed a subnormal total", s.InspectedID(), tt.Texts())
	}
}

func TestPieChartNativeReadingActivationAndHoleHit(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	loading, disabled := false, false
	failure, selected := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		chart.PieChart(c, &s, chart.PieChartOptions{Label: "Composition", Donut: true, ReduceMotion: true, Disabled: disabled, Loading: loading, Error: failure, SelectedID: selected, OnActivate: func(id string) { selected = id }})
	}, 500, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("native reading group absent")
	}
	r := plot.Bounds
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if s.InspectedID() != "" || selected != "" {
		t.Fatal("hole activated a category")
	}
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" || selected != "" {
		t.Fatal("reading applied a filter")
	}
	loading, failure = true, "Refresh failed"
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if s.InspectedID() != "b" || selected != "" {
		t.Fatal("status insertion lost focus or pointer stole reading", s.InspectedID())
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "b" {
		t.Fatal("activation lost original ID", selected)
	}
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Composition")
	r = plot.Bounds
	selected = ""
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if selected != "" || s.InspectedID() != "" {
		t.Fatal("click in hole reused keyboard category")
	}
	// Native SliceAt identifies the angular band; Sector.Contains excludes its gap.
	outer := min(r.W, r.H)/2 - 8
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2-outer*.85)
	if selected != "" || s.InspectedID() != "" {
		t.Fatal("slice padding is an invisible hit target")
	}
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "z" {
		t.Fatal("zero category cannot be read")
	}
	tt.Key(0, ui.KeyEscape)
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "" {
		t.Fatal("disabled plot accepted keyboard input")
	}
}

func TestPieChartMotionSettlesAndActivationMayReplaceSnapshot(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	builds, reduced, activated := 0, false, ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		chart.PieChart(c, &s, chart.PieChartOptions{Label: "Composition", HideLegend: true, ReduceMotion: reduced, OnActivate: func(id string) {
			activated = id
			if err := s.Replace(chart.PieChartSnapshot{}); err != nil {
				t.Fatal(err)
			}
		}})
	}, 500, 480)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("finite entrance keeps rebuilding")
	}
	for n := range 2 {
		data := pieData()
		data.Items[0].Value = 20 + float64(n)*10
		if err := s.Replace(data); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
	}
	reduced = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced transition did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if activated != "a" || s.InspectedID() != "" {
		t.Fatal("activation cannot safely replace its snapshot", activated)
	}
}

func BenchmarkPieChartEightCategories(b *testing.B) {
	var s chart.PieChartState
	data := chart.PieChartSnapshot{}
	for i, name := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
		data.Items = append(data.Items, chart.PieChartItem{ID: name, Label: name, Value: float64(i + 1)})
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		chart.PieChart(c, &s, chart.PieChartOptions{Donut: true, ShowTotal: true, ReduceMotion: true})
	}, 640, 480)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}
