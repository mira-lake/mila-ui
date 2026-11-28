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

type filteredMenuEntry struct {
	entry      Entry
	origGroup  int
	origItem   int
	childQuery string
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
	ui.Row(c.Key("group-header")).FillWidth().MinWidth(0).Padding(6, 10, 4).Gap(8).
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
	ink := tok.Text.Muted
	if !visible {
		glyph = icons.EyeOff()
		ink = tok.Status.Info.Text
	} else if active {
		ink = tok.Status.Info.Text
	} else if highlighted {
		ink = tok.Text.Secondary
	}
	if disabled {
		ink = tok.Disabled.Icon
	}
	ui.Box(c).Size(18, 18).Shrink(0).Center().AccessHidden(true).Children(func() {
		ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).TextColor(ink)
	})
}

// renderSubmenuSearchBar mounts a per-anchor searchable header inside a submenu
// panel. Keyboard users can focus the field via '/', Ctrl+F, or by highlighting
// the search row with Arrow keys and pressing Enter/Space; pressing ArrowDown
// returns navigation smoothly to the filtered menu results.
func renderSubmenuSearchBar(c *ui.Context, m ui.MenuParts, panel, anchor ui.Element, tok theme.Tokens, placeholder string) string {
	key := submenuSearchKey{anchorID: anchor.ID()}
	query := ui.Local(panel, key, func() string { return "" })
	var searchEl ui.Element
	c.Key(key)
	row := m.Item().KeepOpen().FillWidth().MinWidth(0).Padding(2, 4, 6).Gap(4).
		Radius(theme.RadiusControl).AlignItems(ui.Center).Label(placeholder)
	if row.Highlighted() && !row.FocusWithin() {
		if tok.Mode == theme.AppearanceBlack {
			row.Border(theme.BorderWidthBase, tok.Focus.Ring)
		} else {
			row.Background(tok.Surface.Subtle)
		}
	}
	row.Children(func() {
		c.Key("submenu-search-input")
		searchEl = input.Input(c, query, input.Options{
			Label:       placeholder,
			Placeholder: placeholder,
			Icon:        icons.Search(),
			Size:        buttonpkg.Small,
		}).FillWidth()
		if *query != "" {
			c.Key("submenu-search-clear")
			buttonpkg.Button(c, i18n.Text(c, "menuClearSearch", nil), buttonpkg.Options{
				Icon:  icons.X(),
				Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Small, IconOnly: true},
			}).OnClick(func() {
				*query = ""
				if searchEl.Valid() {
					searchEl.Focus()
				}
			})
		}
	})
	focusSearch := func() {
		if searchEl.Valid() {
			searchEl.Focus()
		}
	}
	row.OnClick(focusSearch)
	panel.OnShortcut(0, ui.KeySlash, focusSearch)
	panel.OnShortcut(ui.Ctrl, ui.KeyF, focusSearch)
	if keys := overlay.TrackPreedit(searchEl); keys.Shortcut(searchEl, 0, ui.KeyEscape) {
		searchEl.SetChanged().OnChange(func() {
			if *query != "" {
				*query = ""
			} else {
				panel.Focus()
			}
		})
	}
	return *query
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

func filterMenuGroups(groups []MenuGroup, query string) []filteredMenuGroup {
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

func menuControlSubmenuWidth(c *ui.Context, groups []MenuGroup, prefixWidth float32, searchPlaceholder string) float32 {
	leadingSlot := menuHasLeadingSlot(groups)
	minW := float32(160)
	if searchPlaceholder != "" {
		minW = 204
	}
	w := minW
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
		}
	}
	return w
}
