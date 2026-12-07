package meter

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextRingLocal struct {
	initialized    bool
	lastKnown      bool
	lastRatio      float64
	lastCompacting bool
	fromColor      ui.Color
	lastColor      ui.Color
	settleAt       time.Time
	settleColor    ui.Color
}

// ContextRing draws a small capacity ring with its fill clamped to one turn.
// Unknown capacity shows a dashed track. This decorative geometry owns no input
// or accessibility label; the containing control supplies those semantics.
func ContextRing(c *ui.Context, v ContextSnapshot) {
	box := ui.Box(c)
	disabled, observe := watchDisabled(c, box)
	defer observe()
	contextRingRender(c, box, v, false, disabled)
}

func contextRingRender(c *ui.Context, box ui.Element, v ContextSnapshot, compacting, reduceMotion bool) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	ratio, known := contextPercentRatio(v)
	clamped := float64(0)
	if known {
		clamped = min(1, max(0, ratio))
	}
	tok := theme.TokensOf(c)
	base, accent := tok.Border.Control, contextPercentTone(tok, ratio, known).Mark
	box.Size(theme.IconSmall, theme.IconSmall).Shrink(0)
	reduced := motion.Reduced(c, reduceMotion) || motionPaused(c, box)
	rl := ui.Local(box, "context-ring", func() contextRingLocal { return contextRingLocal{} })

	if !rl.initialized {
		rl.initialized = true
		rl.lastKnown = known
		rl.lastRatio = clamped
		rl.lastCompacting = compacting
		rl.fromColor = accent
		rl.lastColor = accent
		box.Jump("ring-ratio", float32(clamped))
		box.Jump("ring-color", 1)
	} else {
		if rl.lastKnown != known {
			box.Jump("ring-ratio", float32(clamped))
		}
		if known && !reduced && !compacting && ((rl.lastKnown && clamped <= rl.lastRatio-0.05) || (rl.lastCompacting && clamped < rl.lastRatio)) {
			rl.settleAt = c.Now()
			rl.settleColor = accent
		}
		if accent != rl.lastColor {
			rl.fromColor = rl.lastColor
			rl.lastColor = accent
			if reduced {
				box.Jump("ring-color", 1)
			} else {
				box.Jump("ring-color", 0)
			}
		}
		rl.lastKnown = known
		rl.lastRatio = clamped
		rl.lastCompacting = compacting
	}

	var displayRatio float32
	if reduced {
		rl.settleAt = time.Time{}
		displayRatio = box.Jump("ring-ratio", float32(clamped))
	} else {
		displayRatio = box.AnimateTo("ring-ratio", float32(clamped), ui.Animation{Spring: ui.SpringOptions{Duration: 1300 * time.Millisecond}})
	}
	var colorT float32
	if reduced {
		colorT = box.Jump("ring-color", 1)
	} else {
		colorT = box.AnimateTo("ring-color", 1, ui.Animation{Duration: 950 * time.Millisecond})
	}
	strokeColor := rl.fromColor.Mix(accent, colorT)
	// The compaction sweep reads as activity, not occupancy: blue text ink
	// keeps hue and luminance contrast against every occupancy tone in each
	// appearance, while the ring itself dims underneath.
	sweepColor := tok.Accent.Blue.Text
	settleAt, settleColor := rl.settleAt, rl.settleColor

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		const k float32 = .55228475
		x, y, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-2)/2
		var path ui.Path
		path.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
			CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
			CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
			CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad)

		if compacting {
			pulse := 0.55
			head := -math.Pi / 2
			if !reduced {
				now := p.Now()
				motion.RequestFrame(p, ambientPace)
				pulse = 0.5 + 0.5*math.Sin(2*math.Pi*paintutil.CyclePhase(now, 1600*time.Millisecond))
				head = -math.Pi/2 + 2*math.Pi*paintutil.CyclePhase(now, 1450*time.Millisecond)
			}

			// Soft breathing halo around the ring while compaction runs.
			haloR := rad + 0.4
			haloRect := ui.Rect{X: x - haloR, Y: y - haloR, W: haloR * 2, H: haloR * 2}
			p.Stroke(haloRect, sweepColor.Alpha(float32(0.05+0.10*pulse)), haloRect.W/2, 2.2)

			if !known {
				path.Close().Dash(0, 3, 2)
				p.StrokePath(&path, 1.5, strokeColor.Alpha(float32(0.35+0.25*pulse)))
			} else {
				p.StrokePath(&path, 1.8, base)
				if displayRatio > 0 {
					path.Trim(0, min(1, max(0, displayRatio)))
					p.StrokePath(&path, 2, strokeColor.Alpha(float32(0.28+0.22*pulse)))
				}
			}

			// Orbiting luminous sweep indicating active compaction progress;
			// stays fixed at twelve o'clock under reduced motion with zero frames.
			const pieces = 18
			const sweep = 0.78 * math.Pi
			cx, cy, fr := float64(x), float64(y), float64(rad)
			var vertices [pieces + 1][2]float32
			for i := range vertices {
				u := float64(i) / pieces
				a := head - sweep*(1-u)
				sin, cos := math.Sincos(a)
				vertices[i] = [2]float32{float32(cx + fr*cos), float32(cy + fr*sin)}
			}
			for _, layer := range [...]struct{ width, alpha float32 }{
				{3.2, 0.16},
				{2.0, 0.96},
			} {
				for i := range pieces {
					u := float64(i+1) / pieces
					p.StrokePolyline(vertices[i:i+2], layer.width, sweepColor.Alpha(layer.alpha*float32(u*u)))
				}
			}
			return
		}

		// Optional 1-shot completion ripple when occupancy retracts significantly.
		if !settleAt.IsZero() && !reduced {
			elapsed := p.Now().Sub(settleAt).Seconds()
			const settleDuration = 1.35
			if elapsed >= 0 && elapsed < settleDuration {
				motion.RequestFrame(p, interactivePace)
				u := float32(elapsed / settleDuration)
				ease := 1 - (1-u)*(1-u)
				hr := rad + 1.3*ease
				halo := ui.Rect{X: x - hr, Y: y - hr, W: hr * 2, H: hr * 2}
				p.Stroke(halo, settleColor.Alpha(0.38*(1-u)), halo.W/2, 1.6*(1-0.4*u))
			}
		}

		if !known {
			path.Close().Dash(0, 3, 2)
			p.StrokePath(&path, 1.5, strokeColor)
			return
		}
		p.StrokePath(&path, 2, base)
		if displayRatio > 0 {
			path.Trim(0, min(1, max(0, displayRatio)))
			p.StrokePath(&path, 2, strokeColor)
		}
	})
}
