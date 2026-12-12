package meter

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	ringRatioAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 1300 * time.Millisecond}}
	ringColorAnim = ui.Animation{Duration: 950 * time.Millisecond}
)

// ContextRing draws a small capacity ring with its fill clamped to one turn.
// Unknown capacity shows a dashed track. This decorative geometry owns no input
// or accessibility label; the containing control supplies those semantics.
// The ring paints on an internal child canvas so callers may chain Draw or
// DrawOver on the returned element without replacing the graphic.
func ContextRing[V ContextSnapshotSource](v V) ui.Element {
	readSnap, _ := snapshotSource(v)
	return buildContextRing(readSnap, func() bool { return false }, motion.Reduced(false), nil)
}

func buildContextRing(
	readSnap func() ContextSnapshot,
	readCompacting func() bool,
	reduced ui.Reader[bool],
	extDisabled ui.Reader[bool],
) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	host := ui.Box().Style(
		s.Width(theme.IconSmall),
		s.Height(theme.IconSmall),
		s.NoShrink(true),
	)
	probe := attachHostProbe(host, nil)
	tokens := probe.palette
	inView := host.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)

	effectiveDisabled := func() bool {
		dis := probe.Disabled().Get()
		ext := extDisabled != nil && extDisabled.Get()
		return dis || ext
	}
	instantFn := func() bool {
		red := reduced.Get()
		dis := effectiveDisabled()
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		return red || dis || wh || !wa || !iv
	}

	var canvas ui.Element
	host.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	fp := mount.NewFramePacer(c, canvas)

	var (
		core        metercore.RingState
		fromColor   s.Color
		lastColor   s.Color
		settleColor s.Color
		curKnown    bool
		curComp     bool
		curSeverity metercore.OccupancySeverity
	)

	initSnap := ui.Untrack(readSnap)
	initRatio, initKnown := contextPercentRatio(initSnap)
	initClamped := float32(0)
	if initKnown {
		initClamped = float32(metercore.Clamp01(initRatio))
	}
	ratioAnim := ui.NewAnimated(initClamped, ringRatioAnim)
	colorAnim := ui.NewAnimated(1, ringColorAnim)
	var curTarget float32 = initClamped
	disWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
		if !ui.Untrack(ratioAnim.Settled) || !ui.Untrack(colorAnim.Settled) {
			return true
		}
		return fp.Pending() && !ui.Untrack(instantFn)
	}, func() {
		paintutil.Snap(ratioAnim, curTarget)
		paintutil.Snap(colorAnim, 1)
		core.SettleAt = time.Time{}
		fp.Cancel()
	})
	ui.OnCleanup(func() {
		ratioAnim.Stop()
		colorAnim.Stop()
	})

	type ringStepIn struct {
		ratio      float64
		known      bool
		compacting bool
		instant    bool
		tok        *theme.Tokens
	}
	readers.WatchSnapshot(func() ringStepIn {
		ratio, known := contextPercentRatio(readSnap())
		return ringStepIn{
			ratio:      ratio,
			known:      known,
			compacting: readCompacting(),
			instant:    instantFn(),
			tok:        tokens.Get(),
		}
	}, func(in, prev ringStepIn) {
		if !alive {
			return
		}
		instant := in.instant || probe.SyncDisabled()
		severity := metercore.ClassifyOccupancy(in.ratio, in.known)
		accent := occupancyTone(*in.tok, severity).Mark
		wasInit := core.Initialized
		step := core.Step(c.Now(), in.ratio, in.known, in.compacting, instant)
		clamped := float32(step.ClampedRatio)

		curKnown = in.known
		curComp = in.compacting
		prevSeverity := curSeverity
		curSeverity = severity
		curTarget = clamped

		if !wasInit {
			fromColor = accent
			lastColor = accent
			paintutil.Snap(ratioAnim, clamped)
			paintutil.Snap(colorAnim, 1)
		} else {
			if step.JumpRatio {
				paintutil.Snap(ratioAnim, clamped)
			}
			if step.TriggerSettle {
				settleColor = accent
			}
			if accent != lastColor {
				if instant || severity == prevSeverity {
					fromColor = accent
					lastColor = accent
					paintutil.Snap(colorAnim, 1)
				} else {
					fromColor = lastColor
					lastColor = accent
					paintutil.Snap(colorAnim, 0)
				}
			}
		}

		if instant {
			paintutil.Snap(ratioAnim, clamped)
			paintutil.Snap(colorAnim, 1)
			fp.Cancel()
			disWatcher.Stop()
		} else {
			moving := false
			if ratioAnim.Target() != clamped || (ui.Untrack(ratioAnim.Settled) && ratioAnim.Peek() != clamped) {
				ratioAnim.Animate(clamped, ringRatioAnim)
				moving = true
			}
			if colorAnim.Target() != 1 || (ui.Untrack(colorAnim.Settled) && colorAnim.Peek() != 1) {
				colorAnim.Animate(1, ringColorAnim)
				moving = true
			}
			if !in.compacting && core.SettleAt.IsZero() {
				fp.Cancel()
			}
			if moving {
				disWatcher.Start()
			}
		}
		visualChanged := !wasInit || in.ratio != prev.ratio || in.known != prev.known || in.compacting != prev.compacting || in.tok != prev.tok
		if canvas.Valid() && inView.Peek() && !winHidden.Peek() && (visualChanged || in.compacting || !core.SettleAt.IsZero()) {
			canvas.Repaint()
		}
	})

	// Repaint canvas purely on animated spring/color progress frames (zero layout).
	ui.Effect(func() {
		_ = ratioAnim.Get()
		_ = colorAnim.Get()
		if alive && canvas.Valid() {
			canvas.Repaint()
		}
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			fp.Cancel()
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		base := paintutil.PainterColor(p, tok, tok.Border.Control)
		accent := paintutil.PainterColor(p, tok, occupancyTone(*tok, curSeverity).Mark)
		fromCol := paintutil.PainterColor(p, tok, fromColor)
		if !fromCol.IsSet() {
			fromCol = accent
		}
		strokeColor := fromCol.Mix(accent, colorAnim.Peek())
		// The compaction sweep reads as activity, not occupancy: blue text ink
		// keeps hue and luminance contrast against every occupancy tone in each
		// appearance, while the ring itself dims underneath.
		sweepColor := paintutil.PainterColor(p, tok, tok.Accent.Blue.Text)
		displayRatio := ratioAnim.Peek()
		still := ui.Untrack(instantFn) || p.Disabled() || probe.SyncDisabled() || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible())

		const k float32 = .55228475
		x, y, rad := metercore.RingGeometry(toCoreRect(r))
		var path ui.Path
		path.MoveTo(x, y-rad).CubeTo(x+k*rad, y-rad, x+rad, y-k*rad, x+rad, y).
			CubeTo(x+rad, y+k*rad, x+k*rad, y+rad, x, y+rad).
			CubeTo(x-k*rad, y+rad, x-rad, y+k*rad, x-rad, y).
			CubeTo(x-rad, y-k*rad, x-k*rad, y-rad, x, y-rad)

		if curComp {
			var now time.Time
			if !still {
				now = p.Now()
				fp.Request(p, ambientPace.Peek())
				disWatcher.Start()
			} else {
				fp.Cancel()
			}
			pulse, head := metercore.RingCompactionAngles(now, 1600*time.Millisecond, 1450*time.Millisecond, still)

			// Soft breathing halo around the ring while compaction runs.
			haloR := rad + 0.4
			haloRect := ui.Rect{X: x - haloR, Y: y - haloR, W: haloR * 2, H: haloR * 2}
			p.Border(haloRect, sweepColor.Alpha(float32(0.05+0.10*pulse)), 2.2, haloRect.W/2)

			if !curKnown {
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
		if !core.SettleAt.IsZero() && !still {
			elapsed := p.Now().Sub(core.SettleAt).Seconds()
			if hr, alpha, strokeW, active := metercore.RingSettleRipple(elapsed, metercore.RingSettleDurationSeconds, rad); active {
				fp.Request(p, interactivePace.Peek())
				disWatcher.Start()
				halo := ui.Rect{X: x - hr, Y: y - hr, W: hr * 2, H: hr * 2}
				sCol := paintutil.PainterColor(p, tok, settleColor)
				if !sCol.IsSet() {
					sCol = accent
				}
				p.Border(halo, sCol.Alpha(alpha), strokeW, halo.W/2)
			} else {
				core.SettleAt = time.Time{}
				fp.Cancel()
				disWatcher.Stop()
			}
		} else {
			fp.Cancel()
			if still {
				disWatcher.Stop()
			}
		}

		if !curKnown {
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

	return host
}
