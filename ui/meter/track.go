package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func capacityGeometry(size CapacityBarSize) metercore.CapacityBarGeometry {
	return metercore.BarGeometry(size == CapacityBarCompact, theme.CapacityTrackCompactHeight, theme.CapacityTrackHeight)
}

func capacityTrack(c *ui.Context, height float32) ui.Element {
	return ui.Row(c).FillWidth().MinWidth(0).Height(height).Radius(metercore.TrackRadius(height, theme.TokensOf(c).Radius.Control)).Clip()
}

func meterEmptyTrackColor(tok theme.Tokens, subtle bool) ui.Color {
	if tok.Traits.FlatRestingSurfaces {
		if tok.HighContrast {
			return tok.Progress.Track
		}
		return tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
	}
	if subtle {
		return tok.Border.Subtle
	}
	return tok.Border.Base
}

func paintUnknownTrack(p *ui.Painter, r ui.Rect, ink ui.Color, radius float32) {
	if paintutil.VisibleOverlap(r, p.Visible()) {
		p.StrokeDashed(r, ink, metercore.TrackRadius(r.H, radius), 1)
	}
}

func capacityReference(p *ui.Painter, rail ui.Rect, share float64, markHeight float32, background, ink ui.Color) {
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
