package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
	// ControlDefault renders the standard leading checkmark or square glyph.
	ControlDefault MenuControl = iota
	// ControlSwitch renders a compact trailing toggle switch while keeping
	// the leading icon slot intact.
	ControlSwitch
	// ControlCheckbox renders a rounded leading multi-select checkbox box.
	ControlCheckbox
	// ControlVisibility renders a trailing eye / eye-off glyph indicating
	// whether the entry is visible (Checked == true) or hidden (Checked == false).
	ControlVisibility
)

type groupHeaderSnap struct {
	label       string
	actionLabel string
	hasAction   bool
}

func renderMenuGroupHeader(
	m *ui.MenuParts,
	tokens ui.Reader[*theme.Tokens],
	readHeader func() groupHeaderSnap,
	onAction func(),
	initial *initialMenuFocus,
	press *entryPress,
	guard *kbRevealGuard,
) {
	ui.Show(func() bool {
		h := readHeader()
		return h.label != "" || h.actionLabel != "" && h.hasAction
	}, func() {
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
			ui.Show(func() bool { return readHeader().label != "" }, func() {
				ui.Text(func() string { return readHeader().label }).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(s.Regular),
					paintutil.Caption(tokens),
				)
			}, func() {
				ui.Box().Style(s.Grow(1))
			})
			ui.Show(func() bool {
				h := readHeader()
				return menucore.CanDispatchGroupAction(h.actionLabel != "", h.hasAction)
			}, func() {
				btn := m.Item().KeepOpen().Label(func() string { return readHeader().actionLabel })
				initial.offer(btn, nil)
				guard.watchItem(btn, nil)
				pressedSig := ui.NewSignal(false).OwnedWrite()
				btn.Style(
					s.Height(20), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Padding(0, 4),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						bg := s.Transparent
						if btn.Focused() || pressedSig.Get() {
							bg = tok.Selection.Surface
						}
						return s.Of(s.Radius(tok.Radius.Small), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(bg))
					}),
				)
				press.bind(btn, pressedSig, nil, onAction)
				press.watchTarget(pressedSig, func() any { return readHeader().actionLabel })
				btn.Children(func() {
					ui.Text(func() string { return readHeader().actionLabel }).Style(
						s.FontWeight(s.Medium), s.MinWidth(0), s.Ellipsis("…"), s.SingleLine(true),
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
	// checked is already deduplicated by the caller, and CheckboxBox memoizes
	// the derived state itself.
	stateReader := readers.Func[ui.CheckState](func() ui.CheckState {
		if readers.Flag(checked) {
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
			} else if !readers.Flag(checked) && readers.Flag(highlighted) {
				hoverBorder = themerecipe.MenuCheckboxBorder(tok, readers.Flag(pressed))
			}
			var pressGlow, uncheckedPressGlow s.Color
			if !dis && tok.Shadow.Subtle.Color.A > 0 {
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
	host func() s.Color,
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
			return choiceface.ResolveSwitchColors(tokens.Get(), pos, dis, choiceface.SwitchColorOptions{
				Host: host(),
			})
		},
	})
}

func renderMenuVisibilityIcon(
	tokens ui.Reader[*theme.Tokens],
	backdrop func() menucore.InkBackdrop,
	fitSupporting ui.Reader[bool],
	visible ui.Reader[bool],
	active ui.Reader[bool],
	highlighted ui.Reader[bool],
	disabled ui.Reader[bool],
) {
	glyphMemo := memoIcon(func() *ui.SVG {
		if !readers.Flag(visible) {
			return icons.EyeOff()
		}
		return icons.Eye()
	})
	ui.Box().Style(
		s.Width(menucore.VisibilitySlotSize),
		s.Height(menucore.VisibilitySlotSize),
		s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
	).AccessHidden(true).Children(func() {
		ui.Dynamic(func() {
			ui.Icon(glyphMemo.Get()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					ink := menucore.ResolveVisibilityInk(
						toRGBA8(tok.Text.Primary),
						toRGBA8(tok.Text.Secondary),
						toRGBA8(tok.Text.Muted),
						toRGBA8(tok.Status.Info.Text),
						toRGBA8(tok.Disabled.Icon),
						backdrop(),
						toRGBA8(tok.Selection.Text),
						readers.Flag(visible),
						readers.Flag(active),
						readers.Flag(highlighted),
						readers.Flag(disabled),
						readers.Flag(fitSupporting),
					)
					return fromRGBA8(ink)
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
	panel, parentPanel, opener, trigger ui.Element,
	subClosing *bool,
	tree *menuTreeFocus,
	hover *menuHoverState,
	drag *overlay.MenuDrag,
	search *menucore.SubmenuSearchState,
	querySig *ui.Signal[string],
	autofocus bool,
	tokens ui.Reader[*theme.Tokens],
	readPlaceholder func() string,
	focusResult func(),
) {
	alive := true
	var hadFocus bool
	ui.OnCleanup(func() {
		alive = false
		if !hadFocus {
			return
		}
		if subClosing != nil && *subClosing {
			// The submenu itself is closing. Leave focus in the parent menu
			// so an enclosing root close still observes focus within it.
			if parentPanel.Valid() && !ui.Untrack(parentPanel.FocusWithin) {
				if opener.Valid() {
					opener.Focus(ui.FocusOptions{PreventScroll: true})
				}
				if !ui.Untrack(parentPanel.FocusWithin) {
					parentPanel.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
			return
		}
		// The attached layer returns focus to its original opener, which
		// may be in the parent menu. Keep navigation in this submenu.
		if panel.Valid() {
			panel.Focus()
		}
	})

	hub := overlay.NewInputHub()
	var searchIn *ui.TextInputElement

	row := ui.Row().Style(
		s.Margin(0, 6),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Padding(8, 4, 6, 4),
		s.Gap(4),
		s.Align(s.Center),
		menuStickyHeaderStyle(tokens),
	)
	row.Children(func() {
		// A native menu consumes alphanumeric keys even when the focused
		// editor still needs the platform to deliver text. Anchor the field
		// over its slot in a separate key chain, keeping native IME handling.
		height := buttonpkg.Small.Height()
		slot := ui.Box().Style(s.Width(s.Fill), s.Height(height)).AccessHidden(true)
		ui.AttachTo(slot, ui.Placement{MatchWidth: true, Offset: -height}, func(field ui.Element) {
			tree.track(field)
			ui.OnCleanup(func() {
				// Sample before the layer retires, including the clear button.
				hadFocus = field.Valid() && ui.Untrack(field.FocusWithin)
			})
			hover.observePanel(field)
			drag.ChildPanel(field)
			// The attached field has its own input path outside the panel.
			showMenuReturnFocus(c, field, opener, trigger)
			hub.Wrap(func() {
				in := input.SearchInput(querySig, input.SearchOptions{
					Label:       readPlaceholder,
					Placeholder: readPlaceholder,
					ClearLabel:  func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "menuClearSearch", nil) },
					Size:        buttonpkg.Small,
					OnClear:     func() { search.OnClear() },
				})
				searchIn = in
				in.Style(s.Width(s.Fill))
				in.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress {
						search.OnInputPressed()
						hover.clearSession()
					}
				})

				keys := overlay.TrackPreeditOn(in, hub, func(ev ui.InputEvent, marked bool) {
					if ev.Kind != ui.InputKeyDown || ev.Mods&^ui.Shift != 0 || marked {
						return
					}
					// Move focus before dispatch so the native menu handles
					// activation, including closing an enclosing overflow menu.
					switch ev.Key {
					case ui.KeyEnter:
						if ev.Mods == 0 && !ev.Repeat && in.Focused() && kernelbase.NormalizeQuery(querySig.Peek()) != "" {
							focusResult()
						}
					case ui.KeyUp, ui.KeyDown, ui.KeyTab:
						panel.Focus()
					}
				})
				in.OnKey(func(k ui.KeyEvent) bool {
					switch k.Key {
					case ui.KeyEnter:
						return k.Mods == 0
					case ui.KeyPageUp, ui.KeyPageDown:
						if k.Mods&^ui.Shift == 0 {
							hover.clearSession()
							return true
						}
					case ui.KeyTab, ui.KeyDown, ui.KeyUp:
						return keys.Marked()
					}
					return false
				})
				var cancelEmptyEsc func()
				ui.OnCleanup(func() {
					if cancelEmptyEsc != nil {
						cancelEmptyEsc()
						cancelEmptyEsc = nil
					}
				})
				ui.Watch(func() bool { return querySig.Get() == "" }, func(isEmpty, _ bool) {
					if cancelEmptyEsc != nil {
						cancelEmptyEsc()
						cancelEmptyEsc = nil
					}
					if isEmpty && in.Valid() {
						cancelEmptyEsc = keys.OnShortcut(in.Element, 0, ui.KeyEscape, func() {
							if !alive {
								return
							}

							search.OnEscapeEmpty()
							if panel.Valid() {
								panel.Focus()
							}
						})
					}
				})
				// Both shortcuts share an input handler. Filter repeats before either runs.
				in.Element.OnKey(mount.RepeatEscape)
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		})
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
		readers.WatchBool(func() bool {
			return panel.FocusWithin() && !searchIn.Focused()
		}, func(_, _ bool) { syncTakesText() })
		mount.ObserveInput(panel, func(ev ui.InputEvent) {
			if !alive {
				return
			}
			if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
				c.Post(syncTakesText)
			}
		})
		ui.Show(func() bool {
			return panel.Valid() && panel.FocusWithin() && searchIn.Valid() && !searchIn.Focused() && !otherTakesText.Get()
		}, func() {
			focusSearch := func() {
				if alive && searchIn != nil && searchIn.Valid() && !ui.Untrack(searchIn.Focused) && !c.FocusTakesText() {
					search.OnFocusShortcut()
					hover.clearSession()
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
	if autofocus {
		c.Post(func() {
			if alive && searchIn != nil && searchIn.Valid() && (panel.FocusWithin() || opener.Focused()) && !c.FocusTakesText() {
				searchIn.Focus()
			}
		})
	}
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
		func(levelIdx int) (any, bool) {
			gs := levels[levelIdx].groups
			if len(gs) == 0 {
				return nil, false
			}
			return &gs[0], levels[levelIdx].source == nil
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
	item = normalizeEntry(item)
	return menucore.EntryHasLeadingSlot(item.Icon != nil, item.Avatar != nil, !readers.IsNil(item.Checked), toCoreControl(item.Control))
}

func isControlSubmenu(groups []MenuGroup, searchPlaceholder string) bool {
	if searchPlaceholder != "" {
		return true
	}
	for _, g := range groups {
		if len(g.Items) > 0 && g.ActionLabel != "" && g.OnAction != nil {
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

func menuControlSubmenuWidth(c *menuMeasure, tok *theme.Tokens, groups []MenuGroup, prefixWidth float32, searchPlaceholder string, maxWidth float32, trailingMode TrailingIconMode) float32 {
	return menucore.ControlSubmenuWidth(
		menuGroupSlice(groups),
		searchPlaceholder != "",
		menuHasLeadingSlot(groups),
		maxWidth,
		func(gl menucore.GroupList, gi int) float32 {
			g := &gl.(menuGroupSlice)[gi]
			if len(g.Items) == 0 || g.Label == "" && (g.ActionLabel == "" || g.OnAction == nil) {
				return 0
			}
			var labelW, actionW float32
			if g.Label != "" {
				labelW = measureTextIn(c, g.Label, tok.Typography.UIFont, tok.Typography.Caption, s.Regular, "")
			}
			if len(g.Items) > 0 && g.ActionLabel != "" && g.OnAction != nil {
				actionW = measureTextIn(c, g.ActionLabel, tok.Typography.UIFont, tok.Typography.Caption, s.Medium, "")
			}
			return menucore.GroupHeaderWidth(g.Label != "", labelW, g.ActionLabel != "" && g.OnAction != nil, actionW)
		},
		func(gl menucore.GroupList, gi, ii int) (string, bool) {
			e := &gl.(menuGroupSlice)[gi].Items[ii]
			return e.Label, menuEntryHasLeadingSlot(*e)
		},
		func(gl menucore.GroupList, gi, ii int, leading bool) (float32, float32) {
			e := gl.(menuGroupSlice)[gi].Items[ii]
			var pw float32
			if e.Prefix != "" {
				pw = prefixWidth
				if searchPlaceholder != "" {
					pw = max(pw, menuCommandWidth(c, tok, e.Prefix))
				}
			}
			return menuCommandRowWidth(c, tok, e, 0, leading, trailingMode), pw
		},
		func(category string) float32 {
			return menuCategoryBadgeWidth(c, tok, category)
		},
	)
}
