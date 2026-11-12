package mila

import (
	"math"
	"testing"
)

func areaTestData() AreaChartSnapshot {
	return AreaChartSnapshot{Points: []AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}, {ID: "c", X: 2}}, Series: []AreaChartSeries{{ID: "a", Label: "A", Values: []float64{10, 0, math.NaN()}}, {ID: "b", Label: "B", Values: []float64{30, 0, 5}}}}
}
func TestAreaChartCompositionAndMissingDenominator(t *testing.T) {
	var s AreaChartState
	if err := s.Replace(areaTestData()); err != nil {
		t.Fatal(err)
	}
	g := s.areaGeometry(AreaNormalized)
	if !g.valid || g.high[0][0] != .25 || g.low[1][0] != .25 || g.high[1][0] != 1 {
		t.Fatal("incorrect composition", g.high, g.low)
	}
	if g.total[1] != 0 || g.high[1][1] != 0 || !g.complete[1] {
		t.Fatal("zero became missing or 100 percent")
	}
	if g.complete[2] || !math.IsNaN(g.high[1][2]) {
		t.Fatal("missing component became zero")
	}
	if s.areaGeometry(AreaNormalized) != g {
		t.Fatal("unchanged geometry was recomputed")
	}
	s.Inspect("a")
	if s.areaGeometry(AreaNormalized) != g {
		t.Fatal("inspection invalidated data derivation")
	}
	s.SetSeriesVisible("a", false)
	hidden := s.areaGeometry(AreaNormalized)
	if hidden == g || hidden.high[1][0] != 1 || !hidden.complete[2] || hidden.high[1][2] != 1 || hidden.total[2] != 5 {
		t.Fatal("hidden component remained in denominator or coverage")
	}
	s.SetSeriesVisible("a", true)
	if s.areaGeometry(AreaNormalized).complete[2] {
		t.Fatal("restoring missing series invented coverage")
	}
}
func TestAreaChartPositiveAndNegativeStacks(t *testing.T) {
	var s AreaChartState
	data := AreaChartSnapshot{Points: []AreaChartPoint{{ID: "a", X: 0}, {ID: "b", X: 1}}, Series: []AreaChartSeries{{ID: "a", Values: []float64{4, -4}}, {ID: "b", Values: []float64{6, -6}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	g := s.areaGeometry(AreaStacked)
	if g.high[1][0] != 10 || g.low[1][0] != 4 || g.high[1][1] != -10 || g.low[1][1] != -4 || g.total[1] != -10 {
		t.Fatal("signed stack boundary or total incorrect", g)
	}
	if s.areaGeometry(AreaNormalized).valid {
		t.Fatal("negative composition was silently normalized")
	}
	s.SetSeriesVisible("a", false)
	s.SetSeriesVisible("b", false)
	if !s.areaGeometry(AreaNormalized).valid {
		t.Fatal("hidden invalid values block an empty composition")
	}
	replacement := areaTestData()
	if err := s.Replace(replacement); err != nil {
		t.Fatal(err)
	}
	if s.area != nil {
		t.Fatal("replacement retained obsolete area geometry")
	}
}
