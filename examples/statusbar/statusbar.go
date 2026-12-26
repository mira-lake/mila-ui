// Package statusbarexamples contains canonical, compilable Mila UI service status bar usage examples.
package statusbarexamples

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
)

// StatusBar01 demonstrates a service status bar with uptime summary, legend, counts,
// and shared legend spotlight inspection.
//
//mila:example StatusBar-01
func StatusBar01(segments []statusbar.Segment, inspection *statusbar.Inspection) {
	// Retain one statusbar.Inspection per window or group to share legend spotlighting.
	counts := statusbar.CountSegments(segments, nil)
	uptimePct := float64(counts[statusbar.Operational]) / float64(max(1, len(segments))) * 100
	ui.Text(fmt.Sprintf("%.1f%% uptime", uptimePct)).Style(style.FontFeatures("tnum"))
	statusbar.Bar(segments, statusbar.Options{
		Label:      prop.Str("API Gateway"),
		StartLabel: prop.Str("90d ago"),
		EndLabel:   prop.Str("Today"),
		ShowLegend: true,
		ShowCounts: true,
		Inspection: inspection,
	})
}
