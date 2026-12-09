package menu

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Placement requests a side and alignment; native attachment still flips
// and shifts the panel to keep it in the window. Start/End follow direction.
type Placement uint8

const (
	MenuBelowStart Placement = iota
	MenuBelowEnd
	MenuAboveStart
	MenuAboveEnd
	MenuAfter
	MenuBefore
)

// TrailingIconMode controls how decorative trailing source or vendor icons
// appear on menu items. The zero value renders a quiet hairline watermark at
// rest that brightens cleanly when the row is hovered or focused.
type TrailingIconMode uint8

const (
	// TrailingIconWatermark renders trailing icons as a quiet watermark at rest
	// and brightens them on row hover or keyboard highlight.
	TrailingIconWatermark TrailingIconMode = iota
	// TrailingIconHoverOnly hides trailing icons at rest and reveals them only
	// when the row is hovered or focused.
	TrailingIconHoverOnly
	// TrailingIconOff omits trailing icons completely.
	TrailingIconOff
)

// MenuHighlight customizes the pointer and keyboard highlight in light and dark appearances.
// Supply contrasting text/background colors from the host's semantic palette.
type MenuHighlight struct{ Background, Text ui.Color }

// MenuShortcut describes a real host binding. Hint is its caller-formatted visual
// text. Modifiers/Key expose the same binding to native accessibility. The host
// registers it in its original object/window scope; a hint registers no command.
type MenuShortcut struct {
	Hint      string
	Modifiers ui.Modifiers
	Key       ui.Key
}

// Entry is one finite action, checkbox or submenu. IDs must be stable and
// unique for distinct actions throughout this menu. Prefix is secondary command
// notation. An enabled checkable leaf toggles *Checked before calling OnAction
// and remains available when OnAction is nil.
// Children open a native submenu and do not invoke the parent action.
type Entry struct {
	ID, Label, Prefix, Description string
	// Value displays a concise current-value or active-count readout near the
	// trailing edge (for example the active sort order or filter count).
	Value string
	// InlineDescription puts Description after Label on the same baseline.
	// Both use body size; weight and color distinguish their roles.
	InlineDescription          bool
	Icon, TrailingIcon         *ui.SVG
	IconBadge, Badge           *badge.Options
	Shortcut                   *MenuShortcut
	Disabled, Danger, KeepOpen bool
	// Active highlights a modified or currently filtered entry with subtle
	// accent ink on its icon, label, value, and trailing chevron.
	Active bool
	// Control selects the inline control presentation for checkable entries
	// (Switch, Checkbox, or Visibility eye toggle).
	Control MenuControl
	Checked *bool
	// Selected is a read-only radio state; OnAction owns exclusive selection.
	// Checked takes precedence when both are supplied.
	Selected *bool
	// SearchPlaceholder mounts a compact live-filter input at the top of this
	// entry's submenu panel when non-empty. Matching ignores case across Label,
	// Value and Description. Each opener has its own query, reset when the panel unmounts.
	// Escape clears the query before returning focus to the panel.
	SearchPlaceholder string
	Avatar            *badge.PresenceAvatarOptions
	Highlight         *MenuHighlight
	Children          []MenuGroup
}

// MenuGroup separates actions with optional headings. IDs are stable among
// sibling groups. Empty groups produce neither headings nor separators.
// ActionLabel and OnAction optionally place a quiet trailing header action
// (such as "Reset" or "Show all") beside Label without closing the menu. Both are required for the action.
// A blank Label permits an action-only header; two empty labels omit the header.
type MenuGroup struct {
	ID, Label   string
	ActionLabel string
	OnAction    func()
	Items       []Entry
}

