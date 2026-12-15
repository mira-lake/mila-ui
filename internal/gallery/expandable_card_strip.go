package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	locale := c.Locale()
	var curUsage usageDemoSpec
	usageVer := memoVersion(func() bool {
		curUsage = stripCardUsage(d, locale)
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
				Unit:     prop.Str(spec.Unit),
				Segments: func() []meter.UsageSegment { return getUsage().Segments },
				Layout: func(overview, breakdown func()) {
					card.ExpandableCard(d.Open, card.ExpandableCardOptions{
						Title: prop.Str(cardCopy(c.Locale(), "Heading7")), Description: prop.Str(cardCopy(c.Locale(), "StripDescription")),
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

func stripCardSource(locale string) string {
	o := stripCardUsage(&expandableCardDemo{More: ui.NewSignal(false)}, locale)
	var b strings.Builder
	b.WriteString("// Keep model.Open = ui.NewSignal(true) and model.More = ui.NewSignal(false) per section.\nbaseSegments := []meter.UsageSegment{\n")
	for _, segment := range o.Segments {
		fmt.Fprintf(&b, "    {ID: %q, Label: %q, Value: %g},\n", segment.ID, segment.Label, segment.Value)
	}
	b.WriteString(`}
used := func() float64 {
    if model.More.Get() { return 16.4 }
    return 12.4
}
options := meter.UsageMeterOptions{
    Unit: prop.Str("GB"),
    Segments: func() []meter.UsageSegment {
        segments := append([]meter.UsageSegment(nil), baseSegments...)
        if model.More.Get() { segments[1].Value += 4 }
        return segments
    },
}
ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(460), style.AlignSelf(style.Start)).Children(func() {
`)
	fmt.Fprintf(&b, "    options.Layout = func(overview, breakdown func()) {\n        card.ExpandableCard(model.Open, card.ExpandableCardOptions{\n            Title: prop.Str(%q), Description: prop.Str(%q),\n            Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,\n", cardCopy(locale, "Heading7"), cardCopy(locale, "StripDescription"))
	b.WriteString("            Overview: func() { ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(overview) },\n        }, breakdown)\n    }\n    meter.UsageMeter(used, 20.0, options)\n})")
	return b.String()
}
