package meterexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityBar01 demonstrates a regular single-metric capacity bar with an always-visible reading.
//
//mila:example CapacityBar-01
func CapacityBar01() {
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Baseline), style.Gap(theme.SpaceInline)).Children(func() {
			ui.Text("Workspace storage").Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontWeight(style.Medium))
			ui.Text("62%").Style(style.NoShrink(true), style.FontFeatures("tnum"), style.FontWeight(style.Semibold))
			ui.Text("62 / 100 GB").Style(style.NoShrink(true), theme.TextRoleStyle(theme.TextCaption), style.TextColor(func() style.Color { return tokens.Get().Text.Tertiary }), style.FontFeatures("tnum"))
		})
		meter.CapacityBar(62, 100, meter.CapacityBarOptions{
			Label: prop.Str("Workspace storage"),
			Text:  prop.Str("62 / 100 GB"),
		})
	})
}

// CapacityBar02 demonstrates a slim capacity bar with a host-supplied reference mark.
//
//mila:example CapacityBar-02
func CapacityBar02() {
	var reference float64 = 50 // Host-supplied reference mark.
	meter.CapacityBar(62, 100, meter.CapacityBarOptions{
		Size:      meter.CapacityBarCompact,
		Reference: func() *float64 { return &reference },
		Label:     prop.Str("Workspace storage"),
		Text:      prop.Str("62 / 100 GB"),
	})
}

// ReadingRow01 demonstrates aligned regular reading rows including zero and overage values.
//
//mila:example ReadingRow-01
func ReadingRow01() {
	meter.ReadingRow(62, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Workspace storage"),
		ValueText:  prop.Str("62 / 100 GB"),
		LabelWidth: 140,
	})
	meter.ReadingRow(0, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Archive"),
		ValueText:  prop.Str("0 / 100 GB"),
		LabelWidth: 140,
	})
	meter.ReadingRow(112, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Media library"),
		ValueText:  prop.Str("112 / 100 GB"),
		LabelWidth: 140,
	})
}

// ReadingRow02 demonstrates aligned slim reading rows with compact capacity bars.
//
//mila:example ReadingRow-02
func ReadingRow02() {
	meter.ReadingRow(62, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Workspace storage"),
		ValueText:  prop.Str("62 / 100 GB"),
		LabelWidth: 118,
		Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
	})
	meter.ReadingRow(0, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Archive"),
		ValueText:  prop.Str("0 / 100 GB"),
		LabelWidth: 118,
		Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
	})
	meter.ReadingRow(112, 100, meter.ReadingRowOptions{
		Label:      prop.Str("Media library"),
		ValueText:  prop.Str("112 / 100 GB"),
		LabelWidth: 118,
		Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
	})
}

// ReadingRow03 demonstrates regular cycle meters with an optional elapsed-cycle reference mark.
//
//mila:example ReadingRow-03
func ReadingRow03() {
	meter.CapacityReading(39, 100, meter.CapacityReadingOptions{
		Label:      prop.Str("Primary"),
		ValueText:  prop.Str("61%"),
		ValueLabel: prop.Str("Left"),
	})
	var reference float64 = 30 // Host-supplied reference mark.
	meter.CapacityReading(95.8, 100, meter.CapacityReadingOptions{
		Label:      prop.Str("Weekly"),
		ValueText:  prop.Str("4.2%"),
		ValueLabel: prop.Str("Left"),
		Detail:     prop.Str("30% of 7d cycle elapsed"),
		Meta:       prop.Str("4.9d"),
		Bar: meter.CapacityBarOptions{
			Reference: func() *float64 { return &reference },
			Text:      prop.Str("Fill: consumed · mark: 30% of 7d cycle elapsed.\nWeekly resets in 4.9d; primary cycle unknown, no mark."),
		},
	})
}

