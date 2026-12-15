package terrainexamples_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	terrainexamples "github.com/mira-lake/mila-ui/examples/terrain"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleHours(scale float64) []terrain.TerrainHour {
	hours := make([]terrain.TerrainHour, 0, 168)
	for day := range 7 {
		for hour := range 24 {
			val := float64(100+day*25+hour*15) * scale
			hours = append(hours, terrain.TerrainHour{
				ID:    fmt.Sprintf("2026-09-%02dT%02d", 14+day, hour),
				Day:   day,
				Hour:  hour,
				Value: val,
			})
		}
	}
	return hours
}

func formatQuantity(v float64) string {
	return fmt.Sprintf("%.0f", v)
}

func TestActivityTerrainExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	hours := sampleHours(1)
	tokenHours := sampleHours(1200)

	t.Run("ActivityTerrain-01", func(t *testing.T) {
		model := &terrainexamples.Model{Unit: ui.NewSignal("Sessions")}
		opened := ""
		drawMetricChoices := func() {
			segmented.Segmented(model.Unit, []segmented.SegmentOption{
				{ID: "Sessions", Label: "Sessions"},
				{ID: "Deploys", Label: "Deploys"},
			}, segmented.Options{Label: prop.Str("Metric"), Size: button.Small})
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				terrainexamples.ActivityTerrain01(model, hours, formatQuantity, drawMetricChoices, func(id string) { opened = id })
			})
		}, 960, 760)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !model.Initialized {
			t.Fatal("ActivityTerrain-01 did not initialize")
		}
		if _, ok := tt.AccessByRole(ui.RoleGroup, "Weekly activity terrain"); !ok {
			t.Fatal("missing Weekly activity terrain group")
		}
		if err := tt.Click("Deploys"); err != nil {
			t.Fatalf("click metric choice: %v", err)
		}
		if model.Unit.Peek() != "Deploys" {
			t.Fatalf("unit = %q, want Deploys", model.Unit.Peek())
		}
		_ = opened
	})

	cases := []struct {
		name    string
		hours   []terrain.TerrainHour
		wantTop bool
		mount   func(*terrainexamples.Model, []terrain.TerrainHour, func(float64) string, func(string))
	}{
		{"ActivityTerrain-02", tokenHours, false, terrainexamples.ActivityTerrain02},
		{"ActivityTerrain-03", hours, true, terrainexamples.ActivityTerrain03},
		{"ActivityTerrain-04", hours, false, terrainexamples.ActivityTerrain04},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var model terrainexamples.Model
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&model, tc.hours, formatQuantity, func(string) {})
				})
			}, 960, 760)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !model.Initialized {
				t.Fatalf("%s did not initialize", tc.name)
			}
			if model.Chart.TopView != tc.wantTop {
				t.Fatalf("%s TopView = %t, want %t", tc.name, model.Chart.TopView, tc.wantTop)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Weekly activity terrain"); !ok {
				t.Fatalf("%s: missing Weekly activity terrain group", tc.name)
			}
		})
	}
}
