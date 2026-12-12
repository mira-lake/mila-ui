package slider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var precisionThumbAnim = ui.Animation{
	Duration: theme.DurationFast,
	Ease:     ui.EaseOut,
}

type precisionPalette struct {
	trackBg      s.Color
	trackBorder  s.Color
	fill         s.Color
	thumbCore    s.Color
	thumbRing    s.Color
	tickEmpty    s.Color
	tickFilled   s.Color
	bubbleBg     s.Color
	bubbleFg     s.Color
	focus        theme.FocusTokens
	highContrast bool
}

func resolvePrecisionPalette(tok *theme.Tokens, native *ui.Theme, disabled bool) precisionPalette {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	res := func(c s.Color) s.Color { return paintutil.Color(native, c) }
	canvas := res(tok.Surface.Canvas)
	overlayBg := res(tok.Surface.Overlay)
	primary := res(tok.Text.Primary)
	secondary := res(tok.Text.Secondary)
	muted := res(tok.Text.Muted)
	borderCtrl := res(tok.Border.Control)
	borderSubtle := res(tok.Border.Subtle)
	progTrack := res(tok.Progress.Track)
	disIcon := res(tok.Disabled.Icon)
	disBorder := res(tok.Disabled.Border)

	focus := tok.Focus
	focus.Ring = res(focus.Ring)
	focus.Halo = res(focus.Halo)

	pal := precisionPalette{
		bubbleBg:     primary,
		focus:        focus,
		highContrast: tok.HighContrast,
	}
	if tok.Mode == theme.AppearanceLight {
		pal.bubbleFg = overlayBg
		pal.thumbCore = overlayBg
	} else {
		pal.bubbleFg = canvas
		pal.thumbCore = canvas
	}

	if disabled {
		pal.fill = disIcon
		pal.thumbRing = disIcon
		pal.thumbCore = canvas
		pal.trackBg = canvas.Mix(disIcon, .28)
		if tok.Traits.StrongBorders {
			pal.trackBorder = disBorder
		}
		pal.tickEmpty = disBorder
		pal.tickFilled = disIcon
		return pal
	}

	pal.fill = primary
	pal.thumbRing = primary
	switch {
	case tok.Traits.StrokeElevation:
		pal.trackBg = progTrack
		pal.trackBorder = borderSubtle
		if tok.HighContrast {
			pal.trackBorder = borderCtrl
		}
	case tok.Mode == theme.AppearanceDark:
		pal.trackBg = progTrack
		if tok.HighContrast {
			pal.trackBorder = borderCtrl
		}
	default:
		if tok.HighContrast {
			pal.trackBg = progTrack
			pal.trackBorder = borderCtrl
		} else {
			pal.trackBg = progTrack.Mix(borderCtrl, .18)
		}
	}

	if tok.HighContrast {
		pal.tickEmpty = secondary
		pal.tickFilled = primary
	} else {
		pal.tickEmpty = borderCtrl
		pal.tickFilled = muted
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
		p.Border(trackRect, pal.trackBorder, theme.BorderWidthBase, geom.TrackRadius)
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
		p.Border(fromCoreRect(geom.HaloRect), pal.focus.Halo, theme.BorderWidthStrong, geom.HaloRadius)
	}
	outerRect := fromCoreRect(geom.OuterRect)
	p.Fill(fromCoreRect(geom.InnerRect), pal.thumbCore, geom.InnerR)
	p.Border(outerRect, pal.thumbRing, geom.RingW, geom.OuterR)
	if focused {
		paintSliderFocus(p, outerRect, geom.OuterR, pal.focus)
	}
}
