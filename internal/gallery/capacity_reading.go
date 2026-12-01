package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type capacityReadingDemoRow struct {
	row          meter.ReadingRowOptions
	detail, meta string
}

func capacityReadingIsSlim(index int) bool { return index >= 10 }

func capacityReadingBaseKind(index int) int {
	if index >= 10 {
		return index - 3
	}
	return index
}

const readingRowWideThreshold float32 = 460

func capacityReadingSampleValue(kind int, d *usageDemo) float64 {
	if kind == 7 {
		switch d.Step % 3 {
		case 1:
			return 78
		case 2:
			return 112
		default:
			return 62
		}
	}
	if d.Added {
		return 78
	}
	return 62
}

func readingRowLabelFontSize(index int, typography theme.TypographyTokens) float32 {
	if capacityReadingIsSlim(index) {
		return typography.Caption
	}
	return typography.Body
}

func readingRowMeasuredLabelWidth(index int, d *usageDemo, locale, fontFamily string, typography theme.TypographyTokens, rows []capacityReadingDemoRow) float32 {
	if capacityReadingBaseKind(index) != 8 {
		return 0
	}
	if fontFamily == "" {
		fontFamily = theme.Theme(false).Font
	}
	key := readingLabelMeasureKey{
		locale:   locale,
		font:     fontFamily,
		fontSize: readingRowLabelFontSize(index, typography),
		slim:     capacityReadingIsSlim(index),
	}
	if d != nil && d.labelMeasureKey == key && d.labelMeasureW > 0 {
		return d.labelMeasureW
	}
	font := ui.Font{Family: key.font, Size: key.fontSize, Weight: 400, Lang: key.locale}
	var maxW float32
	for _, item := range rows {
		w, _ := ui.ShapeText(item.row.Label, font, 0).Size()
		maxW = max(maxW, w)
	}
	measured := min(float32(160), max(float32(96), float32(math.Ceil(float64(maxW)))+4))
	if d != nil {
		d.labelMeasureKey = key
		d.labelMeasureW = measured
	}
	return measured
}

func capacityReadingOptions(index int, d *usageDemo, locale string) []capacityReadingDemoRow {
	size := meter.CapacityBarDefault
	if capacityReadingIsSlim(index) {
		size = meter.CapacityBarCompact
	}
	kind := capacityReadingBaseKind(index)
	value := capacityReadingSampleValue(kind, d)
	bar := meter.CapacityBarOptions{Value: value, Capacity: 100, Unknown: d.Unknown, Size: size}
	if kind == 7 && capacityReadingIsSlim(index) {
		target := 50.0
		bar.Reference = &target
	}
	valueText := ""
	if kind != 7 || !bar.Unknown {
		valueText = fmt.Sprintf("%.0f / 100 GB", value)
	}
	rows := []capacityReadingDemoRow{{
		row: meter.ReadingRowOptions{Label: usageCopy(locale, "Storage"), ValueText: valueText, Bar: bar},
	}}
	if kind == 8 {
		rows = append(rows,
			capacityReadingDemoRow{row: meter.ReadingRowOptions{Label: usageCopy(locale, "Archive"), ValueText: "0 / 100 GB", Bar: meter.CapacityBarOptions{Capacity: 100, Size: size}}},
			capacityReadingDemoRow{row: meter.ReadingRowOptions{Label: usageCopy(locale, "Media"), ValueText: "112 / 100 GB", Bar: meter.CapacityBarOptions{Value: 112, Capacity: 100, Size: size}}},
		)
		lw := readingRowMeasuredLabelWidth(index, d, locale, "", theme.TokensFor(nil).Typography, rows)
		if lw > 96 {
			for i := range rows {
				rows[i].row.LabelWidth = lw
			}
		}
	}
	if kind == 9 {
		elapsed := 30.0
		used := 95.8
		if d.Added {
			used = 98.2
		}
		rows = []capacityReadingDemoRow{
			{
				row: meter.ReadingRowOptions{Label: usageCopy(locale, "Primary"), ValueLabel: usageCopy(locale, "ValueLabel"), ValueText: "61%", Bar: meter.CapacityBarOptions{Value: 39, Capacity: 100, Unknown: d.Unknown, Size: size}},
			},
			{
				row:    meter.ReadingRowOptions{Label: usageCopy(locale, "Weekly"), ValueLabel: usageCopy(locale, "ValueLabel"), ValueText: fmt.Sprintf("%.1f%%", 100-used), Bar: meter.CapacityBarOptions{Value: used, Capacity: 100, Reference: &elapsed, Unknown: d.Unknown, Size: size, Text: usageCopy(locale, "CycleMeaning")}},
				detail: usageCopy(locale, "CycleElapsed"),
				meta:   usageCopy(locale, "CycleReset"),
			},
		}
	}
	return rows
}

