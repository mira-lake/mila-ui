package recorder

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The four bars use different peaks and periods. In reduced motion, StaticH
// preserves their distinct heights without scheduling animation frames.
var inPlaceEqBars = [recordercore.InPlaceEqBarCount]recordercore.InPlaceEqSpec{
	{Peak: 0.62, StaticH: 0.44, Period: 880 * time.Millisecond, Phase: 0.42, Inner: false},
	{Peak: 1.00, StaticH: 0.94, Period: 660 * time.Millisecond, Phase: 0.14, Inner: true},
	{Peak: 0.78, StaticH: 0.66, Period: 980 * time.Millisecond, Phase: 0.67, Inner: true},
	{Peak: 0.90, StaticH: 0.82, Period: 760 * time.Millisecond, Phase: 0.29, Inner: false},
}

func inPlaceFaceColors(tok theme.Tokens, appearance Appearance, phase Phase, disabled, hovered, pressed, focused bool) (bg, edge, ink s.Color) {
	switch phase {
	case Recording:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		blue := tok.Accent.Blue
		bg = blue.Surface
		if pressed {
			bg = blue.SurfacePressed
		} else if hovered {
			bg = blue.SurfaceHover
		}
		edge = blue.Border
		if tok.HighContrast || hovered || pressed {
			edge = blue.Mark
		}
		ink = blue.Mark
		if tok.Mode != theme.AppearanceLight {
			ink = blue.Text
		}
		return bg, edge, ink

	case Processing:
		if disabled {
			return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}
		ink = tok.Accent.Blue.Mark
		return tok.RestingSurface(tok.Surface.Subtle), tok.Border.Control, ink

	default:
		switch appearance {
		case Quiet:
			if disabled {
				return s.Transparent, s.Transparent, tok.Disabled.Icon
			}
			ink = tok.Text.Secondary
			if hovered || pressed || focused {
				ink = tok.Text.Primary
			}
			hoverEdge, pressEdge := s.Transparent, s.Transparent
			if tok.Traits.StrongBorders {
				hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
			}
			if tok.Traits.FlatRestingSurfaces {
				switch {
				case pressed:
					return tok.Surface.Canvas, pressEdge, ink
				case hovered:
					return tok.Surface.Canvas, hoverEdge, ink
				default:
					return s.Transparent, s.Transparent, ink
				}
			}
			switch {
			case pressed:
				return tok.Action.GhostPressed, pressEdge, ink
			case hovered:
				return tok.Action.GhostHover, hoverEdge, ink
			default:
				return s.Transparent, s.Transparent, ink
			}

		case Soft:
			if disabled {
				edge = s.Transparent
				if tok.Traits.StrokeElevation {
					edge = tok.Disabled.Border
				}
				return tok.Disabled.Surface, edge, tok.Disabled.Icon
			}
			bg = tok.Surface.Subtle
			switch {
			case tok.Traits.FlatRestingSurfaces:
				bg = tok.Surface.Canvas
			case pressed:
				bg = tok.Surface.Pressed
			case hovered:
				bg = tok.Surface.Hover
			}
			edge = s.Transparent
			if tok.Traits.StrokeElevation {
				switch {
				case pressed:
					edge = tok.Action.GhostBorderPressed
				case hovered:
					edge = tok.Border.Strong
				default:
					edge = tok.Border.Subtle
				}
			}
			return bg, edge, tok.Text.Primary

		default: // Outline
			if disabled {
				return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
			}
			bg = tok.Surface.Base
			switch {
			case tok.Traits.FlatRestingSurfaces:
				bg = tok.Surface.Canvas
			case pressed:
				bg = tok.Action.SecondaryPressed
			case hovered:
				bg = tok.Action.SecondaryHover
			}
			switch {
			case pressed:
				edge = tok.Action.SecondaryBorderPressed
			case hovered:
				edge = tok.Action.SecondaryBorderHover
			case tok.Traits.StrokeElevation || tok.HighContrast:
				edge = tok.Border.Control
			default:
				edge = tok.Border.Subtle
			}
			return bg, edge, tok.Text.Primary
		}
	}
}

type inPlaceGlyphState struct {
	phase      recordercore.Phase
	appearance Appearance
	snap       recordercore.InPlacePhaseSnapshot
	signal     recordercore.InPlaceSignal
	metrics    recorderMetrics
	disabled   bool
	reduced    bool
	paused     bool
}

