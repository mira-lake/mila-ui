package chartexamples_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	chartexamples "github.com/mira-lake/mila-ui/examples/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAreaChartExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name  string
		mount func(*chartexamples.AreaModel)
	}{
		{"AreaChart-01", chartexamples.AreaChart01},
		{"AreaChart-02", chartexamples.AreaChart02},
		{"AreaChart-03", chartexamples.AreaChart03},
		{"AreaChart-04", chartexamples.AreaChart04},
		{"AreaChart-05", chartexamples.AreaChart05},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model chartexamples.AreaModel
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(400 * time.Millisecond)

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Daily usage · Sample data")
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing area chart group: %+v", tc.name, group)
			}
		})
	}
}

func TestLineChartExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name  string
		mount func(*chartexamples.LineModel)
	}{
		{"LineChart-01", chartexamples.LineChart01},
		{"LineChart-02", chartexamples.LineChart02},
		{"LineChart-03", chartexamples.LineChart03},
		{"LineChart-04", chartexamples.LineChart04},
		{"LineChart-05", chartexamples.LineChart05},
		{"LineChart-06", chartexamples.LineChart06},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model chartexamples.LineModel
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(400 * time.Millisecond)

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Generation speed · Sample data")
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing line chart group: %+v", tc.name, group)
			}
		})
	}
}

func TestBarChartExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name      string
		groupName string
		mount     func(*chartexamples.BarModel)
	}{
		{"BarChart-01", "Usage by category · Sample data", chartexamples.BarChart01},
		{"BarChart-02", "Usage by category · Sample data", chartexamples.BarChart02},
		{"BarChart-03", "Usage by category · Sample data", chartexamples.BarChart03},
		{"BarChart-04", "Usage by category · Sample data", chartexamples.BarChart04},
		{"BarChart-05", "Usage by category · Sample data", chartexamples.BarChart05},
		{"BarChart-06", "Change from previous day · Sample data", chartexamples.BarChart06},
		{"BarChart-07", "Usage by category · Sample data", chartexamples.BarChart07},
		{"BarChart-09", "Daily token spend segmented stacked bars", chartexamples.BarChart09},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model chartexamples.BarModel
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model)
				})
			}, 960, 720)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(400 * time.Millisecond)

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, tc.groupName)
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing bar chart group %q: %+v", tc.name, tc.groupName, group)
			}
			if tc.name == "BarChart-09" {
				if err := tt.Click("Grok"); err != nil {
					t.Fatalf("BarChart-09: click Grok toggle: %v", err)
				}
				if model.Chart.SeriesVisible("grok") {
					t.Fatal("BarChart-09: clicking Grok toggle did not hide series")
				}
			}
		})
	}

	t.Run("BarChart-08", func(t *testing.T) {
		var model chartexamples.SegmentedBarModel
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				chartexamples.BarChart08(&model)
			})
		}, 960, 720)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Advance(400 * time.Millisecond)

		group, ok := tt.AccessByRole(ui.RoleGroup, "Daily token spend segmented stacked bars")
		if !ok || group.Bounds.W < 100 {
			t.Fatalf("BarChart-08: missing bar chart group: %+v", group)
		}
		// Clicking and programmatic SetSeriesVisible share one visibility state.
		if err := tt.Click("Grok"); err != nil {
			t.Fatalf("BarChart-08: click Grok toggle: %v", err)
		}
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleToggleButton, "Grok"); !ok || btn.Checked {
			t.Fatalf("BarChart-08: Grok toggle should be unchecked: ok=%v node=%+v", ok, btn)
		}
		if !model.SetSeriesVisible("grok", true) {
			t.Fatal("BarChart-08: programmatic SetSeriesVisible failed")
		}
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleToggleButton, "Grok"); !ok || !btn.Checked {
			t.Fatalf("BarChart-08: Grok toggle did not re-check after SetSeriesVisible(true): ok=%v node=%+v", ok, btn)
		}

		// Mutating caller Values slice right after Publish must not leak into next frame.
		vals := []float64{5000}
		if err := model.Publish(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
			Series:     []chart.BarChartSeries{{ID: "grok", Label: "Grok", Values: vals}},
		}); err != nil {
			t.Fatalf("BarChart-08: Publish: %v", err)
		}
		vals[0] = 999000
		tt.Frame()
		if !tt.HasText("5K") || tt.HasText("999K") || tt.HasText("Antigravity") {
			t.Fatalf("BarChart-08: legend failed snapshot isolation or sync: texts=%v", tt.Texts())
		}

		// Hide -> remove -> re-add must keep toggle Checked matched with chart visibility.
		if err := model.Publish(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
			Series: []chart.BarChartSeries{
				{ID: "antigravity", Label: "Antigravity", Values: []float64{1000}},
				{ID: "grok", Label: "Grok", Values: []float64{2000}},
			},
		}); err != nil {
			t.Fatalf("BarChart-08: Publish pair: %v", err)
		}
		tt.Frame()
		if !model.SetSeriesVisible("grok", false) {
			t.Fatal("BarChart-08: hide grok failed")
		}
		tt.Frame()
		if err := model.Publish(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
			Series:     []chart.BarChartSeries{{ID: "antigravity", Label: "Antigravity", Values: []float64{1000}}},
		}); err != nil {
			t.Fatalf("BarChart-08: Publish without grok: %v", err)
		}
		tt.Frame()
		if err := model.Publish(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
			Series: []chart.BarChartSeries{
				{ID: "antigravity", Label: "Antigravity", Values: []float64{1000}},
				{ID: "grok", Label: "Grok", Values: []float64{2000}},
			},
		}); err != nil {
			t.Fatalf("BarChart-08: Publish re-add grok: %v", err)
		}
		tt.Frame()
		grokBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Grok")
		if _, markOK := tt.AccessNamed("Mon, Grok: 2K"); !ok || !grokBtn.Checked || !markOK {
			t.Fatalf("BarChart-08: re-added grok toggle/bar desynced: ok=%v checked=%v mark=%v", ok, grokBtn.Checked, markOK)
		}
		// Clicking the re-added toggle once must hide Grok immediately.
		if err := tt.Click("Grok"); err != nil {
			t.Fatalf("BarChart-08: click re-added Grok: %v", err)
		}
		tt.Frame()
		grokBtn, _ = tt.AccessByRole(ui.RoleToggleButton, "Grok")
		if _, markOK := tt.AccessNamed("Mon, Grok: 2K"); grokBtn.Checked || markOK {
			t.Fatalf("BarChart-08: clicking re-added Grok did not hide series: checked=%v mark=%v", grokBtn.Checked, markOK)
		}
		model.SetSeriesVisible("grok", true)
		tt.Frame()

		// Reordering series while Antigravity is focused must keep Space toggling Antigravity.
		antBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Antigravity")
		if !ok {
			t.Fatal("BarChart-08: missing Antigravity toggle")
		}
		tt.ClickAt(antBtn.Bounds.Center())
		tt.ClickAt(antBtn.Bounds.Center())
		tt.Frame()
		if err := model.Publish(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
			Series: []chart.BarChartSeries{
				{ID: "grok", Label: "Grok", Values: []float64{2000}},
				{ID: "antigravity", Label: "Antigravity", Values: []float64{1000}},
			},
		}); err != nil {
			t.Fatalf("BarChart-08: Publish reorder: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		antAfter, _ := tt.AccessByRole(ui.RoleToggleButton, "Antigravity")
		grokAfter, _ := tt.AccessByRole(ui.RoleToggleButton, "Grok")
		if antAfter.Checked || !grokAfter.Checked {
			t.Fatalf("BarChart-08: reorder shifted Space to wrong series: antChecked=%v grokChecked=%v", antAfter.Checked, grokAfter.Checked)
		}
	})
}

func TestPieChartExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name  string
		mount func(*chartexamples.PieModel)
	}{
		{"PieChart-01", chartexamples.PieChart01},
		{"PieChart-02", chartexamples.PieChart02},
		{"PieChart-03", chartexamples.PieChart03},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model := &chartexamples.PieModel{}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model)
				})
			}, 960, 720)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(400 * time.Millisecond)

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Usage by model · Sample data")
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing pie chart group: %+v", tc.name, group)
			}
		})
	}

	t.Run("PieChart-04", func(t *testing.T) {
		model := &chartexamples.LinkedPieModel{Selected: ui.NewSignal("")}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				chartexamples.PieChart04(model)
			})
		}, 960, 720)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Advance(400 * time.Millisecond)

		group, ok := tt.AccessByRole(ui.RoleGroup, "Usage by model · Sample data")
		if !ok || group.Bounds.W < 100 {
			t.Fatalf("PieChart-04: missing pie chart group: %+v", group)
		}
		if !tt.HasText("42 kToken") {
			t.Fatalf("PieChart-04: missing detail row value: %v", tt.Texts())
		}
		r := group.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyEnter)
		if model.Selected.Peek() != "model-0" {
			t.Fatalf("PieChart-04: selected = %q, want model-0", model.Selected.Peek())
		}
		if err := tt.Click("All categories"); err != nil {
			t.Fatal(err)
		}
		if model.Selected.Peek() != "" || !tt.HasText("28 kToken") {
			t.Fatal("details still filtered")
		}

		// Mutating caller Items slice right after Publish must not leak into next frame.
		items := []chart.PieChartItem{
			{ID: "model-0", Label: "Sol", Value: 84},
			{ID: "model-1", Label: "Astra", Value: 28},
		}
		if err := model.Publish(chart.PieChartSnapshot{Items: items}); err != nil {
			t.Fatalf("PieChart-04: Publish: %v", err)
		}
		items[0].Value = 999
		tt.Frame()
		if !tt.HasText("84 kToken") || tt.HasText("999 kToken") || tt.HasText("42 kToken") {
			t.Fatalf("PieChart-04: detail rows failed sync or buffer isolation: texts=%v", tt.Texts())
		}

		// Reordering and removing the first item keep Astra on slot 1, and explicit Color wins.
		palette := theme.TokensPtrFor(ui.LightTheme()).Chart.Series
		checkDotAndLegendColor := func(label, valueLabel string, want style.Color) {
			t.Helper()
			valRect, ok := tt.Find(valueLabel)
			if !ok {
				t.Fatalf("missing detail value %q in %v", valueLabel, tt.Texts())
			}
			legend, ok := tt.AccessByRole(ui.RoleToggleButton, label)
			if !ok {
				t.Fatalf("missing legend toggle %q", label)
			}
			wantRGBA := color.RGBA{want.R, want.G, want.B, want.A}
			img := tt.Image()
			dotMatches := 0
			for x := 0; x < int(valRect.X); x++ {
				if img.RGBAAt(x, int(valRect.Y+valRect.H/2)) == wantRGBA {
					dotMatches++
				}
			}
			legMatches := 0
			for x := int(legend.Bounds.X); x < int(legend.Bounds.X+min(legend.Bounds.W, 24)); x++ {
				if img.RGBAAt(x, int(legend.Bounds.Y+legend.Bounds.H/2)) == wantRGBA {
					legMatches++
				}
			}
			if dotMatches < 4 || legMatches < 4 {
				t.Fatalf("%s (%s): color mismatch want %v: detailMatches=%d legendMatches=%d", label, valueLabel, wantRGBA, dotMatches, legMatches)
			}
		}
		if err := model.Publish(chart.PieChartSnapshot{
			Items: []chart.PieChartItem{
				{ID: "model-1", Label: "Astra", Value: 28},
				{ID: "model-0", Label: "Sol", Value: 84},
			},
		}); err != nil {
			t.Fatalf("PieChart-04: Publish swap: %v", err)
		}
		tt.Frame()
		checkDotAndLegendColor("Astra", "28 kToken", palette[1])

		if err := model.Publish(chart.PieChartSnapshot{
			Items: []chart.PieChartItem{
				{ID: "model-1", Label: "Astra", Value: 33},
			},
		}); err != nil {
			t.Fatalf("PieChart-04: Publish only Astra: %v", err)
		}
		tt.Frame()
		checkDotAndLegendColor("Astra", "33 kToken", palette[1])

		explicit := style.Hex("#7c3aed")
		if err := model.Publish(chart.PieChartSnapshot{
			Items: []chart.PieChartItem{
				{ID: "model-1", Label: "Astra", Value: 44, Color: explicit},
			},
		}); err != nil {
			t.Fatalf("PieChart-04: Publish explicit color: %v", err)
		}
		tt.Frame()
		checkDotAndLegendColor("Astra", "44 kToken", explicit)
	})
}
