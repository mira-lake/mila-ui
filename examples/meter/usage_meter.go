// Package meterexamples contains canonical, compilable Mila UI meter usage examples.
package meterexamples

import (
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// UsageMeter01 demonstrates a basic workspace storage usage meter.
//
//mila:example UsageMeter-01
func UsageMeter01() {
	meter.UsageMeter(12.4, 20, meter.UsageMeterOptions{
		Label: prop.Str("Workspace storage"),
		Unit:  prop.Str("GB"),
	})
}

// UsageMeter02 demonstrates a segmented usage meter with category breakdown inspection.
//
//mila:example UsageMeter-02
func UsageMeter02() {
	meter.UsageMeter(12.4, 20, meter.UsageMeterOptions{
		Label: prop.Str("Workspace storage"),
		Unit:  prop.Str("GB"),
		Segments: func() []meter.UsageSegment {
			return []meter.UsageSegment{
				{ID: "docs", Label: "Documents", Value: 4.2},
				{ID: "photos", Label: "Images and media", Value: 6.1},
				{ID: "backup", Label: "Backups", Value: 2.1},
			}
		},
	})
}

// UsageMeter03 demonstrates a compact segmented usage meter for narrow surfaces.
//
//mila:example UsageMeter-03
func UsageMeter03() {
	meter.UsageMeter(12.4, 20, meter.UsageMeterOptions{
		Label:   prop.Str("Workspace storage"),
		Unit:    prop.Str("GB"),
		Compact: true,
		Segments: func() []meter.UsageSegment {
			return []meter.UsageSegment{
				{ID: "docs", Label: "Documents", Value: 4.2},
				{ID: "photos", Label: "Images and media", Value: 6.1},
				{ID: "backup", Label: "Backups", Value: 2.1},
			}
		},
	})
}

// UsageMeter04 demonstrates a usage meter in its near-limit warning band.
//
//mila:example UsageMeter-04
func UsageMeter04() {
	meter.UsageMeter(18.6, 20, meter.UsageMeterOptions{
		Label: prop.Str("Workspace storage"),
		Unit:  prop.Str("GB"),
	})
}

// UsageMeter05 demonstrates a segmented usage meter exceeding its allowance.
//
//mila:example UsageMeter-05
func UsageMeter05() {
	meter.UsageMeter(12.4, 10, meter.UsageMeterOptions{
		Label: prop.Str("Workspace storage"),
		Unit:  prop.Str("GB"),
		Segments: func() []meter.UsageSegment {
			return []meter.UsageSegment{
				{ID: "docs", Label: "Documents", Value: 4.2},
				{ID: "photos", Label: "Images and media", Value: 6.1},
				{ID: "backup", Label: "Backups", Value: 2.1},
			}
		},
	})
}

// UsageMeter06 demonstrates an unknown usage reading without fabricating zero.
//
//mila:example UsageMeter-06
func UsageMeter06() {
	meter.UsageMeter(0, 20, meter.UsageMeterOptions{
		Label:   prop.Str("Workspace storage"),
		Unit:    prop.Str("GB"),
		Unknown: prop.True,
	})
}
