// Package taskmonitorexamples contains canonical, compilable Mila UI task monitor usage examples.
package taskmonitorexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskmonitor"
)

// Model holds host-owned state for task monitor examples.
type Model struct {
	Popover taskmonitor.State
	Panel   taskmonitor.State
	Tasks   *ui.Signal[[]taskmonitor.Task]
}

// TaskMonitor01 demonstrates both the floating task monitor popover and the
// collapsible sidebar panel over a shared host task list.
//
//mila:example TaskMonitor-01
func TaskMonitor01(
	model *Model,
	openLog, stopJob, dismissJob func(string),
	clearFinished, focusSidebar func(),
) {
	// Retain one taskmonitor.State per surface; host owns tasks and callbacks.
	ui.OnCleanup(model.Popover.Close)
	ui.OnCleanup(model.Panel.Close)
	opts := taskmonitor.Options{
		HideWhenEmpty:   false,
		Flat:            false,
		OnOpen:          openLog,
		OnStop:          stopJob,
		OnDismiss:       dismissJob,
		OnClearFinished: clearFinished,
		OnExpandAll:     focusSidebar,
	}
	taskmonitor.Popover(&model.Popover, model.Tasks.Get, opts)
	taskmonitor.Panel(&model.Panel, model.Tasks.Get, opts)
}
