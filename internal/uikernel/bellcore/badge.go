package bellcore

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// BadgeEnterStartScale is the initial scale when a badge transitions from 0 to >0.
	BadgeEnterStartScale = float32(0.68)
	// BadgeEnterStartOpacity is the initial opacity when a badge transitions from 0 to >0.
	BadgeEnterStartOpacity = float32(0.85)
	badgeEnterPeakScale    = float32(1.14)
	badgeEnterPeakAt       = float32(0.46)
	badgeEnterFadeAt       = float32(0.30)

	badgePopPeakScale = float32(1.18)
	badgePopPeakAt    = float32(0.34)

	// BadgeExitEndScale is the final scale when a badge transitions from >0 to 0.
	BadgeExitEndScale = float32(0.62)
)

// BadgeMode identifies the active unread-badge scale/opacity curve.
type BadgeMode uint8

const (
	BadgeIdle BadgeMode = iota
	BadgeEnter
	BadgePop
	BadgeExit
)

// BadgeConfig supplies caller-owned badge transition durations from theme tokens.
type BadgeConfig struct {
	EnterDuration time.Duration
	PopDuration   time.Duration
	ExitDuration  time.Duration
}

// BadgeMotion tracks scale and opacity curves for unread-badge enter, pop, and exit.
type BadgeMotion struct {
	Mode        BadgeMode
	StartAt     time.Time
	LastAt      time.Time
	FromScale   float32
	FromOpacity float32
}

// Reset immediately settles the badge motion to idle at full scale and opacity.
func (st *BadgeMotion) Reset() {
	st.Mode = BadgeIdle
	st.StartAt = time.Time{}
	st.LastAt = time.Time{}
	st.FromScale = 1
	st.FromOpacity = 1
}

func (st *BadgeMotion) sampleTime(now time.Time) time.Time {
	if !st.LastAt.IsZero() && now.Before(st.LastAt) {
		return st.LastAt
	}
	st.LastAt = now
	return now
}

func (st *BadgeMotion) duration(cfg BadgeConfig) time.Duration {
	switch st.Mode {
	case BadgeEnter:
		return cfg.EnterDuration
	case BadgePop:
		return cfg.PopDuration
	case BadgeExit:
		return cfg.ExitDuration
	default:
		return 0
	}
}

// Sample evaluates scale, opacity, and completion for the active badge curve at now.
func (st *BadgeMotion) Sample(now time.Time, cfg BadgeConfig) (scale, opacity float32, done bool) {
	if st.Mode == BadgeIdle {
		return 1, 1, true
	}
	dur := st.duration(cfg)
	if dur <= 0 {
		if st.Mode == BadgeExit {
			return BadgeExitEndScale, 0, true
		}
		return 1, 1, true
	}
	fromScale := kernelbase.NonNegFinite32(st.FromScale)
	fromOpacity := kernelbase.Clamp01(st.FromOpacity)
	at := st.sampleTime(now)
	elapsed := at.Sub(st.StartAt)
	if elapsed <= 0 {
		return fromScale, fromOpacity, false
	}
	if elapsed >= dur {
		if st.Mode == BadgeExit {
			return BadgeExitEndScale, 0, true
		}
		return 1, 1, true
	}
	u := float32(float64(elapsed) / float64(dur))
	switch st.Mode {
	case BadgeEnter:
		scale = twoPhasePeak(fromScale, badgeEnterPeakScale, 1, badgeEnterPeakAt, u)
		fade := min(float32(1), u/badgeEnterFadeAt)
		opacity = fromOpacity + (1-fromOpacity)*fade
		return scale, opacity, false
	case BadgePop:
		scale = twoPhasePeak(fromScale, badgePopPeakScale, 1, badgePopPeakAt, u)
		return scale, 1, false
	case BadgeExit:
		scale = fromScale + (BadgeExitEndScale-fromScale)*easeInOutQuad(u)
		opacity = fromOpacity * (1 - easeOutQuad(u))
		return scale, opacity, false
	default:
		return 1, 1, true
	}
}

func twoPhasePeak(from, peak, to, peakAt, u float32) float32 {
	if u <= peakAt {
		t := u / peakAt
		return from + (peak-from)*easeOutCubic(t)
	}
	t := (u - peakAt) / (1 - peakAt)
	return peak + (to-peak)*easeInOutCubic(t)
}

func easeOutCubic(t float32) float32 {
	return kernelbase.EaseOutCubic(t)
}

func easeInOutCubic(t float32) float32 {
	return float32(kernelbase.EaseInOutCubic64(float64(t)))
}

func easeOutQuad(t float32) float32 {
	return float32(kernelbase.EaseOutQuad(float64(t)))
}

func easeInOutQuad(t float32) float32 {
	return float32(kernelbase.EaseInOutQuad(float64(t)))
}
