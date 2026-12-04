package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	floatNotchCubicKappa   float32 = 0.55228475
	floatNotchPad          float32 = 4
	floatNotchOpenStart    float32 = 0.35
	floatNotchSmallCenterY float32 = -1.5
)

type floatNotchSpec struct {
	labelHandle *ui.Handle
	raisedStart float32
	raisedEnd   float32
	radius      float32
	open        float32
	rtl         bool
}

func floatNotchOpen(floatProgress float32) float32 {
	if floatProgress <= floatNotchOpenStart {
		return 0
	}
	if floatProgress >= 1 {
		return 1
	}
	return (floatProgress - floatNotchOpenStart) / (1 - floatNotchOpenStart)
}

func (s floatNotchSpec) gapBounds(c *ui.Context, r ui.Rect) (start, end float32, ok bool) {
	if s.open <= 0 || s.labelHandle == nil || r.W <= 0 {
		return 0, 0, false
	}
	boxW := max(float32(0), r.W-s.raisedStart-s.raisedEnd)
	if boxW <= 0 {
		return 0, 0, false
	}
	// Read the committed layout width of the actual floating label node so the
	// cutout follows inherited Font(), LetterSpacing(), locale shaping, and
	// single-line ellipsis truncation without re-shaping text in Draw/DrawOver.
	laidW := s.labelHandle.Bounds(c).W
	renderedW := min(laidW, boxW) * floatLabelScale
	if renderedW <= 0 {
		return 0, 0, false
	}

	var fullStart, fullEnd float32
	if s.rtl {
		fullEnd = r.X + r.W - s.raisedStart + floatNotchPad
		fullStart = r.X + r.W - s.raisedStart - renderedW - floatNotchPad
	} else {
		fullStart = r.X + s.raisedStart - floatNotchPad
		fullEnd = r.X + s.raisedStart + renderedW + floatNotchPad
	}

	minX := r.X + s.radius + 1
	maxX := r.X + r.W - s.radius - 1
	fullStart = max(fullStart, minX)
	fullEnd = min(fullEnd, maxX)
	if fullEnd <= fullStart {
		return 0, 0, false
	}

	mid := (fullStart + fullEnd) * 0.5
	half := (fullEnd - fullStart) * 0.5 * s.open
	return mid - half, mid + half, true
}

func paintFloatNotchedBorder(c *ui.Context, p *ui.Painter, r ui.Rect, edge ui.Color, spec floatNotchSpec, path *ui.Path) {
	gapStart, gapEnd, notched := spec.gapBounds(c, r)
	if !notched {
		p.Stroke(r, edge, spec.radius, theme.BorderWidthBase)
		return
	}
	strokeNotchedRoundedRect(p, path, r, spec.radius, theme.BorderWidthBase, edge, ui.ButtCap, gapStart, gapEnd)
}

type floatFocusStyle struct {
	ring, halo    ui.Color
	width, offset float32
}

func resolveFloatFocusStyle(tok theme.Tokens, invalid bool) floatFocusStyle {
	ring, halo := tok.Focus.Ring, tok.Focus.Halo
	if invalid {
		ring, halo = tok.Focus.InvalidRing, tok.Focus.InvalidHalo
	}
	if tok.Mode == theme.AppearanceBlack {
		halo = ui.Color{}
	}
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	return floatFocusStyle{
		ring:   ring,
		halo:   halo,
		width:  width,
		offset: tok.Focus.Offset,
	}
}

func paintFloatNotchedFocusRing(c *ui.Context, p *ui.Painter, r ui.Rect, style floatFocusStyle, spec floatNotchSpec, path *ui.Path) {
	expand := style.offset + style.width
	outer := ui.Rect{
		X: r.X - expand,
		Y: r.Y - expand,
		W: r.W + 2*expand,
		H: r.H + 2*expand,
	}
	ringRadius := max(float32(0), spec.radius+expand)

	gapStart, gapEnd, notched := spec.gapBounds(c, r)
	if !notched {
		if style.halo.A > 0 {
			const haloWidth = float32(2)
			haloRect := ui.Rect{
				X: outer.X - haloWidth,
				Y: outer.Y - haloWidth,
				W: outer.W + 2*haloWidth,
				H: outer.H + 2*haloWidth,
			}
			p.Stroke(haloRect, style.halo, ringRadius+haloWidth, haloWidth)
		}
		p.Stroke(outer, style.ring, ringRadius, style.width)
		return
	}

	if style.halo.A > 0 {
		const haloWidth = float32(2)
		haloRect := ui.Rect{
			X: outer.X - haloWidth,
			Y: outer.Y - haloWidth,
			W: outer.W + 2*haloWidth,
			H: outer.H + 2*haloWidth,
		}
		capInset := haloWidth * 0.5
		strokeNotchedRoundedRect(p, path, haloRect, ringRadius+haloWidth, haloWidth, style.halo, ui.RoundCap, gapStart-capInset, gapEnd+capInset)
	}

	capInset := style.width * 0.5
	strokeNotchedRoundedRect(p, path, outer, ringRadius, style.width, style.ring, ui.RoundCap, gapStart-capInset, gapEnd+capInset)
}

// strokeNotchedRoundedRect paints an inset-aligned rounded rectangle outline
// with a horizontal opening along its top edge between gapStart and gapEnd.
// Callers may pass a per-instance reusable path buffer to reduce steady-state
// allocations; StrokePath synchronously flattens path before returning.
func strokeNotchedRoundedRect(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col ui.Color, capStyle ui.LineCap, gapStart, gapEnd float32) {
	if r.W <= 0 || r.H <= 0 || width <= 0 || col.A == 0 {
		return
	}
	half := width * 0.5
	x0, y0 := r.X+half, r.Y+half
	x1, y1 := r.X+r.W-half, r.Y+r.H-half
	if x1 <= x0 || y1 <= y0 {
		return
	}

	cr := max(float32(0), radius-half)
	cr = min(cr, min((x1-x0)*0.5, (y1-y0)*0.5))

	minGap := x0 + cr
	maxGap := x1 - cr
	gapStart = max(gapStart, minGap)
	gapEnd = min(gapEnd, maxGap)
	if gapEnd <= gapStart {
		p.Stroke(r, col, radius, width)
		return
	}

	path.Reset()
	path.Cap(capStyle).Join(ui.RoundJoin)
	path.MoveTo(gapEnd, y0)
	if cr <= 0 {
		path.LineTo(x1, y0)
		path.LineTo(x1, y1)
		path.LineTo(x0, y1)
		path.LineTo(x0, y0)
		path.LineTo(gapStart, y0)
	} else {
		k := cr * floatNotchCubicKappa
		if gapEnd < x1-cr {
			path.LineTo(x1-cr, y0)
		}
		path.CubeTo(x1-cr+k, y0, x1, y0+cr-k, x1, y0+cr)
		path.LineTo(x1, y1-cr)
		path.CubeTo(x1, y1-cr+k, x1-cr+k, y1, x1-cr, y1)
		path.LineTo(x0+cr, y1)
		path.CubeTo(x0+cr-k, y1, x0, y1-cr+k, x0, y1-cr)
		path.LineTo(x0, y0+cr)
		path.CubeTo(x0, y0+cr-k, x0+cr-k, y0, x0+cr, y0)
		if gapStart > x0+cr {
			path.LineTo(gapStart, y0)
		}
	}
	p.StrokePath(path, width, col)
}
