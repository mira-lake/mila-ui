package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	connectedIndent     float32 = 40
	guideTrunkTextInset float32 = 14
	guideTrunkIconInset float32 = theme.IconDefault / 2
	guideMarkerInset    float32 = 8
	guideLeadingPadding         = guideMarkerInset + 2
	connectedRowGap     float32 = 8
	sectionMarkWidth    float32 = 3
)

// Only handles cross the build/paint boundary. Their committed geometry keeps
// the rails attached during native disclosure, scrolling and row removal.
type guideRow struct {
	handle               *ui.Handle
	bounds               ui.Rect
	depth                int
	children             []int
	target               guideTarget
	trunkInset           float32
	trunk, elbow, marker float32
	group, current       bool
}

// Guide rows reuse ordinal geometry slots as branches expand and collapse.
type guideHandles struct {
	pool  *handlepool.Pool
	slots []*ui.Handle
}

func (h *guideHandles) slot(c *ui.Context, index int) *ui.Handle {
	if index == len(h.slots) {
		handle := handlepool.For(c).Take()
		h.slots = append(h.slots, &handle)
	}
	return h.slots[index]
}

// Close returns the geometry slots when the sidebar unmounts.
func (h *guideHandles) Close() error {
	for _, handle := range h.slots {
		h.pool.Put(*handle)
	}
	h.slots = nil
	return nil
}

func styleConnectedRow(c *ui.Context, row ui.Element, depth int, height float32, interactive bool, tok theme.Tokens) ui.Color {
	row.FillWidth().MinWidth(0).Height(height).Shrink(0).AlignItems(ui.Center).
		Padding(0, 16).PaddingStart(float32(depth) * connectedIndent).Gap(connectedRowGap).Radius(6).Background(ui.Transparent)
	if tok.Mode == theme.AppearanceBlack {
		row.Background(tok.Surface.Canvas)
		styleBlackNavigationRow(c, row, tok, 6, 0, interactive, false)
		return tok.Surface.Canvas
	}
	fill := ui.Transparent
	switch {
	case interactive && row.Pressed():
		fill = tok.Surface.Pressed
	case interactive && row.Hovered():
		fill = tok.Surface.Hover
	}
	if fill.A != 0 {
		row.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, fill, 6) })
	}
	if row.FocusVisible() {
		paintNavigationFocus(row, tok, theme.RadiusControl)
	}
	return fill
}

func drawTreeGuides(c *ui.Context, root ui.Element, rows []guideRow, tok theme.Tokens) {
	rtl := c.Direction() == ui.RightToLeft
	root.DrawOver(func(p *ui.Painter, _ ui.Rect) {
		for i := range rows {
			rows[i].bounds = rows[i].handle.Bounds(c)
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
		vertical := func(x, y, end, width float32, ink ui.Color) {
			if end > y {
				p.Fill(ui.Rect{X: x - width/2, Y: y, W: width, H: end - y}, ink, 0)
			}
		}
		horizontal := func(x, end, y, width float32, ink ui.Color) {
			p.Fill(ui.Rect{X: min(x, end), Y: y - width/2, W: max(x, end) - min(x, end), H: width}, ink, 0)
		}
		marker := func(i int, ink ui.Color) {
			y := center(i)
			vertical(xAt(i, -guideMarkerInset), y-6, y+6, 1.5, ink)
		}

		base := tok.Border.Hairline
		for i, row := range rows {
			if row.group {
				ink := tok.Border.Strong
				if row.current {
					ink = tok.Selection.Mark
				}
				marker(i, ink)
			} else if row.marker > 0 {
				marker(i, theme.ScaleAlpha(tok.Selection.Mark, row.marker))
			}
			if len(row.children) == 0 {
				continue
			}
			start := row.bounds.Y + row.bounds.H
			x := xAt(i, row.trunkInset)
			last := row.children[len(row.children)-1]
			vertical(x, start, center(last), 1, base)
			for _, child := range row.children {
				horizontal(x, xAt(child, -guideMarkerInset), center(child), 1, base)
			}
		}

		// A trunk has one animated endpoint. Direct-child junctions are its
		// stops, so a retarget keeps the already-lit portion and follows reflow.
		for i, row := range rows {
			if len(row.children) == 0 || row.trunk <= 0 {
				continue
			}
			start := row.bounds.Y + row.bounds.H
			x := xAt(i, row.trunkInset)
			reach := min(row.trunk, float32(len(row.children)))
			stop := int(reach)
			end := start
			if stop > 0 {
				end = center(row.children[stop-1])
			}
			if stop < len(row.children) {
				end += (center(row.children[stop]) - end) * (reach - float32(stop))
			}
			vertical(x, start, end, 1.5, tok.Selection.Mark)
			for _, child := range row.children[:stop] {
				if ink := rows[child].elbow; ink > 0 {
					horizontal(x, xAt(child, -guideMarkerInset), center(child), 1.5, theme.ScaleAlpha(tok.Selection.Mark, ink))
				}
			}
		}
	})
}
