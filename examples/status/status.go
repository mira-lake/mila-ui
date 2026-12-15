// Package statusexamples contains canonical, compilable Mila UI status usage examples.
package statusexamples

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
)

// StatusBar01 demonstrates a service status bar with uptime summary, legend, counts,
// and shared legend spotlight inspection.
//
//mila:example StatusBar-01
func StatusBar01(segments []status.BarSegment, inspection *status.BarInspection) {
	// Retain one status.BarInspection per window or group to share legend spotlighting.
	counts := status.CountBarSegments(segments, nil)
	uptimePct := float64(counts[status.BarOperational]) / float64(max(1, len(segments))) * 100
	ui.Text(fmt.Sprintf("%.1f%% uptime", uptimePct)).Style(style.FontFeatures("tnum"))
	status.Bar(segments, status.BarOptions{
		Label:      prop.Str("API Gateway"),
		StartLabel: prop.Str("90d ago"),
		EndLabel:   prop.Str("Today"),
		ShowLegend: true,
		ShowCounts: true,
		Inspection: inspection,
	})
}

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
