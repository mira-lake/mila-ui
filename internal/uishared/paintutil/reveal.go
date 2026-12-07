package paintutil

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RevealSweepDuration is the default 520 ms lifetime of a one-shot soft reveal
// sweep, derived from the theme duration scale (2 * theme.DurationSlow).
const RevealSweepDuration = 2 * theme.DurationSlow

// RevealSweep tracks a single-target, one-shot reveal sweep without view
// rebuilds or timers. Callers arm it via Trigger and sample it via ActiveFor.
type RevealSweep struct {
	target string
	start  time.Time
	active bool
}

// Trigger arms a one-shot reveal sweep for target starting at now.
// An empty target clears any active sweep.
func (s *RevealSweep) Trigger(target string, now time.Time) {
	if s == nil {
		return
	}
	if target == "" {
		s.Clear()
		return
	}
	s.target = target
	s.start = now
	s.active = true
}

// Clear stops any active reveal sweep immediately.
func (s *RevealSweep) Clear() {
	if s == nil {
		return
	}
	s.target = ""
	s.start = time.Time{}
	s.active = false
}

// ActiveFor returns the elapsed duration for target when a sweep is active and
// strictly within [0, duration). Backward or expired timestamps automatically
// clear the sweep and return false.
func (s *RevealSweep) ActiveFor(target string, now time.Time, duration time.Duration) (elapsed time.Duration, ok bool) {
	if s == nil || !s.active || target == "" || s.target != target {
		return 0, false
	}
	if duration <= 0 {
		s.Clear()
		return 0, false
	}
	elapsed = now.Sub(s.start)
	if elapsed < 0 || elapsed >= duration {
		s.Clear()
		return 0, false
	}
	return elapsed, true
}

// PaintRevealSweep paints a clipped, one-shot soft tint wash and a feathered
// three-stop horizontal light band sweeping across bounds (left to right in
// LTR, right to left in RTL). It performs pure paint work with no motion
// package dependency and returns true while elapsed is in [0, duration) so the
// caller can request the next frame when the surface is active and enabled.
// Expired, negative, transparent, or degenerate inputs paint nothing and return
// false.
func PaintRevealSweep(p *ui.Painter, bounds ui.Rect, radius float32, elapsed, duration time.Duration, ink ui.Color, peakAlpha float32, rtl bool) bool {
	if p == nil || duration <= 0 || elapsed < 0 || elapsed >= duration ||
		!finite32(bounds.X) || !finite32(bounds.Y) || !finite32(bounds.W) || !finite32(bounds.H) ||
		!finite32(bounds.X+bounds.W) || !finite32(bounds.Y+bounds.H) ||
		bounds.W <= 0 || bounds.H <= 0 || ink.A == 0 || !finite32(peakAlpha) || peakAlpha <= 0 {
		return false
	}
	if peakAlpha > 1 {
		peakAlpha = 1
	}
	if !finite32(radius) || radius < 0 {
		radius = 0
	}
	radius = min(radius, min(bounds.W, bounds.H)/2)

	t := float32(float64(elapsed) / float64(duration))
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	env := float32(math.Sin(math.Pi*float64(t))) * peakAlpha
	if env <= 0 {
		return true
	}

	wash := ink.Alpha(env * 0.35)
	peak := ink.Alpha(env * 0.65)
	if wash.A == 0 && peak.A == 0 {
		return true
	}

	centerFrac := -0.15 + t*1.30
	if rtl {
		centerFrac = 1 - centerFrac
	}
	bandW := bounds.W * 0.56
	band := ui.Rect{
		X: bounds.X + bounds.W*centerFrac - bandW/2,
		Y: bounds.Y,
		W: bandW,
		H: bounds.H,
	}
	edge := TransparentOf(ink)
	stops := [3]ui.GradientStop{
		{Color: edge, At: 0},
		{Color: peak, At: 0.5},
		{Color: edge, At: 1},
	}
	angle := float32(90)
	if rtl {
		angle = 270
	}

	p.Clip(bounds, radius, func() {
		if wash.A > 0 {
			p.Fill(bounds, wash, 0)
		}
		if peak.A > 0 && band.W > 0 {
			p.FillGradient(band, ui.LinearGradient{Angle: angle, Stops: stops[:]}, 0)
		}
	})
	return true
}
