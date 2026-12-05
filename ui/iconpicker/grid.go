package iconpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	gridHeaderHeight = 28
	gridCellSize     = 36
	gridCellGap      = 8
)

// gridRingExtent returns the full outer focus paint extent (offset + stroke +
// optional halo) around an icon tile so grid rows reserve unclipped headroom
// along both axes, including High Contrast Light/Dark (7 DIP).
func gridRingExtent(tok theme.Tokens) float32 {
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	extent := tok.Focus.Offset + width
	if tok.Mode != theme.AppearanceBlack && tok.Focus.Halo.A > 0 {
		extent += 2
	}
	return max(float32(6), extent)
}

func gridRowHeightFor(tok theme.Tokens) float32 {
	return gridCellSize + 2*gridRingExtent(tok)
}

// groupedGrid keeps headers and icon rows in one native virtual list. A header
// is not an icon candidate; only visible rows and native overscan build SVGs.
func groupedGrid(c *ui.Context, s *State, value string, width float32, label string, tok theme.Tokens, confirm func(string)) {
	ringInset := gridRingExtent(tok)
	rowHeight := gridRowHeightFor(tok)
	usable := max(float32(gridCellSize), width-2*ringInset)
	columns := max(1, int((usable+gridCellGap)/(gridCellSize+gridCellGap)))
	s.layout(columns)
	cat := s.catalog
	t := c.Theme()
	s.list.Key = func(i int) any {
		r := s.rows[i]
		key := rowKey{group: cat.categories[r.group].ID, header: r.header}
		if !r.header {
			key.first = cat.entries[s.results[r.from]].Name
		}
		return key
	}
	s.list.Header = func(i int) bool { return s.rows[i].header }
	var active ui.Element
	caption, muted, headerSurface := tok.Typography.Caption, tok.Text.Muted, tok.Surface.Overlay
	selection, selectedInk, selectedEdge := tok.Selection.Surface, tok.Selection.Text, tok.Selection.Border
	hoverBase, hoverEdge, hoverFill := tok.Surface.Base, tok.Action.GhostBorderHover, tok.Action.GhostHover
	focus, mode := tok.Focus, tok.Mode
	c.Key("grid")
	list := ui.List(c, &s.list, len(s.rows), func(i int) {
		r := s.rows[i]
		if r.header {
			group := cat.categories[r.group]
			label := group.Label
			if cat.derivedOther && group.ID == otherCategoryID {
				label = i18n.Text(c, "iconPickerOther", nil)
			}
			ui.Text(c, label).Role(ui.RoleHeading).Level(3).
				FillWidth().Height(gridHeaderHeight).Padding(5, ringInset).FontSize(caption).FontWeight(600).
				TextColor(muted).Background(headerSurface)
			return
		}
		ui.Row(c).FillWidth().Height(rowHeight).Padding(0, ringInset).Gap(gridCellGap).AlignItems(ui.Center).Children(func() {
			for j := r.from; j < r.to; j++ {
				name := cat.entries[s.results[j]].Name
				c.Key(name)
				// The grid cell remains the full-slot hit target for the icon and highlight.
				tile := ui.ButtonBase(c).Grow(1).Basis(0).MinWidth(0).Height(gridCellSize).Center().Radius(t.Radius).
					TabStop(false).Label(name).AccessSelected(name == value).OnClick(func() { confirm(name) })
				if !s.list.Focused(c) {
					tile.Tooltip(name)
				}
				selected := name == value
				hovered := !selected && tile.Hovered()
				focused := j == s.cursor && s.list.Focused(c)
				if j == s.cursor {
					active = tile
				}
				var oledHoverStroke ui.Color
				if selected {
					tile.Background(selection).TextColor(selectedInk).Border(1, selectedEdge)
				} else if hovered {
					if mode == theme.AppearanceBlack {
						tile.Background(hoverBase)
						oledHoverStroke = hoverEdge
					} else {
						tile.Background(hoverFill)
					}
				}
				if oledHoverStroke.A != 0 || focused {
					radius := t.Radius
					tile.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if oledHoverStroke.A != 0 {
							p.Stroke(r, oledHoverStroke, radius, theme.BorderWidthBase)
						}
						if focused {
							(theme.Tokens{Focus: focus, Mode: mode}).PaintFocusRing(p, r, radius, false)
						}
					})
				}
				tile.Children(func() {
					glyph, _ := icons.ByName(name)
					ui.Icon(c, glyph).Size(18, 18).AccessHidden(true)
					if name == value {
						ui.Icon(c, icons.Check()).Size(9, 9).Absolute().Right(1).Bottom(1).AccessHidden(true)
					}
				})
			}
			for j := r.to - r.from; j < columns; j++ {
				ui.Box(c).Grow(1).Basis(0).MinWidth(0)
			}
		})
	}).FillWidth().Grow(1).MinHeight(0).Focusable().FocusRing(false).Label(label)
	if active.Valid() {
		list.ActiveDescendant(active)
	}
	left, right := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		left, right = right, left
	}
	list.OnShortcut(0, left, func() { s.highlight(c, s.cursor-1) }).
		OnShortcut(0, right, func() { s.highlight(c, s.cursor+1) }).
		OnShortcut(0, ui.KeyUp, func() { s.highlight(c, s.vertical(-1)) }).
		OnShortcut(0, ui.KeyDown, func() { s.highlight(c, s.vertical(1)) }).
		OnShortcut(0, ui.KeyHome, func() { s.highlight(c, 0) }).
		OnShortcut(0, ui.KeyEnd, func() { s.highlight(c, len(s.results)-1) }).
		OnShortcut(0, ui.KeyEnter, func() {
			if s.cursor >= 0 && s.cursor < len(s.results) {
				confirm(cat.entries[s.results[s.cursor]].Name)
			}
		})
	if s.reveal && s.cursor >= 0 {
		s.list.ScrollTo(s.itemRows[s.cursor], ui.Start)
		s.reveal = false
		c.Invalidate()
	}
}
