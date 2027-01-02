package backdropcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// DefaultExitDuration is the default honeycomb exit choreography duration.
	DefaultExitDuration = 340 * time.Millisecond
	// MinExitDuration is the shortest supported honeycomb exit duration.
	MinExitDuration = 120 * time.Millisecond
	// MaxExitDuration is the longest supported honeycomb exit duration.
	MaxExitDuration = 1200 * time.Millisecond

	// DefaultExitOriginX is the default normalized horizontal origin for radial ripple exits.
	DefaultExitOriginX float32 = 0.5
	// DefaultExitOriginY is the default normalized vertical origin for radial ripple exits.
	DefaultExitOriginY float32 = 0.48

	// ZoomFadeMaxScale is the subtle outward scale reached at the end of ExitZoomFade.
	ZoomFadeMaxScale float32 = 1.022

	exitRippleSpan float32 = 1.12
	exitRippleBand float32 = 0.40
	exitSweepSpan  float32 = 1.05
	exitSweepBand  float32 = 0.44
)

// ExitStyle selects the geometric exit choreography for a dismissed honeycomb.
type ExitStyle string

const (
	// ExitRipple expands a radial wavefront outward from the normalized origin,
	// briefly catching a restrained rim glow along the wavefront before
	// dissolving cells behind it to transparent.
	ExitRipple ExitStyle = "ripple"
	// ExitZoomFade pairs a calm global fade-out with a subtle outward scale
	// (1.0 -> 1.022) from container center.
	ExitZoomFade ExitStyle = "zoom-fade"
	// ExitSweep wipes cells cleanly top-to-bottom behind a descending transition
	// band while lower cells dissolve smoothly to transparent.
	ExitSweep ExitStyle = "sweep"
)

// ExitSample describes the per-point visual state during a honeycomb exit.
// SeamAlpha in [0, 1] multiplies the resting honeycomb seam alpha (1 at rest,
// 0 once cleared). RimGlow in [0, 1] drives a restrained wavefront rim glow
// along active clearing edges (always 0 at progress 0 and 1).
type ExitSample struct {
	SeamAlpha float32
	RimGlow   float32
}

// NormalizeExitStyle maps unknown or empty exit styles to ExitRipple.
func NormalizeExitStyle(style ExitStyle) ExitStyle {
	switch style {
	case ExitZoomFade, ExitSweep:
		return style
	default:
		return ExitRipple
	}
}

// NormalizeExitDuration fills the default duration for non-positive values and
// clamps positive durations to [MinExitDuration, MaxExitDuration].
func NormalizeExitDuration(d time.Duration) time.Duration {
	if d <= 0 {
		return DefaultExitDuration
	}
	if d < MinExitDuration {
		return MinExitDuration
	}
	if d > MaxExitDuration {
		return MaxExitDuration
	}
	return d
}

// NormalizeExitOrigin validates normalized (x, y) coordinates in (0, 1].
// Non-positive, out-of-range, or non-finite coordinates default independently
// to (DefaultExitOriginX, DefaultExitOriginY).
func NormalizeExitOrigin(x, y float32) (float32, float32) {
	if !finite32(x) || x <= 0 || x > 1 {
		x = DefaultExitOriginX
	}
	if !finite32(y) || y <= 0 || y > 1 {
		y = DefaultExitOriginY
	}
	return x, y
}

// ExitProgress returns the normalized linear progress in [0, 1] for an exit
// animation started at startedAt and evaluated at now over duration.
func ExitProgress(startedAt, now time.Time, duration time.Duration) float32 {
	if duration <= 0 {
		return 1
	}
	dt := now.Sub(startedAt)
	if dt <= 0 {
		return 0
	}
	if dt >= duration {
		return 1
	}
	return float32(dt) / float32(duration)
}

// ExitCanvasScale returns the outward zoom scale around the container center
// for style at progress in [0, 1]. ExitZoomFade eases smoothly from 1.0 to
// ZoomFadeMaxScale; all other styles return 1.0.
func ExitCanvasScale(style ExitStyle, progress float32) float32 {
	if NormalizeExitStyle(style) != ExitZoomFade {
		return 1
	}
	p := clamp01(progress)
	if p <= 0 {
		return 1
	}
	eased := easeOutCubic(p)
	return 1 + (ZoomFadeMaxScale-1)*eased
}

// ExitFrame holds precomputed per-frame constants for sampling exit choreography
// across many honeycomb cells without repeating container-level math.
type ExitFrame struct {
	style         ExitStyle
	valid         bool
	progress      float32
	zoomAlpha     float32
	invHeight     float64
	sweepEdge     float32
	sweepTail     float32
	sweepEnv      float32
	ox            float64
	oy            float64
	invMaxDist    float64
	rippleLead    float32
	rippleTail    float32
	rippleEnv     float32
	fallbackAlpha float32
}

