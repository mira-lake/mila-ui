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
