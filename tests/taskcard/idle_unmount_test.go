package taskcard_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

func TestTaskCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := taskcard.NewState()
	obs := ui.NewSignal(taskcard.Observation{Phase: taskcard.Returned})

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(460), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{
						TaskID:       "task-1",
						ID:           "attempt-1",
						Title:        "Verify bundle outputs",
						Instruction:  "Run deterministic packaging checks and summarize any mismatches.",
						Source:       "Coordinator",
						Target:       "Builder",
						DispatchedAt: "10:15",
					},
					Observation: obs.Get,
					Side:        taskcard.Sent,
					Actions: taskcard.Actions{
						Session:  prop.Str("Open session"),
						OnIntent: func(taskcard.Intent) {},
					},
				}).Key("taskcard-idle")
			})
		})
	}, testkit.WithSize(520, 420))
	h.SetLocale("en")
	h.Frame()

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand the disclosure card and transition observation state, then verify zero idle repaints.
	h.MustClick("Verify bundle outputs")
	testkit.Settle(t, h, 120)
	if !st.IsExpanded() {
		t.Fatal("TaskCard did not expand on click")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	obs.Set(taskcard.Observation{Phase: taskcard.Failed, Attention: true})
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
