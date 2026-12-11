package recorder

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/recordercore"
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

func inPlaceFaceColors(tok theme.Tokens, appearance Appearance, phase Phase, disabled, hovered, pressed, focused bool) (bg, edge, ink ui.Color) {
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
				return ui.Transparent, ui.Transparent, tok.Disabled.Icon
			}
			ink = tok.Text.Secondary
			if hovered || pressed || focused {
				ink = tok.Text.Primary
			}
			hoverEdge, pressEdge := ui.Transparent, ui.Transparent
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
					return ui.Transparent, ui.Transparent, ink
				}
			}
			switch {
			case pressed:
				return tok.Action.GhostPressed, pressEdge, ink
			case hovered:
				return tok.Action.GhostHover, hoverEdge, ink
			default:
				return ui.Transparent, ui.Transparent, ink
			}

		case Soft:
			if disabled {
				edge = ui.Transparent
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
			edge = ui.Transparent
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

func inPlaceGlyphs(
	c *ui.Context,
	b ui.Element,
	tok theme.Tokens,
	phase recordercore.Phase,
	snap recordercore.InPlacePhaseSnapshot,
	ink ui.Color,
	disabled, reduced, paused bool,
	watch paintutil.DisabledWatch,
	signal recordercore.InPlaceSignal,
	metrics recorderMetrics,
) {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	barPrimary, barSecondary := tok.Accent.Blue.Text, tok.Accent.Blue.Mark
	if disabled {
		barPrimary, barSecondary = tok.Disabled.Icon, tok.Disabled.Icon
	}
	ringTrack := tok.Progress.Track

	b.Children(func() {
		c.Key("inplace-glyph")
		ui.Box(c).Size(metrics.GlyphBox, metrics.GlyphBox).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			if !rectVisible(p, r) {
				return
			}
			paused := paused || watch.Disabled(c)
			now := p.Now()
			drawPhase := func(target recordercore.Phase, alpha float32) {
				switch target {
				case recordercore.PhaseRecording:
					reveal := alpha
					if reduced {
						reveal = 1
					}
					drawInPlaceEqualizer(p, interactivePace, r, barPrimary, barSecondary, reveal, alpha, reduced, paused, now, snap.RecordingAt, signal, metrics)
				case recordercore.PhaseProcessing:
					ringInk := ink
					track := ringTrack
					if alpha < .999 {
						ringInk = ringInk.Alpha(alpha)
						track = track.Alpha(alpha)
					}
					drawProcessingRing(p, ambientPace, r, ringInk, track, reduced, paused, snap.ProcessingAt, metrics)
				default:
					micInk := ink
					if alpha < .999 {
						micInk = micInk.Alpha(alpha)
					}
					iconRect := fromCoreRect(recordercore.InPlaceMicRect(toCoreRect(r), metrics.iconSize, alpha, reduced))
					p.Icon(icons.Mic(), iconRect, micInk)
				}
			}

			tf := recordercore.SampleInPlaceTransition(phase, snap.FromPhase, snap.Transitioning, snap.TransitionAt, now, inPlaceTransition, reduced, paused)
			if tf.NeedsFrame {
				motion.RequestFrame(p, interactivePace)
			}
			if tf.HasFrom {
				drawPhase(tf.FromPhase, tf.FromAlpha)
			}
			if tf.HasTo {
				drawPhase(tf.ToPhase, tf.ToAlpha)
			}
		})
	})
}

func drawInPlaceEqualizer(
	p *ui.Painter, pace motion.FramePace,
	r ui.Rect,
	barPrimary, barSecondary ui.Color,
	reveal, alpha float32,
	reduced, paused bool,
	now, started time.Time,
	signal recordercore.InPlaceSignal,
	metrics recorderMetrics,
) {
	if !rectVisible(p, r) {
		return
	}
	eq := recordercore.SampleInPlaceEqualizer(toCoreRect(r), inPlaceEqBars, signal, reveal, reduced, paused, now, started, metrics.Metrics)
	if !eq.Valid {
		return
	}
	if eq.NeedsFrame {
		motion.RequestFrame(p, pace)
	}
	for i := range eq.Bars {
		bar := eq.Bars[i]
		fill := barSecondary.Mix(barPrimary, bar.MixWeight)
		if alpha < .999 {
			fill = fill.Alpha(alpha)
		}
		p.Fill(fromCoreRect(bar.Rect), fill, eq.Radius)
	}
}
