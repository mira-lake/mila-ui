package expandablecardexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ExpandableCard08 demonstrates an expandable card with an OverviewStrip hosting a UsageMeter.
//
//mila:example ExpandableCard-08
func ExpandableCard08(model *Model) {
	// Keep model.Open = ui.NewSignal(true) and model.More = ui.NewSignal(false) per section.
	baseSegments := []meter.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4.2},
		{ID: "photos", Label: "Media", Value: 6.1},
		{ID: "backup", Label: "Backups", Value: 2.1},
	}
	used := func() float64 {
		if model.More.Get() {
			return 16.4
		}
		return 12.4
	}
	options := meter.UsageMeterOptions{
		Unit: prop.Str("GB"),
		Segments: func() []meter.UsageSegment {
			segments := append([]meter.UsageSegment(nil), baseSegments...)
			if model.More.Get() {
				segments[1].Value += 4
			}
			return segments
		},
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(460), style.AlignSelf(style.Start)).Children(func() {
		options.Layout = func(overview, breakdown func()) {
			card.ExpandableCard(model.Open, card.ExpandableCardOptions{
				Title:         prop.Str("Storage"),
				Description:   prop.Str("Project files and attachments"),
				Icon:          icons.HardDrive(),
				OverviewStyle: card.OverviewStrip,
				Overview: func() {
					ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(overview)
				},
			}, breakdown)
		}
		meter.UsageMeter(used, 20.0, options)
	})
}