func renderCapacityReading(c *ui.Context, index int, d *usageDemo, availW float32) {
	rows := capacityReadingOptions(index, d, c.Locale())
	kind := capacityReadingBaseKind(index)
	var rowLabelWidth float32
	if kind == 8 && availW >= readingRowWideThreshold {
		lw := readingRowMeasuredLabelWidth(index, d, c.Locale(), c.Theme().Font, theme.TokensOf(c).Typography, rows)
		if lw > 96 {
			rowLabelWidth = lw
		}
	}
	gap := theme.SpaceMicro
	if kind == 9 {
		gap = theme.SpaceSection
		if capacityReadingIsSlim(index) {
			gap = theme.SpaceControl + theme.SpaceInline
		}
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(func() {
		for i, item := range rows {
			c.Key(i)
			row := item.row
			switch kind {
			case 7:
				bar := row.Bar
				bar.Label = row.Label
				bar.Text = row.ValueText
				meter.CapacityBar(c, bar)
			case 9:
				meter.CapacityReading(c, meter.CapacityReadingOptions{
					Label: row.Label, ValueLabel: row.ValueLabel, ValueText: row.ValueText,
					Detail: item.detail, Meta: item.meta, Bar: row.Bar,
				})
			default:
				row.LabelWidth = rowLabelWidth
				meter.ReadingRow(c, row)
			}
		}
	})
}

func capacityReadingSource(index int, d *usageDemo, locale string) string {
	var b strings.Builder
	kind := capacityReadingBaseKind(index)
	for _, item := range capacityReadingOptions(index, d, locale) {
		row := item.row
		if row.Bar.Reference != nil {
			fmt.Fprintf(&b, "reference := %g // Host-supplied reference mark.\n", *row.Bar.Reference)
		}
		bar := fmt.Sprintf("meter.CapacityBarOptions{Value: %g, Capacity: 100, Unknown: %t", row.Bar.Value, row.Bar.Unknown)
		if row.Bar.Size == meter.CapacityBarCompact {
			bar += ", Size: meter.CapacityBarCompact"
		}
		if row.Bar.Reference != nil {
			bar += ", Reference: &reference"
			if row.Bar.Text != "" {
				bar += fmt.Sprintf(", Text: %q", row.Bar.Text)
			}
		}
		if kind == 7 {
			fmt.Fprintf(&b, "meter.CapacityBar(c, %s, Label: %q", bar, row.Label)
			if row.ValueText != "" {
				fmt.Fprintf(&b, ", Text: %q", row.ValueText)
			}
			b.WriteString("})\n")
		} else {
			component := "ReadingRow"
			if kind == 9 {
				component = "CapacityReading"
			}
			fmt.Fprintf(&b, "meter.%s(c, meter.%sOptions{Label: %q, ValueText: %q, ", component, component, row.Label, row.ValueText)
			if row.LabelWidth > 0 {
				fmt.Fprintf(&b, "LabelWidth: %g, ", row.LabelWidth)
			}
			if row.ValueLabel != "" {
				fmt.Fprintf(&b, "ValueLabel: %q, ", row.ValueLabel)
			}
			if item.detail != "" {
				fmt.Fprintf(&b, "Detail: %q, ", item.detail)
			}
			if item.meta != "" {
				fmt.Fprintf(&b, "Meta: %q, ", item.meta)
			}
			fmt.Fprintf(&b, "Bar: %s}})\n", bar)
		}
	}
	return b.String()
}
