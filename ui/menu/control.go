package menu

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuControl selects the inline control presentation for a checkable [Entry]
// (an entry with a non-nil Checked pointer). With Checked nil, no inline control is drawn. Non-default controls keep the
// menu open automatically on activation so multiple switches, checkboxes, or
// visibility toggles can be adjusted in one pass.
type MenuControl uint8

const (
	// MenuControlDefault renders the standard leading checkmark or square glyph.
	MenuControlDefault MenuControl = iota
	// MenuControlSwitch renders a compact trailing toggle switch while keeping
	// the leading icon slot intact.
	MenuControlSwitch
	// MenuControlCheckbox renders a rounded leading multi-select checkbox box.
	MenuControlCheckbox
	// MenuControlVisibility renders a trailing eye / eye-off glyph indicating
	// whether the entry is visible (*Checked == true) or hidden (*Checked == false).
	MenuControlVisibility
)

const (
	menuSwitchTrackW float32 = 30
	menuSwitchTrackH float32 = 17
	menuSwitchThumb  float32 = 13
)

type submenuSearchKey struct{ anchorID uint64 }

type submenuSearchStateKey struct{}

type submenuSearchState struct {
	anchorID       uint64
	query          string
	autoFocused    bool
	releaseToPanel bool
}

type filteredMenuEntry struct {
	entry      Entry
	origGroup  int
	origItem   int
	childQuery string
	category   string
}

type filteredMenuGroup struct {
	group     MenuGroup
	origGroup int
	items     []filteredMenuEntry
}

func renderMenuGroupHeader(c *ui.Context, m ui.MenuParts, tok theme.Tokens, label, actionLabel string, onAction func()) {
	if label == "" && actionLabel == "" {
		return
	}
	// Reserve the 20-DIP inline action height so showing or hiding Reset / Show all
	// never shifts sibling items or attached submenus vertically.
	ui.Row(c.Key("group-header")).FillWidth().MinWidth(0).MinHeight(30).Padding(6, 10, 4).Gap(8).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(400).
				TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
		} else {
			ui.Box(c).Grow(1)
		}
		if actionLabel != "" && onAction != nil {
			c.Key("group-action")
			btn := m.Item().KeepOpen().Height(20).Padding(0, 4).Radius(theme.RadiusSmall).
				Shrink(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(actionLabel)
			ink := tok.Status.Info.Text
			if btn.Highlighted() || btn.Hovered() || btn.Pressed() {
				if tok.Mode == theme.AppearanceBlack {
					btn.Border(theme.BorderWidthBase, tok.Focus.Ring)
				} else {
					btn.Background(tok.Selection.Surface)
				}
				ink = tok.Selection.Text
			}
			btn.OnClick(onAction).Children(func() {
				ui.Text(c, actionLabel).FontSize(theme.FontCaption).FontWeight(500).
					TextColor(ink).SingleLine().AccessHidden(true)
			})
		}
	})
}

func renderMenuInlineCheckbox(c *ui.Context, tok theme.Tokens, checked, disabled bool) {
	box := ui.Box(c).Size(16, 16).Shrink(0).Radius(theme.RadiusSmall).Center().AccessHidden(true)
	switch {
	case disabled:
		box.Background(tok.Disabled.Surface).Border(theme.BorderWidthBase, tok.Disabled.Border)
		if checked {
			box.Children(func() {
				ui.Icon(c, icons.Check()).Size(11, 11).TextColor(tok.Disabled.Icon)
			})
		}
	case checked:
		box.Background(tok.Action.Primary)
		box.Children(func() {
			ui.Icon(c, icons.Check()).Size(11, 11).TextColor(tok.Action.OnPrimary)
		})
	default:
		box.Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Control)
	}
}

