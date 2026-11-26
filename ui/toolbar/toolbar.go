package toolbar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Align controls horizontal placement of inline items when all items fit
// inside the toolbar's available width.
type Align uint8

const (
	// AlignStart packs items from the inline start edge.
	AlignStart Align = iota
	// AlignEnd packs items against the inline end edge.
	AlignEnd
)

// OverflowSummary controls how hidden item badges are summarized on the
// trailing overflow trigger. Hidden item counts are never combined with
// notification or status counts.
type OverflowSummary uint8

const (
	// OverflowSummaryDot marks the overflow trigger with a semantic dot when
	// at least one hidden enabled item carries a visible badge.
	OverflowSummaryDot OverflowSummary = iota
	// OverflowSummaryNone suppresses automatic badge summarization on the
	// overflow trigger while preserving individual badges inside the menu.
	OverflowSummaryNone
)

// ItemVariant selects the resting visual emphasis of an inline toolbar item.
type ItemVariant uint8

const (
	// VariantQuiet renders a low-emphasis toolbar face with hover and press states.
	VariantQuiet ItemVariant = iota
	// VariantSubtle renders a soft surface fill and hairline border at rest.
	VariantSubtle
	// VariantPrimary highlights the primary action in the toolbar.
	VariantPrimary
	// VariantDanger marks a destructive toolbar action.
	VariantDanger
	// VariantFilter underlines the checked category and sets a trailing badge
	// value as secondary text on the same baseline.
	VariantFilter
)

// State retains per-instance interaction state for one mounted Toolbar,
// including whether its overflow menu is currently open. Callers may pass nil
// when external observation or programmatic dismissal is unnecessary.
type State struct {
	MoreOpen bool
}

// Close dismisses an open overflow menu. Hosts retaining State across mounts
// can call Close before unmounting to return with the menu closed.
func (s *State) Close() {
	if s != nil {
		s.MoreOpen = false
	}
}

// Item describes one command, persistent toggle, immediate switch, or submenu
// inside a Toolbar Group. ID must be non-empty and unique across the toolbar.
type Item struct {
	ID          string
	Label       string
	Description string
	Tooltip     string
	Icon        *ui.SVG
	IconBadge   *badge.Options
	Badge       *badge.Options
	Shortcut    *menu.MenuShortcut
	Variant     ItemVariant
	ShowLabel   bool
	Pinned      bool
	Disabled    bool
	Busy        bool
	Danger      bool
	KeepOpen    bool
	// Checked turns the item into a persistent toggle button when non-nil,
	// or an immediate pill switch when paired with Switch: true.
	Checked  *bool
	Switch   bool
	Children []menu.MenuGroup
	OnClick  func()
}

// Group clusters related toolbar items separated by visual dividers inline
// and menu separators (with optional group headings) when overflowed.
type Group struct {
	ID    string
	Label string
	Items []Item
}

// Options configures layout, sizing, overflow summarization, and shared
// action dispatch for a Toolbar.
type Options struct {
	Label           string
	MoreLabel       string
	MoreIcon        *ui.SVG
	MoreBadge       *badge.Options
	OverflowSummary OverflowSummary
	Size            button.Size
	Align           Align
	Chrome          bool
	Disabled        bool
	ReduceMotion    bool
	// Width overrides container measurement with an explicit DIP budget when > 0.
	Width         float32
	MenuWidth     float32
	MenuMaxHeight float32
	Appearance    *theme.Appearance
	OnAction      func(id string)
}

type toolbarGuard struct {
	measured      bool
	lastWinW      float32
	laidOut       bool
	popupProbe    bool
	host          *State
	localMoreOpen bool
	wasMoreOpen   bool
	inlineOpenID  string
	focusIndex    int
	focusID       string
	moreFocused   bool
}

type toolbarItemKey struct {
	host *State
	id   string
}

type toolbarMoreKey struct{ host *State }

