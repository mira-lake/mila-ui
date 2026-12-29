package heatmapexamples_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	heatmapexamples "github.com/mira-lake/mila-ui/examples/heatmap"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func formatQuantity(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func TestActivityHeatmapExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cases := []struct {
		name        string
		first, last string
		mount       func(*heatmapexamples.Model, func(float64) string, func(string))
	}{
		{"ActivityHeatmap-01", "2025-01-01", "2025-12-31", heatmapexamples.ActivityHeatmap01},
		{"ActivityHeatmap-02", "2025-01-01", "2025-12-31", heatmapexamples.ActivityHeatmap02},
		{"ActivityHeatmap-03", "2025-01-01", "2025-12-31", heatmapexamples.ActivityHeatmap03},
		{"ActivityHeatmap-04", "2025-01-01", "2025-12-31", heatmapexamples.ActivityHeatmap04},
		{"ActivityHeatmap-05", "2025-09-01", "2025-11-30", heatmapexamples.ActivityHeatmap05},
		{"ActivityHeatmap-06", "2025-01-01", "2025-12-31", heatmapexamples.ActivityHeatmap06},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loading, failure := ui.NewSignal(false), ui.NewSignal("")
			model := heatmapexamples.Model{Loading: loading.Get, Error: failure.Get}
			opened := ""
			shown := ui.NewSignal(true)
			replace := func(value float64) {
				t.Helper()
				day := heatmap.HeatmapDay{Date: tc.first, Value: value, Label: tc.first + " · " + formatQuantity(value)}
				if err := model.Chart.Replace(tc.first, tc.last, []heatmap.HeatmapDay{day}); err != nil {
					t.Fatal(err)
				}
			}
			replace(317)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					ui.Show(shown.Get, func() {
						tc.mount(&model, formatQuantity, func(date string) { opened = date })
					})
				})
			}, 960, 640)
			defer tt.Close()
			if issues := tt.StaticEffects(); len(issues) > 0 {
				t.Errorf("static effect: %v", issues)
			}
			defer func() {
				if issues := tt.OwnedWrites(); len(issues) > 0 {
					t.Errorf("owned writes: %v", issues)
				}
			}()
			tt.SetLocale("en")
			tt.Frame()

			checkTotal := func(want string) {
				t.Helper()
				tt.Advance(time.Second)
				if !tt.HasExactText(want) {
					t.Errorf("missing total %s", want)
				}
			}
			checkTotal("317")
			replace(421)
			checkTotal("421")
			shown.Set(false)
			tt.Frame()
			replace(523)
			shown.Set(true)
			checkTotal("523")
			group, ok := tt.AccessByRole(ui.RoleGroup, "Daily activity heatmap")
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing heatmap group: %+v", tc.name, group)
			}
			if tc.name == "ActivityHeatmap-05" && !tt.HasText("activities · Sep 1 – Nov 30, 2025") {
				t.Fatalf("%s: missing explicit three-month date range unit; texts=%v", tc.name, tt.Texts())
			}
			if err := tt.Click(tc.first + " · 523"); err != nil {
				t.Fatalf("%s: click first day %q: %v", tc.name, tc.first+" · 523", err)
			}
			if opened != tc.first {
				t.Fatalf("%s: opened = %q, want %q", tc.name, opened, tc.first)
			}
			if tc.name == "ActivityHeatmap-06" {
				loading.Set(true)
				tt.Frame()
				if g, ok := tt.AccessByRole(ui.RoleGroup, "Daily activity heatmap"); !ok || !g.Busy {
					t.Fatal("missing loading state")
				}
				loading.Set(false)
				failure.Set("Refresh failed")
				tt.Frame()
				if !tt.HasText("Refresh failed") {
					t.Fatal("missing failure message")
				}
				failure.Set("")
			}
		})
	}
}
