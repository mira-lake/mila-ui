package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
)

func capacityReadingOptions(index int, d *usageDemo, locale string) []meter.ReadingRowOptions {
	value := 62.0
	if d.Added {
		value = 78
	}
	rows := []meter.ReadingRowOptions{{Label: usageCopy(locale, "Storage"), ValueText: fmt.Sprintf("%.0f / 100 GB", value), Bar: meter.CapacityBarOptions{Value: value, Capacity: 100, Unknown: d.Unknown}}}
	if index == 8 {
		rows = append(rows, meter.ReadingRowOptions{Label: usageCopy(locale, "Archive"), ValueText: "0 / 100 GB", Bar: meter.CapacityBarOptions{Capacity: 100}}, meter.ReadingRowOptions{Label: usageCopy(locale, "Media"), ValueText: "112 / 100 GB", Bar: meter.CapacityBarOptions{Value: 112, Capacity: 100}})
	}
	if index == 9 {
		elapsed := 30.0
		used := 95.8
		if d.Added {
			used = 98.2
		}
		rows = []meter.ReadingRowOptions{
			{Label: usageCopy(locale, "Primary"), ValueLabel: usageCopy(locale, "ValueLabel"), ValueText: "61%", Bar: meter.CapacityBarOptions{Value: 39, Capacity: 100, Unknown: d.Unknown}},
			{Label: usageCopy(locale, "Weekly"), ValueLabel: usageCopy(locale, "ValueLabel"), ValueText: fmt.Sprintf("%.1f%%", 100-used), Bar: meter.CapacityBarOptions{Value: used, Capacity: 100, Reference: &elapsed, Unknown: d.Unknown, Text: usageCopy(locale, "CycleMeaning")}},
		}
	}
	return rows
}

func renderCapacityReading(c *ui.Context, index int, d *usageDemo) {
	rows := capacityReadingOptions(index, d, c.Locale())
	gap := theme.SpaceMicro
	if index == 9 {
		gap = theme.SpaceSection
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(func() {
			for i, row := range rows {
				c.Key(i)
				switch index {
				case 7:
					bar := row.Bar
					bar.Label = row.Label
					bar.Text = row.ValueText
					meter.CapacityBar(c, bar)
				case 9:
					meter.CapacityReading(c, meter.CapacityReadingOptions{Label: row.Label, ValueLabel: row.ValueLabel, ValueText: row.ValueText, Bar: row.Bar})
				default:
					meter.ReadingRow(c, row)
				}
			}
		})
		if index == 9 {
			meaning := usageCopy(c.Locale(), "CycleMeaning")
			ui.Text(c, strings.ReplaceAll(meaning, "\n", " ")).SingleLine().Tooltip(meaning).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		}
	})
}

func capacityReadingSource(index int, d *usageDemo, locale string) string {
	var b strings.Builder
	for _, row := range capacityReadingOptions(index, d, locale) {
		if row.Bar.Reference != nil {
			fmt.Fprintf(&b, "elapsed := %g // Host-supplied elapsed cycle percentage.\n", *row.Bar.Reference)
		}
		bar := fmt.Sprintf("meter.CapacityBarOptions{Value: %g, Capacity: 100, Unknown: %t", row.Bar.Value, row.Bar.Unknown)
		if row.Bar.Reference != nil {
			bar += fmt.Sprintf(", Reference: &elapsed, Text: %q", row.Bar.Text)
		}
		if index == 7 {
			fmt.Fprintf(&b, "meter.CapacityBar(c, %s, Label: %q, Text: %q})\n", bar, row.Label, row.ValueText)
		} else {
			component := "ReadingRow"
			if index == 9 {
				component = "CapacityReading"
			}
			fmt.Fprintf(&b, "meter.%s(c, meter.%sOptions{Label: %q, ValueText: %q, ", component, component, row.Label, row.ValueText)
			if row.ValueLabel != "" {
				fmt.Fprintf(&b, "ValueLabel: %q, ", row.ValueLabel)
			}
			fmt.Fprintf(&b, "Bar: %s}})\n", bar)
		}
	}
	return b.String()
}