func renderMenuInlineSwitch(c *ui.Context, item ui.Element, tok theme.Tokens, on, disabled bool) {
	target := float32(0)
	if on {
		target = 1
	}
	pos := target
	if c.Preferences().ReduceMotion {
		item.Jump("menu-switch-thumb", target)
	} else {
		pos = item.AnimateTo("menu-switch-thumb", target, ui.Animation{Duration: theme.DurationFast})
	}
	trackColor := tok.Surface.Inset.Mix(tok.Action.Primary, pos)
	thumbColor := tok.Text.Secondary.Mix(tok.Action.OnPrimary, pos)
	edge := tok.Border.Control
	if on {
		edge = ui.Transparent
	}
	if disabled {
		trackColor, thumbColor, edge = tok.Disabled.Surface, tok.Disabled.Icon, tok.Disabled.Border
	}
	radius := menuSwitchTrackH / 2
	track := ui.Box(c).Size(menuSwitchTrackW, menuSwitchTrackH).Shrink(0).
		Radius(radius).Background(trackColor).AccessHidden(true)
	if edge.A != 0 {
		track.Border(theme.BorderWidthBase, edge)
	}
	travel := menuSwitchTrackW - menuSwitchThumb - 4
	track.Children(func() {
		ui.Box(c).Absolute().Start(2+pos*travel).Top(2).
			Size(menuSwitchThumb, menuSwitchThumb).Radius(menuSwitchThumb / 2).
			Background(thumbColor)
	})
}

func renderMenuVisibilityIcon(c *ui.Context, tok theme.Tokens, visible, active, highlighted, disabled bool) {
	glyph := icons.Eye()
	ink := tok.Text.Secondary
	if !visible {
		glyph = icons.EyeOff()
		ink = tok.Text.Muted
		if highlighted {
			ink = tok.Text.Secondary
		}
	} else if active {
		ink = tok.Status.Info.Text
	} else if highlighted {
		ink = tok.Text.Primary
	}
	if disabled {
		ink = tok.Disabled.Icon
	}
	ui.Box(c).Size(18, 18).Shrink(0).Center().AccessHidden(true).Children(func() {
		ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).TextColor(ink)
	})
}

// renderSubmenuSearchBar mounts a per-anchor searchable header inside a submenu
// panel. Opening the submenu focuses the field immediately so typing and
// ArrowUp/ArrowDown act on the current submenu instead of leaking to the parent.
// Escape clears a non-empty query before returning focus to the submenu panel;
// '/' and Ctrl+F refocus the field from the panel.
func renderSubmenuSearchBar(c *ui.Context, panel, anchor ui.Element, tok *theme.Tokens, placeholder string) (string, ui.Element) {
	st := ui.Local(panel, submenuSearchStateKey{}, func() submenuSearchState { return submenuSearchState{} })
	if st.anchorID != anchor.ID() {
		*st = submenuSearchState{anchorID: anchor.ID()}
	}
	panel.Padding(0, 6, 6, 6)
	var searchEl ui.Element
	c.Key(submenuSearchKey{anchorID: anchor.ID()})
	row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).
		Sticky().Top(0).
		Background(menuStickySurface(tok)).
		Padding(8, 4, 6, 4).
		Radius(theme.RadiusPanel-1, theme.RadiusPanel-1, 0, 0).
		Gap(4).AlignItems(ui.Center)
	row.Children(func() {
		c.Key("submenu-search-input")
		searchEl = input.Input(c, &st.query, input.Options{
			Label:       placeholder,
			Placeholder: placeholder,
			Icon:        icons.Search(),
			Size:        buttonpkg.Small,
		}).FillWidth()
		if st.query != "" {
			c.Key("submenu-search-clear")
			buttonpkg.Button(c, i18n.Text(c, "menuClearSearch", nil), buttonpkg.Options{
				Icon:  icons.X(),
				Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, IconOnly: true},
			}).OnClick(func() {
				st.query = ""
				st.releaseToPanel = false
				if searchEl.Valid() {
					searchEl.Focus()
				}
			})
		}
	})
	focusSearch := func() {
		st.releaseToPanel = false
		if searchEl.Valid() {
			searchEl.Focus()
		}
	}
	panel.OnShortcut(0, ui.KeySlash, focusSearch)
	panel.OnShortcut(ui.Ctrl, ui.KeyF, focusSearch)
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Mods == 0 {
			switch ev.Key {
			case ui.KeyDown, ui.KeyUp, ui.KeyTab:
				st.releaseToPanel = true
			}
		}
	})
	if keys := overlay.TrackPreedit(searchEl); keys.Shortcut(searchEl, 0, ui.KeyEscape) {
		searchEl.SetChanged().OnChange(func() {
			if st.query != "" {
				st.query = ""
			} else {
				st.releaseToPanel = true
				panel.Focus()
			}
		})
	}
	if searchEl.Valid() && searchEl.Pressed() {
		st.releaseToPanel = false
	}
	var focusTarget ui.Element
	if !st.autoFocused {
		st.autoFocused = true
		st.releaseToPanel = false
		focusTarget = searchEl
	} else if searchEl.Valid() && searchEl.Focused() && anchor.Valid() && anchor.Hovered() && !panel.Hovered() && !st.releaseToPanel {
		focusTarget = searchEl
	}
	return st.query, focusTarget
}

