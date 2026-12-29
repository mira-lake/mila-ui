package chartexamples_test

import (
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
		{"BarChart-08", "Daily token spend segmented stacked bars", chartexamples.BarChart08},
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
			if tc.name == "BarChart-08" || tc.name == "BarChart-09" {
				if err := tt.Click("Grok"); err != nil {
					t.Fatalf("%s: click Grok toggle: %v", tc.name, err)
				}
				if model.Chart.SeriesVisible("grok") {
					t.Fatalf("%s: clicking Grok toggle did not hide series", tc.name)
				}
				if !model.SetSeriesVisible("grok", true) {
					t.Fatalf("%s: programmatic SetSeriesVisible failed", tc.name)
				}
				tt.Frame()
				if err := tt.Click("Grok"); err != nil {
					t.Fatalf("%s: re-click Grok toggle: %v", tc.name, err)
				}
				if model.Chart.SeriesVisible("grok") {
					t.Fatalf("%s: external toggle desynced after SetSeriesVisible(true)", tc.name)
				}
				if err := model.Replace(chart.BarChartSnapshot{
					Categories: []chart.BarChartCategory{{ID: "day-07", Label: "Mon"}},
					Series:     []chart.BarChartSeries{{ID: "grok", Label: "Grok", Values: []float64{2000}}},
				}); err != nil {
					t.Fatalf("%s: Replace: %v", tc.name, err)
				}
				tt.Frame()
				if !tt.HasText("2K") || tt.HasText("Antigravity") {
					t.Fatalf("%s: external legend did not sync after Replace: texts=%v", tc.name, tt.Texts())
				}
			}
		})
	}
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
		{"PieChart-04", chartexamples.PieChart04},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			model := &chartexamples.PieModel{Selected: ui.NewSignal("")}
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
			if tc.name == "PieChart-04" {
				if !tt.HasText("42 kToken") {
					t.Fatalf("%s: missing detail row value: %v", tc.name, tt.Texts())
				}
				r := group.Bounds
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyEnter)
				if model.Selected.Peek() != "model-0" {
					t.Fatalf("%s: selected = %q, want model-0", tc.name, model.Selected.Peek())
				}
				if err := tt.Click("All categories"); err != nil {
					t.Fatal(err)
				}
				if model.Selected.Peek() != "" || !tt.HasText("28 kToken") {
					t.Fatal("details still filtered")
				}
				if err := model.Replace(chart.PieChartSnapshot{
					Items: []chart.PieChartItem{
						{ID: "model-0", Label: "Sol", Value: 84},
						{ID: "model-1", Label: "Astra", Value: 28},
					},
				}); err != nil {
					t.Fatalf("%s: Replace: %v", tc.name, err)
				}
				tt.Frame()
				if !tt.HasText("84 kToken") || tt.HasText("42 kToken") {
					t.Fatalf("%s: detail rows did not sync after Replace: texts=%v", tc.name, tt.Texts())
				}
			}
		})
	}
}