// Options configures one menu instance. The host owns open, data and actions.
// OnAction observes the updated Checked value; do not toggle it again.
// Width zero fits short vertical menus to content; rich or side-opening menus
// start at 280 DIP. MaxHeight defaults to 360; both respect the current window.
// Hover adds delayed pointer entry/leave while retaining native click/keys.
// Title/Detail optionally identify the original target, without selecting it.
type Options struct {
	Label, Title, Detail string
	HeaderIcon           *ui.SVG
	// TriggerIdentity replaces the ordinary button face without changing Label.
	// HeaderIdentity replaces Title/Detail/HeaderIcon in the popup.
	TriggerIdentity, HeaderIdentity *MenuIdentity
	Footer                          []MenuFooterAction
	Trigger                         buttonpkg.Options
	Placement                       Placement
	Width, MaxHeight                float32
	Hover                           bool
	ReduceMotion                    bool
	// TrailingIconMode configures how Entry.TrailingIcon renders at rest and on highlight.
	TrailingIconMode TrailingIconMode
	OnAction         func(string)
}

// DropdownMenu composes native MenuBase parts. It returns the actual menu
// trigger for this build. Give each instance a stable key and retained open bool.
// Opening, highlighting and hovering never invoke an action. Disabled actions
// remain readable and are skipped by native keyboard/typeahead navigation.
func DropdownMenu(c *ui.Context, open *bool, groups []MenuGroup, o Options) ui.Element {
	root := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Disabled(o.Trigger.Style.Disabled || o.Trigger.Style.Busy || c.WindowHidden())
	mount.Bind(c, root, menuMountKey{}, open, closeMenu)
	if open == nil {
		root.Hidden(true)
		return ui.Element{}
	}
	type menuAnchorBinding struct {
		open  *bool
		epoch uint64
	}
	binding := ui.Local(root, "menu-anchor-binding", func() menuAnchorBinding { return menuAnchorBinding{open: open} })
	if binding.open != open {
		binding.open = open
		binding.epoch++
	}
	anchorKey := "menu-anchor-" + strconv.FormatUint(binding.epoch, 10)
	var trigger ui.Element
	root.Children(func() {
		anchor := ui.Box(c.Key(anchorKey)).MinWidth(0)
		unavailable := menuAnchorUnavailable(anchor)
		if unavailable {
			*open = false
		}
		hover := ui.Local(anchor, "hover", func() menuHoverState { return menuHoverState{} })
		over := anchor.Hovered()
		hoverEnabled := o.Hover && !unavailable && c.Preferences().Hover()
		if hoverEnabled && hover.suppressed {
			_, _, hover.suppressed = anchor.PointerPosition()
			over = over && !hover.suppressed
		}
		openedByHover := hover.before(c, anchor, open, hoverEnabled, over)
		inside := false
		anchor.Children(func() {
			o.Trigger.Style.ReduceMotion = o.Trigger.Style.ReduceMotion || o.ReduceMotion
			var m ui.MenuParts
			if o.TriggerIdentity == nil {
				m = buttonpkg.MenuButton(c, open, o.Label, o.Trigger)
				styleBlackMenuTrigger(c, m.Trigger, o.Trigger.Style.Variant, m.Open())
			} else {
				m = ui.MenuBase(c, open)
				styleIdentityTrigger(c, m.Trigger, *o.TriggerIdentity, o, m.Open())
			}
			trigger = m.Trigger
			if openedByHover && m.Open() {
				// Native Popup remembers the focused opener. Hover has no
				// trigger press to give it that focus.
				trigger.Focus()
			}
			inside = buildPopup(c, m, groups, o, true, nil, hover)
		})
		hover.after(c, open, hoverEnabled, over || inside)
	})
	return trigger
}

type menuMountKey struct{}

func closeMenu(open *bool) { *open = false }

type menuAnchorKey struct{}

func menuAnchorUnavailable(anchor ui.Element) bool {
	if !anchor.Valid() || anchor.IsDisabled() {
		return true
	}
	// InView describes committed layout. Allow a programmatic opening before
	// the trigger's first layout, and retire it if a mounted trigger disappears.
	visible := anchor.InView()
	wasVisible := ui.Local(anchor, menuAnchorKey{}, func() bool { return false })
	*wasVisible = *wasVisible || visible
	return *wasVisible && !visible
}

// BuildPopup builds grouped menu content in this build's native menu popup and
// reports whether the pointer is inside it. When button is true, it attaches the
// popup to the menu trigger using the configured placement.
func BuildPopup(c *ui.Context, m ui.MenuParts, groups []MenuGroup, o Options, button bool) bool {
	return BuildPopupNavigation(c, m, groups, o, button, nil)
}

