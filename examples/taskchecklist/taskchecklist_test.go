package taskchecklistexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	taskchecklistexamples "github.com/mira-lake/mila-ui/examples/taskchecklist"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTaskChecklistExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Checklist-01", func(t *testing.T) {
		inspected := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				taskchecklistexamples.TaskChecklist01("review", func(id string) { inspected = id })
			})
		}, 680, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("View: Check labels and icons"); err != nil {
			t.Fatalf("click View action: %v", err)
		}
		if inspected != "copy" {
			t.Fatalf("inspected = %q, want copy", inspected)
		}
	})

	t.Run("Checklist-02", func(t *testing.T) {
		var model taskchecklistexamples.PlanModel
		inspected := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				taskchecklistexamples.TaskChecklist02(&model, "live-plan", func(id string) { inspected = id })
			})
		}, 680, 520)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !model.Plan.Update("build", status.Done, "Build completed.") {
			t.Fatal("Plan.Update failed")
		}
		tt.Frame()
		if !tt.HasText("Build completed.") {
			t.Fatal("updated detail did not render")
		}
		if err := tt.Click("View: Build changes"); err != nil {
			t.Fatalf("click View: Build changes: %v", err)
		}
		if inspected != "build" {
			t.Fatalf("inspected = %q, want build", inspected)
		}
		if err := model.Plan.Replace([]stepper.StepItem{{ID: "build", Title: "Build changes", Disabled: true}}, ""); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.AccessNamed("View: Build changes"); ok {
			t.Fatal("disabled step still has an action")
		}
	})
}
