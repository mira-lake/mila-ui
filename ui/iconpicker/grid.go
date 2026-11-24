package iconpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	gridHeaderHeight = 28
	gridRowHeight    = 46
	gridRingInset    = 6
)

// groupedGrid keeps headers and icon rows in one native virtual list. A header
// is not an icon candidate; only visible rows and native overscan build SVGs.
func groupedGrid(c *ui.Context, s *State, value string, width float32, label string, tok theme.Tokens, confirm func(string)) {
	const cell = 36
	const gap = 8
	usable := max(float32(cell), width-2*gridRingInset)
	columns := max(1, int((usable+gap)/(cell+gap)))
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
	c.Key("grid")
	list := ui.List(c, &s.list, len(s.rows), func(i int) {
		r := s.rows[i]
		if r.header {
			ui.Text(c, cat.categories[r.group].Label).Role(ui.RoleHeading).Level(3).
				FillWidth().Height(gridHeaderHeight).Padding(5, gridRingInset).FontSize(theme.FontCaption).FontWeight(600).
				TextColor(tok.Text.Muted).Background(tok.Surface.Overlay)
			return
		}
		ui.Row(c).FillWidth().Height(gridRowHeight).Padding(0, gridRingInset).Gap(gap).AlignItems(ui.Center).Children(func() {
			for j := r.from; j < r.to; j++ {
				name := cat.entries[s.results[j]].Name
				c.Key(name)
				tile := ui.ButtonBase(c).Grow(1).Basis(0).MinWidth(0).Height(cell).Center().Radius(t.Radius).
					TabStop(false).Label(name).AccessSelected(name == value).OnClick(func() { confirm(name) })
				if !s.list.Focused(c) {
					tile.Tooltip(name)
				}
				if name == value {
					tile.Background(tok.Selection.Surface).TextColor(tok.Selection.Text).Border(1, tok.Selection.Border)
				} else if tile.Hovered() {
					if tok.Mode == theme.AppearanceBlack {
						tile.Background(tok.Surface.Base).Border(1, tok.Action.GhostBorderHover)
					} else {
						tile.Background(tok.Action.GhostHover)
					}
				}
				if j == s.cursor {
					active = tile
					if s.list.Focused(c) {
						tok.ApplyFocusRingRadius(tile, t.Radius, false)
					}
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
	}).Bind(&s.grid).FillWidth().Grow(1).MinHeight(0).Focusable().FocusRing(false).Label(label)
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
