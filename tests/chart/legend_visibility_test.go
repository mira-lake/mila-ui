package chart_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestAreaChartHiddenLegendDoesNotDimVisibleSeries(t *testing.T) {
	var state chart.AreaChartState
	if err := state.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{{ID: "a"}, {ID: "b", X: 1}},
		Series: []chart.AreaChartSeries{
			{ID: "base", Label: "Base", Values: []float64{40, 40}},
			{ID: "middle", Label: "Middle", Values: []float64{10, 10}},
			{ID: "top", Label: "Top", Values: []float64{40, 40}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&state, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{
				Label: prop.Str("Volume"), Range: staticRange(&chart.LineChartRange{Max: 100}),
			},
			Mode: chart.AreaStacked,
		})
	}, 600, 380)

	fills := func() [2]color.RGBA {
		t.Helper()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Volume")
		if !ok {
			t.Fatal("missing plot")
		}
		b := plot.Bounds
		img := tt.Image()
		x := int(b.X + b.W/2)
		return [2]color.RGBA{img.RGBAAt(x, int(b.Y+b.H*.75)), img.RGBAAt(x, int(b.Y+b.H*.35))}
	}
	all := fills()
	if err := tt.Hover("Middle"); err != nil {
		t.Fatal(err)
	}
	emphasized := fills()
	if emphasized[0] == all[0] || emphasized[1] == all[1] {
		t.Fatalf("visible Middle should dim Base and Top: got %v, rest %v", emphasized, all)
	}
	if err := tt.Click("Middle"); err != nil {
		t.Fatal(err)
	}
	hover := fills()
	tt.MoveTo(ui.Point{X: 1, Y: 370})
	rest := fills()
	if hover != rest || rest[0] == rest[1] {
		t.Errorf("hidden legend hover changed fills: hover %v, rest %v", hover, rest)
	}
	tt.Key(0, ui.KeyTab)
	if got := fills(); got[0] == rest[0] || got[1] != rest[1] {
		t.Errorf("focus on Top should dim only Base: got %v, rest %v", got, rest)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	middle, _ := tt.AccessByRole(ui.RoleToggleButton, "Middle")
	if got := fills(); got != rest || !middle.Focused || middle.Checked {
		t.Fatalf("hidden legend focus: fills %v, want %v, toggle %+v", got, rest, middle)
	}
	tt.Key(0, ui.KeySpace)
	if !state.SeriesVisible("middle") || state.Geometry(chart.AreaStacked).Total[0] != 90 {
		t.Fatal("keyboard did not restore the series and its values")
	}
	middle, _ = tt.AccessByRole(ui.RoleToggleButton, "Middle")
	if got := fills(); got != emphasized || !middle.Focused || !middle.Checked {
		t.Fatalf("restored legend focus: fills %v, want %v, toggle %+v", got, emphasized, middle)
	}
	state.SetSeriesVisible("middle", false)
	tt.Frame()
	if got := fills(); got != rest {
		t.Fatalf("host visibility change left stale emphasis: got %v, want %v", got, rest)
	}
}

func TestPieChartLegendTooltipFollowsViewport(t *testing.T) {
	var state chart.PieChartState
	if err := state.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	escapes := 0
	var scroll ui.Element
	tt := newReducedPlotTester(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		ui.Text("Toolbar").Style(style.Height(80))
		scroll = ui.ScrollView().Style(style.Size(style.Fill, 240))
		scroll.Children(func() {
			chart.PieChart(&state, chart.PieChartOptions{Label: prop.Str("Usage"), Donut: true, HideReadout: true})
			ui.Text("Footer").Style(style.Height(100))
		})
	}, 560, 320)
	check := func(shown bool) {
		t.Helper()
		toggle, ok := tt.AccessByRole(ui.RoleToggleButton, "Alpha")
		tip, open := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || !toggle.Focused || toggle.Offscreen == shown || toggle.Description == "" ||
			open != shown || open && (tip.Name != toggle.Description || tip.Offscreen || tip.Bounds.Empty()) {
			t.Fatalf("want legend and tip visible=%t, got toggle %+v, tip %+v", shown, toggle, tip)
		}
	}
	before := tt.Image()
	tt.Key(0, ui.KeyTab)
	check(true)
	tip, _ := tt.AccessByRole(ui.RoleTooltip, "")
	p := tip.Bounds.Center()
	if tt.Image().RGBAAt(int(p.X), int(p.Y)) == before.RGBAAt(int(p.X), int(p.Y)) {
		t.Fatalf("first Tab frame did not paint the tooltip at %v", tip.Bounds)
	}
	tt.Key(0, ui.KeyEscape)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open || escapes != 0 {
		t.Fatal("first Escape should dismiss only the visible tooltip")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	check(true)
	toggle, _ := tt.AccessByRole(ui.RoleToggleButton, "Alpha")
	scroll.ScrollTo(0, toggle.Bounds.Y+toggle.Bounds.H/2-scroll.Bounds().Y)
	tt.Frame()
	tt.Frame()
	if partial, _ := tt.AccessByRole(ui.RoleToggleButton, "Alpha"); partial.Bounds.Y != scroll.Bounds().Y || partial.Bounds.H <= 0 || partial.Bounds.H >= toggle.Bounds.H {
		t.Fatalf("expected a partially visible legend, got %v in %v", partial.Bounds, scroll.Bounds())
	}
	check(true)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	check(false)
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("offscreen tooltip took Escape")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	check(true)
	tt.Key(0, ui.KeyEscape)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open || escapes != 1 {
		t.Fatal("visible tooltip did not dismiss on Escape")
	}
}

func TestHiddenSeriesLeaveNoReadout(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() { chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend")}) }, 600, 380)
	s.SetSeriesVisible("s", false)
	tt.Frame()
	before := tt.Image()
	texts := tt.Texts()
	s.Inspect("b")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || s.InspectedID() != "b" || plot.Value != "" || len(tt.Texts()) != len(texts) {
		t.Fatalf("hidden series opened a reading: %q, %v", plot.Value, tt.Texts())
	}
	if !testkit.ImagesEqual(testkit.CropRGBA(before, plot.Bounds), testkit.CropRGBA(tt.Image(), plot.Bounds)) {
		t.Error("inspecting an empty category painted a guide")
	}
}

func TestHiddenSeriesLeaveOnlyBarTargets(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() { chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Volume"), Mode: chart.BarStacked}) }, 600, 380)
	s.SetSeriesVisible("s", false)
	tt.Frame()
	before := tt.Image()
	s.Inspect("a")
	tt.Frame()
	if tt.HasText("合计") || !hasReadoutPair(tt, "Goal", "12") {
		t.Errorf("target should stand alone: %v", tt.Texts())
	}
	s.Inspect("b")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Volume")
	if !ok || s.InspectedID() != "b" || plot.Value != "" || tt.HasText("合计") {
		t.Fatalf("empty category reported a total: %q, %v", plot.Value, tt.Texts())
	}
	if !testkit.ImagesEqual(testkit.CropRGBA(before, plot.Bounds), testkit.CropRGBA(tt.Image(), plot.Bounds)) {
		t.Error("inspecting an empty category painted a guide")
	}
}
