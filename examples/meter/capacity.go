package meterexamples

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/meter"
)

// CapacityBar01 demonstrates a regular single-metric capacity bar.
//
//mila:example CapacityBar-01
func CapacityBar01() {
	meter.CapacityBar(62, 100, meter.CapacityBarOptions{
		Label: prop.Str("Workspace storage"),
		Text:  prop.Str("62 / 100 GB"),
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
			Reference: func() *float64 { return &elapsed }, Text: prop.Str("65% used, 40% elapsed")},
	})
}

// ReadingRow06 keeps the track and reading aligned below variable headings.
//
//mila:example ReadingRow-06
func ReadingRow06() {
	meter.CapacityLegend(meter.CapacityLegendOptions{
		Fill: prop.Str("Used"), Reference: prop.Str("Elapsed"),
	})
	primary, weekly := 60.0, 43.0
	meter.ReadingRow(54, 100, meter.ReadingRowOptions{
		Stacked: true, Label: prop.Str("Primary"),
		ValueLabel: prop.Str("Left"), ValueText: prop.Str("46%"), Meta: prop.Str("Resets in 2h"),
		Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact,
			Reference: func() *float64 { return &primary }, TextIncludesValue: true, Text: prop.Str("54% used, 60% elapsed")},
	})
	meter.ReadingRow(33, 100, meter.ReadingRowOptions{
		Stacked: true, Label: prop.Str("Weekly"),
		ValueLabel: prop.Str("Left"), ValueText: prop.Str("67%"), Meta: prop.Str("Resets in 4d"),
		Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact,
			Reference: func() *float64 { return &weekly }, TextIncludesValue: true, Text: prop.Str("33% used, 43% elapsed")},
	})
}
