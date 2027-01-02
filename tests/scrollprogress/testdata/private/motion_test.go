package scrollprogress

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestScalarSpringCriticallyDampedOvershootFreeAndGuardsNonFinite(t *testing.T) {
	var sp scalarSpring
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	v, moving := sp.sample(t0, 0, springOmega, false)
	if v != 0 || moving {
		t.Fatalf("initial sample = (%v, %t), want (0, false)", v, moving)
	}

	// Step toward 0.8 in 16ms increments: must stay monotonic and never overshoot.
	prev := float32(0)
	now := t0
	settled := false
	for i := range 60 {
		now = now.Add(16 * time.Millisecond)
		v, moving = sp.sample(now, 0.8, springOmega, false)
		if v < prev-1e-6 || v > 0.8+1e-6 {
			t.Fatalf("step %d: non-monotonic or overshoot: prev=%v cur=%v", i, prev, v)
		}
		prev = v
		if !moving {
			settled = true
			break
		}
	}
	if !settled || v != 0.8 {
		t.Fatalf("spring did not settle to 0.8: settled=%t v=%v", settled, v)
	}

	// Non-finite goals clamp safely to 0 without NaN poisoning.
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		v, _ = sp.sample(now.Add(16*time.Millisecond), bad, springOmega, true)
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 || v > 1 {
			t.Fatalf("non-finite goal %v produced invalid value %v", bad, v)
		}
	}
}

func TestGeometryAndScrubFractionNonFiniteGuards(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	if _, ok := scrubFraction(10, 10, ui.Rect{W: 0, H: 100}, Top, false); ok {
		t.Fatal("zero-width horizontal scrub unexpectedly succeeded")
	}
	if _, ok := scrubFraction(10, 10, ui.Rect{W: 100, H: 0}, Right, false); ok {
		t.Fatal("zero-height vertical scrub unexpectedly succeeded")
	}
	if _, ok := scrubFraction(10, 10, ui.Rect{W: nan, H: inf}, Top, false); ok {
		t.Fatal("non-finite horizontal bounds unexpectedly succeeded")
	}
	if f, ok := scrubFraction(50, 4, ui.Rect{W: 200, H: 10}, Top, true); !ok || math.Abs(float64(f-0.75)) > 1e-5 {
		t.Fatalf("RTL scrubFraction = (%v, %t), want (0.75, true)", f, ok)
	}
	if f, ok := scrubFraction(nan, 4, ui.Rect{W: 200, H: 10}, Top, false); ok || f != 0 {
		t.Fatalf("NaN pointer X gave (%v, %t), want (0, false)", f, ok)
	}
	if f, ok := scrubFraction(inf, 4, ui.Rect{W: 200, H: 10}, Top, false); ok || f != 0 {
		t.Fatalf("+Inf pointer X gave (%v, %t), want (0, false)", f, ok)
	}
	if f, ok := scrubFraction(10, nan, ui.Rect{W: 10, H: 200}, Right, false); ok || f != 0 {
		t.Fatalf("NaN pointer Y gave (%v, %t), want (0, false)", f, ok)
	}
	if got := finiteClamped(nan, DefaultBarThickness, minBarThickness, maxBarThickness); got != DefaultBarThickness {
		t.Fatalf("finiteClamped(NaN) = %v, want %v", got, DefaultBarThickness)
	}
	if got := finiteClamped(inf, DefaultBarThickness, minBarThickness, maxBarThickness); got != DefaultBarThickness {
		t.Fatalf("finiteClamped(+Inf) = %v, want %v", got, DefaultBarThickness)
	}
}
