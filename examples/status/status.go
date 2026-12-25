// Package statusexamples contains canonical, compilable Mila UI status usage examples.
package statusexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

// StatusIndicator01 demonstrates a labeled task status indicator alongside all five phases.
//
//mila:example StatusIndicator-01
func StatusIndicator01() {
	// Current task status
	status.Indicator(func() status.State { return status.Unknown }, status.StatusIndicatorOptions{
		Label: prop.Str("Update task"),
	})

	// All task status phases
	status.Indicator(func() status.State { return status.Done }, status.StatusIndicatorOptions{})
	status.Indicator(func() status.State { return status.Pending }, status.StatusIndicatorOptions{})
	status.Indicator(func() status.State { return status.Running }, status.StatusIndicatorOptions{})
	status.Indicator(func() status.State { return status.Failed }, status.StatusIndicatorOptions{})
	status.Indicator(func() status.State { return status.Unknown }, status.StatusIndicatorOptions{})
}
