package chart_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBarChartNilStateSafeNoOp(t *testing.T) {
	var s *chart.BarChartState
	if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
		t.Fatalf("nil Replace returned error: %v", err)
	}
	if s.InspectedID() != "" || s.Inspect("a") || s.SetSeriesVisible("s", false) || s.SeriesVisible("s") {
		t.Fatal("nil BarChartState methods should return zero/false")
	}
	if col := s.SeriesColor(nil, "s"); col != (style.Color{}) {
		t.Fatalf("nil SeriesColor = %+v, want zero", col)
	}

	var el ui.Element
	tt := newPlotTester(t, func() {
		el = chart.BarChart(nil, chart.BarChartOptions{Label: prop.Str("Bars")})
	}, 320, 200)
	tt.Frame()
	if el.Valid() {
		t.Fatal("nil BarChart state should return zero Element")
	}
}
