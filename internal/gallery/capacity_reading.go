package gallery

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func weeklyCycleUsed(d *usageDemo) float64 {
	if d != nil && d.Added != nil && d.Added.Get() {
		return 98.2
	}
	return 95.8
}

func weeklyCycleReading(locale string, used float64, unknown, showUsed bool) (valueLabel, valueText string) {
	if unknown {
		return usageCopy(locale, "ValueLabel"), ""
	}
	remText := i18n.TextFor(locale, "quotaPoolRemainingTip", map[string]any{"value": fmt.Sprintf("%.1f%%", 100-used)})
	if !showUsed {
		return "", remText
	}
	usedText := i18n.TextFor(locale, "quotaPoolUsedTip", map[string]any{"value": fmt.Sprintf("%.1f%%", used)})
	return usedText + " ·", remText
}

func weeklyReadingMinWidth(label, usedLabel, remText, fontFamily string, labelSize, captionSize float32) float32 {
	if fontFamily == "" {
		fontFamily = theme.Theme(false).Font
	}
	labelW := ui.ShapeText(label, s.Of(s.Font(fontFamily), s.FontSize(labelSize), s.FontWeight(s.Medium)), 0).Width
	usedW := ui.ShapeText(usedLabel, s.Of(s.Font(fontFamily), s.FontSize(captionSize)), 0).Width
	remW := ui.ShapeText(remText, s.Of(s.Font(fontFamily), s.FontSize(labelSize), s.FontWeight(s.Semibold), s.FontFeatures("tnum")), 0).Width
	// The trailing group fits at most 65% of the row and shares it with the label.
	trailing := usedW + theme.SpaceInline + remW + 4
	return max(trailing/0.65, trailing+labelW+theme.SpaceControl)
}

func capacityReadingOptions(index int, d *usageDemo, locale string, weeklyShowUsed bool) []capacityReadingDemoRow {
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
		used := weeklyCycleUsed(d)
		weeklyValueLabel, weeklyValueText := weeklyCycleReading(locale, used, unknown, weeklyShowUsed)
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
				valueLabel: weeklyValueLabel,
				valueText:  weeklyValueText,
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
	ui.DynamicOn(c.Locale, func(locale string) {
		renderCapacityReadingForLocale(index, d, size, availW, locale)
	})
}

func renderCapacityReadingForLocale(index int, d *usageDemo, size ui.Reader[ui.Size], availW float32, locale string) {
	c := ui.Current()
	tokens := theme.TokensOf()
	kind := capacityReadingBaseKind(index)

	var widthMemo *ui.Memo[float32]
	var weeklyShowUsedMemo *ui.Memo[bool]
	if kind == 9 {
		widthMemo = ui.NewMemo(func() float32 {
			if w := size.Get().Width; w > 0 {
				return w
			}
			return availW
		})
		weeklyLabel := usageCopy(locale, "Weekly")
		minWidth := ui.NewMemo(func() float32 {
			tok := tokens.Get()
			usedLabel, remText := weeklyCycleReading(locale, weeklyCycleUsed(d), false, true)
			return weeklyReadingMinWidth(
				weeklyLabel,
				usedLabel,
				remText,
				tok.Typography.UIFont,
				readingRowLabelFontSize(index, tok.Typography),
				tok.Typography.Caption,
			)
		})
		weeklyShowUsedMemo = ui.NewMemo(func() bool { return widthMemo.Get() >= minWidth.Get() })
	}

	var curRows []capacityReadingDemoRow
	rowsVer := memoVersion(func() bool {
		showUsed := true
		if weeklyShowUsedMemo != nil {
			showUsed = weeklyShowUsedMemo.Get()
		}
		curRows = capacityReadingOptions(index, d, locale, showUsed)
		return true
	})
	getRows := func() []capacityReadingDemoRow { rowsVer.Get(); return curRows }
	rowsVer.Peek()
	if kind == 8 {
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
			readValueLabel := func() string { return getRows()[idx].valueLabel }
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
				if !capacityReadingIsSlim(index) {
					readPct := func() string {
						if readUnknown() {
							return "—"
						}
						return fmt.Sprintf("%.0f%%", readVal()/item.capacity*100)
					}
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Baseline), s.Gap(theme.SpaceInline)).Children(func() {
						ui.Text(item.label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontWeight(s.Medium))
						ui.Text(readPct).Style(s.NoShrink(true), s.FontFeatures("tnum"), s.FontWeight(s.Semibold))
						ui.Text(readValueText).Style(s.NoShrink(true), paintutil.Caption(tokens), s.FontFeatures("tnum")).Hidden(readUnknown)
					})
				}
				bar.Label = prop.Str(item.label)
				bar.Text = readValueText
				meter.CapacityBar(readVal, item.capacity, bar)
				if item.reference != nil {
					refLabel := galleryText(locale, "barTarget")
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(refLabel).Style(
							s.SingleLine(true),
							paintutil.Caption(tokens),
						)
					})
				}
			case 9:
				row := meter.CapacityReading(readVal, item.capacity, meter.CapacityReadingOptions{
					Label:      prop.Str(item.label),
					ValueLabel: readValueLabel,
					ValueText:  readValueText,
					Bar:        bar,
				})
				if item.reference != nil && item.capacity > 0 {
					refRatio := float32(*item.reference / item.capacity)
					footerWidth := ui.NewMemo(func() float32 {
						t := tokens.Get().Typography
						font := t.UIFont
						if font == "" {
							font = theme.Theme(false).Font
						}
						attr := s.Of(s.Font(font), s.FontSize(t.Caption), s.FontFeatures("tnum"))
						return c.ShapeText(item.detail, attr, 0).Width + c.ShapeText(item.meta, attr, 0).Width + theme.SpaceControl
					})
					row.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceControl)).Children(func() {
							caption := s.Of(s.MinWidth(0), s.SingleLine(true), s.FontFeatures("tnum"), paintutil.Caption(tokens))
							ui.Text(item.detail).Style(caption, s.Grow(1), s.Basis(0), s.MarginStart(func() float32 {
								w := widthMemo.Get()
								return max(0, min(w*refRatio, w-footerWidth.Get()))
							})).Tooltip(prop.Str(item.detail))
							ui.Text(item.meta).Style(caption, s.Shrink(1), s.MaxWidth(s.Percent(45)), s.TextAlign(s.End)).Tooltip(prop.Str(item.meta))
						})
					})
				}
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
