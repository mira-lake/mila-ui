package paintutil

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// IconSheenSweepDuration is the active 780 ms highlight sweep traveling
	// across an SVG icon's strokes, derived from the theme duration scale.
	IconSheenSweepDuration = 3 * theme.DurationSlow
	// IconSheenRestDuration is the calm 5 s idle pause between glint sweeps so
	// the cue stays low-frequency and unobtrusive.
	IconSheenRestDuration = 5 * time.Second
	// IconSheenCycleDuration is one complete icon sheen sweep + rest period (5.78 s).
	IconSheenCycleDuration = IconSheenSweepDuration + IconSheenRestDuration
)

// IconSheenColors resolves resting and specular highlight stroke inks for
// PaintIconSheen from tok without capturing theme.Tokens inside Draw callbacks.
func IconSheenColors(tok theme.Tokens) (baseInk, highlightInk ui.Color) {
	switch tok.Mode {
	case theme.AppearanceLight:
		return tok.Text.Secondary, tok.Surface.Raised
	default:
		return tok.Text.Muted, tok.Text.Primary
	}
}

// PaintIconSheen paints an SVG icon whose strokes periodically catch a narrow
// highlight sweep while leaving the surrounding background untouched. During
// the active sweep phase each vertical strip is clipped and painted once to
// preserve anti-aliased edges, returning active=true so the caller requests
// animation frames at its motion pace. During the calm rest phase it paints
// the icon once in baseInk and returns active=false with nextWake set to the
// remaining idle time so the caller can schedule a single p.After(nextWake).
func PaintIconSheen(p *ui.Painter, icon *ui.SVG, bounds ui.Rect, now time.Time, baseInk, highlightInk ui.Color, rtl bool) (active bool, nextWake time.Duration) {
	if p == nil || icon == nil ||
		!finite32(bounds.X) || !finite32(bounds.Y) || !finite32(bounds.W) || !finite32(bounds.H) ||
		!finite32(bounds.X+bounds.W) || !finite32(bounds.Y+bounds.H) ||
		bounds.W <= 0 || bounds.H <= 0 {
		return false, 0
	}

	phase := CyclePhase(now, IconSheenCycleDuration)
	elapsed := time.Duration(phase * float64(IconSheenCycleDuration))
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed >= IconSheenSweepDuration {
		p.Icon(icon, bounds, baseInk)
		rem := IconSheenCycleDuration - elapsed
		if rem <= 0 {
			rem = theme.DurationInstant
		}
		return false, rem
	}

	t := float64(elapsed) / float64(IconSheenSweepDuration)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	u := float32(t * t * (3 - 2*t))
	env := float32(math.Sin(math.Pi * t))
	if env <= 0.02 || baseInk == highlightInk {
		p.Icon(icon, bounds, baseInk)
		return true, 0
	}

	spread := max(bounds.W*0.48, 4)
	travel := -spread*0.6 + u*(bounds.W+spread*1.2)
	beamX := bounds.X + travel
	if rtl {
		beamX = bounds.X + bounds.W - travel
	}

	left := bounds.X
	right := bounds.X + bounds.W
	bandStart := max(left, float32(math.Floor(float64(beamX-spread))))
	bandEnd := min(right, float32(math.Ceil(float64(beamX+spread))))
	if bandEnd <= bandStart {
		p.Icon(icon, bounds, baseInk)
		return true, 0
	}

	// Paint unlit leading portion once.
	if bandStart > left {
		p.Clip(ui.Rect{X: left, Y: bounds.Y, W: bandStart - left, H: bounds.H}, 0, func() {
			p.Icon(icon, bounds, baseInk)
		})
	}
	// Paint 1-DIP illuminated strips strictly inside the active beam so only the
	// icon's strokes brighten while zero background pixels are touched.
	const step float32 = 1
	for sx := bandStart; sx < bandEnd; sx += step {
		sw := min(step, bandEnd-sx)
		if sw <= 0 {
			continue
		}
		cx := sx + sw*0.5
		dist := cx - beamX
		if dist < 0 {
			dist = -dist
		}
		ink := baseInk
		if dist < spread {
			w := float32(0.5*(1+math.Cos(math.Pi*float64(dist)/float64(spread)))) * env
			if w >= 0.02 {
				ink = baseInk.Mix(highlightInk, w)
			}
		}
		p.Clip(ui.Rect{X: sx, Y: bounds.Y, W: sw, H: bounds.H}, 0, func() {
			p.Icon(icon, bounds, ink)
		})
	}
	// Paint unlit trailing portion once.
	if bandEnd < right {
		p.Clip(ui.Rect{X: bandEnd, Y: bounds.Y, W: right - bandEnd, H: bounds.H}, 0, func() {
			p.Icon(icon, bounds, baseInk)
		})
	}
	return true, 0
}
