package splitcore

import (
	"math"
	"testing"
)

func TestScalarEdgeGuards(t *testing.T) {
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))

	if got := clampFloat64To32(math.NaN()); got != 0 {
		t.Fatalf("clampFloat64To32(NaN) = %v, want 0", got)
	}
	if got := clampFloat64To32(1e100); got != math.MaxFloat32 {
		t.Fatalf("clampFloat64To32(+1e100) = %v, want MaxFloat32", got)
	}
	if got := clampFloat64To32(-1e100); got != -math.MaxFloat32 {
		t.Fatalf("clampFloat64To32(-1e100) = %v, want -MaxFloat32", got)
	}

	if got := clampFloat32(50, nan32, 100); got != 50 {
		t.Fatalf("clampFloat32 non-finite lo = %v, want 50", got)
	}
	if got := clampFloat32(50, 10, nan32); got != 10 {
		t.Fatalf("clampFloat32 non-finite hi = %v, want 10", got)
	}
	if got := clampFloat32(50, 80, 20); got != 80 {
		t.Fatalf("clampFloat32 hi<lo = %v, want 80", got)
	}
	if got := clampFloat32(nan32, 10, 80); got != 10 {
		t.Fatalf("clampFloat32 NaN = %v, want 10", got)
	}
	if got := clampFloat32(posInf32, 10, 80); got != 80 {
		t.Fatalf("clampFloat32 +Inf = %v, want 80", got)
	}
	if got := clampFloat32(negInf32, 10, 80); got != 10 {
		t.Fatalf("clampFloat32 -Inf = %v, want 10", got)
	}

	if got := lerpFloat32(nan32, posInf32, 0.5); got != 0 {
		t.Fatalf("lerpFloat32 non-finite endpoints = %v, want 0", got)
	}
	if got := lerpFloat32(10, 20, nan32); got != 10 {
		t.Fatalf("lerpFloat32 NaN t = %v, want 10", got)
	}
	if got := lerpFloat32(10, 20, 1.5); got != 20 {
		t.Fatalf("lerpFloat32 t>1 = %v, want 20", got)
	}

	if got := revealFraction(nan32, 0, 1); got != 1 {
		t.Fatalf("revealFraction NaN = %v, want 1", got)
	}
	if got := revealFraction(0.5, 1, 1); got != 1 {
		t.Fatalf("revealFraction degenerate span = %v, want 1", got)
	}
	if got := revealFraction(-0.5, 0, 1); got != 0 {
		t.Fatalf("revealFraction below start = %v, want 0", got)
	}
	if got := revealFraction(1.5, 0, 1); got != 1 {
		t.Fatalf("revealFraction past end = %v, want 1", got)
	}
}
