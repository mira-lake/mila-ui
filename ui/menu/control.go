package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuControl selects the inline control presentation for a checkable [Entry]
// (an entry with a non-nil Checked reader). With Checked nil, no inline control
// is drawn. Non-default controls keep the menu open automatically on activation
// so multiple switches, checkboxes, or visibility toggles can be adjusted in
// one pass.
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
	// whether the entry is visible (Checked == true) or hidden (Checked == false).
	MenuControlVisibility
)

type groupHeaderSnap struct {
	label       string
	actionLabel string
	hasAction   bool
}

func renderMenuGroupHeader(
	m *ui.MenuParts,
	tokens ui.Reader[*theme.Tokens],
	header ui.Reader[groupHeaderSnap],
	onAction func(),
) {
	showHeader := ui.NewMemo(func() bool {
		h := header.Get()
		return h.label != "" || h.actionLabel != ""
	})
	ui.Show(showHeader, func() {
		// Reserve the 20-DIP inline action height so showing or hiding Reset / Show all
		// never shifts sibling items or attached submenus vertically.
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(30),
			s.Padding(6, 10, 4),
			s.Gap(8),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			hasLabel := ui.NewMemo(func() bool { return header.Get().label != "" })
			ui.Show(hasLabel, func() {
				ui.Text(func() string { return header.Get().label }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(s.Regular),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})
			ui.Show(func() bool { return !hasLabel.Get() }, func() {
				ui.Box().Style(s.Grow(1))
			})
			showAction := ui.NewMemo(func() bool {
				h := header.Get()
				return menucore.CanDispatchGroupAction(h.actionLabel != "", h.hasAction)
			})
			ui.Show(showAction, func() {
				btn := m.Item().KeepOpen().Label(func() string { return header.Get().actionLabel })
				pressedSig := trackItemPressed(btn)
				btn.Style(
					s.Height(20),
					s.Padding(0, 4),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						active := btn.Focused() || pressedSig.Get()
						attrs := []s.Attr{s.Radius(tok.Radius.Small)}
						if active {
							if tok.Traits.StrokeElevation {
								attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Focus.Ring), s.Background(s.Transparent))
							} else {
								attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(tok.Selection.Surface))
							}
						} else {
							attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent))
						}
						return s.Of(attrs...)
					}),
				)
				btn.OnClick(func() {
					if onAction != nil {
						onAction()
					}
				}).Children(func() {
					ui.Text(func() string { return header.Get().actionLabel }).Style(
						s.FontWeight(s.Medium),
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							ink := tok.Status.Info.Text
							if btn.Focused() || pressedSig.Get() {
								ink = tok.Selection.Text
							}
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
						}),
					).AccessHidden(true)
				})
			})
		})
	})
}

func renderMenuInlineCheckbox(
	item ui.Element,
	tokens ui.Reader[*theme.Tokens],
	checked ui.Reader[bool],
	pressed ui.Reader[bool],
	highlighted ui.Reader[bool],
	disabled ui.Reader[bool],
	reduced ui.Reader[bool],
) {
	stateReader := ui.NewMemo(func() ui.CheckState {
		if readBoolReader(checked) {
			return ui.CheckOn
		}
		return ui.CheckOff
	})
	choiceface.CheckboxBox(item, choiceface.CheckboxBoxOptions{
		Size:               16,
		RadiusFunc:         func() float32 { return tokens.Get().Radius.Small },
		StateReader:        stateReader,
		PressedReader:      pressed,
		HoveredReader:      highlighted,
		DisabledReader:     disabled,
		ReduceMotionReader: reduced,
		Colors: func(dis bool) choiceface.CheckboxColors {
			tok := tokens.Get()
			checkedFill, markInk := tok.CheckFill()
			uncheckedFill, uncheckedBorder, hoverBorder := tok.Surface.Inset, tok.Border.Control, tok.Border.Strong
			checkedBorder := s.Transparent
			if dis {
				uncheckedFill, checkedFill = tok.Disabled.Surface, tok.Disabled.Surface
				uncheckedBorder, hoverBorder, checkedBorder = tok.Disabled.Border, tok.Disabled.Border, tok.Disabled.Border
				markInk = tok.Disabled.Icon
			}
			var pressGlow, uncheckedPressGlow s.Color
			if !dis && !tok.Traits.SuppressShadows {
				pressGlow = checkedFill
				uncheckedPressGlow = tok.Border.Strong
			}
			return choiceface.CheckboxColors{
				UncheckedFill:      uncheckedFill,
				UncheckedBorder:    uncheckedBorder,
				HoverBorder:        hoverBorder,
				CheckedFill:        checkedFill,
				CheckedBorder:      checkedBorder,
				MarkInk:            markInk,
				PressGlow:          pressGlow,
				UncheckedPressGlow: uncheckedPressGlow,
			}
		},
	})
}