func menuEntryOwnMatch(e Entry, q string) bool {
	return strings.Contains(strings.ToLower(e.Label), q) ||
		strings.Contains(strings.ToLower(e.Value), q) ||
		strings.Contains(strings.ToLower(e.Description), q)
}

func menuEntryMatchesQuery(e Entry, q string) bool {
	if menuEntryOwnMatch(e, q) {
		return true
	}
	for _, g := range e.Children {
		for _, child := range g.Items {
			if menuEntryMatchesQuery(child, q) {
				return true
			}
		}
	}
	return false
}

func collectMatchingLeaves(
	groups []MenuGroup,
	source overlay.SubmenuSource[MenuGroup],
	q, category string,
	ancestorDisabled bool,
	origGroup, origItem int,
	out *[]filteredMenuEntry,
) {
	for gi, g := range groups {
		for ii, child := range g.Items {
			childDisabled := ancestorDisabled || child.Disabled
			if len(child.Children) > 0 {
				nextCategory := category
				if child.Label != "" {
					nextCategory = child.Label
				}
				children := child.Children
				var next overlay.SubmenuSource[MenuGroup]
				if source != nil {
					children, next = source(gi, ii)
				}
				collectMatchingLeaves(children, next, q, nextCategory, childDisabled, origGroup, origItem, out)
				continue
			}
			if !menuEntryOwnMatch(child, q) {
				continue
			}
			promoted := child
			promoted.Disabled = childDisabled
			*out = append(*out, filteredMenuEntry{
				entry:     promoted,
				origGroup: origGroup,
				origItem:  origItem,
				category:  category,
			})
		}
	}
}

func filterMenuGroups(groups []MenuGroup, source overlay.SubmenuSource[MenuGroup], query string, drillDown bool) []filteredMenuGroup {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]filteredMenuGroup, 0, len(groups))
	for gi, g := range groups {
		if q == "" {
			items := make([]filteredMenuEntry, len(g.Items))
			for ii, e := range g.Items {
				items[ii] = filteredMenuEntry{entry: e, origGroup: gi, origItem: ii}
			}
			out = append(out, filteredMenuGroup{group: g, origGroup: gi, items: items})
			continue
		}
		var matched []filteredMenuEntry
		for ii, e := range g.Items {
			own := menuEntryOwnMatch(e, q)
			if drillDown && len(e.Children) > 0 {
				if own {
					matched = append(matched, filteredMenuEntry{
						entry:     e,
						origGroup: gi,
						origItem:  ii,
					})
				}
				children := e.Children
				var next overlay.SubmenuSource[MenuGroup]
				if source != nil {
					children, next = source(gi, ii)
				}
				collectMatchingLeaves(children, next, q, e.Label, e.Disabled, gi, ii, &matched)
				continue
			}
			if own || menuEntryMatchesQuery(e, q) {
				childQ := ""
				if !own {
					childQ = q
				}
				matched = append(matched, filteredMenuEntry{
					entry:      e,
					origGroup:  gi,
					origItem:   ii,
					childQuery: childQ,
				})
			}
		}
		if len(matched) > 0 {
			out = append(out, filteredMenuGroup{group: g, origGroup: gi, items: matched})
		}
	}
	return out
}

