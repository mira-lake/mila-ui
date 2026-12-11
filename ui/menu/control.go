package menu

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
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

type submenuSearchStateKey struct{}

func renderMenuGroupHeader(c *ui.Context, m ui.MenuParts, tok theme.Tokens, label, actionLabel string, hasAction bool, onAction func()) {
	if label == "" && actionLabel == "" {
		return
	}
	// Reserve the 20-DIP inline action height so showing or hiding Reset / Show all
	// never shifts sibling items or attached submenus vertically.
	ui.Row(c.Key("group-header")).FillWidth().MinWidth(0).MinHeight(30).Padding(6, 10, 4).Gap(8).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(400).
				TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
		} else {
			ui.Box(c).Grow(1)
		}
		if menucore.CanDispatchGroupAction(actionLabel != "", hasAction) {
			c.Key("group-action")
			btn := m.Item().KeepOpen().Height(20).Padding(0, 4).Radius(tok.Radius.Small).
				Shrink(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(actionLabel)
			ink := tok.Status.Info.Text
			if btn.Highlighted() || btn.Hovered() || btn.Pressed() {
				if tok.Traits.StrokeElevation {
					btn.Border(theme.BorderWidthBase, tok.Focus.Ring)
				} else {
					btn.Background(tok.Selection.Surface)
				}
				ink = tok.Selection.Text
			}
			btn.OnClick(onAction).Children(func() {
				ui.Text(c, actionLabel).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(ink).SingleLine().AccessHidden(true)
			})
		}
	})
}

func renderMenuInlineCheckbox(c *ui.Context, item ui.Element, tok theme.Tokens, checked, disabled, reduceMotion bool) {
	state := ui.CheckOff
	if checked {
		state = ui.CheckOn
	}
	checkedFill, markInk := tok.CheckFill()
	uncheckedFill, uncheckedBorder, hoverBorder := tok.Surface.Inset, tok.Border.Control, tok.Border.Strong
	checkedBorder := ui.Transparent
	if disabled {
		uncheckedFill, checkedFill = tok.Disabled.Surface, tok.Disabled.Surface
		uncheckedBorder, hoverBorder, checkedBorder = tok.Disabled.Border, tok.Disabled.Border, tok.Disabled.Border
		markInk = tok.Disabled.Icon
	}
	var pressGlow, uncheckedPressGlow ui.Color
	if !disabled && !tok.Traits.SuppressShadows {
		pressGlow = checkedFill
		uncheckedPressGlow = tok.Border.Strong
	}
	choiceface.CheckboxBox(c, item, choiceface.CheckboxBoxOptions{
		Size:               16,
		Radius:             tok.Radius.Small,
		State:              state,
		Pressed:            item.Pressed(),
		Hovered:            item.Hovered() || item.Highlighted(),
		Disabled:           disabled,
		ReduceMotion:       reduceMotion,
		UncheckedFill:      uncheckedFill,
		UncheckedBorder:    uncheckedBorder,
		HoverBorder:        hoverBorder,
		CheckedFill:        checkedFill,
		CheckedBorder:      checkedBorder,
		MarkInk:            markInk,
		PressGlow:          pressGlow,
		UncheckedPressGlow: uncheckedPressGlow,
	})
}

func renderMenuInlineSwitch(c *ui.Context, item ui.Element, tok theme.Tokens, host ui.Color, on, disabled, reduceMotion bool) {
	choiceface.SwitchTrack(c, item, choiceface.SwitchTrackOptions{
		Width:        menucore.SwitchTrackWidth,
		Height:       menucore.SwitchTrackHeight,
		ThumbSize:    menucore.SwitchThumbSize,
		On:           on,
		Pressed:      item.Pressed(),
		Disabled:     disabled,
		ReduceMotion: reduceMotion,
		Colors: func(pos float32) choiceface.SwitchColors {
			if disabled {
				return choiceface.SwitchColors{
					Track: tok.Disabled.Surface,
					Thumb: tok.Disabled.Icon,
					Edge:  tok.Disabled.Border,
				}
			}
			trackColor, thumbColor := menucore.ResolveSwitchColors(
				&uiColorOps,
				tok.Surface.Inset,
				tok.Surface.Canvas,
				tok.Action.Primary,
				tok.Text.Primary,
				tok.Text.Secondary,
				tok.Text.Muted,
				tok.Action.OnPrimary,
				host,
				tok.Traits.FlatRestingSurfaces,
				pos,
			)
			edge := tok.Border.Control.Alpha(1 - pos)
			thumbRim := tok.Border.Control
			if tok.Traits.StrokeElevation {
				thumbRim = tok.Text.Primary
			}
			var glow ui.Color
			var thumbShadow theme.ShadowSpec
			if !tok.Traits.SuppressShadows {
				thumbShadow = tok.Shadow.Subtle
				glow = tok.Border.Strong.Mix(tok.Action.Primary, pos)
			}
			return choiceface.SwitchColors{
				Track:       trackColor,
				Thumb:       thumbColor,
				Edge:        edge,
				ThumbRim:    thumbRim,
				ThumbShadow: thumbShadow,
				PressGlow:   glow,
			}
		},
	})
}

