package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func capacityGeometry(size CapacityBarSize) metercore.CapacityBarGeometry {
	return metercore.BarGeometry(size == CapacityBarCompact, theme.CapacityTrackCompactHeight, theme.CapacityTrackHeight)
}

func capacityTrack(height float32, tokens ui.Reader[*theme.Tokens], fill func() s.Color) ui.Element {
	return ui.Row().Style(paintutil.TrackStyle(tokens, height, fill))
}

func meterEmptyTrackColor(tok theme.Tokens, subtle bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		return tok.Surface.Well
	}
	if subtle {
		return tok.Border.Subtle
	}
	return tok.Border.Base
}

func paintUnknownTrack(p *ui.Painter, r ui.Rect, ink s.Color, radius float32) {
	if paintutil.VisibleOverlap(r, p.Visible()) {
		p.StrokeDashed(r, ink, metercore.TrackRadius(r.H, radius), 1)
	}
}

func capacityReference(p *ui.Painter, rail ui.Rect, share float64, markHeight float32, background, ink s.Color) {
	cutout, mark, ok := metercore.ComputeReferenceMark(toCoreRect(rail), share, markHeight, p.Scale())
	if !ok {
		return
	}
	cutRect := fromCoreRect(cutout)
	markRect := fromCoreRect(mark)
	visRect := ui.Rect{X: cutRect.X, Y: markRect.Y, W: cutRect.W, H: markRect.H}
	if !paintutil.VisibleOverlap(visRect, p.Visible()) {
		return
	}
	p.Fill(cutRect, background, 0)
	p.Fill(markRect, ink, 0)
}

func paintProjection(p *ui.Painter, r ui.Rect, f projectionState, known bool, ink s.Color, tok *theme.Tokens) {
	if !f.ok || f.share <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	paper := meterEmptyTrackColor(*tok, false)
	if !known {
		// Reserve room for the dashed edge of an unobserved track.
		paper = tok.Surface.Canvas
		inset := theme.BorderWidthBase
		r.X += inset
		r.Y += inset
		r.W -= 2 * inset
		r.H -= 2 * inset
	}
	if r.W <= 0 || r.H <= 0 {
		return
	}
	// Keep all three levels distinct even at minimum or maximum theme tint.
	color := tok.TintColor(paintutil.PainterColor(p, tok, ink), paintutil.PainterColor(p, tok, paper), theme.TintAmount(theme.DefaultTintAmount))
	r.W *= float32(f.share)
	p.Fill(r, color, metercore.TrackRadius(r.H, tok.Radius.Control))
}

// A shorter forecast would be completely covered by the observation.
// Keep its endpoint visible without changing the reported meter value.
func bindProjection(track ui.Element, forecast ui.Reader[projectionState], ink ui.Reader[s.Color], tokens ui.Reader[*theme.Tokens]) {
	type snapshot struct {
		forecast projectionState
		ink      s.Color
	}
	paintutil.RepaintOn(func() any { return snapshot{forecast.Get(), ink.Get()} }, track)
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		f := forecast.Peek()
		if !f.exceeded || r.W <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		// Use a contrasting stroke and a gap even at the rail's rounded ends.
		// A separate Reference, when present, extends beyond this track.
		background := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
		mark := paintutil.PainterColor(p, tok, tok.Text.Primary)
		capacityReference(p, r, f.share, r.H, background, mark)
	})
}
