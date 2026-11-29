package slider

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	precisionTrackHeight     float32 = 4
	precisionThumbRestR      float32 = 8
	precisionThumbHoverR     float32 = 8.5
	precisionThumbActiveR    float32 = 9
	precisionThumbInnerR     float32 = 6
	precisionThumbHCInnerR   float32 = 5
	precisionTickWidth       float32 = 1.5
	precisionTickHeight      float32 = 3.5
	precisionTickOffsetBelow float32 = 12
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
		if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
			pal.trackBorder = tok.Disabled.Border
		}
		pal.tickEmpty = tok.Disabled.Border
		pal.tickFilled = tok.Disabled.Icon
		return pal
	}

	pal.fill = tok.Text.Primary
	pal.thumbRing = tok.Text.Primary
	switch tok.Mode {
	case theme.AppearanceBlack:
		pal.trackBg = tok.Progress.Track
		pal.trackBorder = tok.Border.Subtle
		if tok.HighContrast {
			pal.trackBorder = tok.Border.Control
		}
	case theme.AppearanceDark:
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

func sliderTickCount(minVal, maxVal, step float64) int {
	if step <= 0 || maxVal <= minVal {
		return 0
	}
	n := int(math.Floor((maxVal-minVal)/step+1e-9)) + 1
	if n > 61 {
		return 0
	}
	return n
}

func sliderFraction(v, minVal, maxVal float64) float32 {
	if maxVal <= minVal || math.IsNaN(v) {
		return 0
	}
	return float32(math.Max(0, math.Min(1, (v-minVal)/(maxVal-minVal))))
}

func sliderVisualFraction(v, minVal, maxVal float64, rtl bool) float32 {
	f := sliderFraction(v, minVal, maxVal)
	if rtl {
		return 1 - f
	}
	return f
}

func sliderThumbCenterX(x, w, inset, visualFrac float32) float32 {
	if w <= 2*inset {
		return x + w/2
	}
	return x + inset + (w-2*inset)*visualFrac
}

func precisionFillStart(r ui.Rect, inset float32, rtl bool) float32 {
	if rtl {
		return min(r.X+r.W, r.X+r.W-inset+precisionThumbRestR)
	}
	return max(r.X, r.X+inset-precisionThumbRestR)
}

func paintPrecisionTrack(p *ui.Painter, r ui.Rect, inset, cy float32, pal precisionPalette, ticks int, fillStartX, fillEndX float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	xMin := r.X + inset
	xMax := r.X + r.W - inset
	if xMax < xMin {
		mid := r.X + r.W/2
		xMin, xMax = mid, mid
	}
	trackLeft := max(r.X, xMin-precisionThumbRestR)
	trackRight := min(r.X+r.W, xMax+precisionThumbRestR)
	trackW := max(0, trackRight-trackLeft)
	if trackW <= 0 {
		return
	}
	trackR := precisionTrackHeight / 2
	trackRect := ui.Rect{
		X: trackLeft,
		Y: cy - trackR,
		W: trackW,
		H: precisionTrackHeight,
	}
	p.Fill(trackRect, pal.trackBg, trackR)
	if pal.trackBorder.A != 0 {
		p.Stroke(trackRect, pal.trackBorder, trackR, theme.BorderWidthBase)
	}

	fl := max(trackLeft, min(fillStartX, fillEndX))
	fr := min(trackRight, max(fillStartX, fillEndX))
	if fr > fl {
		p.Fill(ui.Rect{
			X: fl,
			Y: trackRect.Y,
			W: fr - fl,
			H: precisionTrackHeight,
		}, pal.fill, trackR)
	}

	if ticks > 1 {
		tickY := cy + precisionTickOffsetBelow
		span := max(0, xMax-xMin)
		for i := range ticks {
			tx := xMin + span*float32(i)/float32(ticks-1)
			ink := pal.tickEmpty
			if fr > fl && tx >= fl-0.5 && tx <= fr+0.5 {
				ink = pal.tickFilled
			}
			p.Fill(ui.Rect{
				X: tx - precisionTickWidth/2,
				Y: tickY,
				W: precisionTickWidth,
				H: precisionTickHeight,
			}, ink, precisionTickWidth/2)
		}
	}
}

func paintPrecisionThumb(p *ui.Painter, cx, cy, hover, active float32, focused bool, pal precisionPalette) {
	hover = max(0, min(1, hover))
	active = max(0, min(1, active))
	emphasis := max(hover, active)
	outerR := precisionThumbRestR +
		(precisionThumbHoverR-precisionThumbRestR)*emphasis +
		(precisionThumbActiveR-precisionThumbHoverR)*active
	innerR := precisionThumbInnerR
	if pal.highContrast {
		innerR = precisionThumbHCInnerR
	}
	ringW := max(theme.BorderWidthStrong, outerR-innerR)
	outerRect := ui.Rect{
		X: cx - outerR,
		Y: cy - outerR,
		W: 2 * outerR,
		H: 2 * outerR,
	}
	innerRect := ui.Rect{
		X: cx - innerR,
		Y: cy - innerR,
		W: 2 * innerR,
		H: 2 * innerR,
	}
	if focused && pal.focus.Halo.A != 0 {
		width := pal.focus.Width
		if width <= 0 {
			width = theme.BorderWidthStrong
		}
		haloD := pal.focus.Offset + width + theme.BorderWidthStrong
		haloRect := ui.Rect{
			X: outerRect.X - haloD,
			Y: outerRect.Y - haloD,
			W: outerRect.W + 2*haloD,
			H: outerRect.H + 2*haloD,
		}
		p.Stroke(haloRect, pal.focus.Halo, outerR+haloD, theme.BorderWidthStrong)
	}
	p.Fill(innerRect, pal.thumbCore, innerR)
	p.Stroke(outerRect, pal.thumbRing, outerR, ringW)
	if focused {
		paintSliderFocus(p, outerRect, outerR, pal.focus)
	}
}

func animatePrecisionLevel(el ui.Element, key string, target float32, snap bool) float32 {
	if snap {
		return el.Jump(key, target)
	}
	return el.AnimateTo(key, target, precisionThumbAnim)
}
