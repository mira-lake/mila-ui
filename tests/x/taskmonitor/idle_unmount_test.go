package taskmonitor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
)

func TestTaskMonitorZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st taskmonitor.State
	t.Cleanup(st.Dismiss)

	tasks := ui.NewSignalFunc([]taskmonitor.Task{
		{
			ID:         "done-1",
			Title:      "Format workspace",
			Kind:       taskmonitor.TaskCommand,
			Status:     taskmonitor.TaskCompleted,
			Elapsed:    "1.2s",
			Summary:    "exit 0",
			CanOpen:    true,
			CanDismiss: true,
		},
		{
			ID:      "wait-1",
			Title:   "Deploy preview",
			Kind:    taskmonitor.TaskSchedule,
			Status:  taskmonitor.TaskWaiting,
			Elapsed: "4.0s",
			Summary: "Awaiting confirmation",
			CanOpen: true,
			CanStop: true,
		},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				taskmonitor.Popover(&st, tasks, taskmonitor.Options{
					OnOpen:    func(string) {},
					OnStop:    func(string) {},
					OnDismiss: func(string) {},
				}).Key("taskmonitor-idle")
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the popover, expand details, settle, verify zero idle repaints, then unmount while open.
	st.SetOpen(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !st.Open() || !h.HasText("Format workspace") {
		t.Fatalf("TaskMonitor popover did not open: open=%t texts=%v", st.Open(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	st.SetExpanded(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}

func TestTaskMonitorRunningTasksCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st taskmonitor.State
	t.Cleanup(st.Dismiss)

	tasks := ui.NewSignalFunc([]taskmonitor.Task{
		{
			ID:      "run-1",
			Title:   "Run verification suite",
			Kind:    taskmonitor.TaskBuild,
			Status:  taskmonitor.TaskRunning,
			Elapsed: "8.4s",
			Summary: "Running checks",
			CanOpen: true,
			CanStop: true,
		},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				taskmonitor.Panel(&st, tasks, taskmonitor.Options{
					OnOpen: func(string) {},
					OnStop: func(string) {},
				}).Key("taskmonitor-running")
			})
		})
	}, testkit.WithSize(560, 360))
	h.SetLocale("en")

	// Step several frames while running task spinner ticks, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
