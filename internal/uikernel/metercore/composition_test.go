package metercore

import (
	"math"
	"testing"
)

func TestComposition(t *testing.T) {
	for _, tc := range []struct {
		total float64
		parts []float64
		want  bool
	}{
		{8, nil, true}, {8, []float64{2, 4}, true}, {8, []float64{2, 6}, true}, {8, []float64{3, 6}, false},
		{0, nil, false}, {math.NaN(), nil, false}, {math.Inf(1), nil, false}, {8, []float64{-1}, false},
		{8, []float64{math.NaN()}, false}, {8, []float64{math.Inf(1)}, false}, {math.MaxFloat64, []float64{math.MaxFloat64, math.MaxFloat64}, false},
	} {
		if got := ValidComposition(tc.total, len(tc.parts), func(i int) float64 { return tc.parts[i] }); got != tc.want {
			t.Errorf("capacity %v, parts %v: %v", tc.total, tc.parts, got)
		}
	}
	if Percent(2, 8) != 25 || Percent(0, 8) != 0 {
		t.Error("capacity percent")
	}
}
