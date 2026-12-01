package theme_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestZoomLevelsAndStepZoom(t *testing.T) {
	wantLevels := [5]float32{0.85, 1.0, 1.10, 1.25, 1.50}
	gotLevels := theme.ZoomLevels()
	if gotLevels != wantLevels {
		t.Fatalf("ZoomLevels() = %v, want %v", gotLevels, wantLevels)
	}
	// Mutating the returned array must not affect subsequent calls.
	gotLevels[0] = 99
	if theme.ZoomLevels() != wantLevels {
		t.Fatalf("ZoomLevels() mutated library stops: %v", theme.ZoomLevels())
	}

	// Stepping up from lowest to highest, clamping cleanly at the ceiling.
	z := wantLevels[0]
	for i := 1; i < len(wantLevels); i++ {
		z = theme.StepZoom(z, 1)
		if z != wantLevels[i] {
			t.Fatalf("step up #%d = %v, want %v", i, z, wantLevels[i])
		}
	}
	if z := theme.StepZoom(1.50, 1); z != 1.50 {
		t.Fatalf("step up above max = %v, want 1.50", z)
	}

	// Stepping down from highest to lowest, clamping cleanly at the floor.
	z = wantLevels[len(wantLevels)-1]
	for i := len(wantLevels) - 2; i >= 0; i-- {
		z = theme.StepZoom(z, -1)
		if z != wantLevels[i] {
			t.Fatalf("step down to idx %d = %v, want %v", i, z, wantLevels[i])
		}
	}
	if z := theme.StepZoom(0.85, -1); z != 0.85 {
		t.Fatalf("step down below min = %v, want 0.85", z)
	}

	// Guard against floating-point drift, intermediate values, and invalid inputs.
	cases := []struct {
		name    string
		current float32
		dir     int
		want    float32
	}{
		{"drift-up-1.10-high", 1.1000001, 1, 1.25},
		{"drift-up-1.10-low", 1.0999999, 1, 1.25},
		{"drift-down-1.10-high", 1.1000001, -1, 1.0},
		{"drift-down-1.10-low", 1.0999999, -1, 1.0},
		{"between-up", 0.90, 1, 1.0},
		{"between-down", 1.15, -1, 1.10},
		{"below-min-up", 0.50, 1, 0.85},
		{"below-min-down", 0.50, -1, 0.85},
		{"above-max-up", 2.50, 1, 1.50},
		{"above-max-down", 2.50, -1, 1.50},
		{"snap-exact", 1.25, 0, 1.25},
		{"snap-drift", 1.2500001, 0, 1.25},
		{"snap-between", 0.90, 0, 0.85},
		{"snap-below-min", 0.40, 0, 0.85},
		{"snap-above-max", 3.00, 0, 1.50},
		{"snap-max-float32", math.MaxFloat32, 0, 1.50},
		{"snap-smallest-nonzero", math.SmallestNonzeroFloat32, 0, 0.85},
		{"up-max-float32", math.MaxFloat32, 1, 1.50},
		{"down-smallest-nonzero", math.SmallestNonzeroFloat32, -1, 0.85},
		{"zero-up", 0, 1, 1.10},
		{"zero-down", 0, -1, 0.85},
		{"zero-snap", 0, 0, 1.0},
		{"neg-up", -1.2, 1, 1.10},
		{"nan-up", float32(math.NaN()), 1, 1.10},
		{"nan-down", float32(math.NaN()), -1, 0.85},
		{"nan-snap", float32(math.NaN()), 0, 1.0},
		{"posinf-up", float32(math.Inf(1)), 1, 1.10},
		{"neginf-down", float32(math.Inf(-1)), -1, 0.85},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := theme.StepZoom(tc.current, tc.dir); got != tc.want {
				t.Fatalf("StepZoom(%v, %d) = %v, want %v", tc.current, tc.dir, got, tc.want)
			}
		})
	}
}
