package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	connectedIndent             float32 = 40
	guideRowBaseHeight          float32 = 32
	connectedTopGroupBaseMargin float32 = 20
	guideTrunkTextInset         float32 = 14
	guideTrunkIconInset         float32 = theme.IconDefault / 2
	guideMarkerInset            float32 = 8
	guideLeadingPadding                 = guideMarkerInset + 2
	connectedRowGap             float32 = 8
	sectionMarkWidth            float32 = 3
)

func connectedTopGroupMargin(guideRowHeight float32) float32 {
	return connectedTopGroupBaseMargin + guideRowHeight - guideRowBaseHeight
}

type guideRow struct {
	id                               string
	bounds                           ui.Rect
	depth, childStart, childEnd      int
	target                           guideTarget
	trunkInset, trunk, elbow, marker float32
	group, current                   bool
}

func connectedRowPillRect(r ui.Rect, depth int, rtl bool) ui.Rect {
	if depth <= 0 {
		return r
	}
	inset := max(float32(0), float32(depth)*connectedIndent-6)
	if inset >= r.W {
		return ui.Rect{}
	}
	if rtl {
		return ui.Rect{X: r.X, Y: r.Y, W: r.W - inset, H: r.H}
	}
	return ui.Rect{X: r.X + inset, Y: r.Y, W: r.W - inset, H: r.H}
}

func (v *navView) paintRow(r *navRow, item func() navItem, hover, press *ui.Signal[bool]) {
	row := r.el
	c := ui.Current()
	ui.Effect(func() {
		item()
		hover.Get()
		press.Get()
		row.FocusVisible()
		c.Direction()
		v.tokens.Get()
		row.Repaint()
	})
	row.Draw(func(p *ui.Painter, rect ui.Rect) {
		if !row.Valid() {
			return
		}
		it := readers.UntrackValue(item)
		n := it.node()
		o := v.o
		tok := theme.TokensPtrFor(p.Theme())
		rtl := c.Direction() == ui.RightToLeft
		selected := it.selected
		interactive := !it.disabled && !p.Disabled() && (!n.Fixed || n.Selectable)
		hovered, pressed := interactive && hover.Peek(), interactive && press.Peek()
		if !o.TreeGuides {
			if !n.Fixed {
				p.Fill(rect, navrow.Fill(*tok, selected, hovered, pressed), tok.Radius.Control)
			}
			return
		}
		pr := connectedRowPillRect(rect, it.depth, rtl)
		if pr.W <= 0 {
			return
		}
		if bg := tok.RestingSurface(s.Color{}); bg.IsSet() {
			p.Fill(rect, bg, 0)
		}
		if tok.Traits.StrokeElevation {
			// Keep the destination visible beneath either the row or focus outline.
			if selected {
				p.Fill(pr, navrow.Fill(*tok, true, hovered, pressed), tok.Radius.Control)
			}
			if !row.FocusVisible() {
				var edge s.Color
				switch {
				case selected && pressed:
					edge = tok.Text.Primary
				case selected && hovered:
					edge = tok.Text.Secondary
				case selected:
					edge = tok.Selection.Border
				case pressed:
					edge = tok.Border.Strong
				case hovered:
					edge = tok.Border.Subtle
				}
				if edge.IsSet() {
					p.Border(pr, edge, 1, tok.Radius.Control)
				}
			}
			return
		}
		fill := s.Transparent
		switch {
		case selected && pressed:
			fill = tok.Selection.SurfacePressed
		case selected && hovered:
			fill = tok.Selection.SurfaceHover
		case selected:
			fill = tok.Selection.Surface
		case pressed:
			fill = tok.Surface.Pressed.Mix(tok.Surface.Base, .28)
		case hovered:
			fill = tok.Surface.Hover.Mix(tok.Surface.Base, .5)
		}
		p.Fill(pr, fill, tok.Radius.Control)
	})
	row.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		if !row.Valid() {
			return
		}
		it := readers.UntrackValue(item)
		tok := theme.TokensPtrFor(p.Theme())
		if v.o.TreeGuides {
			rect = connectedRowPillRect(rect, it.depth, c.Direction() == ui.RightToLeft)
		} else if tok.Traits.StrokeElevation {
			navrow.PaintBlack(p, rect, *tok, tok.Radius.Control, row.FocusVisible(), it.selected)
			return
		}
		if row.FocusVisible() && rect.W > 0 {
			navrow.PaintFocus(p, rect, *tok, tok.Radius.Control)
		}
	})
}

