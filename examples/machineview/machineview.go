// Package machineviewexamples contains canonical, compilable Mila UI machine view usage examples.
package machineviewexamples

import (
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// MachineView01 demonstrates a collapsible multi-machine service status overview
// with shared legend spotlighting.
//
//mila:example MachineView-01
func MachineView01(fleetState *machineview.State, machines func() []machineview.Machine) {
	// Retain one machineview.State per view to preserve collapse state and shared legend pinning.
	machineview.View(fleetState, machines, machineview.Options{
		Title:      prop.Str("Compute Fleet"),
		Subtitle:   prop.Str("Last 90 days"),
		StartLabel: prop.Str("90d ago"),
		EndLabel:   prop.Str("Today"),
	})
}
