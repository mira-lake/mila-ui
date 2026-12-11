package menu

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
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
	binding := ui.Local(root, "menu-anchor-binding", func() menucore.EpochTracker[*bool] { return menucore.EpochTracker[*bool]{} })
	epoch, _ := binding.Sync(open)
	anchorKey := "menu-anchor-" + strconv.FormatUint(epoch, 10)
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
		if hoverEnabled {
			_, _, ptrOnAnchor := anchor.PointerPosition()
			over = hover.core.ApplySuppression(hoverEnabled, over, ptrOnAnchor)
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
	avail := ui.Local(anchor, menuAnchorKey{}, func() menucore.AnchorAvailability { return menucore.AnchorAvailability{} })
	return avail.Update(true, false, anchor.InView())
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

type menuPanelScratchKey struct{}

type popupPanelScratch struct {
	groupTracker menucore.OccurrenceTracker
	itemTracker  menucore.OccurrenceTracker
	search       menucore.SearchScratch
}

func (s *popupPanelScratch) reset() {
	s.groupTracker.Reset()
	s.itemTracker.Reset()
	s.search.Reset()
}

type popupLevelEnv struct {
	rootGroups  []MenuGroup
	groups      []MenuGroup
	parent      *popupLevelEnv
	via         menucore.PathStep
	viaHead     *MenuGroup
	prefixSteps []menucore.PathStep
	levels      []filteredSubmenuLevel
	hasSource   bool
	onAction    func(string)
	groupBuf    [4]popupGroupEnv
}

func resolveMenuEntry(groups []MenuGroup, path menucore.EntryPath) (*Entry, bool) {
	return menucore.ResolveEntryPath(
		groups, path,
		func(g *MenuGroup) string { return g.ID },
		func(g *MenuGroup) []Entry { return g.Items },
		func(e *Entry) string { return e.ID },
		func(e *Entry) bool { return e.Disabled },
		func(e *Entry) []MenuGroup { return e.Children },
	)
}

func resolveMenuGroup(groups []MenuGroup, ancestors []menucore.PathStep, targetGroup menucore.IdentityKey) *MenuGroup {
	return menucore.ResolveGroupPath(
		groups, ancestors, targetGroup,
		func(g *MenuGroup) string { return g.ID },
		func(g *MenuGroup) []Entry { return g.Items },
		func(e *Entry) string { return e.ID },
		func(e *Entry) bool { return e.Disabled },
		func(e *Entry) []MenuGroup { return e.Children },
	)
}

func (e *popupLevelEnv) validateProjectedAncestors() bool {
	for cur := e; cur.parent != nil; cur = cur.parent {
		anc, _ := resolveMenuEntry(cur.parent.groups, menucore.EntryPath{Root: cur.via})
		if anc == nil || anc.Disabled || len(anc.Children) == 0 || (cur.viaHead != nil && &anc.Children[0] != cur.viaHead) {
			return false
		}
	}
	return true
}

func (e *popupLevelEnv) dispatchEntry(path menucore.EntryPath, leafLevelIdx int) {
	var cur *Entry
	var ancestorDisabled bool
	if e.hasSource {
		// When a stateful SubmenuSource projected child levels during build,
		// re-validate every ancestor hop from the menu root down through any
		// intermediate search levels without re-invoking the source callback.
		if !e.validateProjectedAncestors() {
			return
		}
		if len(path.Deep) > 0 && leafLevelIdx > 0 && leafLevelIdx < len(e.levels) {
			for lvl := leafLevelIdx; lvl > 0; {
				lv := e.levels[lvl]
				parentIdx := lv.parentIdx
				if parentIdx < 0 || parentIdx >= len(e.levels) {
					return
				}
				anc, _ := resolveMenuEntry(e.levels[parentIdx].groups, menucore.EntryPath{Root: lv.via})
				if anc == nil || anc.Disabled || len(anc.Children) == 0 || (lv.viaHead != nil && &anc.Children[0] != lv.viaHead) {
					return
				}
				lvl = parentIdx
			}
			cur, _ = resolveMenuEntry(e.levels[leafLevelIdx].groups, menucore.EntryPath{Root: path.Deep[len(path.Deep)-1]})
		} else {
			cur, ancestorDisabled = resolveMenuEntry(e.groups, path)
		}
	} else {
		fullPath := menucore.PrependEntryPath(e.prefixSteps, path)
		cur, ancestorDisabled = resolveMenuEntry(e.rootGroups, fullPath)
	}
	if cur == nil {
		return
	}
	toggle, invoke := menucore.CanDispatchEntry(ancestorDisabled, cur.Disabled, len(cur.Children) > 0, cur.Checked != nil, e.onAction != nil)
	if toggle {
		*cur.Checked = !*cur.Checked
	}
	if invoke {
		e.onAction(cur.ID)
	}
}

type popupGroupEnv struct {
	level    *popupLevelEnv
	groupKey menucore.IdentityKey
}

func (g *popupGroupEnv) dispatchUnique(entryID string) {
	g.level.dispatchEntry(menucore.EntryPath{
		Root: menucore.PathStep{Group: g.groupKey, Entry: menucore.IdentityKey{ID: entryID, Occurrence: 1}},
	}, 0)
}

func (g *popupGroupEnv) dispatch(entryKey menucore.IdentityKey) {
	g.level.dispatchEntry(menucore.EntryPath{
		Root: menucore.PathStep{Group: g.groupKey, Entry: entryKey},
	}, 0)
}

func (e *popupLevelEnv) dispatchGroupAction(groupKey menucore.IdentityKey) {
	var g *MenuGroup
	if e.hasSource {
		if !e.validateProjectedAncestors() {
			return
		}
		g = resolveMenuGroup(e.groups, nil, groupKey)
	} else {
		g = resolveMenuGroup(e.rootGroups, e.prefixSteps, groupKey)
	}
	if g == nil {
		return
	}
	if menucore.CanDispatchGroupAction(g.ActionLabel != "", g.OnAction != nil) {
		g.OnAction()
	}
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
			width = menuPanelWidthWithFloor(c, width, menucore.CommandMinPanelWidth(rootPrefixWidth, menuHasLeadingSlot(groups)), nested)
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
				Radius(theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase), 0, 0).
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
		rootGroups := groups
		var build func([]MenuGroup, ui.Element, ui.Element, bool, string, overlay.SubmenuSource[MenuGroup], *popupLevelEnv, menucore.PathStep, *MenuGroup, []menucore.PathStep)
		build = func(groups []MenuGroup, panel, anchor ui.Element, root bool, searchPlaceholder string, source overlay.SubmenuSource[MenuGroup], parentEnv *popupLevelEnv, viaStep menucore.PathStep, viaHead *MenuGroup, prefixSteps []menucore.PathStep) {
			tok := theme.TokensOf(c)
			pal := entryVisualPalette(&tok)
			scratch := ui.Local(panel, menuPanelScratchKey{}, func() popupPanelScratch { return popupPanelScratch{} })
			defer scratch.reset()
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
					minFloor = menucore.CommandMinPanelWidth(prefixWidth, menuHasLeadingSlot(groups))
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
				searchQuery = menucore.NormalizeQuery(localQuery)
			}
			var filtered []menucore.FilteredGroup
			var levels []filteredSubmenuLevel
			var leadingSlot bool
			if searchQuery != "" {
				filtered, levels = filterMenuGroups(&scratch.search, groups, source, searchQuery)
				if len(filtered) == 0 {
					ui.Text(c, i18n.Text(c, "menuNoMatches", nil)).
						Padding(8, 10).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
					return
				}
				leadingSlot = menuHasFilteredLeadingSlot(&scratch.search, filtered, levels)
			} else {
				leadingSlot = menuHasLeadingSlot(groups)
			}
			env := &popupLevelEnv{
				rootGroups:  rootGroups,
				groups:      groups,
				parent:      parentEnv,
				via:         viaStep,
				viaHead:     viaHead,
				prefixSteps: prefixSteps,
				levels:      levels,
				hasSource:   source != nil || (parentEnv != nil && parentEnv.hasSource),
				onAction:    o.OnAction,
			}
			shown := false
			renderEntry := func(entry *Entry, widgetKey menucore.IdentityKey, gEnv *popupGroupEnv, path menucore.EntryPath, origGroup, origItem, leafLevelIdx int, category string) {
				c.Key(menucore.EncodeWidgetKey(widgetKey))
				hasChildren := len(entry.Children) > 0
				hasChecked := entry.Checked != nil
				var item ui.Element
				switch menucore.ClassifyEntry(hasChildren, hasChecked, entry.Selected != nil) {
				case menucore.KindSubmenu:
					item = m.SubmenuItem()
				case menucore.KindCheck:
					item = m.CheckItem(*entry.Checked)
				case menucore.KindRadio:
					item = m.RadioItem(*entry.Selected)
				default:
					item = m.Item()
				}
				disabled := menucore.EntryDisabled(entry.Disabled, hasChildren, hasChecked, o.OnAction != nil)
				item.Disabled(disabled)
				if menucore.EntryKeepOpen(entry.KeepOpen, hasChecked, toCoreControl(entry.Control)) {
					item.KeepOpen()
				}
				menuEntryContent(c, item, *entry, nil, hasChildren, leadingSlot, prefixWidth, category, o.TrailingIconMode, &tok, &pal, o.ReduceMotion)
				if hasChildren {
					if root && item.Highlighted() && !disabled {
						rootSubmenu = true
					}
					subChildren := entry.Children
					var subHead *MenuGroup
					if len(subChildren) > 0 {
						subHead = &subChildren[0]
					}
					subPlaceholder := entry.SearchPlaceholder
					step := path.Root
					m.Submenu(item, func(panel ui.Element) {
						children := subChildren
						var next overlay.SubmenuSource[MenuGroup]
						if source != nil {
							children, next = source(origGroup, origItem)
						}
						nextPrefix := append(prefixSteps[:len(prefixSteps):len(prefixSteps)], step)
						build(children, panel, item, false, subPlaceholder, next, env, step, subHead, nextPrefix)
					})
				} else if !disabled {
					if gEnv != nil && len(path.Deep) == 0 {
						ek := path.Root.Entry
						if ek.Occurrence == 1 {
							id := ek.ID
							item.OnClick(func() { gEnv.dispatchUnique(id) })
						} else {
							item.OnClick(func() { gEnv.dispatch(ek) })
						}
					} else {
						clickPath := menucore.CloneEntryPath(path)
						lvlIdx := leafLevelIdx
						item.OnClick(func() {
							env.dispatchEntry(clickPath, lvlIdx)
						})
					}
				}
			}
			beginGroup := func(group *MenuGroup, groupKey menucore.IdentityKey) ui.Element {
				c.Key(menucore.EncodeWidgetKey(groupKey))
				groupBox := ui.Column(c).FillWidth().MinWidth(0).Gap(2)
				if group.Label != "" {
					groupBox.Role(ui.RoleGroup).Label(group.Label)
				}
				return groupBox
			}
			emitGroupChrome := func(group *MenuGroup, groupKey menucore.IdentityKey) {
				if shown {
					menuSeparator(c)
				}
				shown = true
				var onGroupAction func()
				if menucore.CanDispatchGroupAction(group.ActionLabel != "", group.OnAction != nil) {
					gk := groupKey
					onGroupAction = func() { env.dispatchGroupAction(gk) }
				}
				renderMenuGroupHeader(c, m, tok, group.Label, group.ActionLabel, group.OnAction != nil, onGroupAction)
			}
			if searchQuery == "" {
				for gi := range groups {
					group := &groups[gi]
					gKey := scratch.groupTracker.Next(group.ID)
					if len(group.Items) == 0 {
						continue
					}
					var gEnv *popupGroupEnv
					if gi < len(env.groupBuf) {
						env.groupBuf[gi] = popupGroupEnv{level: env, groupKey: gKey}
						gEnv = &env.groupBuf[gi]
					} else {
						gEnv = &popupGroupEnv{level: env, groupKey: gKey}
					}
					beginGroup(group, gKey).Children(func() {
						emitGroupChrome(group, gKey)
						scratch.itemTracker.Reset()
						for ii := range group.Items {
							entry := &group.Items[ii]
							eKey := scratch.itemTracker.Next(entry.ID)
							path := menucore.EntryPath{Root: menucore.PathStep{Group: gKey, Entry: eKey}}
							renderEntry(entry, eKey, gEnv, path, gi, ii, 0, "")
						}
					})
				}
				return
			}
			for _, fg := range filtered {
				matched := scratch.search.Items(fg)
				if len(matched) == 0 {
					continue
				}
				group := &groups[fg.OrigGroup]
				gKey := fg.GroupKey
				beginGroup(group, gKey).Children(func() {
					emitGroupChrome(group, gKey)
					scratch.itemTracker.Reset()
					for _, fe := range matched {
						entry := levels[fe.LevelIdx].groups[fe.GroupIdx].Items[fe.ItemIdx]
						if fe.Promoted {
							entry.Disabled = fe.AncestorDisabled
						}
						wKey := scratch.itemTracker.Next(entry.ID)
						renderEntry(&entry, wKey, nil, fe.Path, fe.OrigGroup, fe.OrigItem, fe.LevelIdx, fe.Category)
					}
				})
			}
		}
		var source overlay.SubmenuSource[MenuGroup]
		if nested {
			source = *overlay.SubmenuSourceFor[MenuGroup](m.Trigger)
		}
		build(groups, panel, m.Trigger, true, "", source, nil, menucore.PathStep{}, nil, nil)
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