func renderMenuVisibilityIcon(c *ui.Context, tok theme.Tokens, backdrop ui.Color, fitSupporting, visible, active, highlighted, disabled bool) {
	glyph := icons.Eye()
	if !visible {
		glyph = icons.EyeOff()
	}
	ink := menucore.ResolveVisibilityInk(
		&uiColorOps,
		tok.Text.Primary,
		tok.Text.Secondary,
		tok.Text.Muted,
		tok.Status.Info.Text,
		tok.Disabled.Icon,
		backdrop,
		tok.Selection.Text,
		visible, active, highlighted, disabled, fitSupporting,
	)
	ui.Box(c).Size(menucore.VisibilitySlotSize, menucore.VisibilitySlotSize).Shrink(0).Center().AccessHidden(true).Children(func() {
		ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).TextColor(ink)
	})
}

// renderSubmenuSearchBar mounts a per-anchor searchable header inside a submenu
// panel. Opening the submenu focuses the field immediately so typing and
// ArrowUp/ArrowDown act on the current submenu instead of leaking to the parent.
// Escape clears a non-empty query before returning focus to the submenu panel;
// '/' and Ctrl+F refocus the field from the panel.
func renderSubmenuSearchBar(c *ui.Context, panel, anchor ui.Element, tok *theme.Tokens, placeholder string, reduceMotion bool) (string, ui.Element) {
	st := ui.Local(panel, submenuSearchStateKey{}, func() menucore.SubmenuSearchState { return menucore.SubmenuSearchState{} })
	st.SyncAnchor(anchor.ID())
	panel.Padding(0, 6, 6, 6)
	var searchEl ui.Element
	c.Key("menu-sub-search-" + strconv.FormatUint(anchor.ID(), 10))
	row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).
		Sticky().Top(0).
		Background(menuStickySurface(tok)).
		Padding(8, 4, 6, 4).
		Radius(theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), 0, 0).
		Gap(4).AlignItems(ui.Center)
	row.Children(func() {
		c.Key("submenu-search-input")
		searchEl = input.SearchInput(c, &st.Query, input.SearchOptions{
			Label:        placeholder,
			Placeholder:  placeholder,
			ClearLabel:   i18n.Text(c, "menuClearSearch", nil),
			Size:         buttonpkg.Small,
			ReduceMotion: reduceMotion,
			OnClear:      st.OnClear,
		}).FillWidth()
	})
	focusSearch := func() {
		st.OnFocusShortcut()
		if searchEl.Valid() {
			searchEl.Focus()
		}
	}
	panel.OnShortcut(0, ui.KeySlash, focusSearch)
	panel.OnShortcut(ui.Ctrl, ui.KeyF, focusSearch)
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			st.OnPanelNavKey(toCoreNavKey(ev.Key), ev.Mods == 0)
		}
	})
	if st.Query == "" {
		if keys := overlay.TrackPreedit(searchEl); keys.Shortcut(searchEl, 0, ui.KeyEscape) {
			searchEl.SetChanged().OnChange(func() {
				st.OnEscapeEmpty()
				panel.Focus()
			})
		}
	}
	if searchEl.Valid() && searchEl.Pressed() {
		st.OnInputPressed()
	}
	var focusTarget ui.Element
	if st.ShouldFocusInput(
		searchEl.Valid(),
		searchEl.Valid() && searchEl.Focused(),
		anchor.Valid(),
		anchor.Valid() && anchor.Hovered(),
		panel.Hovered(),
	) {
		focusTarget = searchEl
	}
	return st.Query, focusTarget
}