// NewExitFrame precomputes container- and progress-level exit constants once
// per frame for repeated [ExitFrame.Sample] queries.
func NewExitFrame(style ExitStyle, progress, width, height, originX, originY float32) ExitFrame {
	if !finitePositive32(width) || !finitePositive32(height) {
		return ExitFrame{}
	}
	if !kernelbase.IsFinite32(progress) {
		return ExitFrame{}
	}
	p := clamp01(progress)
	normStyle := NormalizeExitStyle(style)
	f := ExitFrame{
		style:    normStyle,
		valid:    true,
		progress: p,
	}
	if p <= 0 || p >= 1 {
		return f
	}
	switch normStyle {
	case ExitZoomFade:
		eased := 0.6*smoothstep(p) + 0.4*easeOutCubic(p)
		f.zoomAlpha = 1 - eased
	case ExitSweep:
		f.invHeight = 1 / float64(height)
		eased := 0.35*p + 0.65*smoothstep(p)
		f.sweepEdge = eased * (exitSweepSpan + exitSweepBand)
		f.sweepTail = 1 - smoothstep((p-0.75)/0.25)
		f.sweepEnv = 0.38 * smoothstep(p/0.10) * (1 - smoothstep((p-0.80)/0.20))
	default: // ExitRipple
		oxNorm, oyNorm := NormalizeExitOrigin(originX, originY)
		w64, h64 := float64(width), float64(height)
		f.ox = float64(oxNorm) * w64
		f.oy = float64(oyNorm) * h64
		maxDX := max(f.ox, w64-f.ox)
		maxDY := max(f.oy, h64-f.oy)
		maxDist := math.Hypot(maxDX, maxDY)
		if kernelbase.IsFinite64(maxDist) && maxDist > 0 {
			f.invMaxDist = 1 / maxDist
			eased := easeOutCubic(p)
			f.rippleLead = eased * (exitRippleSpan + exitRippleBand)
			f.rippleTail = 1 - smoothstep((p-0.85)/0.15)
			f.rippleEnv = smoothstep(p/0.10) * (1 - smoothstep((p-0.80)/0.20))
		} else {
			f.fallbackAlpha = 1 - smoothstep(p)
		}
	}
	return f
}

// Sample computes the SeamAlpha and RimGlow multipliers for local point (px, py)
// using the precomputed per-frame state in f.
func (f ExitFrame) Sample(px, py float32) ExitSample {
	if !f.valid || !finite32(px) || !finite32(py) {
		return ExitSample{}
	}
	if f.progress <= 0 {
		return ExitSample{SeamAlpha: 1, RimGlow: 0}
	}
	if f.progress >= 1 {
		return ExitSample{SeamAlpha: 0, RimGlow: 0}
	}
	switch f.style {
	case ExitZoomFade:
		return ExitSample{SeamAlpha: f.zoomAlpha, RimGlow: 0}
	case ExitSweep:
		ny := float64(py) * f.invHeight
		if !kernelbase.IsFinite64(ny) {
			if math.IsInf(ny, 1) {
				ny = 1.15
			} else if math.IsInf(ny, -1) {
				ny = 0
			} else {
				return ExitSample{}
			}
		}
		if ny < 0 {
			ny = 0
		} else if ny > 1.15 {
			ny = 1.15
		}
		u := (f.sweepEdge - float32(ny)) / exitSweepBand
		localAlpha := 1 - smoothstep(u)
		seamAlpha := clamp01(localAlpha * f.sweepTail)
		var rimGlow float32
		if u > 0 && u < 1 {
			rimGlow = float32(math.Sin(math.Pi*float64(u))) * f.sweepEnv
		}
		return ExitSample{SeamAlpha: seamAlpha, RimGlow: clamp01(rimGlow)}
	default: // ExitRipple
		if f.invMaxDist == 0 {
			return ExitSample{SeamAlpha: f.fallbackAlpha, RimGlow: 0}
		}
		dx := float64(px) - f.ox
		dy := float64(py) - f.oy
		d := math.Hypot(dx, dy) * f.invMaxDist
		if !kernelbase.IsFinite64(d) {
			return ExitSample{}
		}
		u := (float64(f.rippleLead) - d) / float64(exitRippleBand)
		localAlpha := float32(1 - kernelbase.Smoothstep64(0, 1, u))
		seamAlpha := clamp01(localAlpha * f.rippleTail)
		var rimGlow float32
		if u > 0 && u < 1 {
			rimGlow = float32(math.Sin(math.Pi*u)) * f.rippleEnv
		}
		return ExitSample{SeamAlpha: seamAlpha, RimGlow: clamp01(rimGlow)}
	}
}

func clamp01(v float32) float32 {
	return kernelbase.Clamp01(v)
}

func easeOutCubic(t float32) float32 {
	return kernelbase.EaseOutCubic(t)
}
