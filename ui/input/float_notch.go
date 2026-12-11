package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type floatNotchSpec struct {
	labelHandle *ui.Handle
	core        inputcore.FloatNotchSpec
}

func toCoreRect(r ui.Rect) inputcore.Rect {
	return inputcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r inputcore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func (s floatNotchSpec) gapBounds(c *ui.Context, r ui.Rect) (start, end float32, ok bool) {
	if s.core.Open <= 0 || s.labelHandle == nil || r.W <= 0 {
		return 0, 0, false
	}
	// Read the committed layout width of the actual floating label node so the
	// cutout follows inherited Font(), LetterSpacing(), locale shaping, and
	// single-line ellipsis truncation without re-shaping text in Draw/DrawOver.
	laidW := s.labelHandle.Bounds(c).W
	return s.core.GapBounds(toCoreRect(r), laidW)
}

func paintFloatNotchedBorder(c *ui.Context, p *ui.Painter, r ui.Rect, edge ui.Color, spec floatNotchSpec, path *ui.Path) {
	gapStart, gapEnd, notched := spec.gapBounds(c, r)
	if !notched {
		p.Stroke(r, edge, spec.core.Radius, theme.BorderWidthBase)
		return
	}
	strokeNotchedRoundedRect(p, path, r, spec.core.Radius, theme.BorderWidthBase, edge, ui.ButtCap, gapStart, gapEnd)
}

type floatFocusStyle struct {
	ring, halo    ui.Color
	width, offset float32
}

func resolveFloatFocusStyle(tok theme.Tokens, invalid bool) floatFocusStyle {
	ring, halo := tok.PaintedFocusColors(invalid)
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
	geom := inputcore.ComputeFloatFocusRingGeometry(toCoreRect(r), spec.core.Radius, style.offset, style.width)
	outer := fromCoreRect(geom.OuterRect)
	haloRect := fromCoreRect(geom.HaloRect)

	gapStart, gapEnd, notched := spec.gapBounds(c, r)
	if !notched {
		if style.halo.A > 0 {
			p.Stroke(haloRect, style.halo, geom.HaloRadius, geom.HaloWidth)
		}
		p.Stroke(outer, style.ring, geom.RingRadius, style.width)
		return
	}

	if style.halo.A > 0 {
		strokeNotchedRoundedRect(p, path, haloRect, geom.HaloRadius, geom.HaloWidth, style.halo, ui.RoundCap, gapStart-geom.HaloCapInset, gapEnd+geom.HaloCapInset)
	}
	strokeNotchedRoundedRect(p, path, outer, geom.RingRadius, style.width, style.ring, ui.RoundCap, gapStart-geom.RingCapInset, gapEnd+geom.RingCapInset)
}

// strokeNotchedRoundedRect paints an inset-aligned rounded rectangle outline
// with a horizontal opening along its top edge between gapStart and gapEnd.
// Callers may pass a per-instance reusable path buffer to reduce steady-state
// allocations; StrokePath synchronously flattens path before returning.
func strokeNotchedRoundedRect(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col ui.Color, capStyle ui.LineCap, gapStart, gapEnd float32) {
	if col.A == 0 {
		return
	}
	built, ok := inputcore.BuildNotchedRectPath(toCoreRect(r), radius, width, gapStart, gapEnd)
	if !ok {
		return
	}
	if built.UseFallback {
		p.Stroke(r, col, radius, width)
		return
	}

	path.Reset()
	path.Cap(capStyle).Join(ui.RoundJoin)
	for i := range built.Count {
		op := built.Ops[i]
		switch op.Kind {
		case inputcore.PathMoveTo:
			path.MoveTo(op.X, op.Y)
		case inputcore.PathLineTo:
			path.LineTo(op.X, op.Y)
		case inputcore.PathCubeTo:
			path.CubeTo(op.X1, op.Y1, op.X2, op.Y2, op.X, op.Y)
		}
	}
	p.StrokePath(path, width, col)
}
