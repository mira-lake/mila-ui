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

const (
	defaultWaitTimeout  = 2 * time.Second
	defaultWaitInterval = 2 * time.Millisecond
)

// WaitUntil polls cond while pumping frames on h (when h is non-nil) until cond
// returns true or timeout elapses, failing t if the condition is not satisfied
// in time. A non-positive timeout defaults to 2s. Reserve WaitUntil for real
// asynchronous I/O or background goroutines; virtual-clock animations and
// timers should use Settle or Advance.
func WaitUntil(t testing.TB, h *Harness, timeout time.Duration, cond func() bool) {
	t.Helper()
	waitUntil(t, h, timeout, cond)
}

// WaitUntil polls cond while pumping frames until cond returns true or timeout
// elapses (defaulting to 2s). Reserve WaitUntil for real asynchronous I/O or
// background goroutines; virtual-clock animations and timers should use Settle
// or Advance.
func (h *Harness) WaitUntil(timeout time.Duration, cond func() bool) {
	h.t.Helper()
	waitUntil(h.t, h, timeout, cond)
}

func waitUntil(t testing.TB, h *Harness, timeout time.Duration, cond func() bool) {
	t.Helper()
	if cond == nil {
		t.Fatal("testkit: WaitUntil requires a non-nil condition")
	}
	if timeout <= 0 {
		timeout = defaultWaitTimeout
	}
	if cond() {
		return
	}
	deadline := time.Now().Add(timeout)
	for {
		if h != nil {
			h.Frame()
		}
		if cond() {
			return
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			t.Fatalf("testkit: WaitUntil condition not met within %v", timeout)
		}
		time.Sleep(min(defaultWaitInterval, remaining))
	}
}
