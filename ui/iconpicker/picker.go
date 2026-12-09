package iconpicker

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the field and localized tool labels. Nil Catalog uses the
// full embedded vocabulary. OnChange fires once for a changed explicit choice
// or clear, never for browsing. Empty labels use the current locale.
// ClearSearchLabel names query-only clearing. A non-empty CountText is a
// caller-supplied unit appended after the result count.
// The host owns adoption and persistence.
type Options struct {
	Label, Placeholder, SearchLabel, EmptyText, ClearLabel, UnavailableText string
	ClearSearchLabel, CountText                                             string
	Catalog                                                                 *Catalog
	Disabled, Clearable, IconOnly                                           bool
	OnChange                                                                func(string)
}

type iconPickerOwner struct {
	state *State
	gen   uint64
}

// Picker edits a caller-owned canonical icon name through a native popover and
// windowed grouped icon list. Key before construction. Arrows move a separate highlight;
// click or grid Enter confirms. Search Enter never selects (including IME).
// Escape, outside press and Tab away dismiss without adoption. Missing values
// remain readable; candidate replacement never silently chooses another icon.
func Picker(c *ui.Context, value *string, s *State, o Options) ui.Element {
	if s == nil {
		panic("iconpicker: Picker requires a non-nil *State")
	}
	frame := ui.Row(c).MinWidth(0)
	mount.Bind(c, frame, "icon-picker", s, (*State).dismiss)
	owner := ui.Local(frame, "icon-picker-owner", func() iconPickerOwner { return iconPickerOwner{state: s, gen: 1} })
	if owner.state != s {
		owner.state = s
		owner.gen++
	}
	if o.IconOnly {
		frame.Width(36)
	}
	frame.Children(func() { picker(c, value, s, o, owner.gen).Grow(1) })
	return frame
}