// BuildPopupNavigation builds the popup as BuildPopup does, invoking navigate
// once for the root panel when supplied. The callback receives the panel and
// whether it contains a submenu; native submenus retain their keyboard navigation.
func BuildPopupNavigation(c *ui.Context, m ui.MenuParts, groups []MenuGroup, o Options, button bool, navigate func(ui.Element, bool)) bool {
	return buildPopup(c, m, groups, o, button, navigate, nil)
}

func buildPopup(c *ui.Context, m ui.MenuParts, groups []MenuGroup, o Options, button bool, navigate func(ui.Element, bool), hover *menuHoverState) bool {
	inside := false
	var autoFocusTarget ui.Element
	m.Popup(func(panel ui.Element) {
		requestedHeight := o.MaxHeight
		if !(requestedHeight > 0) {
			requestedHeight = 360
		}
		rootPrefixWidth, commandPanelWidth := menuCommandLayout(c, groups, o.TrailingIconMode)
		requestedWidth := o.Width
		if !(requestedWidth > 0) && !simpleMenu(groups, o) {
			requestedWidth = max(float32(280), commandPanelWidth)
		}
		// Only a simple menu of leaves can still have an auto-fit width.
		nested := requestedWidth > 0 && menuHasChildren(groups)
		width := requestedWidth
		if width > 0 {
			width = menuPanelWidthWithFloor(c, width, menuCommandMinPanelWidth(rootPrefixWidth, menuHasLeadingSlot(groups)), nested)
		}
		maxHeight := menuPopupMaxHeight(c, panel, m.Trigger, button, o.Placement, requestedHeight)
		tok := theme.TokensOf(c)
		stylePopup(c, &tok, panel, width, maxHeight)
		if button {
			attachMenu(panel, m.Trigger, width, o.Placement)
		}
		panel.Label(o.Label)
		hover.observePanel(panel)
		inside = panel.Hovered()
		if o.HeaderIdentity != nil {
			panel.Padding(0, 6, 6, 6)
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
				Sticky().Top(0).
				Background(menuStickySurface(&tok)).
				Padding(6, 0, 0, 0).
				Radius(theme.NestedRadius(theme.TokensOf(c).Radius.Panel, theme.BorderWidthBase), theme.NestedRadius(theme.TokensOf(c).Radius.Panel, theme.BorderWidthBase), 0, 0).
				Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Padding(10).Gap(10).AlignItems(ui.Center).Children(func() {
						menuIdentityContent(c, &tok, *o.HeaderIdentity, 36)
					})
					menuSeparator(c)
				})
		} else {
			menuHeader(c, panel, &tok, o.Title, o.Detail, o.HeaderIcon)
		}
		rootSubmenu := false
		var build func([]MenuGroup, ui.Element, ui.Element, bool, string, overlay.SubmenuSource[MenuGroup])
		build = func(groups []MenuGroup, panel, anchor ui.Element, root bool, searchPlaceholder string, source overlay.SubmenuSource[MenuGroup]) {
			tok := theme.TokensOf(c)
			prefixWidth := rootPrefixWidth
			if !root {
				var requested, minFloor float32
				if isControlSubmenu(groups, searchPlaceholder) {
					prefixWidth = menuPrefixWidth(c, groups)
					capW := menuPanelWidth(c, 1e6, true)
					requested = menuControlSubmenuWidth(c, groups, prefixWidth, searchPlaceholder, capW, o.TrailingIconMode)
				} else {
					var commandWidth float32
					prefixWidth, commandWidth = menuCommandLayout(c, groups, o.TrailingIconMode)
					requested = o.Width
					if !(requested > 0) {
						requested = max(float32(280), commandWidth)
					}
					minFloor = menuCommandMinPanelWidth(prefixWidth, menuHasLeadingSlot(groups))
				}
				width := menuPanelWidthWithFloor(c, requested, minFloor, true)
				stylePopup(c, &tok, panel, width, requestedHeight)
				attachSubmenu(panel, anchor, width, 0)
				hover.observePanel(panel)
				inside = inside || panel.Hovered()
			}
			searchQuery := ""
			if !root && searchPlaceholder != "" {
				localQuery, focusTarget := renderSubmenuSearchBar(c, panel, anchor, &tok, searchPlaceholder, o.ReduceMotion)
				if focusTarget.Valid() {
					autoFocusTarget = focusTarget
				}
				searchQuery = strings.TrimSpace(localQuery)
			}
			var filtered []filteredMenuGroup
			var leadingSlot bool
			if searchQuery != "" {
				filtered = filterMenuGroups(groups, source, searchQuery)
				if len(filtered) == 0 {
					ui.Text(c, i18n.Text(c, "menuNoMatches", nil)).
						Padding(8, 10).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
					return
				}
				leadingSlot = menuHasFilteredLeadingSlot(filtered)
			} else {
				leadingSlot = menuHasLeadingSlot(groups)
			}
			shown := false
			renderEntry := func(entry Entry, origGroup, origItem int, category string) {
				c.Key(entry.ID)
				var item ui.Element
				switch {
				case len(entry.Children) > 0:
					item = m.SubmenuItem()
				case entry.Checked != nil:
					item = m.CheckItem(*entry.Checked)
				case entry.Selected != nil:
					item = m.RadioItem(*entry.Selected)
				default:
					item = m.Item()
				}
				disabled := entry.Disabled || (len(entry.Children) == 0 && entry.Checked == nil && o.OnAction == nil)
				item.Disabled(disabled)
				if entry.KeepOpen || (entry.Checked != nil && entry.Control != MenuControlDefault) {
					item.KeepOpen()
				}
				menuEntryContent(c, item, entry, nil, len(entry.Children) > 0, leadingSlot, prefixWidth, category, o.TrailingIconMode, &tok, o.ReduceMotion)
				if len(entry.Children) > 0 {
					if root && item.Highlighted() && !disabled {
						rootSubmenu = true
					}
					m.Submenu(item, func(panel ui.Element) {
						children := entry.Children
						var next overlay.SubmenuSource[MenuGroup]
						if source != nil {
							children, next = source(origGroup, origItem)
						}
						build(children, panel, item, false, entry.SearchPlaceholder, next)
					})
				} else {
					item.OnClick(func() {
						if disabled {
							return
						}
						if entry.Checked != nil {
							*entry.Checked = !*entry.Checked
						}
						if o.OnAction != nil {
							o.OnAction(entry.ID)
						}
					})
				}
			}
			renderGroup := func(group MenuGroup, items func()) {
				c.Key(group.ID)
				groupBox := ui.Column(c).FillWidth().MinWidth(0).Gap(2)
				if group.Label != "" {
					groupBox.Role(ui.RoleGroup).Label(group.Label)
				}
				groupBox.Children(func() {
					if shown {
						menuSeparator(c)
					}
					shown = true
					renderMenuGroupHeader(c, m, tok, group.Label, group.ActionLabel, group.OnAction)
					items()
				})
			}
			if searchQuery == "" {
				for gi, group := range groups {
					if len(group.Items) == 0 {
						continue
					}
					renderGroup(group, func() {
						for ii, entry := range group.Items {
							renderEntry(entry, gi, ii, "")
						}
					})
				}
				return
			}
			for _, fg := range filtered {
				if len(fg.items) == 0 {
					continue
				}
				renderGroup(fg.group, func() {
					for _, fe := range fg.items {
						renderEntry(fe.entry, fe.origGroup, fe.origItem, fe.category)
					}
				})
			}
		}
		var source overlay.SubmenuSource[MenuGroup]
		if nested {
			source = *overlay.SubmenuSourceFor[MenuGroup](m.Trigger)
		}
		build(groups, panel, m.Trigger, true, "", source)
		menuFooter(c, &tok, m, o.Footer, o.OnAction)
		if navigate != nil {
			navigate(panel, rootSubmenu)
		}
	})
	if autoFocusTarget.Valid() {
		autoFocusTarget.Focus()
	}
	return inside
}

