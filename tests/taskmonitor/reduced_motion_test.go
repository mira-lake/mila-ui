package taskmonitor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
	"github.com/mira-lake/mila-ui/ui/theme"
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
		scoped bool
		system bool
	}{
		{"scoped", true, false},
		{"system", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state taskmonitor.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
					mount := func() {
						taskmonitor.Panel(&state, tasks, taskmonitor.Options{
							OnOpen:    func(string) {},
							OnDismiss: func(string) {},
						})
					}
					if tc.scoped {
						theme.WithReducedMotion(ui.NewSignal(true), mount)
					} else {
						mount()
					}
				})
			}, testkit.WithSize(360, 200), testkit.WithReduceMotion(tc.system))
			tt.SetLocale("en")
			tt.Frame()

			row, ok := tt.Find("Build artifacts")
			if !ok {
				t.Fatal("missing task row")
			}
			tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
			if tt.FrameRequested() {
				t.Fatalf("row hover transition scheduled frames under %s ReduceMotion", tc.name)
			}
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			if tt.FrameRequested() {
				t.Fatalf("row unhover transition scheduled frames under %s ReduceMotion", tc.name)
			}
		})
	}
}
