package meterexamples

import (
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
