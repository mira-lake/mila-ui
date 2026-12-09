package uimath_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

func TestAbs32(t *testing.T) {
	negativeZero := float32(math.Copysign(0, -1))
	for _, tc := range []struct {
		name string
		v    float32
		want float32
	}{
		{"positive", 3, 3},
		{"negative", -3, 3},
		{"positive zero", 0, 0},
		{"negative zero", negativeZero, negativeZero},
		{"positive infinity", float32(math.Inf(1)), float32(math.Inf(1))},
		{"negative infinity", float32(math.Inf(-1)), float32(math.Inf(1))},
		{"nan", float32(math.NaN()), float32(math.NaN())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := uimath.Abs32(tc.v)
			if math.Float32bits(got) != math.Float32bits(tc.want) && !(math.IsNaN(float64(got)) && math.IsNaN(float64(tc.want))) {
				t.Fatalf("Abs32(%v) = %v (bits %08x), want %v (bits %08x)", tc.v, got, math.Float32bits(got), tc.want, math.Float32bits(tc.want))
			}
		})
	}
}

func TestIsFinite(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    float64
		want bool
	}{
		{"zero", 0, true},
		{"negative", -2, true},
		{"nan", math.NaN(), false},
		{"positive infinity", math.Inf(1), false},
		{"negative infinity", math.Inf(-1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.IsFinite(tc.v); got != tc.want {
				t.Errorf("IsFinite(%v) = %t, want %t", tc.v, got, tc.want)
			}
			if got := uimath.IsFinite(float32(tc.v)); got != tc.want {
				t.Errorf("IsFinite(float32(%v)) = %t, want %t", tc.v, got, tc.want)
			}
		})
	}
}

func TestFinitePositive(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    float64
		want bool
	}{
		{"positive", 1, true},
		{"zero", 0, false},
		{"negative", -1, false},
		{"nan", math.NaN(), false},
		{"positive infinity", math.Inf(1), false},
		{"negative infinity", math.Inf(-1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.FinitePositive(tc.v); got != tc.want {
				t.Errorf("FinitePositive(%v) = %t, want %t", tc.v, got, tc.want)
			}
		})
	}
}

func TestFinitePositiveOr(t *testing.T) {
	for _, tc := range []struct {
		name        string
		v, fallback float64
		want        float64
	}{
		{"positive", 2, 9, 2},
		{"zero", 0, 9, 9},
		{"negative", -2, 9, 9},
		{"nan", math.NaN(), 9, 9},
		{"positive infinity", math.Inf(1), 9, 9},
		{"negative infinity", math.Inf(-1), 9, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.FinitePositiveOr(tc.v, tc.fallback); got != tc.want {
				t.Errorf("FinitePositiveOr(%v, %v) = %v, want %v", tc.v, tc.fallback, got, tc.want)
			}
		})
	}
}

func TestFiniteNonNegative(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	for _, tc := range []struct {
		name string
		v    float64
		want float64
	}{
		{"positive", 2, 2},
		{"zero", 0, 0},
		{"negative zero", negativeZero, negativeZero},
		{"negative", -2, 0},
		{"nan", math.NaN(), 0},
		{"positive infinity", math.Inf(1), 0},
		{"negative infinity", math.Inf(-1), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := uimath.FiniteNonNegative(tc.v)
			if math.Float64bits(got) != math.Float64bits(tc.want) {
				t.Errorf("FiniteNonNegative(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	for _, tc := range []struct {
		name      string
		v, lo, hi float64
		want      float64
	}{
		{"inside", 2, 0, 4, 2},
		{"below", -1, 0, 4, 0},
		{"above", 5, 0, 4, 4},
		{"nan", math.NaN(), 0, 4, 0},
		{"positive infinity", math.Inf(1), 0, 4, 4},
		{"negative infinity", math.Inf(-1), 0, 4, 0},
		{"reversed bounds", 2, 4, 0, 4},
		{"reversed bounds and nan", math.NaN(), 4, 0, 4},
		{"negative zero", negativeZero, -1, 1, negativeZero},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := uimath.Clamp(tc.v, tc.lo, tc.hi)
			if math.Float64bits(got) != math.Float64bits(tc.want) {
				t.Errorf("Clamp(%v, %v, %v) = %v, want %v", tc.v, tc.lo, tc.hi, got, tc.want)
			}
		})
	}
}

func TestClamp01(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    float64
		want float64
	}{
		{"fraction", .25, .25},
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"one", 1, 1},
		{"above", 2, 1},
		{"nan", math.NaN(), math.NaN()},
		{"positive infinity", math.Inf(1), 1},
		{"negative infinity", math.Inf(-1), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := uimath.Clamp01(tc.v)
			if math.Float64bits(got) != math.Float64bits(tc.want) && !(math.IsNaN(got) && math.IsNaN(tc.want)) {
				t.Errorf("Clamp01(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestClamp01Finite(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    float32
		want float32
	}{
		{"fraction", .25, .25},
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"one", 1, 1},
		{"above", 2, 1},
		{"nan", float32(math.NaN()), 0},
		{"positive infinity", float32(math.Inf(1)), 0},
		{"negative infinity", float32(math.Inf(-1)), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.Clamp01Finite(tc.v); got != tc.want {
				t.Errorf("Clamp01Finite(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestClampPercent(t *testing.T) {
	for _, tc := range []struct {
		name string
		v    float64
		want float64
	}{
		{"fraction", 42.5, 42.5},
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"hundred", 100, 100},
		{"above", 101, 100},
		{"nan", math.NaN(), 0},
		{"positive infinity", math.Inf(1), 0},
		{"negative infinity", math.Inf(-1), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.ClampPercent(tc.v); got != tc.want {
				t.Errorf("ClampPercent(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestFiniteClampedOr(t *testing.T) {
	for _, tc := range []struct {
		name                string
		v, fallback, lo, hi float64
		want                float64
	}{
		{"finite inside", 2, 1, 0, 4, 2},
		{"finite below", -1, 1, 0, 4, 0},
		{"finite above", 5, 1, 0, 4, 4},
		{"nan uses fallback", math.NaN(), 2, 0, 4, 2},
		{"infinity clamps fallback", math.Inf(1), 8, 0, 4, 4},
		{"fallback below", math.NaN(), -1, 0, 4, 0},
		{"reversed bounds", math.NaN(), 2, 4, 0, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := uimath.FiniteClampedOr(tc.v, tc.fallback, tc.lo, tc.hi); got != tc.want {
				t.Errorf("FiniteClampedOr(%v, %v, %v, %v) = %v, want %v", tc.v, tc.fallback, tc.lo, tc.hi, got, tc.want)
			}
		})
	}
}
