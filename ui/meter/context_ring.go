package meter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextRingLocal struct {
	core        metercore.RingState
	fromColor   ui.Color
	lastColor   ui.Color
	settleColor ui.Color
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
	severity := metercore.ClassifyOccupancy(ratio, known)
	tok := theme.TokensOf(c)
	base, accent := tok.Border.Control, occupancyTone(tok, severity).Mark
	box.Size(theme.IconSmall, theme.IconSmall).Shrink(0)
	reduced := motion.Reduced(c, reduceMotion) || motionPaused(c, box)
	rl := ui.Local(box, "context-ring", func() contextRingLocal { return contextRingLocal{} })

	wasInit := rl.core.Initialized
	step := rl.core.Step(c.Now(), ratio, known, compacting, reduced)
	clamped := float32(step.ClampedRatio)
	if !wasInit {
		rl.fromColor = accent
		rl.lastColor = accent
		box.Jump("ring-ratio", clamped)
		box.Jump("ring-color", 1)
	} else {
		if step.JumpRatio {
			box.Jump("ring-ratio", clamped)
		}
		if step.TriggerSettle {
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
	}

	var displayRatio float32
	if reduced {
		displayRatio = box.Jump("ring-ratio", clamped)
	} else {
		displayRatio = box.AnimateTo("ring-ratio", clamped, ui.Animation{Spring: ui.SpringOptions{Duration: 1300 * time.Millisecond}})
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
	settleAt, settleColor := rl.core.SettleAt, rl.settleColor

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		const k float32 = .55228475
		x, y, rad := metercore.RingGeometry(toCoreRect(r))
		var path ui.Path
		path.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
			CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
			CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
			CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad)

		if compacting {
			var now time.Time
			if !reduced {
				now = p.Now()
				motion.RequestFrame(p, ambientPace)
			}
			pulse, head := metercore.RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, reduced)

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
					path.Trim(0, metercore.Clamp01Float32(displayRatio))
					p.StrokePath(&path, 2, strokeColor.Alpha(float32(0.28+0.22*pulse)))
				}
			}

			// Orbiting luminous sweep indicating active compaction progress;
			// stays fixed at twelve o'clock under reduced motion with zero frames.
			var vertices [metercore.RingSweepPieces + 1][2]float32
			metercore.RingSweepVertices(x, y, rad, head, metercore.RingSweepArcRadians, &vertices)
			for _, layer := range [...]struct{ width, alpha float32 }{
				{3.2, 0.16},
				{2.0, 0.96},
			} {
				for i := range metercore.RingSweepPieces {
					u := float64(i+1) / metercore.RingSweepPieces
					p.StrokePolyline(vertices[i:i+2], layer.width, sweepColor.Alpha(layer.alpha*float32(u*u)))
				}
			}
			return
		}

		// Optional 1-shot completion ripple when occupancy retracts significantly.
		if !settleAt.IsZero() && !reduced {
			elapsed := p.Now().Sub(settleAt).Seconds()
			if hr, alpha, strokeW, active := metercore.RingSettleRipple(elapsed, metercore.RingSettleDurationSeconds, rad); active {
				motion.RequestFrame(p, interactivePace)
				halo := ui.Rect{X: x - hr, Y: y - hr, W: hr * 2, H: hr * 2}
				p.Stroke(halo, settleColor.Alpha(alpha), halo.W/2, strokeW)
			}
		}

		if !known {
			path.Close().Dash(0, 3, 2)
			p.StrokePath(&path, 1.5, strokeColor)
			return
		}
		p.StrokePath(&path, 2, base)
		if displayRatio > 0 {
			path.Trim(0, metercore.Clamp01Float32(displayRatio))
			p.StrokePath(&path, 2, strokeColor)
		}
	})
}
