package chart_test

import (
	"github.com/mira-lake/mila-ui/ui/chart"
	"math"
	"testing"
)

func areaTestData() chart.AreaChartSnapshot {
	return chart.AreaChartSnapshot{Points: []chart.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}, {ID: "c", X: 2}}, Series: []chart.AreaChartSeries{{ID: "a", Label: "A", Values: []float64{10, 0, math.NaN()}}, {ID: "b", Label: "B", Values: []float64{30, 0, 5}}}}
}
func TestAreaChartCompositionAndMissingDenominator(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(areaTestData()); err != nil {
		t.Fatal(err)
	}
	g := s.Geometry(chart.AreaNormalized)
	if !g.Valid || g.High[0][0] != .25 || g.Low[1][0] != .25 || g.High[1][0] != 1 {
		t.Fatal("incorrect composition", g.High, g.Low)
	}
	if g.Total[1] != 0 || g.High[1][1] != 0 || !g.Complete[1] {
		t.Fatal("zero became missing or 100 percent")
	}
	if g.Complete[2] || !math.IsNaN(g.High[1][2]) {
		t.Fatal("missing component became zero")
	}
	if s.Geometry(chart.AreaNormalized) != g {
		t.Fatal("unchanged geometry was recomputed")
	}
	s.Inspect("a")
	if s.Geometry(chart.AreaNormalized) != g {
		t.Fatal("inspection invalidated data derivation")
	}
	s.SetSeriesVisible("a", false)
	hidden := s.Geometry(chart.AreaNormalized)
	if hidden == g || hidden.High[1][0] != 1 || !hidden.Complete[2] || hidden.High[1][2] != 1 || hidden.Total[2] != 5 {
		t.Fatal("hidden component remained in denominator or coverage")
	}
	s.SetSeriesVisible("a", true)
	if s.Geometry(chart.AreaNormalized).Complete[2] {
		t.Fatal("restoring missing series invented coverage")
	}
}
func TestAreaChartPositiveAndNegativeStacks(t *testing.T) {
	var s chart.AreaChartState
	data := chart.AreaChartSnapshot{Points: []chart.AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}}, Series: []chart.AreaChartSeries{{ID: "a", Values: []float64{4, -4}}, {ID: "b", Values: []float64{6, -6}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	g := s.Geometry(chart.AreaStacked)
	if g.High[1][0] != 10 || g.Low[1][0] != 4 || g.High[1][1] != -10 || g.Low[1][1] != -4 || g.Total[1] != -10 {
		t.Fatal("signed stack boundary or total incorrect", g)
	}
	if s.Geometry(chart.AreaNormalized).Valid {
		t.Fatal("negative composition was silently normalized")
	}
	s.SetSeriesVisible("a", false)
	s.SetSeriesVisible("b", false)
	if !s.Geometry(chart.AreaNormalized).Valid {
		t.Fatal("hidden invalid values block an empty composition")
	}
	replacement := areaTestData()
	if err := s.Replace(replacement); err != nil {
		t.Fatal(err)
	}
	if s.HasCachedGeometry() {
		t.Fatal("replacement retained obsolete area geometry")
	}
}