type filteredSubmenuLevel struct {
	groups    []MenuGroup
	source    overlay.SubmenuSource[MenuGroup]
	parentIdx int
	via       menucore.PathStep
	viaHead   *MenuGroup
}

func filterMenuGroups(
	scratch *menucore.SearchScratch,
	groups []MenuGroup,
	source overlay.SubmenuSource[MenuGroup],
	query string,
) ([]menucore.FilteredGroup, []filteredSubmenuLevel) {
	levels := []filteredSubmenuLevel{{groups: groups, source: source, parentIdx: -1}}
	filtered := menucore.FilterGroups(
		scratch,
		query,
		func(levelIdx int) int {
			return len(levels[levelIdx].groups)
		},
		func(levelIdx, gi int) (string, int) {
			g := &levels[levelIdx].groups[gi]
			return g.ID, len(g.Items)
		},
		func(levelIdx, gi, ii int) menucore.SearchEntryMeta {
			e := &levels[levelIdx].groups[gi].Items[ii]
			return menucore.SearchEntryMeta{
				ID:          e.ID,
				Label:       e.Label,
				Value:       e.Value,
				Description: e.Description,
				Disabled:    e.Disabled,
				HasChildren: len(e.Children) > 0,
			}
		},
		func(levelIdx int) any {
			gs := levels[levelIdx].groups
			if len(gs) == 0 {
				return nil
			}
			return &gs[0]
		},
		func(levelIdx, gi, ii int, via menucore.PathStep) (int, bool) {
			lv := levels[levelIdx]
			origChildren := lv.groups[gi].Items[ii].Children
			var viaHead *MenuGroup
			if len(origChildren) > 0 {
				viaHead = &origChildren[0]
			}
			children := origChildren
			var next overlay.SubmenuSource[MenuGroup]
			if lv.source != nil {
				children, next = lv.source(gi, ii)
			}
			if len(children) == 0 {
				return 0, false
			}
			idx := len(levels)
			levels = append(levels, filteredSubmenuLevel{
				groups:    children,
				source:    next,
				parentIdx: levelIdx,
				via:       via,
				viaHead:   viaHead,
			})
			return idx, true
		},
	)
	return filtered, levels
}

func menuEntryHasLeadingSlot(item Entry) bool {
	return menucore.EntryHasLeadingSlot(item.Icon != nil, item.Avatar != nil, item.Checked != nil, toCoreControl(item.Control))
}

func menuHasFilteredLeadingSlot(scratch *menucore.SearchScratch, groups []menucore.FilteredGroup, levels []filteredSubmenuLevel) bool {
	for _, fg := range groups {
		for _, fe := range scratch.Items(fg) {
			if menuEntryHasLeadingSlot(levels[fe.LevelIdx].groups[fe.GroupIdx].Items[fe.ItemIdx]) {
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
			if menucore.IsControlSubmenuEntry(toCoreControl(e.Control), e.Value != "", e.SearchPlaceholder != "") {
				return true
			}
		}
	}
	return false
}

func menuControlSubmenuWidth(c *ui.Context, groups []MenuGroup, prefixWidth float32, searchPlaceholder string, maxWidth float32, trailingMode TrailingIconMode) float32 {
	tok := theme.TokensOf(c)
	return menucore.ControlSubmenuWidth(
		groups,
		searchPlaceholder != "",
		menuHasLeadingSlot(groups),
		maxWidth,
		func(g *MenuGroup) (float32, []Entry) {
			if g.Label == "" && g.ActionLabel == "" {
				return 0, g.Items
			}
			var labelW, actionW float32
			if g.Label != "" {
				labelW, _ = c.MeasureText(0, ui.Span{Text: g.Label, Font: tok.Typography.UIFont, Size: tok.Typography.Caption})
			}
			if g.ActionLabel != "" {
				actionW, _ = c.MeasureText(0, ui.Span{Text: g.ActionLabel, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: 500})
			}
			return menucore.GroupHeaderWidth(g.Label != "", labelW, g.ActionLabel != "", actionW), g.Items
		},
		func(e *Entry) (string, bool, []MenuGroup) {
			return e.Label, menuEntryHasLeadingSlot(*e), e.Children
		},
		func(e *Entry, leading bool) float32 {
			return menuCommandRowWidth(c, *e, prefixWidth, leading, trailingMode)
		},
		func(category string) float32 {
			return menuCategoryBadgeWidth(c, category)
		},
	)
}
