package iconpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	gridHeaderHeight = 28
	gridCellSize     = 36
	gridCellGap      = 8
	maxColumns       = (panelMaxWidth - 2*(panelPadding+panelBorder) + gridCellGap) / (gridCellSize + gridCellGap)
)

func gridRingExtent(tok *theme.Tokens) float32 {
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	extent := tok.Focus.Offset + width
	if _, halo := tok.PaintedFocusColors(false); halo.A > 0 {
		extent += 2
	}
	return max(float32(6), extent)
}

func gridRowHeightFor(tok *theme.Tokens) float32 {
	return gridCellSize + 2*gridRingExtent(tok)
}

func (g *gridData) row(k string) iconRow {
	if i, ok := g.byKey[k]; ok {
		return g.rows[i]
	}
	return iconRow{}
}

// groupedGrid mounts a single virtual list. Headers participate in scrolling
// but have no candidate index. Only the visible rows and overscan load SVGs.
func (p *popup) groupedGrid(empty ui.Reader[bool]) {
	c := ui.Current()
	selected := ui.NewSelector(p.value)
	var current *ui.Selector[string]
	p.list = ui.List[string, string](func() []string { return p.data.Get().rowKeys }, func(k string) string { return k }, func(k string, _ ui.ListRow) {
		// The first icon can survive a change in column count or neighbors.
		ui.DynamicOn(func() string { return p.data.Get().row(k).signature() }, func(sig string) {
			if sig == "" {
				return
			}
			row := p.data.Peek().row(k)
			if row == (iconRow{}) {
				return
			}
			if row.header() {
				ui.Text(func() string {
					if row.other {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "iconPickerOther", nil)
					}
					return row.heading
				}).Role(ui.RoleHeading).Level(3).Style(
					s.Width(s.Fill),
					s.Height(gridHeaderHeight),
					s.FontWeight(600),
					s.PaddingY(5),
					s.PaddingX(func() float32 { return gridRingExtent(p.tokens.Get()) }),
					paintutil.CaptionSize(p.tokens),
					paintutil.MutedText(p.tokens),
					s.Background(func() s.Color { return p.tokens.Get().Surface.Overlay }),
				)
				return
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(gridCellGap),
				s.Align(s.Center),
				s.Height(func() float32 { return gridRowHeightFor(p.tokens.Get()) }),
				s.PaddingX(func() float32 { return gridRingExtent(p.tokens.Get()) }),
			).Children(func() {
				for _, name := range row.names[:row.columns] {
					if name == "" {
						ui.Box().Style(cellSlot)
						continue
					}
					p.tile(name, selected, current)
				}
			})
		})
	}).Header(func(k string) bool { return p.data.Peek().row(k).header() }).Overscan(2).Label(p.title).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	active := ui.NewMemo(func() string {
		if p.list.Focused() {
			g, i := p.data.Get(), p.cursor.Get()
			if i >= 0 && i < len(g.names) {
				return g.names[i]
			}
		}
		return ""
	})
	current = ui.NewSelector(active)
	p.list.Focusable().FocusRing(false).OnKey(func(k ui.KeyEvent) bool { return p.gridKey(k) })
	ui.Watch(p.data.Get, func(g, _ *gridData) {
		p.revision++
		i := g.index(p.state.active)
		p.cursor.Set(i)
		if i < 0 {
			p.list.ActiveDescendant(ui.Element{})
		}
		if len(g.names) == 0 {
			if ui.Untrack(p.list.FocusWithin) {
				p.search.Focus()
			}
			return
		}
		row := 0
		if i >= 0 {
			row = g.itemRows[i]
		}
		p.list.ScrollTo(row, s.Start)
	})
	p.list.Hidden(empty.Get)
}

var cellSlot = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))

func (p *popup) tile(name string, selected, current *ui.Selector[string]) {
	chosen := func() bool { return selected.Is(name) }
	tile := ui.ButtonBase().TabStop(false).FocusRing(false).Label(name).AccessSelected(chosen).
		Style(cellSlot, s.Height(gridCellSize)).
		Tooltip(func() string {
			if p.list.Focused() {
				return ""
			}
			return name
		})
	// The virtual list places replacement rows at layout. Retire filtered
	// buttons from input and accessibility as soon as the edit is bound.
	tile.Hidden(func() bool { return p.data.Get().index(name) < 0 })
	p.bindClick(tile, &p.revision, func() { p.confirm(name) })
	glyph, _ := icons.ByName(name)
	check := icons.Check()
	var isSelected, isFocused bool
	readers.WatchInt(func() int {
		var bits int
		if chosen() {
			bits |= 1
		}
		if current.Is(name) {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		isSelected = next&1 != 0
		isFocused = next&2 != 0
		if isFocused {
			p.list.ActiveDescendant(tile)
		}
		tile.Repaint()
	})
	tile.Draw(func(pt *ui.Painter, r ui.Rect) {
		t := paintutil.PaintTokens(p.tokens.Peek(), pt.Theme())
		radius := t.Radius.Control
		ink := t.Text.Primary
		if isSelected {
			ink = t.Selection.Text
			pt.Fill(r, t.Selection.Surface, radius)
			pt.Border(r, t.Selection.Border, theme.BorderWidthBase, radius)
		} else if pt.Hovered() {
			if t.Traits.StrokeElevation {
				pt.Fill(r, t.Surface.Base, radius)
				pt.Border(r, t.Action.GhostBorderHover, theme.BorderWidthBase, radius)
			} else {
				pt.Fill(r, t.Action.GhostHover, radius)
			}
		}
		// Paint the glyph and its selection from the same frame's theme.
		center := r.Center()
		pt.Icon(glyph, ui.Rect{X: center.X - 9, Y: center.Y - 9, W: 18, H: 18}, ink)
		if isSelected {
			pt.Icon(check, ui.Rect{X: r.X + r.W - 10, Y: r.Y + r.H - 10, W: 9, H: 9}, ink)
		}
		if isFocused {
			t.PaintFocusRing(pt, r, radius, false)
		}
	})
}

func (p *popup) highlight(at int) {
	g := p.data.Peek()
	if len(g.names) == 0 {
		return
	}
	i := max(0, min(at, len(g.names)-1))
	p.state.active = g.names[i]
	p.cursor.Set(i)
	p.list.ScrollTo(g.itemRows[i], 0)
	p.list.Focus()
}

func (p *popup) gridKey(k ui.KeyEvent) bool {
	if k.Mods != 0 || !p.act() || !ui.Untrack(p.list.Focused) {
		return false
	}
	g, i := p.data.Peek(), p.cursor.Peek()
	switch k.Key {
	case ui.KeyLeft, ui.KeyRight:
		if (k.Key == ui.KeyRight) != p.rtl.Peek() {
			i++
		} else {
			i--
		}
	case ui.KeyUp:
		i = g.vertical(i, -1)
	case ui.KeyDown:
		i = g.vertical(i, 1)
	case ui.KeyHome:
		i = 0
	case ui.KeyEnd:
		i = len(g.names) - 1
	case ui.KeyEnter:
		if i >= 0 && i < len(g.names) {
			p.confirm(g.names[i])
		}
		return true
	default:
		return false
	}
	p.highlight(i)
	return true
}
