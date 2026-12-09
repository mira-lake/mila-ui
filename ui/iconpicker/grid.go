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

type iconGridStyle struct {
	caption       float32
	radius        float32
	muted         ui.Color
	headerSurface ui.Color
	selection     theme.SelectionTokens
	hoverBase     ui.Color
	hoverEdge     ui.Color
	hoverFill     ui.Color
	focus         theme.FocusTokens
	mode          theme.AppearanceMode
}

func resolveIconGridStyle(tok theme.Tokens) iconGridStyle {
	return iconGridStyle{
		caption:       tok.Typography.Caption,
		radius:        tok.Radius.Control,
		muted:         tok.Text.Muted,
		headerSurface: tok.Surface.Overlay,
		selection:     tok.Selection,
		hoverBase:     tok.Surface.Base,
		hoverEdge:     tok.Action.GhostBorderHover,
		hoverFill:     tok.Action.GhostHover,
		focus:         tok.Focus,
		mode:          tok.Mode,
	}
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
	style := resolveIconGridStyle(tok)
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
				FillWidth().Height(gridHeaderHeight).Padding(5, ringInset).FontSize(style.caption).FontWeight(600).
				TextColor(style.muted).Background(style.headerSurface)
			return
		}
		ui.Row(c).FillWidth().Height(rowHeight).Padding(0, ringInset).Gap(gridCellGap).AlignItems(ui.Center).Children(func() {
			for j := r.from; j < r.to; j++ {
				name := cat.entries[s.results[j]].Name
				c.Key(name)
				// The grid cell remains the full-slot hit target for the icon and highlight.
				tile := ui.ButtonBase(c).Grow(1).Basis(0).MinWidth(0).Height(gridCellSize).Center().Radius(style.radius).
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
					tile.Background(style.selection.Surface).TextColor(style.selection.Text).Border(1, style.selection.Border)
				} else if hovered {
					if style.mode == theme.AppearanceBlack {
						tile.Background(style.hoverBase)
						oledHoverStroke = style.hoverEdge
					} else {
						tile.Background(style.hoverFill)
					}
				}
				if oledHoverStroke.A != 0 || focused {
					tile.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if oledHoverStroke.A != 0 {
							p.Stroke(r, oledHoverStroke, style.radius, theme.BorderWidthBase)
						}
						if focused {
							(theme.Tokens{Focus: style.focus, Mode: style.mode}).PaintFocusRing(p, r, style.radius, false)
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
