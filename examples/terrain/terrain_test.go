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
		if err := model.PublishMetric("Sessions", days, byMetric["Sessions"]); err != nil {
			t.Fatal(err)
		}
		selected := ui.NewSignal("Sessions")
		mounted := ui.NewSignal(true)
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
				ui.Show(mounted.Get, func() {
					terrainexamples.ActivityTerrain01(model, formatQuantity, drawMetricChoices, func(id string) { opened = id })
				})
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
		// Unmounting and remounting with the retained model preserves the switched metric and unit.
		mounted.Set(false)
		tt.Frame()
		opened = ""
		mounted.Set(true)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("Mon 00:00 · 3 Deploys"); err != nil {
			t.Fatalf("remount lost switched metric peak: %v", err)
		}
		if opened != "deploys-mon-00" {
			t.Fatalf("after remount opened = %q, want deploys-mon-00", opened)
		}
		// Invalid snapshots must preserve the prior unit and values.
		if err := model.PublishMetric("Broken", days, []terrain.TerrainHour{{ID: "bad", Day: 9, Hour: 0, Value: 1}}); err == nil {
			t.Fatal("expected invalid snapshot error")
		}
		if model.Unit.Peek() != "Deploys" || model.Chart.Summary().Total != 3 {
			t.Fatalf("invalid snapshot corrupted state: unit=%q total=%v", model.Unit.Peek(), model.Chart.Summary().Total)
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
		twoHours := []terrain.TerrainHour{
			{ID: "mon-00", Day: 0, Hour: 0, Value: 10},
			{ID: "mon-01", Day: 0, Hour: 1, Value: 8},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				terrainexamples.ActivityTerrain04(model, twoHours, formatQuantity, func(id string) { opened = id })
			})
		}, 960, 760)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		// Verify peaks open normally, become disabled during loading/error, and recover.
		if err := tt.Click("Mon 00:00 · 10 Sessions"); err != nil {
			t.Fatalf("baseline peak click failed: %v", err)
		}
		if opened != "mon-00" {
			t.Fatalf("baseline opened = %q, want mon-00", opened)
		}
		opened = ""
		loading.Set(true)
		tt.Frame()
		if !tt.HasText("Loading hourly activity…") {
			t.Fatalf("loading state missing loading text: %v", tt.Texts())
		}
		if group, ok := tt.AccessByRole(ui.RoleGroup, "Weekly activity terrain"); !ok || !group.Busy {
			t.Fatalf("loading state did not mark terrain busy: ok=%v node=%+v", ok, group)
		}
		if peak, ok := tt.AccessByRole(ui.RoleToggleButton, "Mon 01:00 · 8 Sessions"); !ok || !peak.Disabled {
			t.Fatalf("loading state did not disable peak button: ok=%v node=%+v", ok, peak)
		} else {
			tt.ClickAt(peak.Bounds.Center())
			tt.Frame()
		}
		if opened != "" {
			t.Fatalf("loading state allowed selecting %q", opened)
		}
		loading.Set(false)
		errText.Set("Refresh failed")
		tt.Frame()
		if !tt.HasText("Refresh failed") {
			t.Fatalf("error state missing Refresh failed text: %v", tt.Texts())
		}
		if peak, ok := tt.AccessByRole(ui.RoleToggleButton, "Mon 01:00 · 8 Sessions"); !ok || !peak.Disabled {
			t.Fatalf("error state did not disable peak button: ok=%v node=%+v", ok, peak)
		} else {
			tt.ClickAt(peak.Bounds.Center())
			tt.Frame()
		}
		if opened != "" {
			t.Fatalf("error state allowed selecting %q", opened)
		}
		errText.Set("")
		tt.Frame()
		if err := tt.Click("Mon 01:00 · 8 Sessions"); err != nil {
			t.Fatalf("peak click after recovery failed: %v", err)
		}
		if opened != "mon-01" {
			t.Fatalf("after recovery opened = %q, want mon-01", opened)
		}
	})
}
