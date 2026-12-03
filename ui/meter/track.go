package meter

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The clipped rail and the projecting annotation have separate bounds. A
// reference never changes measured spans, and clipping never trims its ends.
type capacityBarGeometry struct {
	track, lane, mark float32
}

func capacityGeometry(size CapacityBarSize) capacityBarGeometry {
	if size == CapacityBarCompact {
		return capacityBarGeometry{track: theme.CapacityTrackCompactHeight, lane: 14, mark: capacityMarkHeight(theme.CapacityTrackCompactHeight)}
	}
	return capacityBarGeometry{track: theme.CapacityTrackHeight, lane: 28, mark: capacityMarkHeight(theme.CapacityTrackHeight)}
}

func capacityTrackRadius(height, radius float32) float32 {
	return min(radius, height/2)
}

func capacityMarkHeight(height float32) float32 {
	const overhang float32 = 4
	return height + 2*min(overhang, height/2)
}

func capacityTrack(c *ui.Context, height float32) ui.Element {
	return ui.Row(c).FillWidth().MinWidth(0).Height(height).Radius(capacityTrackRadius(height, theme.TokensOf(c).Radius.Control)).Clip()
}

func meterEmptyTrackColor(tok theme.Tokens, subtle bool) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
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
		p.StrokeDashed(r, ink, capacityTrackRadius(r.H, radius), 1)
	}
}

func capacityReference(p *ui.Painter, rail ui.Rect, share float64, markHeight float32, background, ink ui.Color) {
	if rail.W <= 0 {
		return
	}
	scale := p.Scale()
	// Snap both edges of the one-DIP line and side gaps to physical pixels.
	// At zero/full, keep the line inside the same horizontal coordinate plane.
	stroke := min(rail.W, max(1, float32(math.Round(float64(scale))))/scale)
	gap := max(1, float32(math.Round(float64(scale)))) / scale
	x := float32(math.Round(float64((rail.X+rail.W*float32(share)-stroke/2)*scale))) / scale
	x = max(rail.X, min(rail.X+rail.W-stroke, x))
	left, right := max(rail.X, x-gap), min(rail.X+rail.W, x+stroke+gap)
	if !paintutil.VisibleOverlap(ui.Rect{X: left, Y: rail.Y + (rail.H-markHeight)/2, W: right - left, H: markHeight}, p.Visible()) {
		return
	}
	p.Fill(ui.Rect{X: left, Y: rail.Y, W: right - left, H: rail.H}, background, 0)
	p.Fill(ui.Rect{X: x, Y: rail.Y + (rail.H-markHeight)/2, W: stroke, H: markHeight}, ink, 0)
}