type menuPopupTrack struct {
	size   [2]float32
	bounds ui.Rect
}

func menuPopupMaxHeight(c *ui.Context, panel, trigger ui.Element, button bool, placement Placement, requested float32) float32 {
	const edge, gap float32 = 12, 4
	w, h := c.Size()
	maxPanel := max(0, h-2*edge)
	if !button || placement == MenuAfter || placement == MenuBefore {
		return min(requested, maxPanel)
	}
	r := trigger.Bounds()
	track := ui.Local(panel, "menu-popup-track", func() menuPopupTrack { return menuPopupTrack{} })
	if track.size != [2]float32{w, h} || track.bounds != r {
		track.size = [2]float32{w, h}
		track.bounds = r
		c.Invalidate()
	}
	if r.W <= 0 && r.H <= 0 {
		return min(requested, maxPanel)
	}
	up, down := overlay.VerticalRoom(h, r, edge, gap)
	var avail float32
	switch placement {
	case MenuAboveStart, MenuAboveEnd:
		if up >= 96 || up >= down {
			avail = up
		} else {
			avail = down
		}
	default:
		if down >= 96 || down >= up {
			avail = down
		} else {
			avail = up
		}
	}
	return min(requested, maxPanel, avail)
}

func stylePopup(c *ui.Context, tok *theme.Tokens, panel ui.Element, width, height float32) ui.Element {
	w, h := c.Size()
	panel = stylePanel(c, panel, tok).AttachEdgeMargin(12).MaxHeight(min(height, max(float32(0), h-24)))
	if width > 0 {
		width = min(width, max(float32(0), w-24))
		panel.Width(width).MinWidth(min(120, width)).MaxWidth(width)
	}
	return panel
}

