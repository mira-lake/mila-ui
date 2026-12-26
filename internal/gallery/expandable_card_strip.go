package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func stripCardUsage(d *expandableCardDemo, locale string) usageDemoSpec {
	o := usageOptions(2, &usageDemo{Added: d.More}, locale)
	if len(o.Segments) > 1 {
		o.Segments[1].Label = cardCopy(locale, "StripMedia")
	}
	o.Label = ""
	o.Compact = false
	return o
}

func renderStripCard(d *expandableCardDemo) {
	c := ui.Current()
	var curUsage usageDemoSpec
	usageVer := memoVersion(func() bool {
		curUsage = stripCardUsage(d, c.Locale())
		return true
	})
	getUsage := func() usageDemoSpec { usageVer.Get(); return curUsage }
	usageVer.Peek()
	spec := curUsage
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(460)).Children(func() {
		meter.UsageMeter(
			func() float64 { return getUsage().Used },
			spec.Limit,
			meter.UsageMeterOptions{
				Unit:     func() string { return getUsage().Unit },
				Segments: func() []meter.UsageSegment { return getUsage().Segments },
				Layout: func(overview, breakdown func()) {
					card.ExpandableCard(d.Open, card.ExpandableCardOptions{
						Title: liveText(cardCopy, "Heading7"), Description: liveText(cardCopy, "StripDescription"),
						Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,
						Overview: func() {
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(overview)
						},
					}, breakdown)
				},
			},
		)
	})
}