type toolbarFallbackKey struct {
	id  string
	dup int
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing.
func Toolbar(c *ui.Context, state *State, groups []Group, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensFor(t)
	barLabel := o.Label
	if barLabel == "" {
		barLabel = i18n.Text(c, "toolbarLabel", nil)
	}

	windowHidden := c.WindowHidden()
	root := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(toolbarItemGap).
		Role(ui.RoleToolbar).Label(barLabel).FocusGroup(ui.Horizontal).Disabled(o.Disabled || windowHidden)
	if o.Width > 0 {
		if o.Chrome && o.Align == AlignStart {
			root.MaxWidth(o.Width).AlignSelf(ui.Start).Shrink(0)
		} else {
			root.Width(o.Width).Shrink(0)
		}
	} else {
		root.FillWidth()
	}
	if o.Align == AlignEnd {
		root.Justify(ui.End)
	}
	if o.Chrome {
		root.Padding(3).Radius(t.Radius+2).Background(tok.Surface.Base).Border(1, tok.Border.Subtle)
	}

	mount.Bind(c, root, "toolbar-state", state, (*State).Close)
	guard := ui.Local(root, "mila-toolbar-guard", func() toolbarGuard { return toolbarGuard{} })
	if guard.host != state {
		guard.host = state
		guard.inlineOpenID = ""
		guard.wasMoreOpen = false
		guard.localMoreOpen = false
		guard.popupProbe = false
		guard.focusIndex = 0
		guard.focusID = ""
		guard.moreFocused = false
	}
	moreOpenPtr := &guard.localMoreOpen
	if state != nil {
		moreOpenPtr = &state.MoreOpen
	}

	bounds := root.LayoutBounds()
	layoutHidden := guard.laidOut && bounds.H == 0
	guard.laidOut = guard.laidOut || bounds.H > 0
	winW, _ := c.Size()
	availW := o.Width
	if availW <= 0 {
		availW = bounds.W
		if availW <= 0 {
			availW = max(float32(0), winW)
			if !guard.measured {
				guard.measured = true
				guard.lastWinW = winW
				c.AnimationFrame()
			}
		} else {
			guard.measured = true
			if winW != guard.lastWinW {
				guard.lastWinW = winW
				c.AnimationFrame()
			}
		}
	}

	if o.Width <= 0 {
		observeToolbarLayout(c, root, availW)
	}

	budget := availW
	if o.Chrome {
		budget -= toolbarChromeInset
		if budget <= 0 && availW > 0 {
			// Leave room for the trigger even when Chrome's insets alone
			// would consume the budget.
			root.Padding(0).Border(0, tok.Border.Subtle)
			budget = availW
		}
	}
	moreW := min(o.Size.Height(), max(0, budget))
	layout := partitionToolbar(c, groups, budget, moreW, o)
	hasMore := layout.folded != nil
	disabled := root.IsDisabled() || layoutHidden
	if !hasMore || disabled {
		*moreOpenPtr = false
	}

	hadFocusWithin := root.FocusWithin()
	prevMoreOpen := guard.wasMoreOpen
	prevInlineID := guard.inlineOpenID
	prevMoreFocused := guard.moreFocused
	guard.moreFocused = false

	var (
		anyChildFocused     bool
		nearInline          ui.Element
		lastInline          ui.Element
		moreParts           ui.MenuParts
		moreOpenLocal       bool
		activeInline        *bool
		activeItem          Item
		activeParts         ui.MenuParts
		prevInlineAvailable bool
	)

	root.Children(func() {
		seenGroupKeys := make(map[string]int)
		seenItemKeys := make(map[string]int)
		shownGroups := 0
		focusIndex := guard.focusIndex
		nearestDistance := 0
		focusFolded := false
		focusID := guard.focusID
		if prevInlineID != "" {
			focusID = prevInlineID
		}

		index := -1
		for g := range layout.groups {
			grp := g.source
			if g.kept > 0 {
				if shownGroups > 0 {
					c.Key(toolbarFallbackKey{id: "sep:" + grp.ID, dup: shownGroups})
					divH := float32(16)
					if o.Size != button.Small {
						divH = 20
					}
					ui.Box(c).Width(1).Height(divH).Margin(0, 2).Shrink(0).
						Background(tok.Border.Hairline).Role(ui.RoleSeparator).AccessHidden(true)
				}
				shownGroups++
			}
			for ii, fit := range g.items {
				index++
				if !fit.kept {
					item := &grp.Items[ii]
					focusFolded = focusFolded || (focusID != "" && item.ID == focusID && !item.Disabled && !item.Busy)
					continue
				}
				item := grp.Items[ii]
				if fit.compact {
					item.ShowLabel = false
				}
				dupCount := seenItemKeys[item.ID]
				seenItemKeys[item.ID] = dupCount + 1
				if item.ID != "" && dupCount == 0 {
					c.Key(toolbarItemKey{state, item.ID})
				} else {
					gk := seenGroupKeys[grp.ID]
					seenGroupKeys[grp.ID] = gk + 1
					c.Key(toolbarFallbackKey{id: grp.ID + "/" + item.ID, dup: dupCount + gk})
				}

				var elem ui.Element
				switch {
				case item.hasSubmenu():
					wasOpen := item.ID != "" && item.ID == prevInlineID
					available := !disabled && !item.Disabled && !item.Busy
					prevInlineAvailable = prevInlineAvailable || (wasOpen && available)
					// MenuBase binds to this pass's open flag for this trigger.
					open := wasOpen && available && !*moreOpenPtr
					parts := renderInlineMenuTrigger(c, &open, item, fit.width, o)
					elem = parts.Trigger
					if !available || elem.IsDisabled() {
						open = false
					}
					if open {
						if activeInline == nil || item.ID != prevInlineID {
							if activeInline != nil {
								*activeInline = false
							}
							activeInline, activeItem, activeParts = &open, item, parts
						} else {
							open = false
						}
					}
				case item.isSwitch():
					elem = renderInlineSwitch(c, item, fit.width, o)
				default:
					elem = renderInlineActionOrToggle(c, item, fit.width, o)
				}

				if !elem.IsDisabled() {
					lastInline = elem
					distance := max(index-focusIndex, focusIndex-index)
					if !nearInline.Valid() || distance <= nearestDistance {
						nearInline = elem
						nearestDistance = distance
					}
					if elem.Focused() {
						anyChildFocused = true
						guard.focusIndex = index
						guard.focusID = item.ID
					}
				}
			}
		}

		if hasMore {
			c.Key(toolbarMoreKey{state})
			moreOpenLocal = !disabled && *moreOpenPtr
			moreParts = renderMoreTrigger(c, &moreOpenLocal, layout, moreW, o)
			if disabled || moreParts.Trigger.IsDisabled() {
				moreOpenLocal = false
			}
			if moreParts.Trigger.Focused() {
				anyChildFocused = true
				guard.moreFocused = true
			}
		}

		// A newly opened More wins over the previous inline menu. An
		// inline menu newly opened from More takes over its popup.
		if activeInline != nil {
			if moreOpenLocal && !prevMoreOpen {
				*activeInline = false
				activeInline = nil
			} else {
				moreOpenLocal = false
			}
		}
		guard.inlineOpenID = ""
		if activeInline != nil {
			guard.inlineOpenID = activeItem.ID
			*moreOpenPtr = false
			if prevInlineID != activeItem.ID && prevMoreOpen {
				activeParts.Trigger.Focus()
				c.After(time.Nanosecond)
			}
			menu.BuildPopup(c, activeParts, activeItem.Children, menu.Options{
				Label:      activeItem.Label,
				Width:      measureChildMenuWidth(c, activeItem.Children, o),
				MaxHeight:  o.MenuMaxHeight,
				Appearance: o.Appearance,
				OnAction:   o.OnAction,
			}, true)
			if !*activeInline {
				guard.inlineOpenID = ""
			}
		} else if hasMore {
			*moreOpenPtr = moreOpenLocal
			// MyGo may close the menu before dispatching the selected item.
			// Keep the guard independent of that normal close.
			var popupGuard func() bool
			if moreOpenLocal {
				popupGuard = overlay.WatchAnchor(c, moreParts.Trigger, nil, func() { *moreOpenPtr = false })
			}
			if popupGuard != nil {
				if !prevMoreOpen && prevInlineID != "" {
					moreParts.Trigger.Focus()
					c.After(time.Nanosecond)
				}
				built := buildOverflowPopup(c, moreParts, layout, o, popupGuard)
				*moreOpenPtr = moreOpenLocal && built
			}
		} else {
			*moreOpenPtr = false
		}

		// Recover focus cleanly if a focused inline item folded into More, was
		// removed/disabled, or More itself disappeared when widening.
		if !disabled && !*moreOpenPtr && activeInline == nil && !anyChildFocused {
			if hadFocusWithin || (prevMoreOpen && !hasMore) || (prevInlineID != "" && !prevInlineAvailable) {
				switch {
				case hasMore && (focusFolded || !nearInline.Valid()):
					moreParts.Trigger.Focus()
					guard.moreFocused = true
				case (prevMoreOpen || prevMoreFocused) && lastInline.Valid():
					lastInline.Focus()
				case nearInline.Valid():
					nearInline.Focus()
				}
			}
		}

		guard.wasMoreOpen = *moreOpenPtr
		// Hidden ancestors retain Local state. While an inline popup is open, give
		// each build burst one chance to observe the newly committed bounds.
		guard.popupProbe = !guard.popupProbe && guard.inlineOpenID != ""
		if guard.popupProbe {
			c.After(0)
		}
	})

	return root
}

func invokeItemCallbacks(item Item, o Options) {
	if item.OnClick != nil {
		item.OnClick()
	}
	if o.OnAction != nil && item.ID != "" {
		o.OnAction(item.ID)
	}
}

func formatToolbarBadgeSummary(c *ui.Context, bo badge.Options) string {
	s := badge.AccessibleSummary(c, bo)
	if s == "" {
		return ""
	}
	if txt := badge.BadgeDisplayText(bo); txt != "" && bo.Label != "" && !strings.Contains(bo.Label, txt) {
		return bo.Label + ": " + txt
	}
	return s
}

func itemAccessibleDescription(c *ui.Context, item Item) string {
	var parts []string
	if item.Description != "" {
		parts = append(parts, item.Description)
	}
	if item.IconBadge != nil {
		if s := formatToolbarBadgeSummary(c, *item.IconBadge); s != "" {
			parts = append(parts, s)
		}
	}
	if item.Badge != nil && (item.Badge.Label != "" || item.filterValue() == "") {
		if s := formatToolbarBadgeSummary(c, *item.Badge); s != "" && (len(parts) == 0 || parts[len(parts)-1] != s) {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " \u00b7 ")
}

func itemTooltipText(item Item, iconOnly bool) string {
	if item.Tooltip != "" {
		return item.Tooltip
	}
	hasHint := item.Shortcut != nil && item.Shortcut.Hint != ""
	if !iconOnly && !hasHint {
		return ""
	}
	if hasHint && item.Label != "" {
		return item.Label + " (" + item.Shortcut.Hint + ")"
	}
	return item.Label
}

func mapButtonVariant(item Item) button.Variant {
	if item.Danger || item.Variant == VariantDanger {
		return button.Danger
	}
	switch item.Variant {
	case VariantSubtle:
		return button.Neutral
	case VariantPrimary:
		return button.Primary
	default:
		return button.Quiet
	}
}

func applyInlineToolbarFace(c *ui.Context, elem ui.Element, item Item, iconOnly, toggled, open bool, o Options) ui.Color {
	tok := theme.TokensFor(c.Theme())
	disabled := o.Disabled || item.Disabled || item.Busy
	bStyle := button.Style{
		Variant:      mapButtonVariant(item),
		Size:         o.Size,
		IconOnly:     iconOnly,
		Disabled:     o.Disabled || item.Disabled,
		Busy:         item.Busy,
		ReduceMotion: o.ReduceMotion,
	}
	button.StyleButton(c, elem, bStyle).FocusRingOffset(1)

	restingCutout := tok.Surface.Canvas
	if o.Chrome {
		restingCutout = tok.Surface.Base
	}

	if item.Variant == VariantFilter && !item.Danger {
		styleFilter(tok, elem, toggled, open)
		return restingCutout
	}

	// Preserve subtle surface & hairline border even for icon-only VariantSubtle items.
	if item.Variant == VariantSubtle && !item.Danger && !toggled {
		bg := subtleToolbarFill(tok, o)
		restingCutout = bg
		if !disabled {
			if open || elem.Pressed() {
				bg = tok.Surface.Pressed
				restingCutout = tok.Surface.Pressed
			} else if elem.Hovered() {
				bg = tok.Surface.Hover
				restingCutout = tok.Surface.Hover
			}
		}
		elem.Background(bg).Border(1, tok.Border.Subtle).TextColor(tok.Text.Primary)
		return restingCutout
	}

	if (item.Danger || item.Variant == VariantDanger) && iconOnly && !toggled {
		bg := ui.Transparent
		if !disabled {
			if open || elem.Pressed() {
				bg = tok.Action.DangerSurfacePressed
			} else if elem.Hovered() {
				bg = tok.Action.DangerSurfaceHover
			}
		}
		elem.Background(bg).Border(1, ui.Transparent).TextColor(tok.Action.DangerText)
		return theme.Composite(bg, restingCutout)
	}

	if toggled {
		fill, rim := tok.Selection.Surface, tok.Selection.Border
		if !disabled {
			switch {
			case elem.Pressed():
				fill = tok.Selection.SurfacePressed
			case elem.Hovered():
				fill = tok.Selection.SurfaceHover
			}
		}
		ink := tok.Selection.Text
		if disabled {
			ink, rim = tok.Disabled.Text, tok.Disabled.Border
		}
		elem.Background(fill).TextColor(ink).Border(1, rim)
		return theme.Composite(fill, restingCutout)
	}

	if open && !disabled {
		bg := tok.Surface.Pressed
		if bStyle.Variant == button.Primary {
			bg = tok.Action.PrimaryPressed
		}
		elem.Background(bg)
		return bg
	}
	if bStyle.Variant == button.Primary {
		if !disabled && elem.Pressed() {
			return tok.Action.PrimaryPressed
		}
		if !disabled && elem.Hovered() {
			return tok.Action.PrimaryHover
		}
		return tok.Action.Primary
	}
	if !disabled {
		if elem.Pressed() {
			return tok.Surface.Pressed
		}
		if elem.Hovered() {
			return tok.Surface.Hover
		}
	}
	return restingCutout
}

func renderInlineItemBody(c *ui.Context, elem ui.Element, item Item, cutout ui.Color, o Options) {
	disabled := elem.IsDisabled()
	isSwitch := item.isSwitch()
	iconSz := o.Size.IconSize()
	badges := classifyItemBadges(item)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	elem.Children(func() {
		if item.Icon != nil {
			renderGlyph := func() {
				ui.Box(c).Size(iconSz, iconSz).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, item.Icon).Size(iconSz, iconSz).AccessHidden(true)
				})
			}
			if badges.corner != nil {
				bo := *badges.corner
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				bo.Disabled = bo.Disabled || disabled
				bo.ReduceMotion = bo.ReduceMotion || reduced
				if bo.CutoutColor.A == 0 && !bo.NoCutout {
					bo.CutoutColor = cutout
				}
				c.Key("corner-badge")
				badge.BadgeBox(c, bo, renderGlyph)
			} else {
				c.Key("icon")
				renderGlyph()
			}
		}
		if item.ShowLabel || item.Icon == nil {
			if item.Label != "" {
				ui.Text(c, item.Label).SingleLine().Shrink(0).AccessHidden(isSwitch)
			}
		}
		if badges.fallbackIcon != nil {
			bo := *badges.fallbackIcon
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			bo.ReduceMotion = bo.ReduceMotion || reduced
			c.Key("fallback-icon-badge")
			badge.Badge(c, bo)
		}
		if value := item.filterValue(); value != "" {
			filterCounter(c, value)
		} else if badges.trailing != nil {
			bo := *badges.trailing
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			bo.ReduceMotion = bo.ReduceMotion || reduced
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if item.hasSubmenu() {
			c.Key("submenu-chevron")
			ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		} else if isSwitch {
			c.Key("switch-track")
			renderCompactSwitchTrack(c, elem, *item.Checked, o.Size, disabled, reduced)
		}
	})
}

