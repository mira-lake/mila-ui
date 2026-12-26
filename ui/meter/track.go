package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func capacityGeometry(size CapacityBarSize) metercore.CapacityBarGeometry {
	return metercore.BarGeometry(size == CapacityBarCompact, theme.CapacityTrackCompactHeight, theme.CapacityTrackHeight)
}

func paintUnknownTrack(p *ui.Painter, r ui.Rect, ink s.Color, radius float32) {
	if paintutil.VisibleOverlap(r, p.Visible()) {
		p.StrokeDashed(r, ink, metercore.TrackRadius(r.H, radius), 1)
	}
}

func resolveProjection(v *float64, capacity, value float64, known bool) projectionState {
	if v == nil {
		return projectionState{}
	}
	ratio, ok := metercore.CapacityRatio(*v, capacity, false)
	if !ok {
		return projectionState{}
	}
	// Compare the readings before clamping their painted lengths.
	return projectionState{share: metercore.Clamp01(ratio), ok: true, exceeded: known && value > *v}
}

// The forecast must remain distinct from both observed ink and empty space
// even at the extremes of the window's tint preference.
func projectionTint(tok *theme.Tokens, ink, paper s.Color) s.Color {
	return tok.TintColor(ink, paper, theme.TintAmount(theme.DefaultTintAmount))
}

func physicalShare(share float64, rtl bool) float64 {
	if rtl {
		return 1 - share
	}
	return share
}

func paintProjection(p *ui.Painter, r ui.Rect, f projectionState, known bool, ink s.Color, tok *theme.Tokens, rtl bool) {
	if !f.ok || f.share <= 0 || !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	paper := metertrack.EmptyColor(*tok, false)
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
	color := projectionTint(tok, metertrack.Ink(p, tok, ink, tok.Accent.Blue.Mark), paintutil.PainterColor(p, tok, paper))
	if rtl {
		r.X += r.W * float32(1-f.share)
	}
	r.W *= float32(f.share)
	p.Fill(r, color, metercore.TrackRadius(r.H, tok.Radius.Control))
}

// A shorter forecast would be completely covered by the observation.
// Keep its endpoint visible without changing the reported meter value.
func bindProjection(track ui.Element, readForecast, peekForecast func() projectionState, readInk func() s.Color, tokens ui.Reader[*theme.Tokens], rtl ui.Reader[bool]) {
	type snapshot struct {
		forecast projectionState
		ink      s.Color
		rtl      bool
	}
	paintutil.RepaintOn(func() any { return snapshot{readForecast(), readInk(), rtl.Get()} }, track)
	track.DrawOver(func(p *ui.Painter, r ui.Rect) {
		f := peekForecast()
		if !f.exceeded || r.W <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		// Use a contrasting stroke and a gap even at the rail's rounded ends.
		// A separate Reference, when present, extends beyond this track.
		background := paintutil.PainterColor(p, tok, tok.Surface.Canvas)
		mark := paintutil.PainterColor(p, tok, tok.Text.Primary)
		metertrack.CapacityReference(p, r, physicalShare(f.share, rtl.Peek()), r.H, background, mark)
	})
}
