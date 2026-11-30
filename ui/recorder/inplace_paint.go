package recorder

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type inPlaceEqSpec struct {
	peak    float32
	staticH float32
	period  time.Duration
	phase   float64
	inner   bool
}

// The four bars use different peaks and periods. In reduced motion, staticH
// preserves their distinct heights without scheduling animation frames.
var inPlaceEqBars = [4]inPlaceEqSpec{
	{peak: 0.62, staticH: 0.44, period: 880 * time.Millisecond, phase: 0.42, inner: false},
	{peak: 1.00, staticH: 0.94, period: 660 * time.Millisecond, phase: 0.14, inner: true},
	{peak: 0.78, staticH: 0.66, period: 980 * time.Millisecond, phase: 0.67, inner: true},
	{peak: 0.90, staticH: 0.82, period: 760 * time.Millisecond, phase: 0.29, inner: false},
}

func inPlaceFaceColors(tok theme.Tokens, appearance Appearance, phase Phase, disabled, hovered, pressed, focused bool) (bg, edge, ink ui.Color) {
	black := tok.Mode == theme.AppearanceBlack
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
		if black {
			return tok.Surface.Canvas, tok.Border.Control, ink
		}
		return tok.Surface.Subtle, tok.Border.Control, ink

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
			if black || tok.HighContrast {
				hoverEdge, pressEdge = tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
			}
			if black {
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
				if black {
					edge = tok.Disabled.Border
				}
				return tok.Disabled.Surface, edge, tok.Disabled.Icon
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, tok.Action.GhostBorderPressed, tok.Text.Primary
				case hovered:
					return tok.Surface.Canvas, tok.Border.Strong, tok.Text.Primary
				default:
					return tok.Surface.Canvas, tok.Border.Subtle, tok.Text.Primary
				}
			}
			switch {
			case pressed:
				return tok.Surface.Pressed, ui.Transparent, tok.Text.Primary
			case hovered:
				return tok.Surface.Hover, ui.Transparent, tok.Text.Primary
			default:
				return tok.Surface.Subtle, ui.Transparent, tok.Text.Primary
			}

		default: // Outline
			if disabled {
				return tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
			}
			if black {
				switch {
				case pressed:
					return tok.Surface.Canvas, tok.Action.SecondaryBorderPressed, tok.Text.Primary
				case hovered:
					return tok.Surface.Canvas, tok.Action.SecondaryBorderHover, tok.Text.Primary
				default:
					return tok.Surface.Canvas, tok.Border.Control, tok.Text.Primary
				}
			}
			switch {
			case pressed:
				return tok.Action.SecondaryPressed, tok.Action.SecondaryBorderPressed, tok.Text.Primary
			case hovered:
				return tok.Action.SecondaryHover, tok.Action.SecondaryBorderHover, tok.Text.Primary
			default:
				edge = tok.Border.Subtle
				if tok.HighContrast {
					edge = tok.Border.Control
				}
				return tok.Surface.Base, edge, tok.Text.Primary
			}
		}
	}
}