func decorateAccessibility(c *ui.Context, elem ui.Element, item Item, iconOnly bool) {
	elem.Label(item.accessibleLabel())
	if tip := itemTooltipText(item, iconOnly); tip != "" {
		elem.Tooltip(tip)
	}
	if desc := itemAccessibleDescription(c, item); desc != "" {
		elem.Description(desc)
	}
	if item.Shortcut != nil {
		elem.KeyShortcuts(item.Shortcut.Modifiers, item.Shortcut.Key)
	}
}

func renderInlineActionOrToggle(c *ui.Context, item Item, itemW float32, o Options) ui.Element {
	iconOnly := isInlineIconOnly(item)
	disabled := o.Disabled || item.Disabled || item.Busy
	if item.Checked != nil {
		elem := choiceinput.Toggle(c, item.Checked, disabled)
		cutout := applyInlineToolbarFace(c, elem, item, iconOnly, *item.Checked, false, o)
		elem.Width(itemW).Shrink(0)
		decorateAccessibility(c, elem, item, iconOnly)
		renderInlineItemBody(c, elem, item, cutout, o)
		elem.OnChange(func() {
			if !disabled {
				invokeItemCallbacks(item, o)
			}
		})
		return elem
	}

	elem := ui.Button(c, "")
	cutout := applyInlineToolbarFace(c, elem, item, iconOnly, false, false, o)
	elem.Width(itemW).Shrink(0)
	decorateAccessibility(c, elem, item, iconOnly)
	renderInlineItemBody(c, elem, item, cutout, o)
	elem.OnClick(func() {
		if !disabled {
			invokeItemCallbacks(item, o)
		}
	})
	return elem
}