// ReadingRow04 demonstrates slim cycle meters with compact bars and reference marks.
//
//mila:example ReadingRow-04
func ReadingRow04() {
	meter.CapacityReading(39, 100, meter.CapacityReadingOptions{
		Label:      prop.Str("Primary"),
		ValueText:  prop.Str("61%"),
		ValueLabel: prop.Str("Left"),
		Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
	})
	var reference float64 = 30 // Host-supplied reference mark.
	meter.CapacityReading(95.8, 100, meter.CapacityReadingOptions{
		Label:      prop.Str("Weekly"),
		ValueText:  prop.Str("4.2%"),
		ValueLabel: prop.Str("Left"),
		Detail:     prop.Str("30% of 7d cycle elapsed"),
		Meta:       prop.Str("4.9d"),
		Bar: meter.CapacityBarOptions{
			Size:      meter.CapacityBarCompact,
			Reference: func() *float64 { return &reference },
			Text:      prop.Str("Fill: consumed · mark: 30% of 7d cycle elapsed.\nWeekly resets in 4.9d; primary cycle unknown, no mark."),
		},
	})
}

// CapacityBar03 draws a forecast total on the observation's scale.
//
//mila:example CapacityBar-03
func CapacityBar03() {
	projected := 82.0
	meter.CapacityBar(54, 100, meter.CapacityBarOptions{
		Comparison: true,
		Label:      prop.Str("Storage"),
		Text:       prop.Str("54 GB used, 82 GB projected"),
		Projection: func() *float64 { return &projected },
	})
}

// ReadingRow05 keeps remaining capacity and reset time separately aligned.
//
//mila:example ReadingRow-05
func ReadingRow05() {
	elapsed := 40.0
	meter.ReadingRow(65, 100, meter.ReadingRowOptions{
		Label: prop.Str("Weekly"), ValueLabel: prop.Str("Left"), ValueText: prop.Str("35%"),
		Meta: prop.Str("Resets in 4d"), MetaWidth: 112,
		Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact,
			Reference: func() *float64 { return &elapsed }, Text: prop.Str("Elapsed 40%")},
	})
}

// ReadingRow06 gives the bar full row width with quiet header readings and a shared legend.
//
//mila:example ReadingRow-06
func ReadingRow06() {
	tokens := theme.TokensOf()
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
		meter.CapacityLegend(meter.CapacityLegendOptions{
			Fill:  prop.Str("Used"),
			Color: func() style.Color { return tokens.Get().Text.Secondary },
		})
		meter.CapacityLegend(meter.CapacityLegendOptions{
			Fill:      prop.Str("Near limit (≤10% left)"),
			Reference: prop.Str("Elapsed"),
			Color:     func() style.Color { return tokens.Get().Status.Warning.Mark },
		})
	})
	primary, weekly := 60.0, 43.0
	meter.ReadingRow(54, 100, meter.ReadingRowOptions{
		Stacked: true, Label: prop.Str("Primary"),
		ValueLabel: prop.Str("Left"), ValueText: prop.Str("46%"),
		Meta: prop.Str("2h 15m"), MetaWidth: 76,
		Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact,
			Color:     func() style.Color { return tokens.Get().Text.Secondary },
			Reference: func() *float64 { return &primary }, TextIncludesValue: true, Text: prop.Str("54% used, 60% elapsed")},
	})
	meter.ReadingRow(93, 100, meter.ReadingRowOptions{
		Stacked: true, Label: prop.Str("Weekly"),
		ValueLabel: prop.Str("Left"), ValueText: prop.Str("7%"),
		ValueColor: func() style.Color { return tokens.Get().Status.Warning.Text },
		Meta:       prop.Str("4d 6h"), MetaWidth: 76,
		Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact,
			Color:     func() style.Color { return tokens.Get().Status.Warning.Mark },
			Reference: func() *float64 { return &weekly }, TextIncludesValue: true, Text: prop.Str("93% used, 43% elapsed")},
	})
}

// BarStrip01 demonstrates a selectable vertical-bar strip sharing one scale across buckets.
//
//mila:example BarStrip-01
func BarStrip01(selected *ui.Signal[string]) {
	meter.BarStrip([]meter.BarStripItem{
		{ID: "w1", Label: "11/24", ValueText: "18.4×", Value: 18.4},
		{ID: "w2", Label: "12/01", ValueText: "29.1×", Value: 29.1},
		{ID: "w3", Label: "12/08", ValueText: "9.0×", Value: 9.0},
		{ID: "current", Label: "Current", ValueText: "21.6×", Value: 21.6, Projection: 36.0},
	}, meter.BarStripOptions{
		Label:      prop.Str("Period comparison"),
		SelectedID: selected.Get,
		OnSelect:   selected.Set,
	})
}