func (v *navView) drawGuides() {
	c := ui.Current()
	ui.Effect(func() { v.model.Get(); c.Direction(); v.tokens.Get(); v.tree.Repaint() })
	v.tree.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		if !v.tree.Valid() {
			return
		}
		model := v.model.Peek()
		rows, children := model.guides, model.children
		if len(rows) == 0 {
			return
		}
		rtl := c.Direction() == ui.RightToLeft
		tok := theme.TokensPtrFor(p.Theme())
		base, strong, mark := tok.Border.Hairline, tok.Border.Strong, tok.Selection.Mark
		vis := p.Visible()
		cullY := vis.H > 0
		visTop, visBottom := vis.Y, vis.Y+vis.H
		for i := range rows {
			r := v.rows[rows[i].id]
			if r == nil || !r.el.Valid() {
				return
			}
			// Follow the row's displayed position, including a moving
			// disclosure parent. The tree painter applies its own pose.
			x, y, ok := v.tree.WindowToLocal(r.el.LocalToWindow(0, 0))
			if !ok {
				return
			}
			b := r.el.LayoutBounds()
			b.X, b.Y = rect.X+x, rect.Y+y
			rows[i].bounds = b
			rows[i].trunk, rows[i].elbow, rows[i].marker = r.trunk.Peek(), r.elbow.Peek(), r.marker.Peek()
		}
		xAt := func(i int, inset float32) float32 {
			r := rows[i].bounds
			x := float32(rows[i].depth)*connectedIndent + inset
			if rtl {
				return r.X + r.W - x
			}
			return r.X + x
		}
		center := func(i int) float32 {
			r := rows[i].bounds
			return r.Y + r.H/2
		}
		vertical := func(x, y, end, width float32, ink s.Color) {
			if end > y {
				p.Fill(ui.Rect{X: x - width/2, Y: y, W: width, H: end - y}, ink, 0)
			}
		}
		horizontal := func(x, end, y, width float32, ink s.Color) {
			p.Fill(ui.Rect{X: min(x, end), Y: y - width/2, W: max(x, end) - min(x, end), H: width}, ink, 0)
		}
		marker := func(i int, ink s.Color) {
			y := center(i)
			if cullY && (y+6 < visTop || y-6 > visBottom) {
				return
			}
			vertical(xAt(i, -guideMarkerInset), y-6, y+6, 1.5, ink)
		}

		for i, row := range rows {
			kids := children[row.childStart:row.childEnd]
			if row.group {
				ink := strong
				if row.current {
					ink = mark
				}
				marker(i, ink)
			} else if row.marker > 0 {
				marker(i, theme.ScaleAlpha(mark, row.marker))
			}
			if len(kids) == 0 {
				continue
			}
			start := row.bounds.Y + row.bounds.H
			last := kids[len(kids)-1]
			end := center(last)
			x := xAt(i, row.trunkInset)
			if !cullY || (end+1 >= visTop && start-1 <= visBottom) {
				vertical(x, start, end, 1, base)
			}
			for _, child := range kids {
				cy := center(child)
				if cullY && (cy+1 < visTop || cy-1 > visBottom) {
					continue
				}
				horizontal(x, xAt(child, -guideMarkerInset), cy, 1, base)
			}
		}

		// A trunk has one animated endpoint. Direct-child junctions are its
		// stops, so a retarget keeps the already-lit portion and follows reflow.
		for i, row := range rows {
			kids := children[row.childStart:row.childEnd]
			if len(kids) == 0 || row.trunk <= 0 {
				continue
			}
			start := row.bounds.Y + row.bounds.H
			reach := min(row.trunk, float32(len(kids)))
			stop := int(reach)
			end := start
			if stop > 0 {
				end = center(kids[stop-1])
			}
			if stop < len(kids) {
				end += (center(kids[stop]) - end) * (reach - float32(stop))
			}
			x := xAt(i, row.trunkInset)
			if !cullY || (end+1 >= visTop && start-1 <= visBottom) {
				vertical(x, start, end, 1.5, mark)
			}
			for _, child := range kids[:stop] {
				if ink := rows[child].elbow; ink > 0 {
					cy := center(child)
					if cullY && (cy+1 < visTop || cy-1 > visBottom) {
						continue
					}
					horizontal(x, xAt(child, -guideMarkerInset), cy, 1.5, theme.ScaleAlpha(mark, ink))
				}
			}
		}
	})
}