func renderMenuInlineSwitch(
	item ui.Element,
	tokens ui.Reader[*theme.Tokens],
	host ui.Reader[s.Color],
	on ui.Reader[bool],
	pressed ui.Reader[bool],
	disabled ui.Reader[bool],
	reduced ui.Reader[bool],
) {
	choiceface.SwitchTrack(item, choiceface.SwitchTrackOptions{
		Width:              menucore.SwitchTrackWidth,
		Height:             menucore.SwitchTrackHeight,
		ThumbSize:          menucore.SwitchThumbSize,
		OnReader:           on,
		PressedReader:      pressed,
		DisabledReader:     disabled,
		ReduceMotionReader: reduced,
		Colors: func(pos float32, dis bool) choiceface.SwitchColors {
			tok := tokens.Get()
			if dis {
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
				host.Get(),
				tok.Traits.FlatRestingSurfaces,
				pos,
			)
			edge := tok.Border.Control.Alpha(1 - pos)
			thumbRim := tok.Border.Control
			if tok.Traits.StrokeElevation {
				thumbRim = tok.Text.Primary
			}
			var glow s.Color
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

func renderMenuVisibilityIcon(
	tokens ui.Reader[*theme.Tokens],
	backdrop ui.Reader[s.Color],
	fitSupporting ui.Reader[bool],
	visible ui.Reader[bool],
	active ui.Reader[bool],
	highlighted ui.Reader[bool],
	disabled ui.Reader[bool],
) {
	ui.Box().Style(
		s.Width(menucore.VisibilitySlotSize),
		s.Height(menucore.VisibilitySlotSize),
		s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
	).AccessHidden(true).Children(func() {
		ui.Dynamic(func() {
			glyph := icons.Eye()
			if !readBoolReader(visible) {
				glyph = icons.EyeOff()
			}
			ui.Icon(glyph).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					ink := menucore.ResolveVisibilityInk(
						&uiColorOps,
						tok.Text.Primary,
						tok.Text.Secondary,
						tok.Text.Muted,
						tok.Status.Info.Text,
						tok.Disabled.Icon,
						backdrop.Get(),
						tok.Selection.Text,
						readBoolReader(visible),
						readBoolReader(active),
						readBoolReader(highlighted),
						readBoolReader(disabled),
						readBoolReader(fitSupporting),
					)
					return s.TextColor(ink)
				}),
			)
		})
	})
}

// renderSubmenuSearchBar mounts a per-submenu live search header inside panel.
// Opening the submenu focuses the field immediately so typing and arrow keys
// act on the current submenu instead of leaking to the parent. Escape clears a
// non-empty query before returning focus to the submenu panel; '/' and Ctrl+F
// refocus the field from the panel without intercepting typing inside the input.
func renderSubmenuSearchBar(
	c *ui.Context,
	panel, anchor ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readPlaceholder func() string,
	reduced ui.Reader[bool],
) ui.Reader[string] {
	querySig := ui.NewSignal("").OwnedWrite()
	st := &menucore.SubmenuSearchState{}
	st.SyncAnchor(anchor.ID())

	alive := true
	ui.OnCleanup(func() { alive = false })

	hub := overlay.NewInputHub()
	var searchIn *ui.TextInputElement

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Position(s.Sticky),
		s.Top(0),
		s.Padding(8, 4, 6, 4),
		s.Gap(4),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			r := theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase)
			return s.Of(
				s.Background(menuStickySurface(tok)),
				s.Radius(r, r, 0, 0),
			)
		}),
	)
	row.Children(func() {
		hub.Wrap(func() {
			in := input.SearchInput(querySig, input.SearchOptions{
				LabelFunc:        readPlaceholder,
				PlaceholderFunc:  readPlaceholder,
				ClearLabelFunc:   func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "menuClearSearch", nil) },
				Size:             buttonpkg.Small,
				ReduceMotionFunc: reduced.Get,
				OnClear:          st.OnClear,
			})
			searchIn = in
			in.Style(s.Width(s.Fill))
			in.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					st.OnInputPressed()
				}
			})

			keys := overlay.TrackPreedit(in, hub)
			var cancelEmptyEsc func()
			ui.OnCleanup(func() {
				if cancelEmptyEsc != nil {
					cancelEmptyEsc()
					cancelEmptyEsc = nil
				}
			})
			emptyQuery := ui.NewMemo(func() bool { return querySig.Get() == "" })
			ui.Watch(emptyQuery.Get, func(isEmpty, _ bool) {
				if cancelEmptyEsc != nil {
					cancelEmptyEsc()
					cancelEmptyEsc = nil
				}
				if isEmpty && in.Valid() {
					cancelEmptyEsc = keys.OnShortcut(in.Element, 0, ui.KeyEscape, func() {
						if !alive {
							return
						}
						st.OnEscapeEmpty()
						if panel.Valid() {
							panel.Focus()
						}
					})
				}
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
	})

	panel.OnKey(func(k ui.KeyEvent) bool {
		if !alive {
			return false
		}
		// Never steal '/' or Ctrl+F when any text editor (the submenu search
		// input itself or another focused text input) currently accepts text.
		if !c.FocusTakesText() && searchIn != nil && searchIn.Valid() && !ui.Untrack(searchIn.Focused) {
			if (k.Mods == 0 && k.Key == ui.KeySlash) || (k.Mods == ui.Ctrl && k.Key == ui.KeyF) {
				st.OnFocusShortcut()
				searchIn.Focus()
				return true
			}
		}
		st.OnPanelNavKey(toCoreNavKey(k.Key), k.Mods == 0)
		return false
	})

	// Register overlay-scoped '/' and Ctrl+F shortcuts strictly while keyboard
	// focus lives inside this submenu panel, outside searchIn, and no other
	// text editor currently takes text. Unmounting OverlayShortcut whenever
	// focus moves to another editor prevents SDK overlay key consumption from
	// stealing keys away from that editor.
	if searchIn != nil && searchIn.Valid() {
		otherTakesText := ui.NewSignal(false).OwnedWrite()
		syncTakesText := func() {
			if !alive {
				return
			}
			v := c.FocusTakesText()
			if otherTakesText.Peek() != v {
				otherTakesText.Set(v)
			}
		}
		ui.Watch(func() [2]bool {
			return [2]bool{panel.FocusWithin(), searchIn.Focused()}
		}, func(_, _ [2]bool) {
			syncTakesText()
		})
		panel.ObserveInput(func(ev ui.InputEvent) {
			if !alive {
				return
			}
			if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
				c.Post(syncTakesText)
			}
		})
		canFocusSearch := ui.NewMemo(func() bool {
			return panel.Valid() && panel.FocusWithin() && searchIn.Valid() && !searchIn.Focused() && !otherTakesText.Get()
		})
		ui.Show(canFocusSearch, func() {
			focusSearch := func() {
				if alive && searchIn != nil && searchIn.Valid() && !ui.Untrack(searchIn.Focused) && !c.FocusTakesText() {
					st.OnFocusShortcut()
					searchIn.Focus()
				}
			}
			ui.Box().AccessHidden(true).
				OverlayShortcut(0, ui.KeySlash, focusSearch).
				OverlayShortcut(ui.Ctrl, ui.KeyF, focusSearch)
		})
	}

	// Auto-focus the search input right after MenuParts.Popup finishes its own
	// initial focus placement so both pointer-opened and keyboard-opened
	// searchable submenus start ready to type.
	c.Post(func() {
		if alive && searchIn != nil && searchIn.Valid() {
			if st.ShouldFocusInput(true, false, anchor.Valid(), false, false) {
				searchIn.Focus()
			}
		}
	})

	return querySig
}

