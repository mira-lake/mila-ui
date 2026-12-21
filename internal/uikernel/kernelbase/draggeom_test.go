package kernelbase

import (
	"math"
	"testing"
)

func TestClampVelocity(t *testing.T) {
	negZero := float32(math.Copysign(0, -1))
	for _, tc := range []struct {
		name      string
		v, maxAbs float32
		want      float32
	}{
		{"zero", 0, 20, 0},
		{"negative zero", negZero, 20, 0},
		{"within", 12, 20, 12},
		{"negative within", -12, 20, -12},
		{"exact positive bound", 20, 20, 20},
		{"exact negative bound", -20, 20, -20},
		{"positive clamp", 21, 20, 20},
		{"negative clamp", -21, 20, -20},
		{"positive infinity", float32(math.Inf(1)), 20, 20},
		{"negative infinity", float32(math.Inf(-1)), 20, -20},
		{"nan velocity", float32(math.NaN()), 20, 0},
		{"nan velocity infinite bound", float32(math.NaN()), float32(math.Inf(1)), 0},
		{"zero bound", 12, 0, 0},
		{"negative bound", 12, -1, 0},
		{"negative infinity bound", 12, float32(math.Inf(-1)), 0},
		{"nan bound", 12, float32(math.NaN()), 0},
		{"infinite bound positive inf", float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))},
		{"infinite bound negative inf", float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ClampVelocity(tc.v, tc.maxAbs)
			if math.IsNaN(float64(got)) || got != tc.want {
				t.Errorf("ClampVelocity(%v, %v) = %v, want %v", tc.v, tc.maxAbs, got, tc.want)
			}
		})
	}
}
