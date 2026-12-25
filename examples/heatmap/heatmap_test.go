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
			var model heatmapexamples.Model
			opened := ""
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model, tc.days, formatQuantity, func(date string) { opened = date })
				})
			}, 960, 640)
			defer tt.Close()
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
		})
	}
}
