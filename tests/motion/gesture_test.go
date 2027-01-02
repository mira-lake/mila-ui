package motion_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestDragSamplesReleaseWindows(t *testing.T) {
	at := time.Unix(0, 0)
	const span = 100 * time.Millisecond
	var samples motion.DragSamples
	samples.Move(at.Add(-span-time.Nanosecond), 100)
	samples.Move(at.Add(-span), 10)
	samples.Move(at, 0)
	// A duplicate release or invalid point must not extend the fling.
	rest := at.Add(50 * time.Millisecond)
	samples.Move(rest, 0)
	samples.Move(rest, float32(math.NaN()))
	if v := samples.FlingVelocity(rest); v != -100 {
		t.Fatalf("fling after 50ms = %v, want -100", v)
	}
	if v := samples.FlingVelocity(rest.Add(time.Nanosecond)); v != 0 {
		t.Fatalf("fling after rest = %v, want 0", v)
	}
	if dy, dt := samples.Travel(at.Add(span)); dy != -10 || dt != .1 {
		t.Fatalf("travel at 100ms = (%v, %v), want (-10, 0.1)", dy, dt)
	}
	if dy, dt := samples.Travel(at.Add(span + time.Nanosecond)); dy != 0 || dt != 0 {
		t.Fatalf("stale travel = (%v, %v)", dy, dt)
	}
}

func TestDragSamplesContinuous(t *testing.T) {
	var samples motion.DragSamples
	at := time.Unix(0, 0)
	for i := range 12 {
		if delta := samples.Push(at.Add(time.Duration(i)*time.Millisecond), float32(i)); delta != float32(min(i, 1)) {
			t.Fatalf("sample %d displacement = %v", i, delta)
		}
	}
	at = at.Add(12 * time.Millisecond)
	samples.Push(at, 11)
	if dy, dt := samples.Travel(at); dy != 6 || dt != .007 {
		t.Fatalf("last eight samples including rest = (%v, %v), want (6, 0.007)", dy, dt)
	}
	samples = motion.DragSamples{}
	samples.Push(at, 1)
	samples.Push(at, 3)
	if v := samples.FlingVelocity(at); v != 0 {
		t.Fatalf("simultaneous samples gave velocity %v", v)
	}
	at = at.Add(time.Millisecond)
	samples.Move(at, math.MaxFloat32)
	if v := samples.FlingVelocity(at); v != 0 {
		t.Fatalf("overflowing fling velocity = %v, want 0", v)
	}
}

func TestDragSamplesPushIgnoresNonFinite(t *testing.T) {
	var samples motion.DragSamples
	at := time.Unix(0, 0)
	if d := samples.Push(at, 10); d != 0 {
		t.Fatalf("first Push delta = %v, want 0", d)
	}
	at = at.Add(20 * time.Millisecond)
	if d := samples.Push(at, 30); d != 20 {
		t.Fatalf("second Push delta = %v, want 20", d)
	}

	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if d := samples.Push(at.Add(5*time.Millisecond), bad); d != 0 {
			t.Fatalf("Push(%v) = %v, want 0", bad, d)
		}
	}
	if dy, dt := samples.Travel(at); dy != 20 || dt != 0.02 {
		t.Fatalf("Travel after non-finite Push = (%v, %v), want (20, 0.02)", dy, dt)
	}
	if v := samples.FlingVelocity(at); v != 1000 {
		t.Fatalf("FlingVelocity after non-finite Push = %v, want 1000", v)
	}

	// Opposite extreme finite values must not produce non-finite displacement.
	var wide motion.DragSamples
	t0 := time.Unix(0, 0)
	wide.Push(t0, -math.MaxFloat32)
	if d := wide.Push(t0.Add(10*time.Millisecond), math.MaxFloat32); math.IsInf(float64(d), 0) || math.IsNaN(float64(d)) {
		t.Fatalf("extreme Push delta = %v, want finite", d)
	}
	if dy, _ := wide.Travel(t0.Add(10 * time.Millisecond)); math.IsInf(float64(dy), 0) || math.IsNaN(float64(dy)) {
		t.Fatalf("extreme Travel displacement = %v, want finite", dy)
	}
}

func TestDisclosureAnimations(t *testing.T) {
	reveal, turn := motion.DisclosureReveal(), motion.DisclosureTurn()
	if reveal.Duration != 200*time.Millisecond || turn.Duration != 150*time.Millisecond {
		t.Fatalf("reveal and turn durations = %v and %v", reveal.Duration, turn.Duration)
	}
	for _, a := range []ui.Animation{reveal, turn} {
		if a.Ease == nil || a.Ease(.5) != ui.EaseOut(.5) {
			t.Fatal("disclosure lost ease-out")
		}
	}
	spring := motion.DisclosureTurnSpring().Spring
	if spring.Duration != 170*time.Millisecond || spring.Bounce != .3 || spring.Precision != .005 {
		t.Fatalf("disclosure spring = %+v", spring)
	}
}
