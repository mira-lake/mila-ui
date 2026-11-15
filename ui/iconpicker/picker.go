package iconpicker

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the field and localized tool labels. Nil Catalog uses the
// full embedded vocabulary. OnChange fires once for a changed explicit choice
// or clear, never for browsing. The host owns adoption and persistence.
type Options struct {
	Label, Placeholder, SearchLabel, CategoryLabel, AllLabel, EmptyText, ClearLabel, UnavailableText string
	Catalog                                                                                          *Catalog
	Disabled, Clearable, IconOnly                                                                    bool
	Appearance                                                                                       *theme.Appearance
	OnChange                                                                                         func(string)
}

// Picker edits a caller-owned canonical icon name through a native popover and
// windowed GridView. Key before construction. Arrows move a separate highlight;
// click or grid Enter confirms. Search Enter never selects (including IME).
// Escape, outside press and Tab away dismiss without adoption. Missing values
// remain readable; candidate replacement never silently chooses another icon.
func Picker(c *ui.Context, value *string, s *State, o Options) ui.Element {
	frame := ui.Row(c).MinWidth(0)
	if o.IconOnly {
		frame.Width(36)
	}
	frame.Children(func() { picker(c, value, s, o).Grow(1) })
	return frame
}

func picker(c *ui.Context, value *string, s *State, o Options) ui.Element {
	cat := o.Catalog
	if cat == nil {
		cat = DefaultCatalog()
	}
	s.reconcile(cat)
	text := func(v, f string) string {
		if v != "" {
			return v
		}
		return f
	}
	label := text(o.Label, "Icon")
	t := c.Theme()
	if o.Disabled {
		s.Open = false
	}
	if s.Open && s.shown && s.hadFocus && !s.panel.FocusWithin(c) && !s.trigger.Focused(c) {
		s.Open = false
	}
	c.Key("trigger")
	b := ui.ButtonBase(c).Bind(&s.trigger).Row().Height(36).MinWidth(0).Padding(0, 12).Gap(8).AlignItems(ui.Center).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius).Label(label).Value(*value).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Expanded(s.Open).Disabled(o.Disabled)
	if o.IconOnly {
		b.Width(36).Padding(0).Center()
	}
	b.OnClick(func() { s.Open = !s.Open }).OnShortcut(0, ui.KeyDown, func() { s.Open = true })
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		glyph, ok := icons.ByName(*value)
		if !ok {
			glyph = icons.Shapes()
		}
		ui.Icon(c, glyph).Size(16, 16).AccessHidden(true)
		if !o.IconOnly {
			v := *value
			if v == "" {
				v = text(o.Placeholder, "Choose icon")
			}
			ui.Text(c, v).SingleLine().MinWidth(0).Grow(1).AccessHidden(true)
			ui.Icon(c, icons.ChevronsUpDown()).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
		}
	})
	confirm := func(name string) {
		if o.Disabled {
			return
		}
		if name != "" {
			if _, ok := cat.index[name]; !ok {
				return
			}
		}
		s.Open = false
		s.trigger.Focus(c)
		if *value != name {
			*value = name
			if o.OnChange != nil {
				o.OnChange(name)
			}
		}
	}
	c.Key("popup")
	p := ui.PopoverBase(c, b, &s.Open, func(panel ui.Element) {
		w, h := c.Size()
		bounds := s.trigger.Bounds(c)
		room := max(h-bounds.Y-bounds.H-12, bounds.Y-12)
		height := min(float32(380), max(float32(160), room))
		if room < 160 {
			height = min(float32(380), h-24)
			panel.AttachTo(b, ui.AnchorTopStart, ui.AnchorTopStart)
		}
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Bind(&s.panel).Column().Width(min(float32(344), w-24)).MaxHeight(height).Padding(8).Gap(8).Radius(theme.RadiusPanel).Border(1, t.Border).AttachEdgeMargin(12).Label(label)
		c.Key("search")
		edit := input.StyleInput(c, ui.TextInputBase(c, &s.Query)).Bind(&s.search).FillWidth().Height(32).Label(text(o.SearchLabel, "Search icons")).Placeholder(text(o.SearchLabel, "Search icons"))
		edit.OnShortcut(0, ui.KeyDown, func() {
			if len(s.results) > 0 {
				s.cursor = max(0, s.cursor)
				s.grid.Focus(c)
			}
		})
		c.Key("categories")
		choices := ui.SelectBase(c, &s.Category)
		categoryLabel := text(o.AllLabel, "All categories")
		for _, g := range cat.categories {
			if g.ID == s.Category {
				categoryLabel = g.Label
			}
		}
		choices.Trigger.FillWidth().Height(28).Padding(0, 8).Radius(t.Radius).Background(t.SurfaceHover).Label(text(o.CategoryLabel, "Category")).Value(categoryLabel).Children(func() { ui.Text(c, categoryLabel).Grow(1).SingleLine(); ui.Icon(c, icons.ChevronDown()).Size(14, 14) })
		choices.Popup(func(p ui.Element) {
			surface.StyleFloating(c, p, nil).Width(min(float32(310), w-40)).Padding(4).Radius(t.Radius)
			ui.Scroll(c).MaxHeight(min(float32(220), h-40)).Children(func() {
				choices.Item("").Padding(6, 8).Label(text(o.AllLabel, "All categories")).Children(func() { ui.Text(c, text(o.AllLabel, "All categories")) })
				for _, g := range cat.categories {
					c.Key(g.ID)
					choices.Item(g.ID).Padding(6, 8).Label(g.Label).Children(func() { ui.Text(c, g.Label) })
				}
			})
		})
		if *value != "" {
			if _, ok := cat.index[*value]; !ok {
				ui.Text(c, text(o.UnavailableText, "Current icon is outside this set")).FontSize(11).TextColor(t.TextMuted)
			}
		}
		s.grid.Selected = &s.cursor
		s.grid.Key = func(i int) any { return cat.entries[s.results[i]].Name }
		s.grid.Label = func(i int) string { return cat.entries[s.results[i]].Name }
		c.Key("grid")
		grid := ui.GridView(c, &s.grid, len(s.results), 36, 36, func(i int) {
			name := cat.entries[s.results[i]].Name
			c.Key(name)
			tile := ui.ButtonBase(c).FillWidth().Height(36).Center().Radius(t.Radius).TabStop(false).Label(name).Tooltip(name).AccessSelected(name == *value).OnClick(func() { confirm(name) })
			if name == *value {
				tile.Background(t.Accent).TextColor(t.AccentText)
			} else if tile.Hovered() {
				tile.Background(t.SurfaceHover)
			}
			tile.Children(func() { glyph, _ := icons.ByName(name); ui.Icon(c, glyph).Size(18, 18).AccessHidden(true) })
		}).FillWidth().Height(max(float32(36), height-116)).MinHeight(0).Label(label)
		if s.reveal > 0 && s.cursor >= 0 {
			s.grid.ScrollTo(s.cursor, ui.Center)
			s.reveal--
			c.Invalidate()
		}
		grid.OnChange(func() {
			if s.cursor >= 0 && s.cursor < len(s.results) {
				s.active = cat.entries[s.results[s.cursor]].Name
			}
		})
		grid.OnSubmit(func() {
			if s.cursor >= 0 && s.cursor < len(s.results) {
				confirm(cat.entries[s.results[s.cursor]].Name)
			}
		})
		if len(s.results) == 0 {
			ui.Text(c, text(o.EmptyText, "No matching icons")).FontSize(12).TextColor(t.TextMuted)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprint(len(s.results))).FontSize(11).TextColor(t.TextMuted).Grow(1)
			if o.Clearable && *value != "" {
				ui.ButtonBase(c).Label(text(o.ClearLabel, "Clear icon")).Padding(4, 8).Radius(t.Radius).OnClick(func() { confirm("") }).Children(func() { ui.Icon(c, icons.X()).Size(14, 14) })
			}
		})
	})
	if s.Open && !s.shown {
		if s.active == "" {
			s.active = *value
			for j, i := range s.results {
				if cat.entries[i].Name == s.active {
					s.cursor = j
					s.grid.ScrollTo(j, ui.Center)
					s.reveal = 2
					break
				}
			}
		}
		s.search.Focus(c)
	}
	if p.Valid() && p.Dismissed() && !p.PressedOutside() {
		s.trigger.Focus(c)
	}
	s.hadFocus = s.Open && s.panel.FocusWithin(c)
	s.shown = s.Open
	return b
}
