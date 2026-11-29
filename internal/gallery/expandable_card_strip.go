package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func stripCardUsage(d *expandableCardDemo, locale string) meter.UsageMeterOptions {
	o := usageOptions(2, &usageDemo{Added: d.More}, locale)
	if len(o.Segments) > 1 {
		o.Segments[1].Label = cardCopy(locale, "StripMedia")
	}
	o.Label = ""
	o.Compact = false
	return o
}

func renderStripCard(c *ui.Context, d *expandableCardDemo) {
	o := stripCardUsage(d, c.Locale())
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(460).Children(func() {
		o.Layout = func(overview, breakdown func()) {
			card.ExpandableCard(c, &d.Open, card.ExpandableCardOptions{
				Title: cardCopy(c.Locale(), "Heading7"), Description: cardCopy(c.Locale(), "StripDescription"),
				Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,
				Overview: func() { ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(overview) },
			}, breakdown)
		}
		meter.UsageMeter(c, o)
	})
}

func stripCardSource(locale string) string {
	o := stripCardUsage(&expandableCardDemo{}, locale)
	var b strings.Builder
	b.WriteString("// Initialize model.Open = true once; retain it by session and section across navigation.\noptions := meter.UsageMeterOptions{\n    Unit: \"GB\", Used: 12.4, Limit: 20,\n    Segments: []meter.UsageSegment{\n")
	for _, segment := range o.Segments {
		fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %g},\n", segment.ID, segment.Label, segment.Value)
	}
	b.WriteString("    },\n}\nif model.More {\n    options.Used += 4\n    options.Segments[1].Value += 4\n}\nui.Column(c).FillWidth().MinWidth(0).MaxWidth(460).AlignSelf(ui.Start).Children(func() {\n")
	fmt.Fprintf(&b, "    options.Layout = func(overview, breakdown func()) {\n        card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{\n            Title: %q, Description: %q,\n            Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,\n", cardCopy(locale, "Heading7"), cardCopy(locale, "StripDescription"))
	b.WriteString("            Overview: func() { ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(overview) },\n        }, breakdown)\n    }\n    meter.UsageMeter(c, options)\n})")
	return b.String()
}