func renderInlineMenuTrigger(c *ui.Context, open *bool, item Item, itemW float32, o Options) ui.MenuParts {
	parts := ui.MenuBase(c, open)
	iconOnly := isInlineIconOnly(item)
	cutout := applyInlineToolbarFace(c, parts.Trigger, item, iconOnly, false, parts.Open(), o)
	parts.Trigger.Width(itemW).Shrink(0)
	decorateAccessibility(c, parts.Trigger, item, iconOnly)
	renderInlineItemBody(c, parts.Trigger, item, cutout, o)
	return parts
}

func renderInlineSwitch(c *ui.Context, item Item, itemW float32, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensFor(t)
	disabled := o.Disabled || item.Disabled || item.Busy
	pad, gap := toolbarSizeSpacing(t, o.Size)
	h := o.Size.Height()

	elem := choiceinput.Switch(c, item.Checked, disabled).
		Width(itemW).Height(h).Padding(0, pad).Gap(gap).Shrink(0).
		Radius(t.Radius).FontSize(t.FontSize).FontWeight(500).
		Disabled(disabled).Busy(item.Busy).Center()
	tok.ConfigureFocusRing(elem, false).FocusRingOffset(1)

	bg := ui.Transparent
	cutout := tok.Surface.Canvas
	if o.Chrome {
		cutout = tok.Surface.Base
	}
	if item.Variant == VariantSubtle {
		bg = subtleToolbarFill(tok, o)
		cutout = bg
		elem.Border(1, tok.Border.Subtle)
	}
	if !disabled {
		if elem.Pressed() {
			bg = tok.Surface.Pressed
			cutout = tok.Surface.Pressed
		} else if elem.Hovered() {
			bg = tok.Surface.Hover
			cutout = tok.Surface.Hover
		}
	}
	elem.Background(bg).TextColor(tok.Text.Primary)
	decorateAccessibility(c, elem, item, false)

	renderInlineItemBody(c, elem, item, cutout, o)

	elem.OnChange(func() {
		if !disabled {
			invokeItemCallbacks(item, o)
		}
	})
	return elem
}

