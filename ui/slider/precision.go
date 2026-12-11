package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var precisionThumbAnim = ui.Animation{
	Duration: theme.DurationFast,
	Ease:     ui.EaseOut,
}

type precisionPalette struct {
	trackBg      ui.Color
	trackBorder  ui.Color
	fill         ui.Color
	thumbCore    ui.Color
	thumbRing    ui.Color
	tickEmpty    ui.Color
	tickFilled   ui.Color
	bubbleBg     ui.Color
	bubbleFg     ui.Color
	focus        theme.FocusTokens
	highContrast bool
}

func resolvePrecisionPalette(tok theme.Tokens, disabled bool) precisionPalette {
	pal := precisionPalette{
		bubbleBg:     tok.Text.Primary,
		focus:        tok.Focus,
		highContrast: tok.HighContrast,
	}
	if tok.Mode == theme.AppearanceLight {
		pal.bubbleFg = tok.Surface.Overlay
		pal.thumbCore = tok.Surface.Overlay
	} else {
		pal.bubbleFg = tok.Surface.Canvas
		pal.thumbCore = tok.Surface.Canvas
	}

	if disabled {
		pal.fill = tok.Disabled.Icon
		pal.thumbRing = tok.Disabled.Icon
		pal.thumbCore = tok.Surface.Canvas
		pal.trackBg = tok.Surface.Canvas.Mix(tok.Disabled.Icon, .28)
		if tok.Traits.StrongBorders {
			pal.trackBorder = tok.Disabled.Border
		}
		pal.tickEmpty = tok.Disabled.Border
		pal.tickFilled = tok.Disabled.Icon
		return pal
	}

	pal.fill = tok.Text.Primary
	pal.thumbRing = tok.Text.Primary
	switch {
	case tok.Traits.StrokeElevation:
		pal.trackBg = tok.Progress.Track
		pal.trackBorder = tok.Border.Subtle
		if tok.HighContrast {
			pal.trackBorder = tok.Border.Control
		}
	case tok.Mode == theme.AppearanceDark:
		pal.trackBg = tok.Progress.Track
		if tok.HighContrast {
			pal.trackBorder = tok.Border.Control
		}
	default:
		if tok.HighContrast {
			pal.trackBg = tok.Progress.Track
			pal.trackBorder = tok.Border.Control
		} else {
			pal.trackBg = tok.Progress.Track.Mix(tok.Border.Control, .18)
		}
	}

	if tok.HighContrast {
		pal.tickEmpty = tok.Text.Secondary
		pal.tickFilled = tok.Text.Primary
	} else {
		pal.tickEmpty = tok.Border.Control
		pal.tickFilled = tok.Text.Muted
	}
	return pal
}

func paintPrecisionTrack(p *ui.Painter, r ui.Rect, inset, cy float32, pal precisionPalette, ticks int, fillStartX, fillEndX float32) {
	geom := slidercore.ComputePrecisionTrack(toCoreRect(r), inset, cy, fillStartX, fillEndX)
	if !geom.Valid {
		return
	}
	trackRect := fromCoreRect(geom.TrackRect)
	p.Fill(trackRect, pal.trackBg, geom.TrackRadius)
	if pal.trackBorder.A != 0 {
		p.Stroke(trackRect, pal.trackBorder, geom.TrackRadius, theme.BorderWidthBase)
	}
	if geom.HasFill {
		p.Fill(fromCoreRect(geom.FillRect), pal.fill, geom.TrackRadius)
	}
	if ticks > 1 {
		var tickBuf [slidercore.PrecisionMaxTicks]slidercore.PrecisionTick
		for _, tk := range slidercore.AppendPrecisionTicks(tickBuf[:0], geom, ticks) {
			ink := pal.tickEmpty
			if tk.Filled {
				ink = pal.tickFilled
			}
			p.Fill(fromCoreRect(tk.Rect), ink, tk.Radius)
		}
	}
}

func paintPrecisionThumb(p *ui.Painter, cx, cy, hover, active float32, focused bool, pal precisionPalette) {
	geom := slidercore.ComputePrecisionThumb(
		cx, cy, hover, active,
		theme.BorderWidthStrong, pal.focus.Offset, pal.focus.Width,
		pal.highContrast, focused, pal.focus.Halo.A != 0,
	)
	if geom.HasHalo {
		p.Stroke(fromCoreRect(geom.HaloRect), pal.focus.Halo, geom.HaloRadius, theme.BorderWidthStrong)
	}
	outerRect := fromCoreRect(geom.OuterRect)
	p.Fill(fromCoreRect(geom.InnerRect), pal.thumbCore, geom.InnerR)
	p.Stroke(outerRect, pal.thumbRing, geom.OuterR, geom.RingW)
	if focused {
		paintSliderFocus(p, outerRect, geom.OuterR, pal.focus)
	}
}

func animatePrecisionLevel(el ui.Element, key string, target float32, snap bool) float32 {
	if snap {
		return el.Jump(key, target)
	}
	return el.AnimateTo(key, target, precisionThumbAnim)
}
