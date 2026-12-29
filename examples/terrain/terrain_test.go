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
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		byMetric := map[string][]terrain.TerrainHour{
			"Sessions": {{ID: "sessions-mon-00", Day: 0, Hour: 0, Value: 120}},
			"Deploys":  {{ID: "deploys-mon-00", Day: 0, Hour: 0, Value: 3}},
		}
		model := &terrainexamples.Model{Unit: ui.NewSignal("Sessions")}
		selected := ui.NewSignal("Sessions")
		opened := ""
		drawMetricChoices := func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "Sessions", Label: "Sessions"},
				{ID: "Deploys", Label: "Deploys"},
			}, segmented.Options{
				Label: prop.Str("Metric"),
				Size:  button.Small,
				OnChange: func(unit string) {
					_ = model.PublishMetric(unit, days, byMetric[unit])
				},
			})
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				terrainexamples.ActivityTerrain01(model, byMetric["Sessions"], formatQuantity, drawMetricChoices, func(id string) { opened = id })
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
		tt.Frame()
		if model.Unit.Peek() != "Deploys" || model.Chart.Summary().Total != 3 {
			t.Fatalf("unit=%q total=%v, want Deploys / 3", model.Unit.Peek(), model.Chart.Summary().Total)
		}
		if err := tt.Click("Mon 00:00 · 3 Deploys"); err != nil {
			t.Fatalf("click updated peak: %v", err)
		}
		if opened != "deploys-mon-00" {
			t.Fatalf("opened = %q, want deploys-mon-00", opened)
		}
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

	t.Run("ActivityTerrain-04_LoadingAndErrorBlockSelect", func(t *testing.T) {
		loading := ui.NewSignal(false)
		errText := ui.NewSignal("")
		opened := ""
		model := &terrainexamples.Model{
			Loading: loading.Get,
			Error:   errText.Get,
		}
		oneHour := []terrain.TerrainHour{{ID: "mon-00", Day: 0, Hour: 0, Value: 10}}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				terrainexamples.ActivityTerrain04(model, oneHour, formatQuantity, func(id string) { opened = id })
			})
		}, 960, 760)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		loading.Set(true)
		tt.Frame()
		_ = tt.Click("Mon 00:00 · 10 Sessions")
		if opened != "" {
			t.Fatalf("loading state allowed selecting %q", opened)
		}
		loading.Set(false)
		errText.Set("Refresh failed")
		tt.Frame()
		_ = tt.Click("Mon 00:00 · 10 Sessions")
		if opened != "" {
			t.Fatalf("error state allowed selecting %q", opened)
		}
	})
}
