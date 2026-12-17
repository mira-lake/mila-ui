// Package gaugeexamples contains canonical, compilable Mila UI radial gauge usage examples.
package gaugeexamples

import (
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Gauge01 demonstrates a basic percentage ring gauge.
//
//mila:example Gauge-01
func Gauge01() {
	gauge.Gauge(67, gauge.Options{
		Label: prop.Str("Usage percentage"),
	})
}

// Gauge02 demonstrates a radial gauge with semantic threshold bands.
//
//mila:example Gauge-02
func Gauge02() {
	gauge.Gauge(72, gauge.Options{
		Label: prop.Str("Disk usage"),
		Thresholds: func() []gauge.GaugeThreshold {
			return []gauge.GaugeThreshold{
				{From: 0, Tone: gauge.Success, Label: "Plenty of space"},
				{From: 70, Tone: gauge.Warning, Label: "Near the limit"},
				{From: 90, Tone: gauge.Danger, Label: "Almost full"},
				{From: 100, Tone: gauge.Danger, Label: "Full"},
			}
		},
	})
}

// Gauge03 demonstrates a radial gauge with a custom numeric range, unit, and detail caption.
//
//mila:example Gauge-03
func Gauge03() {
	gauge.Gauge(36, gauge.Options{
		Label:  prop.Str("Sensor temperature"),
		Min:    func() float64 { return -20 },
		Max:    func() float64 { return 120 },
		Unit:   prop.Str("°C"),
		Detail: prop.Str("Range −20 to 120°C"),
	})
}

// Gauge04 demonstrates a compact radial gauge with threshold status bands.
//
//mila:example Gauge-04
func Gauge04() {
	gauge.Gauge(67, gauge.Options{
		Label:   prop.Str("Usage percentage"),
		Compact: true,
		Thresholds: func() []gauge.GaugeThreshold {
			return []gauge.GaugeThreshold{
				{From: 0, Tone: gauge.Success, Label: "Plenty of space"},
				{From: 70, Tone: gauge.Warning, Label: "Near the limit"},
				{From: 90, Tone: gauge.Danger, Label: "Almost full"},
				{From: 100, Tone: gauge.Danger, Label: "Full"},
			}
		},
	})
}

// Gauge05 demonstrates an unavailable gauge whose reading is unknown rather than zero.
//
//mila:example Gauge-05
func Gauge05() {
	gauge.Gauge(0, gauge.Options{
		Label:   prop.Str("Usage percentage"),
		Unknown: prop.True,
	})
}
