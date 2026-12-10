package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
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

// Only handles cross the build/paint boundary. Their committed geometry keeps
// the rails attached during native disclosure, scrolling and row removal.
type guideRow struct {
	handle               *ui.Handle
	bounds               ui.Rect
	depth                int
	childStart, childEnd int
	target               guideTarget
	trunkInset           float32
	trunk, elbow, marker float32
	group, current       bool
}

// Guide rows reuse ordinal geometry slots and backing buffers as branches expand and collapse.
type guideHandles struct {
	lastRows      int
	pass          uint64
	pool          *handlepool.Pool
	slots         []*ui.Handle
	rows          []guideRow
	children      []int
	activeElbows  map[uint64]uint64
	activeMarkers map[uint64]uint64
	activeTrunks  map[uint64]activeGuideTrunk
}

func (h *guideHandles) slot(c *ui.Context, index int) *ui.Handle {
	if index == len(h.slots) {
		handle := handlepool.For(c).Take()
		h.slots = append(h.slots, &handle)
	}
	return h.slots[index]
}

// pruneStale removes animation entries for rows that were not built during pass.
func (h *guideHandles) pruneStale(pass uint64) {
	for id, seen := range h.activeElbows {
		if seen != pass {
			delete(h.activeElbows, id)
		}
	}
	for id, seen := range h.activeMarkers {
		if seen != pass {
			delete(h.activeMarkers, id)
		}
	}
	for id, entry := range h.activeTrunks {
		if entry.pass != pass {
			delete(h.activeTrunks, id)
		}
	}
}

// clearActive drops guide animation and scratch state when tree guides turn off.
func (h *guideHandles) clearActive() {
	if len(h.rows) > 0 {
		clear(h.rows)
		h.rows = h.rows[:0]
	}
	if len(h.children) > 0 {
		h.children = h.children[:0]
	}
	h.lastRows = 0
	if len(h.activeElbows) > 0 {
		clear(h.activeElbows)
	}
	if len(h.activeMarkers) > 0 {
		clear(h.activeMarkers)
	}
	if len(h.activeTrunks) > 0 {
		clear(h.activeTrunks)
	}
}

// Close returns the geometry slots when the sidebar unmounts.
func (h *guideHandles) Close() error {
	if h.pool != nil {
		for _, handle := range h.slots {
			h.pool.Put(*handle)
		}
	}
	h.slots = nil
	clear(h.rows)
	h.rows = nil
	h.children = nil
	h.activeElbows = nil
	h.activeMarkers = nil
	h.activeTrunks = nil
	return nil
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

func styleConnectedRow(c *ui.Context, row ui.Element, depth int, height float32, interactive, selected bool, tok theme.Tokens) ui.Color {
	radius := tok.Radius.Control
	rtl := c.Direction() == ui.RightToLeft
	row.FillWidth().MinWidth(0).Height(height).Shrink(0).AlignItems(ui.Center).
		Padding(0, 16).PaddingStart(float32(depth) * connectedIndent).Gap(connectedRowGap).Radius(radius).Background(ui.Transparent).FocusRing(false)
	hovered := interactive && row.Hovered()
	pressed := interactive && row.Pressed()
	if tok.Traits.FlatRestingSurfaces || tok.Traits.StrokeElevation {
		bg := ui.Transparent
		if tok.Traits.FlatRestingSurfaces {
			bg = tok.Surface.Canvas
			row.Background(bg)
		}
		if row.FocusVisible() {
			ring := tok.Focus
			row.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if pr := connectedRowPillRect(r, depth, rtl); pr.W > 0 {
					p.Stroke(pr, ring.Ring, radius, ring.Width)
				}
			})
			return bg
		}
		if tok.Traits.StrokeElevation {
			var edge ui.Color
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
			if edge.A != 0 {
				row.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if pr := connectedRowPillRect(r, depth, rtl); pr.W > 0 {
						p.Stroke(pr, edge, radius, 1)
					}
				})
			}
		}
		return bg
	}
	fill := ui.Transparent
	switch {
	case selected && pressed:
		fill = tok.Selection.SurfacePressed
	case selected && hovered:
		fill = tok.Selection.SurfaceHover
	case selected:
		fill = tok.Selection.Surface
	case pressed:
		fill = tok.Surface.Pressed.Mix(tok.Surface.Base, 0.28)
	case hovered:
		fill = tok.Surface.Hover.Mix(tok.Surface.Base, 0.50)
	}
	if fill.A != 0 {
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if pr := connectedRowPillRect(r, depth, rtl); pr.W > 0 {
				p.Fill(pr, fill, radius)
			}
		})
	}
	if row.FocusVisible() {
		ring := tok.Focus
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pr := connectedRowPillRect(r, depth, rtl); pr.W > 0 {
				p.Stroke(pr, ring.Ring, radius, ring.Width)
			}
		})
	}
	return fill
}

func drawTreeGuides(c *ui.Context, root ui.Element, rows []guideRow, children []int, tok theme.Tokens) {
	rtl := c.Direction() == ui.RightToLeft
	base, strong, mark := tok.Border.Hairline, tok.Border.Strong, tok.Selection.Mark
	root.DrawOver(func(p *ui.Painter, _ ui.Rect) {
		vis := p.Visible()
		cullY := vis.H > 0
		visTop, visBottom := vis.Y, vis.Y+vis.H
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
