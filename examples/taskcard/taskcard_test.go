package taskcardexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	taskcardexamples "github.com/mira-lake/mila-ui/examples/taskcard"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleAttempt() taskcard.Attempt {
	return taskcard.Attempt{
		TaskID:       "navigation",
		ID:           "navigation-1",
		Title:        "Audit sidebar spacing",
		Instruction:  "Verify indentation and row height across tree levels.",
		SourceID:     "planning",
		TargetID:     "navigation-worker",
		Source:       "Planning",
		Target:       "Navigation worker",
		Model:        "Sol",
		Effort:       "high",
		DispatchedAt: "14:32",
	}
}

func TestTaskCardExamplesSmokeAndIntents(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mount func(*taskcard.State, taskcard.Attempt, *ui.Signal[taskcard.Observation], func(taskcard.Intent))
	}{
		{"TaskCard-01", taskcardexamples.TaskCard01},
		{"TaskCard-02", taskcardexamples.TaskCard02},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			var reading taskcard.State
			attempt := sampleAttempt()
			snapshot := ui.NewSignal(taskcard.Observation{Phase: taskcard.Running})
			var gotIntent taskcard.Intent

			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(&reading, attempt, snapshot, func(intent taskcard.Intent) { gotIntent = intent })
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText("Audit sidebar spacing") {
				t.Fatalf("%s: missing task title in %v", tc.name, tt.Texts())
			}
			if err := tt.Click("Open conversation"); err != nil {
				t.Fatalf("%s: click Open conversation: %v", tc.name, err)
			}
			if gotIntent.Kind != taskcard.OpenSession || gotIntent.AttemptID != attempt.ID {
				t.Fatalf("%s: intent = %+v, want OpenSession for %s", tc.name, gotIntent, attempt.ID)
			}
		})
	}
}
