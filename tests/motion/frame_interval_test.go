package motion_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestFrameInterval(t *testing.T) {
	// At 60 Hz a single-precision timer rounds up one nanosecond.
	if d, ok := motion.FrameInterval(motion.FPS60); !ok || d != 16_666_667 {
		t.Errorf("single precision: got %v, %t", d, ok)
	}
	if d, ok := motion.FrameInterval(float64(motion.FPS60)); !ok || d != time.Second/60 {
		t.Errorf("double precision: got %v, %t", d, ok)
	}
	if d, ok := motion.FrameInterval(math.MaxFloat32); !ok || d != 0 {
		t.Errorf("subnanosecond interval: got %v, %t", d, ok)
	}
	for _, fps := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), 1e9 / (1 << 63), math.SmallestNonzeroFloat32} {
		if d, ok := motion.FrameInterval(fps); ok || d != 0 {
			t.Errorf("FrameInterval(%v) = %v, %t, want 0, false", fps, d, ok)
		}
	}
}

func TestFramePaceTimerDelay(t *testing.T) {
	if got := motion.FrameTimerDelay(motion.FPS60); got != 16_666_667 {
		t.Errorf("single precision timer: got %v, want 16.666667ms", got)
	}
	for _, tc := range []struct {
		pace          motion.FramePace
		gpu, software time.Duration
	}{
		{motion.FramePace{}, 0, 0},
		{motion.PaceFor(motion.Policy{}, motion.CadenceAmbient, true), 0, time.Second / 30},
		{motion.PaceFor(motion.Policy{MaxFPS: 120}, motion.CadenceInteractive, false), time.Second / 30, time.Second / 30},
		{motion.FramePace{FPS: 60, SoftwareFPS: 24}, time.Second / 60, time.Second / 24},
		{motion.FramePace{FPS: float32(math.Inf(1))}, 0, 0},
		{motion.FramePace{FPS: math.MaxFloat32}, time.Millisecond, time.Millisecond},
		{motion.FramePace{FPS: math.SmallestNonzeroFloat32}, time.Millisecond, time.Millisecond},
	} {
		gpu := motion.FrameTimerDelay(float64(tc.pace.EffectiveFPS(true)))
		sw := motion.FrameTimerDelay(float64(tc.pace.EffectiveFPS(false)))
		if gpu != tc.gpu || sw != tc.software {
			t.Errorf("%+v: got %v/%v, want %v/%v", tc.pace, gpu, sw, tc.gpu, tc.software)
		}
	}
}

func TestBoundedFrameDelay(t *testing.T) {
	const limit = 1 << 62
	const atLimit = 1e9 / limit
	for _, tc := range []struct {
		fps            float32
		overflow, want time.Duration
	}{
		{motion.FPSAuto, time.Second, 0},
		{motion.FPS60, 0, time.Second / 60},
		{2000, time.Hour, time.Millisecond},
		{atLimit * 2, time.Second, limit / 2},
		{atLimit, time.Second, time.Second},
		{atLimit / 2, time.Hour, time.Hour},
		{math.SmallestNonzeroFloat32, 0, limit},
	} {
		if got := motion.BoundedFrameDelay(tc.fps, tc.overflow); got != tc.want {
			t.Errorf("BoundedFrameDelay(%v, %v) = %v, want %v", tc.fps, tc.overflow, got, tc.want)
		}
	}
}

func TestFrameDelayPolicies(t *testing.T) {
	for _, tc := range []struct {
		delay, clamped, withDefault time.Duration
	}{
		{-1, time.Millisecond, 16 * time.Millisecond},
		{0, time.Millisecond, 16 * time.Millisecond},
		{time.Nanosecond, time.Millisecond, time.Nanosecond},
		{time.Second / 60, time.Second / 60, time.Second / 60},
	} {
		if got := motion.ClampFrameDelay(tc.delay); got != tc.clamped {
			t.Errorf("ClampFrameDelay(%v) = %v, want %v", tc.delay, got, tc.clamped)
		}
		if got := motion.FrameDelayOrDefault(tc.delay); got != tc.withDefault {
			t.Errorf("FrameDelayOrDefault(%v) = %v, want %v", tc.delay, got, tc.withDefault)
		}
	}
}

func TestFirstFrameOrigins(t *testing.T) {
	now := time.Unix(100, 0)
	if got := motion.RetargetOrigin(time.Time{}, now); got != now {
		t.Errorf("unset request used %v, want %v", got, now)
	}
	for _, tc := range []struct {
		gap                              time.Duration
		entranceDelayed, retargetDelayed bool
	}{
		{-time.Second, false, false},
		{20 * time.Millisecond, false, false},
		{20*time.Millisecond + 1, true, false},
		{32 * time.Millisecond, true, false},
		{32*time.Millisecond + 1, true, true},
	} {
		requested := now.Add(-tc.gap)
		if got := motion.EntranceDelayed(requested, now); got != tc.entranceDelayed {
			t.Errorf("entrance after %v: delayed = %t", tc.gap, got)
		}
		want := now
		if tc.retargetDelayed {
			want = requested
		}
		if got := motion.RetargetOrigin(requested, now); got != want {
			t.Errorf("retarget after %v: got %v, want %v", tc.gap, got, want)
		}
	}
}
