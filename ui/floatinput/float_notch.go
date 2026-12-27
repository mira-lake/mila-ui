package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type floatNotchSpec struct {
	labelEl ui.Element
	core    inputcore.FloatNotchSpec
}

func toCoreRect(r ui.Rect) inputcore.Rect {
	return inputcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func (sp floatNotchSpec) gapBounds(r ui.Rect) (start, end float32, ok bool) {
	if sp.core.Open <= 0 || !sp.labelEl.Valid() || r.W <= 0 {
		return 0, 0, false
	}
	// Read the untransformed committed layout width of the floating label node
	// so the cutout follows inherited Font(), LetterSpacing(), locale shaping,
	// and single-line ellipsis truncation without double-scaling or re-shaping
	// text during paint.
	laidW := sp.labelEl.LayoutBounds().W
	return sp.core.GapBounds(toCoreRect(r), laidW)
}

func paintFloatNotchedBorder(p *ui.Painter, r ui.Rect, edge s.Color, spec floatNotchSpec, path *ui.Path) {
	col := paintutil.Color(p.Theme(), edge)
	if col.A == 0 {
		return
	}
	gapStart, gapEnd, notched := spec.gapBounds(r)
	if !notched {
		p.Border(r, col, theme.BorderWidthBase, spec.core.Radius)
		return
	}
	strokeNotchedRoundedRect(p, path, r, spec.core.Radius, theme.BorderWidthBase, col, ui.ButtCap, gapStart, gapEnd)
}

func paintFloatNotchedFocusBorder(p *ui.Painter, r ui.Rect, tok *theme.Tokens, invalid bool, spec floatNotchSpec, path *ui.Path) {
	ring := paintutil.Color(p.Theme(), inputframe.FocusBorderColor(tok, invalid))
	if ring.A == 0 {
		return
	}
	width := inputframe.FocusBorderWidth(tok)
	gapStart, gapEnd, notched := spec.gapBounds(r)
	if !notched {
		p.Border(r, ring, width, spec.core.Radius)
		return
	}
	strokeNotchedRoundedRect(p, path, r, spec.core.Radius, width, ring, ui.ButtCap, gapStart, gapEnd)
}

// strokeNotchedRoundedRect paints an inset-aligned rounded rectangle outline
// with a horizontal opening along its top edge between gapStart and gapEnd.
// Callers may pass a per-instance reusable path buffer to reduce steady-state
// allocations; StrokePath synchronously flattens path before returning.
func strokeNotchedRoundedRect(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col s.Color, capStyle ui.LineCap, gapStart, gapEnd float32) {
	col = paintutil.Color(p.Theme(), col)
	if col.A == 0 {
		return
	}
	built, ok := inputcore.BuildNotchedRectPath(toCoreRect(r), radius, width, gapStart, gapEnd)
	if !ok {
		return
	}
	if built.UseFallback {
		p.Border(r, col, width, radius)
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
