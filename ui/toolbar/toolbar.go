package toolbar

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	IconBadge   *badge.BadgeOptions
	Badge       *badge.BadgeOptions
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
	MoreBadge       *badge.BadgeOptions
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
	host          *State
	localMoreOpen bool
	wasMoreOpen   bool
	inlineOpenID  string
	focusIndex    int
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

type inlinePopupEntry struct {
	id   string
	item Item
	open bool
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing.
func Toolbar(c *ui.Context, state *State, groups []Group, o Options) ui.Element {
	t := c.Theme()
	barLabel := o.Label
	if barLabel == "" {
		barLabel = i18n.Text(c, "toolbarLabel", nil)
	}

	root := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(toolbarItemGap).
		Role(ui.RoleToolbar).Label(barLabel).FocusGroup(ui.Horizontal).Disabled(o.Disabled)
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
		root.Padding(3).Radius(t.Radius+2).Background(t.Surface).Border(1, t.Border)
	}

	guard := ui.Local(root, "mila-toolbar-guard", func() toolbarGuard { return toolbarGuard{} })
	if guard.host != state {
		guard.host = state
		guard.inlineOpenID = ""
		guard.wasMoreOpen = false
		guard.localMoreOpen = false
	}
	moreOpenPtr := &guard.localMoreOpen
	if state != nil {
		moreOpenPtr = &state.MoreOpen
	}

	winW, _ := c.Size()
	availW := o.Width
	if availW <= 0 {
		availW = root.Bounds().W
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
		observeToolbarLayout(c, root, handlepool.Local(c, root, "toolbar-layout-handle"), availW)
	}

	budget := availW
	if o.Chrome {
		budget -= toolbarChromeInset
		if budget <= 0 && availW > 0 {
			// Leave room for the trigger even when Chrome's insets alone
			// would consume the budget.
			root.Padding(0).Border(0, t.Border)
			budget = availW
		}
	}
	moreW := min(o.Size.Height(), max(0, budget))
	inlineGroups, overflowGroups := partitionToolbar(c, groups, budget, moreW, o)
	hasMore := len(overflowGroups) > 0
	disabled := root.IsDisabled()
	if !hasMore || disabled {
		*moreOpenPtr = false
	}

	hadFocusWithin := root.FocusWithin()
	prevMoreOpen := guard.wasMoreOpen
	prevInlineID := guard.inlineOpenID

	var (
		anyChildFocused     bool
		nearInline          ui.Element
		lastInline          ui.Element
		moreParts           ui.MenuParts
		moreOpenLocal       bool
		inlinePopups        []*inlinePopupEntry
		inlineParts         []ui.MenuParts
		prevInlineAvailable bool
	)

	root.Children(func() {
		seenGroupKeys := make(map[string]int, len(inlineGroups))
		seenItemKeys := make(map[string]int)
		shownGroups := 0
		inlineIndex := 0
		focusIndex := guard.focusIndex
		nearestDistance := 0

		for _, grp := range inlineGroups {
			if len(grp.Items) == 0 {
				continue
			}
			if shownGroups > 0 {
				c.Key(toolbarFallbackKey{id: "sep:" + grp.ID, dup: shownGroups})
				divH := float32(16)
				if o.Size != button.Small {
					divH = 20
				}
				ui.Box(c).Width(1).Height(divH).Margin(0, 2).Shrink(0).
					Background(t.Border).Role(ui.RoleSeparator).AccessHidden(true)
			}
			shownGroups++

			for _, item := range grp.Items {
				dupCount := seenItemKeys[item.ID]
				seenItemKeys[item.ID] = dupCount + 1
				if item.ID != "" && dupCount == 0 {
					c.Key(toolbarItemKey{state, item.ID})
				} else {
					gk := seenGroupKeys[grp.ID]
					seenGroupKeys[grp.ID] = gk + 1
					c.Key(toolbarFallbackKey{id: grp.ID + "/" + item.ID, dup: dupCount + gk})
				}

				itemW := measureInlineItemWidth(c, item, o)
				var elem ui.Element
				if len(item.Children) > 0 {
					wasOpen := item.ID != "" && item.ID == prevInlineID
					available := !disabled && !item.Disabled && !item.Busy
					prevInlineAvailable = prevInlineAvailable || (wasOpen && available)
					// Give MenuBase a stable pointer for the whole pass, even
					// when later triggers grow the slice.
					slot := &inlinePopupEntry{id: item.ID, item: item, open: wasOpen && available && !*moreOpenPtr}
					inlinePopups = append(inlinePopups, slot)
					parts := renderInlineMenuTrigger(c, &slot.open, item, itemW, o)
					inlineParts = append(inlineParts, parts)
					elem = parts.Trigger
					if elem.IsDisabled() {
						slot.open = false
					}
				} else if item.Switch && item.Checked != nil {
					elem = renderInlineSwitch(c, item, itemW, o)
				} else {
					elem = renderInlineActionOrToggle(c, item, itemW, o)
				}

				if !elem.IsDisabled() {
					lastInline = elem
					distance := max(inlineIndex-focusIndex, focusIndex-inlineIndex)
					if !nearInline.Valid() || distance <= nearestDistance {
						nearInline = elem
						nearestDistance = distance
					}
					if elem.Focused() {
						anyChildFocused = true
						guard.focusIndex = inlineIndex
					}
				}
				inlineIndex++
			}
		}

		if hasMore {
			c.Key(toolbarMoreKey{state})
			moreOpenLocal = !disabled && *moreOpenPtr
			moreParts = renderMoreTrigger(c, &moreOpenLocal, overflowGroups, moreW, o)
			if moreParts.Trigger.IsDisabled() {
				moreOpenLocal = false
			}
			if moreParts.Trigger.Focused() {
				anyChildFocused = true
			}
		}

		// Coordinate single-open popup ownership across inline menu buttons and More.
		activeInline := -1
		for i := range inlinePopups {
			if inlinePopups[i].open {
				if activeInline < 0 || inlinePopups[i].id != prevInlineID {
					activeInline = i
				}
			}
		}
		if hasMore && moreOpenLocal && (!prevMoreOpen || activeInline < 0) {
			activeInline = -1
		} else if activeInline >= 0 {
			moreOpenLocal = false
		}

		for i := range inlinePopups {
			inlinePopups[i].open = i == activeInline
		}
		guard.inlineOpenID = ""
		if activeInline >= 0 {
			slot := inlinePopups[activeInline]
			parts := inlineParts[activeInline]
			guard.inlineOpenID = slot.id
			*moreOpenPtr = false
			if prevInlineID != slot.id && prevMoreOpen {
				parts.Trigger.Focus()
				c.After(time.Nanosecond)
			}
			menu.BuildPopup(c, parts, slot.item.Children, menu.MenuOptions{
				Label:      slot.item.Label,
				Width:      measureChildMenuWidth(c, slot.item.Children, o),
				MaxHeight:  o.MenuMaxHeight,
				Appearance: o.Appearance,
				OnAction:   o.OnAction,
			}, true)
			if !slot.open {
				guard.inlineOpenID = ""
			}
		} else if hasMore {
			*moreOpenPtr = moreOpenLocal
			if moreOpenLocal {
				if !prevMoreOpen && prevInlineID != "" {
					moreParts.Trigger.Focus()
					c.After(time.Nanosecond)
				}
				buildOverflowPopup(c, moreParts, overflowGroups, o)
				if !moreOpenLocal {
					*moreOpenPtr = false
				}
			}
		} else {
			*moreOpenPtr = false
		}

		// Recover focus cleanly if a focused inline item folded into More, was
		// removed/disabled, or More itself disappeared when widening.
		if !disabled && !*moreOpenPtr && activeInline < 0 && !anyChildFocused {
			if hadFocusWithin || (prevMoreOpen && !hasMore) || (prevInlineID != "" && !prevInlineAvailable) {
				if hasMore && !moreParts.Trigger.IsDisabled() {
					moreParts.Trigger.Focus()
				} else if prevMoreOpen && lastInline.Valid() {
					lastInline.Focus()
				} else if nearInline.Valid() {
					nearInline.Focus()
				}
			}
		}

		guard.wasMoreOpen = *moreOpenPtr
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

func formatToolbarBadgeSummary(c *ui.Context, bo badge.BadgeOptions) string {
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
	t := c.Theme()
	disabled := o.Disabled || item.Disabled || item.Busy
	bStyle := button.ButtonStyle{
		Variant:      mapButtonVariant(item),
		Size:         o.Size,
		IconOnly:     iconOnly,
		Disabled:     o.Disabled || item.Disabled,
		Busy:         item.Busy,
		ReduceMotion: o.ReduceMotion,
	}
	button.StyleButton(c, elem, bStyle).FocusRingOffset(1).FocusRingColor(t.Focus)

	restingCutout := t.Background
	if o.Chrome {
		restingCutout = t.Surface
	}

	if item.Variant == VariantFilter && !item.Danger {
		styleFilter(c, elem, toggled, open)
		return restingCutout
	}

	// Preserve subtle surface & hairline border even for icon-only VariantSubtle items.
	if item.Variant == VariantSubtle && !item.Danger && !toggled {
		bg := subtleToolbarFill(t, o)
		restingCutout = bg
		if !disabled {
			if open || elem.Pressed() {
				bg = t.SurfacePressed
				restingCutout = t.SurfacePressed
			} else if elem.Hovered() {
				bg = t.SurfaceHover
				restingCutout = t.SurfaceHover
			}
		}
		elem.Background(bg).Border(1, t.Border).TextColor(t.Text)
		return restingCutout
	}

	if (item.Danger || item.Variant == VariantDanger) && iconOnly && !toggled {
		bg := ui.Transparent
		if !disabled {
			if open || elem.Pressed() {
				bg = t.Danger.Alpha(.24)
			} else if elem.Hovered() {
				bg = t.Danger.Alpha(.14)
			}
		}
		elem.Background(bg).Border(1, ui.Transparent).TextColor(t.Danger)
		return restingCutout
	}

	if toggled {
		ink := t.AccentPressed
		if t.Dark {
			ink = t.Focus
		}
		alpha := float32(.14)
		if !disabled {
			if elem.Pressed() {
				alpha = .30
			} else if elem.Hovered() {
				alpha = .22
			}
		}
		rim := t.Accent.Alpha(.5)
		if elem.Focused() {
			rim = ui.Transparent
		}
		elem.Background(t.Accent.Alpha(alpha)).TextColor(ink).Border(1, rim)
		return restingCutout.Mix(t.Accent, alpha)
	}

	if open && !disabled {
		bg := t.SurfacePressed
		if bStyle.Variant == button.Primary {
			bg = t.AccentPressed
		}
		elem.Background(bg)
		return bg
	}
	if !disabled {
		if elem.Pressed() {
			return t.SurfacePressed
		}
		if elem.Hovered() {
			return t.SurfaceHover
		}
	}
	if bStyle.Variant == button.Primary {
		return t.Accent
	}
	return restingCutout
}

func renderInlineItemBody(c *ui.Context, elem ui.Element, item Item, cutout ui.Color, submenu bool, o Options) {
	disabled := elem.IsDisabled()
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
				ui.Text(c, item.Label).SingleLine().Shrink(0)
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
		if submenu {
			chev := icons.ChevronDown()
			c.Key("submenu-chevron")
			ui.Icon(c, chev).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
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
		elem := ui.ToggleBase(c, item.Checked)
		cutout := applyInlineToolbarFace(c, elem, item, iconOnly, *item.Checked, false, o)
		elem.Width(itemW).Shrink(0)
		decorateAccessibility(c, elem, item, iconOnly)
		renderInlineItemBody(c, elem, item, cutout, false, o)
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
	renderInlineItemBody(c, elem, item, cutout, false, o)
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
	renderInlineItemBody(c, parts.Trigger, item, cutout, true, o)
	return parts
}

func renderInlineSwitch(c *ui.Context, item Item, itemW float32, o Options) ui.Element {
	t := c.Theme()
	disabled := o.Disabled || item.Disabled || item.Busy
	pad, gap := toolbarSizeSpacing(t, o.Size)
	h := o.Size.Height()
	iconSz := o.Size.IconSize()
	badges := classifyItemBadges(item)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	elem := ui.SwitchBase(c, item.Checked).
		Width(itemW).Height(h).Padding(0, pad).Gap(gap).Shrink(0).
		Radius(t.Radius).FontSize(t.FontSize).FontWeight(500).
		Disabled(disabled).Busy(item.Busy).Center().FocusRingOffset(1).FocusRingColor(t.Focus)

	bg := ui.Transparent
	cutout := t.Background
	if o.Chrome {
		cutout = t.Surface
	}
	if item.Variant == VariantSubtle {
		bg = subtleToolbarFill(t, o)
		cutout = bg
		elem.Border(1, t.Border)
	}
	if !disabled {
		if elem.Pressed() {
			bg = t.SurfacePressed
			cutout = t.SurfacePressed
		} else if elem.Hovered() {
			bg = t.SurfaceHover
			cutout = t.SurfaceHover
		}
	}
	elem.Background(bg).TextColor(t.Text)
	decorateAccessibility(c, elem, item, false)

	on := *item.Checked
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
				ui.Text(c, item.Label).SingleLine().Shrink(0).AccessHidden(true)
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
		if badges.trailing != nil {
			bo := *badges.trailing
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			bo.ReduceMotion = bo.ReduceMotion || reduced
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		c.Key("switch-track")
		renderCompactSwitchTrack(c, elem, on, o.Size, disabled, reduced)
	})

	elem.OnChange(func() {
		if !disabled {
			invokeItemCallbacks(item, o)
		}
	})
	return elem
}

func renderCompactSwitchTrack(c *ui.Context, owner ui.Element, on bool, size button.Size, disabled, reduced bool) {
	t := c.Theme()
	trackW, trackH, thumbSz := inlineSwitchTrackDims(size)
	active, _ := checkbox.StateColors(c, ui.Color{})
	inactive := t.Border.Mix(t.Text, .22).Alpha(1)
	if t.Dark {
		inactive = t.Surface.Mix(t.Text, .13)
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
	thumbColor := ui.RGB(255, 255, 255)
	if disabled {
		trackFill = theme.ScaleAlpha(trackFill, .5)
		thumbColor = theme.ScaleAlpha(thumbColor, .8)
	}

	inset := (trackH - thumbSz) / 2
	travel := trackW - thumbSz - 2*inset
	ui.Box(c).Size(trackW, trackH).Shrink(0).Radius(trackH/2).Background(trackFill).Border(1, t.Border.Alpha(.85).Mix(active, pos)).AccessHidden(true).Children(func() {
		ui.Box(c).Absolute().Start(inset+pos*travel).Top(inset).
			Size(thumbSz, thumbSz).Radius(thumbSz / 2).Background(thumbColor)
	})
}

func subtleToolbarFill(t *ui.Theme, o Options) ui.Color {
	if !o.Chrome {
		return t.Surface
	}
	if t.Dark {
		return t.Surface.Mix(t.SurfaceHover, .65)
	}
	return t.Background
}
