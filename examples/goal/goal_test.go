package goalexamples_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	goalexamples "github.com/mira-lake/mila-ui/examples/goal"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestGoalActions(t *testing.T) {
	ui.TakeTurn(t)
	var state goal.State
	status := ui.NewSignal(goal.Active)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		goalexamples.View(&state, status)
	}, 640, 480)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()
	for _, step := range []struct {
		label string
		want  goal.Status
	}{
		{"Goal", goal.Active}, {"Pause", goal.Paused}, {"Resume", goal.Active},
	} {
		if err := tt.Click(step.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if status.Peek() != step.want {
			t.Fatalf("after %s: got %v, want %v", step.label, status.Peek(), step.want)
		}
	}
}