func mountInPlaceGlyphs(
	c *ui.Context,
	b ui.Element,
	tokens ui.Reader[*theme.Tokens],
	metrics recorderMetrics,
	readState func() inPlaceGlyphState,
) (glyphEl ui.Element, stopPacer func()) {
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	glyphEl = ui.Box().Style(
		s.Width(metrics.GlyphBox),
		s.Height(metrics.GlyphBox),
		s.NoShrink(true),
	).AccessHidden(true)

	pacer := mount.NewFramePacer(c, glyphEl)
	paintutil.RepaintOnWindowState(glyphEl)

	glyphEl.Draw(func(p *ui.Painter, r ui.Rect) {
		if !rectVisible(p, r) {
			pacer.Cancel()
			return
		}
		st := readState()
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		dis := st.disabled || p.Disabled()
		red := st.reduced || p.ReduceMotion()
		paused := st.paused || dis || winHidden.Peek() || !winActive.Peek()
		hovered := !dis && p.Hovered()
		pressed := !dis && p.Pressed()
		focused := !dis && ui.Untrack(b.Focused)

		barPrimary := paintutil.Color(p.Theme(), tok.Accent.Blue.Text)
		barSecondary := paintutil.Color(p.Theme(), tok.Accent.Blue.Mark)
		if dis {
			barPrimary = paintutil.Color(p.Theme(), tok.Disabled.Icon)
			barSecondary = barPrimary
		}
		ringTrack := paintutil.Color(p.Theme(), tok.Progress.Track)

		now := p.Now()
		needInteractive := false
		needAmbient := false

		drawPhase := func(tok *theme.Tokens, target recordercore.Phase, alpha float32) {
			_, _, rawInk := inPlaceFaceColors(*tok, st.appearance, Phase(target), dis, hovered, pressed, focused)
			ink := paintutil.Color(p.Theme(), rawInk)
			switch target {
			case recordercore.PhaseRecording:
				reveal := alpha
				if red {
					reveal = 1
				}
				if drawInPlaceEqualizer(p, r, barPrimary, barSecondary, reveal, alpha, red, paused, now, st.snap.RecordingAt, st.signal, st.metrics) {
					needInteractive = true
				}
			case recordercore.PhaseProcessing:
				ringInk := ink
				track := ringTrack
				if alpha < .999 {
					ringInk = ringInk.Alpha(alpha)
					track = track.Alpha(alpha)
				}
				if drawProcessingRing(p, r, ringInk, track, red, paused, st.snap.ProcessingAt, st.metrics) {
					needAmbient = true
				}
			default:
				micInk := ink
				if alpha < .999 {
					micInk = micInk.Alpha(alpha)
				}
				iconRect := fromCoreRect(recordercore.InPlaceMicRect(toCoreRect(r), st.metrics.iconSize, alpha, red))
				p.Icon(icons.Mic(), iconRect, micInk)
			}
		}

		tf := recordercore.SampleInPlaceTransition(st.phase, st.snap.FromPhase, st.snap.Transitioning, st.snap.TransitionAt, now, inPlaceTransition, red, paused)
		if tf.NeedsFrame {
			needInteractive = true
		}
		if tf.HasFrom {
			drawPhase(tok, tf.FromPhase, tf.FromAlpha)
		}
		if tf.HasTo {
			drawPhase(tok, tf.ToPhase, tf.ToAlpha)
		}

		switch {
		case needInteractive:
			pacer.Request(p, interactivePace.Peek())
		case needAmbient:
			pacer.Request(p, ambientPace.Peek())
		default:
			pacer.Cancel()
		}
	})

	return glyphEl, func() { pacer.Cancel() }
}

func drawInPlaceEqualizer(
	p *ui.Painter,
	r ui.Rect,
	barPrimary, barSecondary s.Color,
	reveal, alpha float32,
	reduced, paused bool,
	now, started time.Time,
	signal recordercore.InPlaceSignal,
	metrics recorderMetrics,
) (needsFrame bool) {
	if !rectVisible(p, r) {
		return false
	}
	eq := recordercore.SampleInPlaceEqualizer(toCoreRect(r), inPlaceEqBars, signal, reveal, reduced, paused, now, started, metrics.Metrics)
	if !eq.Valid {
		return false
	}
	for i := range eq.Bars {
		bar := eq.Bars[i]
		fill := barSecondary.Mix(barPrimary, bar.MixWeight)
		if alpha < .999 {
			fill = fill.Alpha(alpha)
		}
		p.Fill(fromCoreRect(bar.Rect), fill, eq.Radius)
	}
	return eq.NeedsFrame
}
