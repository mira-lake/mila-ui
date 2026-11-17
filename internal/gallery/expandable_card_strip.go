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
	o.Label = ""
	return o
}

func renderStripCard(c *ui.Context, d *expandableCardDemo) {
	o := stripCardUsage(d, c.Locale())
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).AlignSelf(ui.Start).Children(func() {
		card.ExpandableCard(c, &d.Open, card.ExpandableCardOptions{
			Title: cardCopy(c.Locale(), "Heading7"), Description: cardCopy(c.Locale(), "StripDescription"),
			Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,
			Overview: func() { meter.UsageMeter(c, o).Gap(theme.SpaceMicro) },
		}, func() { stripCardDetails(c, o) })
	})
}

func stripCardDetails(c *ui.Context, o meter.UsageMeterOptions) {
	for _, segment := range o.Segments {
		c.Key(segment.ID)
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Text(c, segment.Label).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			ui.Text(c, fmt.Sprintf("%.1f %s", segment.Value, o.Unit)).Shrink(0).FontSize(theme.FontCaption).FontFeatures("tnum").Selectable()
		})
	}
}

func stripCardSource(locale string) string {
	o := stripCardUsage(&expandableCardDemo{}, locale)
	var b strings.Builder
	b.WriteString("// Initialize model.Open = true; keep model.More with the same object/window.\noptions := meter.UsageMeterOptions{\n    Unit: \"GB\", Used: 12.4, Limit: 20, Compact: true,\n    Segments: []meter.UsageSegment{\n")
	for _, segment := range o.Segments {
		fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %g},\n", segment.ID, segment.Label, segment.Value)
	}
	b.WriteString("    },\n}\nif model.More {\n    options.Used += 4\n    options.Segments[1].Value += 4\n}\nui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).AlignSelf(ui.Start).Children(func() {\n")
	fmt.Fprintf(&b, "    card.ExpandableCard(c, &model.Open, card.ExpandableCardOptions{\n        Title: %q, Description: %q,\n        Icon: icons.HardDrive(), OverviewStyle: card.OverviewStrip,\n", cardCopy(locale, "Heading7"), cardCopy(locale, "StripDescription"))
	b.WriteString("        Overview: func() { meter.UsageMeter(c, options).Gap(theme.SpaceMicro) },\n    }, func() {\n        for _, segment := range options.Segments {\n            c.Key(segment.ID)\n            ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {\n                ui.Text(c, segment.Label).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)\n                ui.Text(c, fmt.Sprintf(\"%.1f %s\", segment.Value, options.Unit)).Shrink(0).FontSize(theme.FontCaption).FontFeatures(\"tnum\").Selectable()\n            })\n        }\n    })\n})")
	return b.String()
}
