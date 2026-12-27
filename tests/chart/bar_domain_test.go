package chart_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBarChartExtremeDomainClip(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "x", Label: "Day"}}, Series: []chart.BarChartSeries{{ID: "a", Label: "Count", Values: []float64{1e100}}}}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Count"), HideLegend: true, Range: staticRange(&chart.LineChartRange{Min: 0, Max: 1}), FormatValue: func(float64) string { return "large" }})
	}, 500, 400)
	if m, ok := tt.AccessNamed("Day, Count: large"); !ok || m.Bounds.H < 100 {
		t.Fatalf("clipped mark %v, found %v", m.Bounds, ok)
	}
}
