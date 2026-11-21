package iconpicker

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the field and localized tool labels. Nil Catalog uses the
// full embedded vocabulary. OnChange fires once for a changed explicit choice
// or clear, never for browsing. ClearSearchLabel names query-only clearing;
// CountText is the localized count unit (default "icons").
// The host owns adoption and persistence.
type Options struct {
	Label, Placeholder, SearchLabel, EmptyText, ClearLabel, UnavailableText string
	ClearSearchLabel, CountText                                             string
	Catalog                                                                 *Catalog
	Disabled, Clearable, IconOnly                                           bool
	Appearance                                                              *theme.Appearance
	OnChange                                                                func(string)
}

// Picker edits a caller-owned canonical icon name through a native popover and
// windowed grouped icon list. Key before construction. Arrows move a separate highlight;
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
	text := func(v, f string) string {
		if v != "" {
			return v
		}
		return f
	}
	label := text(o.Label, "Icon")
	t := c.Theme()
	tok := theme.TokensFor(t)
	if o.Disabled {
		s.Open = false
	}
	c.Key("trigger")
	b := ui.ButtonBase(c).Bind(&s.trigger).Row().Height(36).MinWidth(0).Padding(0, 12).Gap(8).AlignItems(ui.Center).
		Background(tok.Action.Secondary).Border(1, tok.Border.Control).Radius(t.Radius).Label(label).Value(*value).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Disabled(o.Disabled)
	// Let a pointer press on the trigger finish its toggle. Tab to the trigger
	// is a focus exit, just like Tab to any other control outside the panel.
	wasOpen := s.Open
	if s.Open && s.shown && s.hadFocus && !s.panel.FocusWithin(c) && !b.Pressed() {
		s.Open = false
	}
	tok.ConfigureFocusRing(b, false).Expanded(s.Open)
	if o.IconOnly {
		b.Width(36).Padding(0).Center()
		if *value == "" {
			b.BorderStyle(ui.BorderDashed).TextColor(tok.Text.Muted)
		}
		if !s.Open {
			b.Tooltip(label)
		}
	}
	b.OnClick(func() { s.Open = !wasOpen }).OnShortcut(0, ui.KeyDown, func() { s.Open = true })
	if b.Hovered() {
		b.Background(tok.Action.SecondaryHover)
	}
	b.Children(func() {
		glyph, ok := icons.ByName(*value)
		if !ok {
			glyph = icons.CircleHelp()
			if *value == "" {
				glyph = icons.Plus()
			}
		}
		ui.Icon(c, glyph).Size(16, 16).AccessHidden(true)
		if !o.IconOnly {
			v := *value
			if v == "" {
				v = text(o.Placeholder, "Choose icon")
			}
			ui.Text(c, v).SingleLine().MinWidth(0).Grow(1).AccessHidden(true)
			ui.Icon(c, icons.ChevronsUpDown()).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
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
		s.active = name
		s.cursor = -1
		for j, i := range s.results {
			if cat.entries[i].Name == name {
				s.cursor = j
				break
			}
		}
		s.reveal = s.cursor >= 0
		s.Open = false
		s.trigger.Focus(c)
		if *value != name {
			*value = name
			if o.OnChange != nil {
				o.OnChange(name)
			}
		}
	}
	if s.Open {
		c.Key(overlay.AnchorKey(b.ID()))
	}
	p := ui.PopoverBase(c, b, &s.Open, func(panel ui.Element) {
		s.reconcile(cat)
		w, h := c.Size()
		bounds := s.trigger.Bounds(c)
		room := max(h-bounds.Y-bounds.H-12, bounds.Y-12)
		height := min(float32(380), max(float32(160), room))
		if room < 160 {
			height = min(float32(380), h-24)
			panel.AttachTo(b, ui.AnchorTopStart, ui.AnchorTopStart)
		}
		border := tok.Border.Floating
		if tok.HighContrast {
			border = tok.Border.Base
		}
		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).Bind(&s.panel).Column().Width(min(float32(344), w-24)).MaxHeight(height).Padding(8).Gap(8).Radius(theme.RadiusPanel).Border(1, border).AttachEdgeMargin(12).Label(label)
		c.Key("search-frame")
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("search")
			edit := input.StyleInput(c, ui.TextInputBase(c, &s.Query)).Bind(&s.search).Grow(1).MinWidth(0).Height(32).Label(text(o.SearchLabel, "Search icons")).Placeholder(text(o.SearchLabel, "Search icons"))
			composing := edit.Composing()
			edit.OnTextKey(func(k ui.TextKey) bool {
				// Keep preedit Escape out of the popover's dismissal shortcut.
				return composing && k.Mods == 0 && k.Key == ui.KeyEscape
			})
			edit.OnShortcut(0, ui.KeyDown, func() {
				if !composing && len(s.results) > 0 {
					s.highlight(c, max(0, s.cursor))
				}
			})
			c.Key("clear-query")
			clear := text(o.ClearSearchLabel, "Clear search")
			ui.ButtonBase(c).Size(28, 28).Center().Radius(t.Radius).Label(clear).Tooltip(clear).TabStop(false).Disabled(s.Query == "").OnClick(func() { s.Query = ""; s.search.Focus(c) }).Children(func() { ui.Icon(c, icons.X()).Size(14, 14) })
		})
		if *value != "" {
			if _, ok := cat.index[*value]; !ok {
				ui.Text(c, text(o.UnavailableText, "Current icon is outside this set")).FontSize(11).TextColor(tok.Text.Muted)
			}
		}
		bodyHeight := max(float32(42), height-94)
		// The resting panel starts with a header and complete 42-DIP icon rows.
		// Native wheel scrolling stays continuous instead of snapping every gesture.
		if bodyHeight >= 70 {
			bodyHeight = 28 + float32(int((bodyHeight-28)/42))*42
		}
		if len(s.results) == 0 {
			if s.grid.FocusWithin(c) {
				s.search.Focus(c)
			}
			c.Key("empty")
			ui.Box(c).FillWidth().Height(min(float32(112), bodyHeight)).Center().Children(func() {
				ui.Text(c, text(o.EmptyText, "No matching icons")).Role(ui.RoleStatus).FontSize(12).TextColor(tok.Text.Muted)
			})
		} else {
			groupedGrid(c, s, *value, min(float32(344), w-24)-18, bodyHeight, label, tok, confirm)
		}
		c.Key("footer")
		ui.Row(c).FillWidth().Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
			reading := fmt.Sprintf("%d %s", len(s.results), text(o.CountText, "icons"))
			if s.list.Focused(c) && s.cursor >= 0 && s.cursor < len(s.results) {
				reading = cat.entries[s.results[s.cursor]].Name
			}
			ui.Text(c, reading).Role(ui.RoleStatus).FontSize(11).SingleLine().MinWidth(0).Grow(1).Tooltip(reading).TextColor(tok.Text.Muted)
			if o.Clearable && *value != "" {
				clear := text(o.ClearLabel, "Clear icon")
				ui.ButtonBase(c).Label(clear).Height(28).Padding(0, 8).Radius(t.Radius).OnClick(func() { confirm("") }).Children(func() { ui.Text(c, clear).FontSize(11).SingleLine() })
			}
		})
	})
	if s.Open && !s.shown {
		if s.active == "" {
			s.active = *value
			for j, i := range s.results {
				if cat.entries[i].Name == s.active {
					s.cursor = j
					s.reveal = true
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
