package taskmonitor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
)

func TestTaskMonitorRowColorTransitionHonorsReduceMotion(t *testing.T) {
	tasks := []taskmonitor.Task{
		{
			ID:         "done-1",
			Title:      "Build artifacts",
			Kind:       taskmonitor.TaskBuild,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "2.1s",
			CanOpen:    true,
			CanDismiss: true,
		},
	}
	for _, tc := range []struct {
		name   string
		option bool
		system bool
	}{
		{"option", true, false},
		{"system", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state taskmonitor.State
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12).Children(func() {
					taskmonitor.Panel(c, &state, taskmonitor.Options{
						Tasks:        tasks,
						ReduceMotion: tc.option,
						OnOpen:       func(string) {},
						OnDismiss:    func(string) {},
					})
				})
			}, 360, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.system}})
			tt.SetLocale("en")
			tt.Frame()

			row, ok := tt.Find("Build artifacts")
			if !ok {
				t.Fatal("missing task row")
			}
			tt.Move(row.X+row.W/2, row.Y+row.H/2)
			if tt.FramePending() {
				t.Fatalf("row hover transition scheduled frames under %s ReduceMotion", tc.name)
			}
			tt.Move(2, 2)
			if tt.FramePending() {
				t.Fatalf("row unhover transition scheduled frames under %s ReduceMotion", tc.name)
			}
		})
	}
}