func menuPopupMaxHeight(c *ui.Context, panel, trigger ui.Element, button bool, placement Placement, requested float32) float32 {
	w, h := c.Size()
	var r ui.Rect
	if button && placement != MenuAfter && placement != MenuBefore {
		r = trigger.Bounds()
		track := ui.Local(panel, "menu-popup-track", func() menucore.PopupTrack { return menucore.PopupTrack{} })
		if track.Update(w, h, toCoreRect(r)) {
			c.Invalidate()
		}
	}
	return menucore.PopupMaxHeight(h, toCoreRect(r), button, toCorePlacement(placement), requested)
}

func stylePopup(c *ui.Context, tok *theme.Tokens, panel ui.Element, width, height float32) ui.Element {
	w, h := c.Size()
	clampedW, minW, maxH := menucore.ClampPopupBounds(w, h, width, height)
	panel = stylePanel(c, panel, tok).AttachEdgeMargin(12).MaxHeight(maxH)
	if clampedW > 0 {
		panel.Width(clampedW).MinWidth(minW).MaxWidth(clampedW)
	}
	return panel
}

func simpleMenu(groups []MenuGroup, o Options) bool {
	if !menucore.IsSimpleMenuHeader(menucore.SimpleMenuHeader{
		HasTitle:          o.Title != "",
		HasDetail:         o.Detail != "",
		HasHeaderIcon:     o.HeaderIcon != nil,
		HasHeaderIdentity: o.HeaderIdentity != nil,
		HasFooter:         len(o.Footer) > 0,
		Placement:         toCorePlacement(o.Placement),
	}) {
		return false
	}
	for _, group := range groups {
		if group.Label != "" || group.ActionLabel != "" {
			return false
		}
		for _, item := range group.Items {
			if !menucore.IsSimpleEntry(
				item.Description != "",
				item.Value != "",
				toCoreControl(item.Control),
				item.SearchPlaceholder != "",
				item.Avatar != nil,
				item.Prefix != "",
				item.Shortcut != nil,
				item.Badge != nil,
				item.IconBadge != nil,
				len(item.Children) > 0,
			) {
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
	w, _ := c.Size()
	return menucore.PanelWidthWithFloor(w, width, minFloor, nested)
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

func attachMenu(panel, trigger ui.Element, width float32, placement Placement) {
	spec := menucore.MenuAttachment(toCorePlacement(placement), width)
	panel.AttachTo(trigger, fromCoreAnchor(spec.At), fromCoreAnchor(spec.Self))
	applyMenuMargins(panel, spec.Margins)
}

func attachSubmenu(panel, item ui.Element, width, gap float32) {
	spec := menucore.SubmenuAttachment(width, gap)
	panel.AttachTo(item, fromCoreAnchor(spec.At), fromCoreAnchor(spec.Self))
	applyMenuMargins(panel, spec.Margins)
}

func menuStickySurface(tok *theme.Tokens) ui.Color {
	return tok.RestingSurface(tok.Surface.Overlay)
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
			ui.Row(c).FillWidth().MinWidth(0).Padding(8, 10).AlignItems(ui.Center).Gap(menucore.ItemGap).Children(func() {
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

type menuHoverState struct {
	core       menucore.HoverSession
	dwell      overlay.HoverDwell
	leaveGrace overlay.LeaveGrace
}

func (s *menuHoverState) before(c *ui.Context, anchor ui.Element, open *bool, enabled, over bool) bool {
	outsideFocused := enabled && c.Root().FocusWithin() && !anchor.FocusWithin()
	anyKeyDown := enabled && len(c.KeysDown()) > 0
	switch s.core.Before(enabled, over, *open, outsideFocused, anyKeyDown, s.dwell.Active()) {
	case menucore.HoverResetDwell:
		s.dwell.Reset()
		return false
	case menucore.HoverCheckDwell:
		if s.dwell.ReadyOn(c, anchor, overlay.HoverDelay(c, overlay.HoverOpenDelay, overlay.HoverOpenFloor)) {
			*open = true
			s.core.MarkOpened()
			return true
		}
		return false
	default:
		return false
	}
}

func (s *menuHoverState) observePanel(panel ui.Element) {
	if s == nil || !s.core.SessionActive() {
		return
	}
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputKeyDown {
			return
		}
		s.core.ObserveKeyDown(toCoreNavKey(ev.Key), ev.Mods&^ui.Shift != 0)
	})
}

func (s *menuHoverState) after(c *ui.Context, open *bool, enabled, inside bool) {
	if s.core.After(enabled, *open, inside) == menucore.HoverAfterReset {
		s.leaveGrace.Reset()
		return
	}
	if !s.leaveGrace.Hold(c, c.Now(), overlay.HoverPanelCloseDelay) {
		*open = false
		s.core.ClearSession()
		c.After(0)
	}
}