func menuEntryHasLeadingSlot(item Entry) bool {
	return item.Icon != nil || item.Avatar != nil || (item.Checked != nil && (item.Control == MenuControlDefault || item.Control == MenuControlCheckbox))
}

func menuHasFilteredLeadingSlot(groups []filteredMenuGroup) bool {
	for _, fg := range groups {
		for _, fe := range fg.items {
			if menuEntryHasLeadingSlot(fe.entry) {
				return true
			}
		}
	}
	return false
}

func isControlSubmenu(groups []MenuGroup, searchPlaceholder string) bool {
	if searchPlaceholder != "" {
		return true
	}
	for _, g := range groups {
		if g.ActionLabel != "" {
			return true
		}
		for _, e := range g.Items {
			if e.Control != MenuControlDefault || e.Value != "" || e.SearchPlaceholder != "" {
				return true
			}
		}
	}
	return false
}

func menuControlSubmenuWidth(c *ui.Context, groups []MenuGroup, prefixWidth float32, searchPlaceholder string, maxWidth float32) float32 {
	leadingSlot := menuHasLeadingSlot(groups)
	minW := float32(160)
	if searchPlaceholder != "" {
		minW = 228
	}
	w := minW
	var catWidths map[string]float32
	for _, g := range groups {
		if g.Label != "" || g.ActionLabel != "" {
			hw := float32(28)
			if g.Label != "" {
				lw, _ := c.MeasureText(0, ui.Span{Text: g.Label, Font: c.Theme().Font, Size: theme.FontCaption})
				hw += lw
			}
			if g.ActionLabel != "" {
				aw, _ := c.MeasureText(0, ui.Span{Text: g.ActionLabel, Font: c.Theme().Font, Size: theme.FontCaption, Weight: 500})
				hw += aw + 20
			}
			w = max(w, hw)
		}
		for _, e := range g.Items {
			w = max(w, menuCommandRowWidth(c, e, prefixWidth, leadingSlot))
			if maxWidth > 0 && w >= maxWidth {
				return maxWidth
			}
			if searchPlaceholder != "" && len(e.Children) > 0 {
				if catWidths == nil {
					catWidths = make(map[string]float32, len(g.Items))
				}
				w = max(w, menuDescendantSearchWidth(c, e.Children, e.Label, prefixWidth, maxWidth, catWidths))
				if maxWidth > 0 && w >= maxWidth {
					return maxWidth
				}
			}
		}
	}
	return w
}

func menuDescendantSearchWidth(c *ui.Context, groups []MenuGroup, category string, prefixWidth, maxWidth float32, catWidths map[string]float32) float32 {
	var w float32
	catW := float32(0)
	if category != "" {
		cached, ok := catWidths[category]
		if !ok {
			cached = menuCategoryBadgeWidth(c, category)
			catWidths[category] = cached
		}
		if cached > 0 {
			catW = cached + menuItemGap
		}
	}
	for _, g := range groups {
		for _, child := range g.Items {
			if len(child.Children) > 0 {
				nextCat := category
				if child.Label != "" {
					nextCat = child.Label
				}
				w = max(w, menuDescendantSearchWidth(c, child.Children, nextCat, prefixWidth, maxWidth, catWidths))
				if maxWidth > 0 && w >= maxWidth {
					return maxWidth
				}
				continue
			}
			rowW := menuCommandRowWidth(c, child, prefixWidth, menuEntryHasLeadingSlot(child)) + catW
			w = max(w, rowW)
			if maxWidth > 0 && w >= maxWidth {
				return maxWidth
			}
		}
	}
	return w
}