func simpleMenu(groups []MenuGroup, o Options) bool {
	if o.Title != "" || o.Detail != "" || o.HeaderIcon != nil || o.HeaderIdentity != nil || len(o.Footer) > 0 || o.Placement == MenuAfter || o.Placement == MenuBefore {
		return false
	}
	for _, group := range groups {
		if group.Label != "" || group.ActionLabel != "" {
			return false
		}
		for _, item := range group.Items {
			if item.Description != "" || item.Value != "" || item.Control != MenuControlDefault || item.SearchPlaceholder != "" || item.Avatar != nil || item.Prefix != "" || item.Shortcut != nil || item.Badge != nil || item.IconBadge != nil || len(item.Children) > 0 {
				return false
			}
		}
	}
	return true
}

func menuHasLeadingSlot(groups []MenuGroup) bool {
	for _, group := range groups {
		for _, item := range group.Items {
			if menuEntryHasLeadingSlot(item) {
				return true
			}
		}
	}
	return false
}

// Keep adjacent native submenu levels narrow enough to fit together while
// honoring an optional minimum width floor (such as full leading commands).
func menuPanelWidth(c *ui.Context, width float32, nested bool) float32 {
	return menuPanelWidthWithFloor(c, width, 0, nested)
}

func menuPanelWidthWithFloor(c *ui.Context, width, minFloor float32, nested bool) float32 {
	if width <= 0 {
		width = 280
	}
	w, _ := c.Size()
	if nested {
		half := max(float32(0), (w-48)/2)
		width = min(width, max(half, minFloor))
	}
	return min(width, max(float32(0), w-24))
}
func menuHasChildren(groups []MenuGroup) bool {
	for _, g := range groups {
		for _, e := range g.Items {
			if len(e.Children) > 0 {
				return true
			}
		}
	}
	return false
}

// Equal edge anchors plus the panel width place it beside the trigger, while
// retaining native flip-and-shift on that axis. Opposite side anchors only flip
// in this SDK and can overflow when neither side fits, especially after resize.
func attachMenu(panel, trigger ui.Element, width float32, placement Placement) {
	panel.Margin(0)
	switch placement {
	case MenuAfter:
		panel.AttachTo(trigger, ui.AnchorEnd, ui.AnchorEnd).MarginStart(width + 4)
	case MenuBefore:
		panel.AttachTo(trigger, ui.AnchorStart, ui.AnchorStart).MarginEnd(width + 4)
	default:
		at, self := menuAnchors(placement)
		panel.AttachTo(trigger, at, self)
		menuPanelGap(panel, at, self)
	}
}

