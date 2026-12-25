// Package sparklineexamples contains canonical, compilable Mila UI sparkline usage examples.
package sparklineexamples

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned state for sparkline examples.
type Model struct {
	Sparkline   chart.SparklineState
	Initialized bool
}

// Sparkline01 demonstrates a metric card sparkline with area fill and delta readout.
//
//mila:example Sparkline-01
func Sparkline01(model *Model) {
	// Retain model.Sparkline on your window or row model outside View.
	// 0 is a true baseline observation; math.NaN() marks a missing sample.
	if !model.Initialized {
		snapshot := chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "r0-s0", Label: "14:00", Value: 46},
				{ID: "r0-s1", Label: "14:04", Value: 48},
				{ID: "r0-s2", Label: "14:08", Value: 45},
				{ID: "r0-s3", Label: "14:12", Value: 51},
				{ID: "r0-s4", Label: "14:16", Value: 53},
				{ID: "r0-s5", Label: "14:20", Value: 49},
				{ID: "r0-s6", Label: "14:24", Value: 54},
				{ID: "r0-s7", Label: "14:28", Value: 52},
				{ID: "r0-s8", Label: "14:32", Value: 56},
				{ID: "r0-s9", Label: "14:36", Value: 55},
				{ID: "r0-s10", Label: "14:40", Value: 59},
				{ID: "r0-s11", Label: "14:44", Value: 57},
				{ID: "r0-s12", Label: "14:48", Value: 61},
				{ID: "r0-s13", Label: "14:52", Value: 58},
			},
		}
		if err := model.Sparkline.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.Sparkline(&model.Sparkline, chart.SparklineOptions{
		Label:       prop.Str("Generation speed"),
		Change:      prop.Str("+11.4%"),
		Unit:        prop.Str("tok/s"),
		Height:      54,
		Tone:        func() chart.SparklineTone { return chart.SparklineSuccess },
		Area:        true,
		IncludeZero: false,
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// Sparkline02 demonstrates a compact inline row sparkline with aligned tabular readout.
//
//mila:example Sparkline-02
func Sparkline02(model *Model) {
	// Retain model.Sparkline on your window or row model outside View.
	// 0 is a true baseline observation; math.NaN() marks a missing sample.
	if !model.Initialized {
		snapshot := chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "row0-s0", Label: "14:00", Value: 48},
				{ID: "row0-s1", Label: "14:05", Value: 51},
				{ID: "row0-s2", Label: "14:10", Value: 49},
				{ID: "row0-s3", Label: "14:15", Value: 54},
				{ID: "row0-s4", Label: "14:20", Value: 57},
				{ID: "row0-s5", Label: "14:25", Value: 55},
				{ID: "row0-s6", Label: "14:30", Value: 60},
				{ID: "row0-s7", Label: "14:35", Value: 62},
				{ID: "row0-s8", Label: "14:40", Value: 59},
				{ID: "row0-s9", Label: "14:45", Value: 64},
			},
		}
		if err := model.Sparkline.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.Sparkline(&model.Sparkline, chart.SparklineOptions{
		Label:        prop.Str("Fast synthesis route"),
		Unit:         prop.Str("tok/s"),
		Inline:       true,
		ShowValue:    true,
		Width:        104,
		Height:       24,
		ReadoutWidth: 104,
		Static:       true,
		Area:         true,
		IncludeZero:  false,
		FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// Sparkline03 demonstrates a compact bar sparkline including an explicit zero observation.
//
//mila:example Sparkline-03
func Sparkline03(model *Model) {
	// Retain model.Sparkline on your window or row model outside View.
	// 0 is a true baseline observation; math.NaN() marks a missing sample.
	if !model.Initialized {
		snapshot := chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "day-s0", Label: "11/01", Value: 112},
				{ID: "day-s1", Label: "11/02", Value: 138},
				{ID: "day-s2", Label: "11/03", Value: 126},
				{ID: "day-s3", Label: "11/04", Value: 164},
				{ID: "day-s4", Label: "11/05", Value: 152},
				{ID: "day-s5", Label: "11/06", Value: 88},
				{ID: "day-s6", Label: "11/07", Value: 0},
				{ID: "day-s7", Label: "11/08", Value: 134},
				{ID: "day-s8", Label: "11/09", Value: 149},
				{ID: "day-s9", Label: "11/10", Value: 172},
				{ID: "day-s10", Label: "11/11", Value: 161},
				{ID: "day-s11", Label: "11/12", Value: 142},
				{ID: "day-s12", Label: "11/13", Value: 96},
				{ID: "day-s13", Label: "11/14", Value: 148},
			},
		}
		if err := model.Sparkline.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.Sparkline(&model.Sparkline, chart.SparklineOptions{
		Label:       prop.Str("Daily token usage"),
		Change:      prop.Str("+8.5% vs prior 14d"),
		Unit:        prop.Str("k tok"),
		Height:      56,
		Kind:        chart.SparklineBar,
		Tone:        func() chart.SparklineTone { return chart.SparklineAccent },
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}