func renderCompactSwitchTrack(c *ui.Context, owner ui.Element, on bool, size button.Size, disabled, reduced bool) {
	tok := theme.TokensFor(c.Theme())
	trackW, trackH, thumbSz := inlineSwitchTrackDims(size)
	inactive, active := tok.Surface.Inset, tok.Selection.Track
	inactiveEdge, activeEdge := tok.Border.Control, tok.Selection.Border
	inactiveThumb, activeThumb := tok.Text.Secondary, tok.Action.OnPrimary
	if disabled {
		inactive, active = tok.Disabled.Surface, tok.Disabled.Surface
		inactiveEdge, activeEdge = tok.Disabled.Border, tok.Disabled.Border
		inactiveThumb, activeThumb = tok.Disabled.Icon, tok.Disabled.Icon
	}

	target := float32(0)
	if on {
		target = 1
	}
	pos := target
	if reduced {
		owner.Jump("mila-toolbar-switch", target)
	} else {
		pos = owner.AnimateTo("mila-toolbar-switch", target, ui.Animation{Duration: 140 * time.Millisecond})
	}
	trackFill := inactive.Mix(active, pos)
	thumbColor := inactiveThumb.Mix(activeThumb, pos)
	edge := inactiveEdge.Mix(activeEdge, pos)

	inset := (trackH - thumbSz) / 2
	travel := trackW - thumbSz - 2*inset
	ui.Box(c).Size(trackW, trackH).Shrink(0).Radius(trackH/2).Background(trackFill).Border(1, edge).AccessHidden(true).Children(func() {
		ui.Box(c).Absolute().Start(inset+pos*travel).Top(inset).
			Size(thumbSz, thumbSz).Radius(thumbSz / 2).Background(thumbColor)
	})
}

func subtleToolbarFill(tok theme.Tokens, o Options) ui.Color {
	if !o.Chrome {
		return tok.Surface.Base
	}
	if tok.Mode == theme.AppearanceDark {
		return tok.Surface.Raised
	}
	return tok.Surface.Canvas
}