type filteredSubmenuLevel struct {
	groups []MenuGroup
	source overlay.SubmenuSource[MenuGroup]
}

func filterMenuGroups(
	scratch *menucore.SearchScratch,
	groups []MenuGroup,
	source overlay.SubmenuSource[MenuGroup],
	query string,
) ([]menucore.FilteredGroup, []filteredSubmenuLevel) {
	levels := []filteredSubmenuLevel{{groups: groups, source: source}}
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
		func(levelIdx, gi, ii int, _ menucore.PathStep) (int, bool) {
			lv := levels[levelIdx]
			children := lv.groups[gi].Items[ii].Children
			var next overlay.SubmenuSource[MenuGroup]
			if lv.source != nil {
				children, next = lv.source(gi, ii)
			}
			if len(children) == 0 {
				return 0, false
			}
			idx := len(levels)
			levels = append(levels, filteredSubmenuLevel{
				groups: children,
				source: next,
			})
			return idx, true
		},
	)
	return filtered, levels
}

func menuEntryHasLeadingSlot(item Entry) bool {
	return menucore.EntryHasLeadingSlot(item.Icon != nil, item.Avatar != nil, !readers.IsNil(item.Checked), toCoreControl(item.Control))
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

func menuControlSubmenuWidth(c *ui.Context, tok *theme.Tokens, groups []MenuGroup, prefixWidth float32, searchPlaceholder string, maxWidth float32, trailingMode TrailingIconMode) float32 {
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
				labelW = measureTextIn(c, g.Label, tok.Typography.UIFont, tok.Typography.Caption, s.Regular, "")
			}
			if g.ActionLabel != "" {
				actionW = measureTextIn(c, g.ActionLabel, tok.Typography.UIFont, tok.Typography.Caption, s.Medium, "")
			}
			return menucore.GroupHeaderWidth(g.Label != "", labelW, g.ActionLabel != "", actionW), g.Items
		},
		func(e *Entry) (string, bool, []MenuGroup) {
			return e.Label, menuEntryHasLeadingSlot(*e), e.Children
		},
		func(e *Entry, leading bool) float32 {
			return menuCommandRowWidth(c, tok, *e, prefixWidth, leading, trailingMode)
		},
		func(category string) float32 {
			return menuCategoryBadgeWidth(c, tok, category)
		},
	)
}