func attachSubmenu(panel, item ui.Element, width, gap float32) {
	// Equal edge anchors let native positioning shift the panel when
	// neither side of the parent item has enough room.
	panel.AttachTo(item, ui.AnchorTopEnd, ui.AnchorTopEnd).MarginStart(width + gap)
}

func menuStickySurface(tok *theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Surface.Canvas
	}
	return tok.Surface.Overlay
}

func menuHeader(c *ui.Context, panel ui.Element, tok *theme.Tokens, title, detail string, icon *ui.SVG) {
	if title == "" && detail == "" {
		return
	}
	panel.Padding(0, 6, 6, 6)
	ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
		Sticky().Top(0).
		Background(menuStickySurface(tok)).
		Padding(6, 0, 0, 0).
		Radius(theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), 0, 0).
		Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Padding(8, 10).AlignItems(ui.Center).Gap(menuItemGap).Children(func() {
				if icon != nil {
					ui.Icon(c, icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
				}
				ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					if title != "" {
						ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(600).SingleLine().MinWidth(0)
					}
					if detail != "" {
						ui.Text(c, detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(1.5)
					}
				})
			})
			menuSeparator(c)
		})
}

func menuSeparator(c *ui.Context) {
	ui.Column(c).Margin(6, 4).Shrink(0).Children(func() {
		divider.Divider(c, divider.Options{Hairline: true})
	})
}

func menuAnchors(p Placement) (ui.Anchor, ui.Anchor) {
	switch p {
	case MenuBelowEnd:
		return ui.AnchorBottomEnd, ui.AnchorTopEnd
	case MenuAboveStart:
		return ui.AnchorTopStart, ui.AnchorBottomStart
	case MenuAboveEnd:
		return ui.AnchorTopEnd, ui.AnchorBottomEnd
	case MenuAfter:
		return ui.AnchorEnd, ui.AnchorStart
	case MenuBefore:
		return ui.AnchorStart, ui.AnchorEnd
	default:
		return ui.AnchorBottomStart, ui.AnchorTopStart
	}
}

type menuHoverState struct {
	over, session, suppressed, outsideFocus bool
	dwell                                   overlay.HoverDwell
	leaveGrace                              overlay.LeaveGrace
}

func (s *menuHoverState) before(c *ui.Context, anchor ui.Element, open *bool, enabled, over bool) bool {
	if !enabled {
		*s = menuHoverState{suppressed: s.suppressed || s.over}
		return false
	}
	outsideFocused := c.Root().FocusWithin() && !anchor.FocusWithin()
	entered := over && !s.over
	s.over = over
	if !over || *open {
		s.dwell.Reset()
		s.outsideFocus = outsideFocused
		return false
	}
	if s.dwell.Active() && outsideFocused && (!s.outsideFocus || len(c.KeysDown()) > 0) {
		s.dwell.Reset()
		s.suppressed = true
		s.outsideFocus = outsideFocused
		return false
	}
	if entered {
		s.outsideFocus = outsideFocused
	}
	if !entered && !s.dwell.Active() {
		return false
	}
	if s.dwell.ReadyOn(c, anchor, overlay.HoverDelay(c, overlay.HoverOpenDelay, overlay.HoverOpenFloor)) {
		*open = true
		s.session = true
		return true
	}
	return false
}

func (s *menuHoverState) observePanel(panel ui.Element) {
	if s == nil || !s.session {
		return
	}
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputKeyDown || ev.Mods&^ui.Shift != 0 {
			return
		}
		// Leave navigation and typeahead to MyGo. The focused level's
		// input only changes ownership of the hover dismissal deadline.
		switch ev.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeySpace, ui.KeyTab, ui.KeyEscape:
			s.session = false
		default:
			if ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ || ev.Key >= ui.Key0 && ev.Key <= ui.Key9 {
				s.session = false
			}
		}
	})
}

func (s *menuHoverState) after(c *ui.Context, open *bool, enabled, inside bool) {
	if !enabled || !*open {
		s.session = false
		s.leaveGrace.Reset()
		return
	}
	if inside || !s.session {
		s.leaveGrace.Reset()
		return
	}
	if !s.leaveGrace.Hold(c, c.Now(), overlay.HoverPanelCloseDelay) {
		*open = false
		s.session = false
		c.After(0)
	}
}
