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

func sampleDays(first, last string, scale float64) []heatmap.HeatmapDay {
	start, _ := time.Parse(time.DateOnly, first)
	end, _ := time.Parse(time.DateOnly, last)
	var out []heatmap.HeatmapDay
	for d, i := start, 0; !d.After(end); d, i = d.AddDate(0, 0, 1), i+1 {
		v := float64((i%14)+1) * scale
		key := d.Format(time.DateOnly)
		out = append(out, heatmap.HeatmapDay{
			Date:  key,
			Value: v,
			Label: fmt.Sprintf("%s · %.0f", key, v),
		})
	}
	return out
}

func formatQuantity(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1fk", v/1000)
	}
	return fmt.Sprintf("%.0f", v)
}

func TestActivityHeatmapExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	yearDays := sampleDays("2025-01-01", "2025-12-31", 1)
	tokenDays := sampleDays("2025-01-01", "2025-12-31", 12000)
	quarterDays := sampleDays("2025-09-01", "2025-11-30", 1)

	cases := []struct {
		name      string
		days      []heatmap.HeatmapDay
		clickDate string
		mount     func(*heatmapexamples.Model, []heatmap.HeatmapDay, func(float64) string, func(string))
	}{
		{"ActivityHeatmap-01", yearDays, "2025-01-01", heatmapexamples.ActivityHeatmap01},
		{"ActivityHeatmap-02", tokenDays, "2025-01-01", heatmapexamples.ActivityHeatmap02},
		{"ActivityHeatmap-03", yearDays, "2025-01-01", heatmapexamples.ActivityHeatmap03},
		{"ActivityHeatmap-04", yearDays, "2025-01-01", heatmapexamples.ActivityHeatmap04},
		{"ActivityHeatmap-05", quarterDays, "2025-09-01", heatmapexamples.ActivityHeatmap05},
		{"ActivityHeatmap-06", yearDays, "2025-01-01", heatmapexamples.ActivityHeatmap06},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loading, failure := ui.NewSignal(false), ui.NewSignal("")
			model := heatmapexamples.Model{Loading: loading.Get, Error: failure.Get}
			opened := ""
			updated := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					ui.DynamicOn(updated.Get, func(next bool) {
						days := tc.days
						if next {
							days = []heatmap.HeatmapDay{{Date: tc.clickDate, Value: 123}}
						}
						tc.mount(&model, days, formatQuantity, func(date string) { opened = date })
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

			if !model.Initialized {
				t.Fatalf("%s: model did not initialize", tc.name)
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Daily activity heatmap")
			if !ok || group.Bounds.W < 100 {
				t.Fatalf("%s: missing heatmap group: %+v", tc.name, group)
			}
			if tc.name == "ActivityHeatmap-05" && !tt.HasText("activities · Sep 1 – Nov 30, 2025") {
				t.Fatalf("%s: missing explicit three-month date range unit; texts=%v", tc.name, tt.Texts())
			}
			if err := tt.Click(tc.days[0].Label); err != nil {
				t.Fatalf("%s: click first day %q: %v", tc.name, tc.days[0].Label, err)
			}
			if opened != tc.clickDate {
				t.Fatalf("%s: opened = %q, want %q", tc.name, opened, tc.clickDate)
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
			model.Days.Set([]heatmap.HeatmapDay{{Date: tc.clickDate, Value: 42}})
			tt.Frame()
			if total := model.Chart.Summary().Total; total != 42 {
				t.Fatalf("live total = %v, want 42", total)
			}
			updated.Set(true)
			tt.Frame()
			if total := model.Chart.Summary().Total; total != 123 {
				t.Fatalf("updated total = %v, want 123", total)
			}
		})
	}
}
