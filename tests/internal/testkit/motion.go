package testkit

import (
	"testing"
	"time"
)

const defaultSettleMaxFrames = 120

// MotionPending reports whether h has an active animation, pending frame
// request, or scheduled timer.
func MotionPending(h *Harness) bool {
	return h.MotionPending()
}

// MotionPending reports whether the harness has an active animation, pending
// frame request, or scheduled timer.
func (h *Harness) MotionPending() bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

// AssertIdle fails t if h still has pending frames, animations, or timers.
func AssertIdle(t testing.TB, h *Harness) {
	t.Helper()
	if h.MotionPending() {
		next, ok := h.NextTimer()
		t.Fatalf("testkit: expected idle harness, got animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t)",
			h.Animating(), h.FrameRequested(), h.Timers(), next, ok)
	}
}

// AssertIdle fails the test if the harness still has pending frames,
// animations, or timers. An optional context label is included in failures.
func (h *Harness) AssertIdle(context ...string) {
	h.t.Helper()
	if !h.MotionPending() {
		return
	}
	next, ok := h.NextTimer()
	if len(context) > 0 && context[0] != "" {
		h.t.Fatalf("testkit: %s: expected idle harness, got animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t)",
			context[0], h.Animating(), h.FrameRequested(), h.Timers(), next, ok)
	}
	h.t.Fatalf("testkit: expected idle harness, got animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t)",
		h.Animating(), h.FrameRequested(), h.Timers(), next, ok)
}

// Settle steps at most maxFrames frames while MotionPending(h) reports true,
// failing t if motion or timers have not settled within maxFrames frames.
// A non-positive maxFrames defaults to 120 frames.
func Settle(t testing.TB, h *Harness, maxFrames int) int {
	t.Helper()
	if maxFrames <= 0 {
		maxFrames = defaultSettleMaxFrames
	}
	frames := 0
	for h.MotionPending() {
		if frames >= maxFrames {
			next, ok := h.NextTimer()
			t.Fatalf("testkit: motion did not settle within %d frame(s) (animating=%t frameRequested=%t timers=%d nextTimer=(%v,%t))",
				maxFrames, h.Animating(), h.FrameRequested(), h.Timers(), next, ok)
		}
		h.Frame()
		frames++
	}
	return frames
}

// Settle advances the tester until Animating and FrameRequested both report
// false within maxDuration, delegating to SettleMotion.
func (h *Harness) Settle(maxDuration time.Duration) time.Duration {
	h.t.Helper()
	return h.SettleMotion(maxDuration)
}
