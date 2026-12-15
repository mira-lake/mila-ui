package gallery

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type capacityReadingDemoRow struct {
	label, valueLabel, valueText string
	detail, meta                 string
	value, capacity              float64
	unknown                      bool
	reference                    *float64
	barText                      string
	size                         meter.CapacityBarSize
	labelWidth                   float32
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
		switch d.Step.Get() % 3 {
		case 1:
			return 78
		case 2:
			return 112
		default:
			return 62
		}
	}
	if d.Added.Get() {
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
	font := s.Of(s.Font(key.font), s.FontSize(key.fontSize), s.FontWeight(400))
	var maxW float32
	for _, item := range rows {
		w := ui.ShapeText(item.label, font, 0).Width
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
	unknown := d.Unknown.Get()
	var reference *float64
	if kind == 7 && capacityReadingIsSlim(index) {
		target := 50.0
		reference = &target
	}
	valueText := ""
	if kind != 7 || !unknown {
		valueText = fmt.Sprintf("%.0f / 100 GB", value)
	}
	rows := []capacityReadingDemoRow{{
		label:     usageCopy(locale, "Storage"),
		valueText: valueText,
		value:     value,
		capacity:  100,
		unknown:   unknown,
		reference: reference,
		size:      size,
	}}
	if kind == 8 {
		rows = append(rows,
			capacityReadingDemoRow{label: usageCopy(locale, "Archive"), valueText: "0 / 100 GB", value: 0, capacity: 100, size: size},
			capacityReadingDemoRow{label: usageCopy(locale, "Media"), valueText: "112 / 100 GB", value: 112, capacity: 100, size: size},
		)
		lw := d.labelWidth.Get()
		if lw > 96 {
			for i := range rows {
				rows[i].labelWidth = lw
			}
		}
	}
	if kind == 9 {
		elapsed := 30.0
		used := 95.8
		if d.Added.Get() {
			used = 98.2
		}
		rows = []capacityReadingDemoRow{
			{
				label:      usageCopy(locale, "Primary"),
				valueLabel: usageCopy(locale, "ValueLabel"),
				valueText:  "61%",
				value:      39,
				capacity:   100,
				unknown:    unknown,
				size:       size,
			},
			{
				label:      usageCopy(locale, "Weekly"),
				valueLabel: usageCopy(locale, "ValueLabel"),
				valueText:  fmt.Sprintf("%.1f%%", 100-used),
				detail:     usageCopy(locale, "CycleElapsed"),
				meta:       usageCopy(locale, "CycleReset"),
				value:      used,
				capacity:   100,
				unknown:    unknown,
				reference:  &elapsed,
				barText:    usageCopy(locale, "CycleMeaning"),
				size:       size,
			},
		}
	}
	return rows
}

func renderCapacityReading(index int, d *usageDemo, size ui.Reader[ui.Size], availW float32) {
	c := ui.Current()
	locale := c.Locale()
	var curRows []capacityReadingDemoRow
	rowsVer := memoVersion(func() bool {
		curRows = capacityReadingOptions(index, d, locale)
		return true
	})
	getRows := func() []capacityReadingDemoRow { rowsVer.Get(); return curRows }
	rowsVer.Peek()
	kind := capacityReadingBaseKind(index)
	if kind == 8 {
		tokens := theme.TokensOf()
		labels := curRows
		ui.Watch(func() float32 {
			width := size.Get().Width
			if width <= 0 {
				width = availW
			}
			if width < readingRowWideThreshold {
				return 0
			}
			lw := readingRowMeasuredLabelWidth(index, d, locale, c.Theme().Font, tokens.Get().Typography, labels)
			if lw > 96 {
				return lw
			}
			return 0
		}, func(width, _ float32) { d.labelWidth.Set(width) })
	}
	gap := theme.SpaceMicro
	if kind == 9 {
		gap = theme.SpaceSection
		if capacityReadingIsSlim(index) {
			gap = theme.SpaceControl + theme.SpaceInline
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Children(func() {
		for i, item := range curRows {
			idx := i
			readVal := func() float64 { return getRows()[idx].value }
			readUnknown := func() bool { return getRows()[idx].unknown }
			readValueText := func() string { return getRows()[idx].valueText }
			bar := meter.CapacityBarOptions{
				Unknown: readUnknown,
				Size:    item.size,
			}
			if item.reference != nil {
				ref := *item.reference
				bar.Reference = func() *float64 { v := ref; return &v }
			}
			if item.barText != "" {
				bar.Text = prop.Str(item.barText)
			}
			switch kind {
			case 7:
				bar.Label = prop.Str(item.label)
				bar.Text = readValueText
				meter.CapacityBar(readVal, item.capacity, bar)
			case 9:
				meter.CapacityReading(readVal, item.capacity, meter.CapacityReadingOptions{
					Label:      prop.Str(item.label),
					ValueLabel: prop.Str(item.valueLabel),
					ValueText:  readValueText,
					Detail:     prop.Str(item.detail),
					Meta:       prop.Str(item.meta),
					Bar:        bar,
				})
			default:
				ui.DynamicOn(d.labelWidth.Get, func(lw float32) {
					meter.ReadingRow(readVal, item.capacity, meter.ReadingRowOptions{
						Label:      prop.Str(item.label),
						ValueLabel: prop.Str(item.valueLabel),
						ValueText:  readValueText,
						LabelWidth: lw,
						Bar:        bar,
					})
				})
			}
		}
	})
}

func capacityReadingSource(index int, d *usageDemo, locale string) string {
	var b strings.Builder
	kind := capacityReadingBaseKind(index)
	for _, item := range capacityReadingOptions(index, d, locale) {
		if item.reference != nil {
			fmt.Fprintf(&b, "var reference float64 = %g // Host-supplied reference mark.\n", *item.reference)
		}
		var barFields []string
		if item.unknown {
			barFields = append(barFields, "Unknown: prop.True")
		}
		if item.size == meter.CapacityBarCompact {
			barFields = append(barFields, "Size: meter.CapacityBarCompact")
		}
		if item.reference != nil {
			barFields = append(barFields, "Reference: func() *float64 { return &reference }")
			if item.barText != "" {
				barFields = append(barFields, fmt.Sprintf("Text: prop.Str(%q)", item.barText))
			}
		}
		if kind == 7 {
			barFields = append(barFields, fmt.Sprintf("Label: prop.Str(%q)", item.label))
			if item.valueText != "" {
				barFields = append(barFields, fmt.Sprintf("Text: prop.Str(%q)", item.valueText))
			}
			fmt.Fprintf(&b, "meter.CapacityBar(%g, %g, meter.CapacityBarOptions{%s})\n", item.value, item.capacity, strings.Join(barFields, ", "))
		} else {
			component := "ReadingRow"
			if kind == 9 {
				component = "CapacityReading"
			}
			fmt.Fprintf(&b, "meter.%s(%g, %g, meter.%sOptions{Label: prop.Str(%q), ValueText: prop.Str(%q), ", component, item.value, item.capacity, component, item.label, item.valueText)
			if item.labelWidth > 0 {
				fmt.Fprintf(&b, "LabelWidth: %g, ", item.labelWidth)
			}
			if item.valueLabel != "" {
				fmt.Fprintf(&b, "ValueLabel: prop.Str(%q), ", item.valueLabel)
			}
			if item.detail != "" {
				fmt.Fprintf(&b, "Detail: prop.Str(%q), ", item.detail)
			}
			if item.meta != "" {
				fmt.Fprintf(&b, "Meta: prop.Str(%q), ", item.meta)
			}
			fmt.Fprintf(&b, "Bar: meter.CapacityBarOptions{%s}})\n", strings.Join(barFields, ", "))
		}
	}
	return b.String()
}
