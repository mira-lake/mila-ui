package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var precisionThumbAnim = ui.Animation{
	Duration: theme.DurationFast,
	Ease:     ui.EaseOut,
}

func resolvePrecisionPalette(tok *theme.Tokens, native *ui.Theme, disabled bool) themerecipe.PrecisionTrackPlan {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	return themerecipe.PrecisionTrack(tok, native, disabled)
}

func paintPrecisionTrack(p *ui.Painter, r ui.Rect, inset, cy float32, pal themerecipe.PrecisionTrackPlan, ticks int, fillStartX, fillEndX float32) {
	geom := slidercore.ComputePrecisionTrack(sliderface.ToCoreRect(r), inset, cy, fillStartX, fillEndX)
	if !geom.Valid {
		return
	}
	trackRect := sliderface.FromCoreRect(geom.TrackRect)
	p.Fill(trackRect, pal.TrackBg, geom.TrackRadius)
	if pal.TrackBorder.A != 0 {
		p.Border(trackRect, pal.TrackBorder, theme.BorderWidthBase, geom.TrackRadius)
	}
	if geom.HasFill {
		p.Fill(sliderface.FromCoreRect(geom.FillRect), pal.Fill, geom.TrackRadius)
	}
	if ticks > 1 {
		var tickBuf [slidercore.PrecisionMaxTicks]slidercore.PrecisionTick
		for _, tk := range slidercore.AppendPrecisionTicks(tickBuf[:0], geom, ticks) {
			ink := pal.TickEmpty
			if tk.Filled {
				ink = pal.TickFilled
			}
			p.Fill(sliderface.FromCoreRect(tk.Rect), ink, tk.Radius)
		}
	}
}

func paintPrecisionThumb(p *ui.Painter, tok *theme.Tokens, cx, cy, hover, active float32, focused bool, pal themerecipe.PrecisionTrackPlan) {
	geom := themerecipe.PrecisionThumbGeometry(tok, p.Theme(), cx, cy, hover, active, focused)
	if geom.DrawHalo {
		p.Border(ui.Rect{X: geom.Halo[0], Y: geom.Halo[1], W: geom.Halo[2], H: geom.Halo[3]}, pal.Focus.Halo, theme.BorderWidthStrong, geom.HaloRadius)
	}
	outerRect := ui.Rect{X: geom.Outer[0], Y: geom.Outer[1], W: geom.Outer[2], H: geom.Outer[3]}
	p.Fill(ui.Rect{X: geom.Inner[0], Y: geom.Inner[1], W: geom.Inner[2], H: geom.Inner[3]}, pal.ThumbCore, geom.InnerR)
	p.Border(outerRect, pal.ThumbRing, geom.RingW, geom.OuterR)
	if focused {
		sliderface.PaintFocus(p, outerRect, geom.OuterR, pal.Focus)
	}
}
