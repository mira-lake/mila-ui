package modelselectorexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	modelselectorexamples "github.com/mira-lake/mila-ui/examples/modelselector"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestModelSelectorExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("ModelSelector-01", func(t *testing.T) {
		model := &modelselectorexamples.SessionModel{
			ProviderID:   ui.NewSignal("local"),
			ModelID:      ui.NewSignal("balanced"),
			EffortID:     ui.NewSignal("high"),
			SpeedID:      ui.NewSignal("standard"),
			PermissionID: ui.NewSignal("auto"),
		}
		defer model.ExecState.Dismiss()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				modelselectorexamples.ModelSelector01(
					model,
					func(id string) { model.ProviderID.Set(id) },
					func(id string) { model.ModelID.Set(id) },
					func(string) {},
					func(id string) { model.EffortID.Set(id) },
					func(id string) { model.SpeedID.Set(id) },
					func(id string) { model.PermissionID.Set(id) },
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Balanced · high · Auto"); err != nil {
			t.Fatalf("open execution picker: %v", err)
		}
		if !model.ExecState.Open {
			t.Fatal("execution picker did not open")
		}
		if err := tt.Click("Full Access"); err != nil {
			t.Fatalf("select Full Access: %v", err)
		}
		if model.PermissionID.Peek() != "full" {
			t.Fatalf("permission = %q, want full", model.PermissionID.Peek())
		}
	})

	t.Run("ModelSelector-02", func(t *testing.T) {
		effort := ui.NewSignal("high")
		changed := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				modelselectorexamples.ModelSelector02(effort, func(id string) { changed = id })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Low"); err != nil {
			t.Fatalf("click Low: %v", err)
		}
		if effort.Peek() != "low" || changed != "low" {
			t.Fatalf("effort=%q changed=%q, want low", effort.Peek(), changed)
		}
	})

	t.Run("ModelSelector-03", func(t *testing.T) {
		effort := ui.NewSignal("high")
		speed := ui.NewSignal(slider.ReasoningSpeedFast)
		changed := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				modelselectorexamples.ModelSelector03(effort, speed, func(id string) { changed = id })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("ultra"); err != nil {
			t.Fatalf("click ultra: %v", err)
		}
		if effort.Peek() != "ultra" || changed != "ultra" {
			t.Fatalf("effort=%q changed=%q, want ultra", effort.Peek(), changed)
		}
	})
}