func inPlaceGlyphs(
	c *ui.Context,
	b ui.Element,
	tok theme.Tokens,
	phase, fromPhase Phase,
	transitioning bool,
	transitionAt time.Time,
	ink ui.Color,
	disabled, reduced, paused bool,
	watch paintutil.DisabledWatch,
	recordingAt, processingAt time.Time,
	sampleBins [4]float32,
	samplesSupplied bool,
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
		ui.Box(c).Size(metrics.glyphBox, metrics.glyphBox).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			if !rectVisible(p, r) {
				return
			}
			paused := paused || watch.Disabled(c)
			drawPhase := func(target Phase, alpha float32) {
				if alpha <= .01 {
					return
				}
				switch target {
				case Recording:
					reveal := alpha
					if reduced {
						reveal = 1
					}
					drawInPlaceEqualizer(p, interactivePace, r, barPrimary, barSecondary, reveal, alpha, reduced, paused, recordingAt, sampleBins, samplesSupplied, metrics.size)
				case Processing:
					ringInk := ink
					track := ringTrack
					if alpha < .999 {
						ringInk = ringInk.Alpha(alpha)
						track = track.Alpha(alpha)
					}
					drawProcessingRing(p, ambientPace, r, ringInk, track, reduced, paused, processingAt, metrics)
				default:
					micInk := ink
					if alpha < .999 {
						micInk = micInk.Alpha(alpha)
					}
					size := metrics.iconSize
					if !reduced && alpha < .999 {
						size *= .84 + .16*alpha
					}
					iconRect := ui.Rect{
						X: r.X + (r.W-size)/2,
						Y: r.Y + (r.H-size)/2,
						W: size,
						H: size,
					}
					p.Icon(icons.Mic(), iconRect, micInk)
				}
			}

			if !transitioning || reduced || paused || fromPhase == phase {
				drawPhase(phase, 1)
				return
			}
			dt := max(0, p.Now().Sub(transitionAt))
			if dt >= inPlaceTransition {
				drawPhase(phase, 1)
				return
			}
			t := float32(dt) / float32(inPlaceTransition)
			inv := 1 - t
			eased := 1 - inv*inv*inv
			motion.RequestFrame(p, interactivePace)
			drawPhase(fromPhase, 1-eased)
			drawPhase(phase, eased)
		})
	})
}

func inPlaceEqualizerMetrics(size Size) (barW, gap, minH, maxH float32) {
	switch size {
	case SizeSmall:
		return 2.0, 2.0, 3.5, 13.0
	case SizeMedium:
		return 3.0, 2.0, 4.5, 16.5
	default:
		return 3.0, 3.0, 5.0, 18.0
	}
}

func drawInPlaceEqualizer(
	p *ui.Painter, pace motion.FramePace,
	r ui.Rect,
	barPrimary, barSecondary ui.Color,
	reveal, alpha float32,
	reduced, paused bool,
	started time.Time,
	sampleBins [4]float32,
	samplesSupplied bool,
	size Size,
) {
	if !rectVisible(p, r) {
		return
	}
	barW, gap, minH, maxH := inPlaceEqualizerMetrics(size)
	count := len(inPlaceEqBars)
	totalW := float32(count)*barW + float32(count-1)*gap
	startX := r.X + (r.W-totalW)/2
	midY := r.Y + r.H/2
	radius := barW / 2

	hasAudibleSample := false
	if samplesSupplied {
		for _, v := range sampleBins {
			if v > 0.001 {
				hasAudibleSample = true
				break
			}
		}
	}

	animated := !reduced && !paused && (!samplesSupplied || hasAudibleSample)
	var elapsed time.Duration
	if animated {
		elapsed = max(0, p.Now().Sub(started))
		motion.RequestFrame(p, pace)
	}

	for i, spec := range inPlaceEqBars {
		var ratio float32
		if samplesSupplied {
			sample := sampleBins[i]
			if sample > 0.001 {
				base := spec.peak * (0.14 + 0.86*sample)
				if animated {
					sec := float64(elapsed) / float64(spec.period)
					w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+spec.phase))
					w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+spec.phase*1.73))
					shimmer := float32(0.88 + 0.12*(0.74*w1+0.26*w2))
					ratio = base * shimmer
				} else {
					ratio = base
				}
			}
		} else if animated {
			sec := float64(elapsed) / float64(spec.period)
			w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+spec.phase))
			w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+spec.phase*1.73))
			organic := float32(0.24 + 0.76*(0.74*w1+0.26*w2))
			ratio = spec.peak * organic
		} else {
			ratio = spec.staticH
		}

		// Scale height smoothly out of the vertical centerline during morph-in/out.
		targetH := minH + (maxH-minH)*ratio
		h := minH + (targetH-minH)*reveal
		x := startX + float32(i)*(barW+gap)
		bar := ui.Rect{X: x, Y: midY - h/2, W: barW, H: h}

		mixWeight := float32(0.18) + 0.52*ratio
		if spec.inner {
			mixWeight = float32(0.55) + 0.45*ratio
		}
		fill := barSecondary.Mix(barPrimary, mixWeight)
		if alpha < .999 {
			fill = fill.Alpha(alpha)
		}
		p.Fill(bar, fill, radius)
	}
}
