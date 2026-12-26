package checklist_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestChecklistZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	tasks := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "t1", Title: "Prepare build", State: status.Done},
		{ID: "t2", Title: "Verify artifacts", Detail: "Check hashes", ActionLabel: "Inspect", State: status.Pending},
	}, nil)

	actionHits := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				checklist.TaskChecklist(tasks, checklist.TaskChecklistOptions{
					Title:       prop.Str("Release checklist"),
					ShowSummary: true,
					OnAction:    func(string) { actionHits++ },
				}).Key("task-checklist-idle")
			})
		})
	}, testkit.WithSize(500, 320))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger item action, update state, settle, and re-verify zero idle repaints.
	h.MustClick("Inspect")
	tasks.Set([]checklist.TaskChecklistItem{
		{ID: "t1", Title: "Prepare build", State: status.Done},
		{ID: "t2", Title: "Verify artifacts", Detail: "Check hashes", ActionLabel: "Inspect", State: status.Done},
	})
	h.Frame()
	testkit.Settle(t, h, 120)
	if actionHits != 1 || !h.HasText("This list: 2 of 2 completed") {
		t.Fatalf("checklist interaction failed: hits=%d texts=%v", actionHits, h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestChecklistInProgressCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	tasks := ui.NewSignalFunc([]checklist.TaskChecklistItem{
		{ID: "t1", Title: "Running step", State: status.Running},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				checklist.TaskChecklist(tasks, checklist.TaskChecklistOptions{
					Title: prop.Str("Active tasks"),
				}).Key("active-checklist")
			})
		})
	}, testkit.WithSize(420, 240))

	// Step several frames while running markers animate, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}
