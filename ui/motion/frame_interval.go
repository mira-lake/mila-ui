package motion

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// FrameInterval converts a fixed frame rate to a duration using the rate's
// floating-point precision. Automatic, invalid and overflowing rates return
// zero and false. A positive interval shorter than a nanosecond rounds down
// to zero and still reports true.
func FrameInterval[F ~float32 | ~float64](fps F) (time.Duration, bool) {
	if !uimath.FinitePositive(fps) {
		return 0, false
	}
	ns := F(time.Second) / fps
	if ns >= 1<<63 {
		return 0, false
	}
	return time.Duration(ns), true
}

// FrameTimerDelay converts a rate from FramePace.EffectiveFPS to a repaint
// delay. Automatic rates return zero for display refresh. For a fixed rate,
// even an unrepresentable interval gets the minimum timer tick.
func FrameTimerDelay[F ~float32 | ~float64](fps F) time.Duration {
	if !uimath.FinitePositive(fps) {
		return 0
	}
	delay, _ := FrameInterval(fps)
	return ClampFrameDelay(delay)
}

// BoundedFrameDelay converts an effective rate to a timer delay with room
// for deadline arithmetic. At or above 1<<62 nanoseconds it uses overflow
// if positive, otherwise the bound itself. Automatic rates return zero.
func BoundedFrameDelay(fps float32, overflow time.Duration) time.Duration {
	if !uimath.FinitePositive(fps) {
		return 0
	}
	const limit = 1 << 62
	delay, ok := FrameInterval(float64(fps))
	if !ok || delay >= limit {
		if overflow > 0 {
			return overflow
		}
		return limit
	}
	return ClampFrameDelay(delay)
}

// ClampFrameDelay keeps a scheduled repaint at least one millisecond away.
func ClampFrameDelay(delay time.Duration) time.Duration {
	return max(time.Millisecond, delay)
}

// FrameDelayOrDefault keeps any positive interval, even a submillisecond
// one. Timers without a usable interval fall back to a 16 ms frame.
func FrameDelayOrDefault(delay time.Duration) time.Duration {
	if delay <= 0 {
		return 16 * time.Millisecond
	}
	return delay
}

// RetargetOrigin aligns a value change with its first paint. After a gap
// longer than 32 ms, the transition catches up from the original request.
func RetargetOrigin(requested, now time.Time) time.Time {
	if !requested.IsZero() && now.Sub(requested) > 32*time.Millisecond {
		return requested
	}
	return now
}

// EntranceDelayed reports whether a first sample missed the 20 ms window
// for starting an entrance at zero and should catch up from its origin.
func EntranceDelayed(origin, now time.Time) bool {
	return now.Sub(origin) > 20*time.Millisecond
}