func picker(c *ui.Context, value *string, s *State, o Options, ownerGen uint64) ui.Element {
	cat := o.Catalog
	if cat == nil {
		cat = DefaultCatalog()
	}
	if s.catalog != nil && s.catalog != cat {
		// The native frame keeps its row builder even while the panel is closed.
		// Retire it with its projection, keeping the grid's window focus identity.
		s.catalogGrid = catalogGrid{list: ui.ListState{Handle: s.list.Handle}, cursor: -1}
	}
	text := func(v, key string) string {
		if v != "" {
			return v
		}
		return i18n.Text(c, key, nil)
	}
	label := text(o.Label, "iconPickerLabel")
	display := s.displayName(*value)
	t := c.Theme()
	tok := theme.TokensOf(c)
	// The popover trigger hosts both icon-only and labeled dropdown faces.
	b := ui.ButtonBase(c.Key("iconpicker-trigger-"+strconv.FormatUint(ownerGen, 10))).Bind(&s.trigger).Row().Height(36).MinWidth(0).Padding(0, 12).Gap(8).AlignItems(ui.Center).
		Background(tok.Action.Secondary).Border(1, tok.Border.Control).Radius(t.Radius).Label(label).Value(display).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Disabled(o.Disabled)
	// Let a pointer press on the trigger finish its toggle. Tab to the trigger
	// is a focus exit, just like Tab to any other control outside the panel.
	wasOpen := s.Open
	if s.Open && s.shown && s.hadFocus && !s.panel.FocusWithin(c) && !b.Pressed() {
		s.Open = false
	}
	var act func() bool
	if s.Open {
		act = overlay.WatchAnchor(c, b, &s.Open, func() {
			s.dismiss()
			root := c.Root()
			if b.FocusWithin() || s.panel.FocusWithin(c) || !root.FocusWithin() {
				// Keep native focus restoration from scrolling back to a retired trigger.
				root.TabStop(false).Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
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
	b.OnClick(func() {
		if !c.WindowHidden() {
			s.Open = !wasOpen
		}
	}).OnShortcut(0, ui.KeyDown, func() {
		if !c.WindowHidden() {
			s.Open = true
		}
	})
	if b.Hovered() && !b.IsDisabled() {
		b.Background(tok.Action.SecondaryHover)
	}
	b.Children(func() {
		glyph, ok := icons.ByName(display)
		if !ok {
			glyph = icons.CircleHelp()
			if *value == "" {
				glyph = icons.Plus()
			}
		}
		ui.Icon(c, glyph).Size(16, 16).AccessHidden(true)
		if !o.IconOnly {
			v := display
			if v == "" {
				v = text(o.Placeholder, "iconPickerPlaceholder")
			}
			ui.Text(c, v).SingleLine().MinWidth(0).Grow(1).AccessHidden(true)
			ui.Icon(c, icons.ChevronsUpDown()).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
		}
	})
	confirm := func(name string) {
		if o.Disabled || act == nil || !act() {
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
	var p ui.Element
	if act != nil {
		c.Key("iconpicker-popover-" + strconv.FormatUint(b.ID(), 10))
		p = ui.PopoverBase(c, b, &s.Open, func(panel ui.Element) {
			const (
				edgeMargin     = 12
				panelPadding   = 8
				panelBorder    = 1
				panelGap       = 8
				panelMaxHeight = 380
				searchHeight   = theme.ControlHeightSmall
				footerHeight   = 28
				emptyHeight    = 112
			)
			theme.TokensOf(c).ApplyFloating(panel).Bind(&s.panel).Column().
				Padding(panelPadding).Gap(panelGap).
				AttachEdgeMargin(edgeMargin).Label(label)
			searchLabel := text(o.SearchLabel, "iconPickerSearch")
			var edit ui.Element
			// The editor and its clear action share one Tab stop. Text editing
			// keeps its horizontal caret keys inside the group.
			ui.Row(c.Key("search-header")).FillWidth().Gap(theme.SpaceMicro).AlignItems(ui.Center).
				FocusGroup(ui.Horizontal).Children(func() {
				ui.Box(c.Key("search-slot")).Grow(1).MinWidth(0).Children(func() {
					edit = input.Input(c.Key("search"), &s.Query, input.Options{
						Label: searchLabel, Placeholder: searchLabel, Size: button.Small,
					}).Bind(&s.search)
				})
				if s.Query != "" {
					clear := text(o.ClearSearchLabel, "iconPickerClearSearch")
					button.IconButton(c.Key("clear-query"), clear, icons.X(), button.Style{
						Size: button.Small, Variant: button.Quiet,
					}).KeepFocus().OnClick(func() {
						if act() {
							s.Query = ""
							s.search.Focus(c)
						}
					})
				}
			})
			keys := overlay.TrackPreedit(edit)
			down := keys.Shortcut(edit, 0, ui.KeyDown)
			if keys.Shortcut(edit, 0, ui.KeyEscape) && act() {
				s.Open = false
				if !panel.PressedOutside() {
					s.trigger.Focus(c)
				}
			}
			s.reconcile(cat)
			w, h := c.Size()
			width := max(0, min(344, w-2*edgeMargin))
			innerWidth := max(0, width-2*(panelPadding+panelBorder))
			chromeHeight := float32(2*(panelPadding+panelBorder) + 2*panelGap + searchHeight + footerHeight)
			var notice string
			var noticeHeight float32
			if _, ok := cat.index[*value]; *value != "" && !ok {
				notice = text(o.UnavailableText, "iconPickerUnavailable")
				_, noticeHeight = c.MeasureText(max(1, innerWidth), ui.Span{Text: notice, Size: tok.Typography.Micro})
				chromeHeight += panelGap
			}
			bounds := s.trigger.Bounds(c)
			room := max(h-bounds.Y-bounds.H-edgeMargin, bounds.Y-edgeMargin)
			height := min(panelMaxHeight, room)
			rowHeight := gridRowHeightFor(tok)
			minBody := float32(gridHeaderHeight) + rowHeight
			if len(s.results) == 0 {
				minBody = 42
			}
			if room < min(panelMaxHeight, max(160, chromeHeight+noticeHeight+minBody)) {
				height = min(panelMaxHeight, h-2*edgeMargin)
				panel.AttachTo(b, ui.AnchorTopStart, ui.AnchorTopStart)
			}
			height = max(0, height)
			if len(s.results) == 0 {
				height = min(height, chromeHeight+noticeHeight+emptyHeight)
			} else if bodyAvail := height - chromeHeight - noticeHeight; bodyAvail >= minBody {
				// Fit an exact integer count of icon rows beneath the sticky
				// category header so the resting viewport never clips a partial
				// row above the footer.
				visibleRows := int((bodyAvail - float32(gridHeaderHeight)) / rowHeight)
				height = chromeHeight + noticeHeight + float32(gridHeaderHeight) + float32(visibleRows)*rowHeight
			}
			panel.Size(width, height)
			if notice != "" {
				c.Key("unavailable")
				renderNotice := func() {
					ui.Text(c, notice).FillWidth().FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
				}
				// Keep a row reachable even when the notice is taller than the available space.
				available := max(0, height-chromeHeight-minBody)
				if noticeHeight > available {
					ui.Scroll(c).FillWidth().Height(available).MinHeight(0).Shrink(0).Children(renderNotice)
				} else {
					renderNotice()
				}
			}
			if len(s.results) == 0 {
				if s.list.Handle.FocusWithin(c) {
					s.search.Focus(c)
				}
				c.Key("empty")
				ui.Box(c).FillWidth().Grow(1).MinHeight(0).Clip().Center().Children(func() {
					ui.Text(c, text(o.EmptyText, "iconPickerEmpty")).Role(ui.RoleStatus).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				})
			} else {
				groupedGrid(c, s, display, innerWidth, label, tok, confirm)
				if down && act() {
					s.highlight(c, max(0, s.cursor))
				}
			}
			c.Key("footer")
			ui.Row(c).FillWidth().Height(footerHeight).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
				var reading string
				if s.list.Focused(c) && s.cursor >= 0 && s.cursor < len(s.results) {
					reading = cat.entries[s.results[s.cursor]].Name
				} else if o.CountText != "" {
					reading = fmt.Sprintf("%d %s", len(s.results), o.CountText)
				} else {
					reading = i18n.Text(c, "iconPickerCount", map[string]any{"count": len(s.results)})
				}
				ui.Text(c, reading).Role(ui.RoleStatus).FontSize(tok.Typography.Micro).SingleLine().MinWidth(0).Grow(1).Tooltip(reading).TextColor(tok.Text.Muted)
				if o.Clearable && *value != "" {
					clear := text(o.ClearLabel, "iconPickerClear")
					button.Button(c, clear, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).
						OnClick(func() { confirm("") })
				}
			})
		})
	}
	b.Expanded(s.Open)
	if s.Open && !s.shown {
		if s.active == "" {
			s.active = canonicalName(*value)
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
	if p.Valid() && p.Dismissed() && !p.PressedOutside() && !b.IsDisabled() && b.InView() && !c.WindowHidden() {
		s.trigger.Focus(c)
	}
	s.hadFocus = s.Open && s.panel.FocusWithin(c)
	s.shown = s.Open
	return b
}
