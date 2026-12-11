package toolbarcore

import "strings"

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

// ControlSize selects toolbar control sizing tiers.
type ControlSize uint8

const (
	// SizeMedium selects the default control size.
	SizeMedium ControlSize = iota
	// SizeSmall selects the compact control size.
	SizeSmall
	// SizeLarge selects the spacious control size.
	SizeLarge
)

// ButtonVariant selects the mapped base button emphasis for an inline item.
type ButtonVariant uint8

const (
	// ButtonQuiet maps to a quiet button face.
	ButtonQuiet ButtonVariant = iota
	// ButtonNeutral maps to a subtle/neutral button face.
	ButtonNeutral
	// ButtonPrimary maps to a primary button face.
	ButtonPrimary
	// ButtonDanger maps to a destructive button face.
	ButtonDanger
)

// InlineItemKind classifies which native control builds an inline toolbar item.
type InlineItemKind uint8

const (
	// InlineAction is a plain command button.
	InlineAction InlineItemKind = iota
	// InlineToggle is a persistent toggle button (Checked != nil, not Switch).
	InlineToggle
	// InlineSwitch is an immediate pill switch (Checked != nil, Switch == true, no Children).
	InlineSwitch
	// InlineSubmenu is a menu trigger opening a dropdown panel (len(Children) > 0).
	InlineSubmenu
)

// BadgeSource identifies which item badge field occupies a rendered badge slot.
type BadgeSource uint8

const (
	// BadgeNone omits the slot.
	BadgeNone BadgeSource = iota
	// BadgeFromIcon uses Item.IconBadge.
	BadgeFromIcon
	// BadgeFromTrailing uses Item.Badge.
	BadgeFromTrailing
)

// BadgeSlots classifies where an inline item's IconBadge and Badge render so
// measurement and rendering share one badge placement rule.
type BadgeSlots struct {
	Corner       BadgeSource
	FallbackIcon BadgeSource
	Trailing     BadgeSource
}

// ItemMeta captures the UI-independent classification fields of a toolbar item.
type ItemMeta struct {
	Variant          ItemVariant
	HasIcon          bool
	ShowLabel        bool
	HasChildren      bool
	HasChecked       bool
	Switch           bool
	Disabled         bool
	Busy             bool
	Danger           bool
	HasIconBadge     bool
	IconBadgeVisible bool
	HasBadge         bool
	BadgeVisible     bool
	BadgeHasText     bool
}

// Unavailable reports whether the item is disabled or busy and cannot be invoked.
func (m ItemMeta) Unavailable() bool {
	return m.Disabled || m.Busy
}

// HasSubmenu reports whether the item opens a submenu rather than acting as a leaf.
func (m ItemMeta) HasSubmenu() bool {
	return m.HasChildren
}

// IsSwitch reports whether the item behaves as an immediate pill switch.
// Children take precedence over switch behavior in both inline and overflow placements.
func (m ItemMeta) IsSwitch() bool {
	return !m.HasChildren && m.Switch && m.HasChecked
}

// InlineKind classifies the inline control kind for the item.
func (m ItemMeta) InlineKind() InlineItemKind {
	switch {
	case m.HasChildren:
		return InlineSubmenu
	case m.IsSwitch():
		return InlineSwitch
	case m.HasChecked:
		return InlineToggle
	default:
		return InlineAction
	}
}

// ClassifyBadges resolves corner, fallback-icon, and trailing badge slots for
// an inline item. An iconless item promotes a visible IconBadge to an inline
// fallback slot; a dot-only trailing badge on an icon-only button promotes to
// the icon corner so the button stays square.
func (m ItemMeta) ClassifyBadges() BadgeSlots {
	var out BadgeSlots
	if m.HasIcon {
		if m.HasIconBadge && m.IconBadgeVisible {
			out.Corner = BadgeFromIcon
		} else if m.HasBadge && m.BadgeVisible && !m.BadgeHasText && !m.ShowLabel && !m.IsSwitch() {
			out.Corner = BadgeFromTrailing
		}
	} else if m.HasIconBadge && m.IconBadgeVisible {
		out.FallbackIcon = BadgeFromIcon
	}
	if m.HasBadge && m.BadgeVisible && out.Corner != BadgeFromTrailing {
		out.Trailing = BadgeFromTrailing
	}
	return out
}

// IsInlineIconOnly reports whether an inline item renders as a square icon-only
// target without a visible label, chevron, switch track, or inline badge pill.
func (m ItemMeta) IsInlineIconOnly() bool {
	if m.IsSwitch() {
		return false
	}
	if !m.HasIcon || m.ShowLabel || m.HasSubmenu() {
		return false
	}
	badges := m.ClassifyBadges()
	return badges.Trailing == BadgeNone && badges.FallbackIcon == BadgeNone
}

// ButtonVariant maps the toolbar item variant and danger flag to a base button
// emphasis tier.
func (m ItemMeta) ButtonVariant() ButtonVariant {
	if m.Danger || m.Variant == VariantDanger {
		return ButtonDanger
	}
	switch m.Variant {
	case VariantSubtle:
		return ButtonNeutral
	case VariantPrimary:
		return ButtonPrimary
	default:
		return ButtonQuiet
	}
}

// UsesLeadingSlot reports whether a folded item requires a leading icon or
// checkmark alignment slot inside the overflow menu group.
func (m ItemMeta) UsesLeadingSlot() bool {
	return m.HasIcon || (m.HasChecked && !m.IsSwitch())
}

// CanCompact reports whether a pinned inline item has both an icon and a visible
// label that can collapse to icon-only before folding into overflow.
func (m ItemMeta) CanCompact() bool {
	return m.HasIcon && m.ShowLabel
}

// FilterValue returns the secondary count/value text displayed on the same
// baseline for a non-switch VariantFilter item, or "" otherwise.
func FilterValue(variant ItemVariant, hasBadge, isSwitch bool, badgeText string) string {
	if variant != VariantFilter || !hasBadge || isSwitch {
		return ""
	}
	return badgeText
}

// AccessibleLabel combines an item label with its inline filter value when
// present so screen readers announce category counts alongside the label.
func AccessibleLabel(label, filterValue string) string {
	if filterValue != "" {
		return label + " " + filterValue
	}
	return label
}

// TooltipText derives the hover tooltip for a toolbar item, preserving any
// explicit tooltip and appending the keyboard shortcut hint when shown.
func TooltipText(tooltip, label, shortcutHint string, iconOnly bool) string {
	if tooltip != "" {
		return tooltip
	}
	hasHint := shortcutHint != ""
	if !iconOnly && !hasHint {
		return ""
	}
	if hasHint && label != "" {
		return label + " (" + shortcutHint + ")"
	}
	return label
}

// FormatBadgeSummary formats a badge's accessible summary, pairing its label
// and visible text when the label does not already include the display text.
func FormatBadgeSummary(accessibleSummary, displayText, label string) string {
	if accessibleSummary == "" {
		return ""
	}
	if displayText != "" && label != "" && !strings.Contains(label, displayText) {
		return label + ": " + displayText
	}
	return accessibleSummary
}

// AccessibleDescription joins non-empty accessibility description fragments
// with a middle dot, omitting duplicate trailing summaries and unlabeled
// trailing badge values already announced via filterValue.
func AccessibleDescription(description, presenceStatus, iconBadgeSummary, trailingBadgeSummary string, trailingHasLabel bool, filterValue string) string {
	var parts [4]string
	n := 0
	if description != "" {
		parts[n] = description
		n++
	}
	if presenceStatus != "" {
		parts[n] = presenceStatus
		n++
	}
	if iconBadgeSummary != "" {
		parts[n] = iconBadgeSummary
		n++
	}
	if trailingBadgeSummary != "" && (trailingHasLabel || filterValue == "") {
		if n == 0 || parts[n-1] != trailingBadgeSummary {
			parts[n] = trailingBadgeSummary
			n++
		}
	}
	switch n {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		return strings.Join(parts[:n], " \u00b7 ")
	}
}

// Presence classifies a badge's semantic presence indicator.
type Presence uint8

const (
	// PresenceNone indicates no presence status.
	PresenceNone Presence = iota
	// PresenceOnline indicates an online status.
	PresenceOnline
	// PresenceBusy indicates a busy status.
	PresenceBusy
	// PresenceDegraded indicates a degraded status.
	PresenceDegraded
	// PresenceOffline indicates an offline status.
	PresenceOffline
	// PresenceError indicates an error status.
	PresenceError
)

// BadgeTone classifies a badge's semantic tone for overflow summarization.
type BadgeTone uint8

const (
	// ToneDefault is a neutral/default badge tone.
	ToneDefault BadgeTone = iota
	// ToneBrand is a brand-colored badge tone.
	ToneBrand
	// ToneAccent is an accent-colored badge tone.
	ToneAccent
	// ToneSuccess is a success badge tone.
	ToneSuccess
	// ToneWarning is a warning badge tone.
	ToneWarning
	// ToneDanger is a danger/error badge tone.
	ToneDanger
)

// BadgeSeverityRank ranks a visible badge by urgency so the overflow trigger
// surfaces the highest-severity hidden status without conflating counts.
func BadgeSeverityRank(visible bool, presence Presence, tone BadgeTone) int {
	if !visible {
		return 0
	}
	if presence != PresenceNone {
		switch presence {
		case PresenceError:
			return 60
		case PresenceDegraded, PresenceBusy:
			return 50
		case PresenceOnline:
			return 20
		case PresenceOffline:
			return 10
		}
	}
	switch tone {
	case ToneDanger:
		return 60
	case ToneWarning:
		return 50
	case ToneBrand:
		return 40
	case ToneAccent:
		return 30
	case ToneSuccess:
		return 20
	default:
		return 15
	}
}

// SelectOverflowSummaryBadge scans folded items in source order and selects
// the first strictly highest-severity visible badge among available items
// (checking IconBadge before Badge on each item).
func SelectOverflowSummaryBadge(
	layout *Layout,
	summaryEnabled, toolbarDisabled bool,
	itemRank func(groupIdx, itemIdx int) (iconRank, badgeRank int, available bool),
) (groupIdx, itemIdx int, useIconBadge bool, ok bool) {
	if layout == nil || !summaryEnabled || toolbarDisabled || !layout.HasOverflow() || itemRank == nil {
		return 0, 0, false, false
	}
	bestRank := 0
	for gi := range layout.GroupCount() {
		g := layout.Group(gi)
		if g.Folded == 0 {
			continue
		}
		for ii := range g.Count {
			if layout.Item(g.Start + ii).Kept {
				continue
			}
			iconRank, badgeRank, available := itemRank(gi, ii)
			if !available {
				continue
			}
			if iconRank > bestRank {
				bestRank = iconRank
				groupIdx, itemIdx, useIconBadge, ok = gi, ii, true, true
			}
			if badgeRank > bestRank {
				bestRank = badgeRank
				groupIdx, itemIdx, useIconBadge, ok = gi, ii, false, true
			}
		}
	}
	return groupIdx, itemIdx, useIconBadge, ok
}

// GroupUsesLeadingSlot reports whether any folded item in groupIdx needs a
// leading icon or toggle checkmark slot so sibling rows stay aligned.
func GroupUsesLeadingSlot(layout *Layout, groupIdx int, itemUsesLeading func(itemIdx int) bool) bool {
	if layout == nil || groupIdx < 0 || groupIdx >= layout.GroupCount() || itemUsesLeading == nil {
		return false
	}
	g := layout.Group(groupIdx)
	if g.Folded == 0 {
		return false
	}
	for ii := range g.Count {
		if layout.Item(g.Start + ii).Kept {
			continue
		}
		if itemUsesLeading(ii) {
			return true
		}
	}
	return false
}

// OverflowRowKind selects which native menu row primitive renders an entry.
type OverflowRowKind uint8

const (
	// RowAction is a plain clickable menu item.
	RowAction OverflowRowKind = iota
	// RowCheck is a toggleable check or switch menu item.
	RowCheck
	// RowRadio is a read-only radio selection menu item.
	RowRadio
	// RowSubmenu is a cascading submenu parent row.
	RowSubmenu
)

// OverflowTrailingKind selects the trailing accessory indicator on an overflow row.
type OverflowTrailingKind uint8

const (
	// TrailingNone omits any trailing accessory indicator.
	TrailingNone OverflowTrailingKind = iota
	// TrailingSwitchTrack renders a compact inline switch track.
	TrailingSwitchTrack
	// TrailingSubmenuChevron renders a directional submenu disclosure chevron.
	TrailingSubmenuChevron
	// TrailingIcon renders an entry's explicit trailing icon.
	TrailingIcon
)

// OverflowRowInput captures the UI-independent flags for classifying one
// overflow or cascaded submenu row.
type OverflowRowInput struct {
	HasChildren      bool
	HasChecked       bool
	CheckedValue     bool
	IsSwitch         bool
	HasSelected      bool
	SelectedValue    bool
	HasIcon          bool
	HasAvatar        bool
	HasIconBadge     bool
	IconBadgeVisible bool
	HasBadge         bool
	BadgeVisible     bool
	HasTrailingIcon  bool
	HasFilterValue   bool
	KeepOpen         bool
	ToolbarDisabled  bool
	EntryDisabled    bool
	LeadSlot         bool
}

// OverflowRowSpec holds the resolved presentation and eligibility flags for one
// overflow or cascaded submenu row.
type OverflowRowSpec struct {
	Kind                    OverflowRowKind
	IsSwitch                bool
	IsToggle                bool
	Disabled                bool
	KeepOpen                bool
	ShowLeading             bool
	OverlayLeadingIconBadge bool
	ShowFallbackIconBadge   bool
	ShowTrailingBadge       bool
	ShowToggleCheck         bool
	ShowRadioCheck          bool
	Trailing                OverflowTrailingKind
}

// ClassifyOverflowRow resolves the native row role, disabled state, keep-open
// policy, and leading/trailing slot visibility for an overflow or submenu row.
func ClassifyOverflowRow(in OverflowRowInput) OverflowRowSpec {
	hasSubmenu := in.HasChildren
	isSwitch := in.IsSwitch && !hasSubmenu && in.HasChecked
	isToggle := in.HasChecked && !isSwitch && !hasSubmenu

	kind := RowAction
	switch {
	case hasSubmenu:
		kind = RowSubmenu
	case isSwitch || isToggle:
		kind = RowCheck
	case in.HasSelected:
		kind = RowRadio
	}

	trailing := TrailingNone
	switch {
	case isSwitch:
		trailing = TrailingSwitchTrack
	case hasSubmenu:
		trailing = TrailingSubmenuChevron
	case in.HasTrailingIcon:
		trailing = TrailingIcon
	}

	return OverflowRowSpec{
		Kind:                    kind,
		IsSwitch:                isSwitch,
		IsToggle:                isToggle,
		Disabled:                in.ToolbarDisabled || in.EntryDisabled,
		KeepOpen:                in.KeepOpen || isSwitch,
		ShowLeading:             (!isSwitch && in.LeadSlot) || (isSwitch && in.HasIcon),
		OverlayLeadingIconBadge: in.HasIconBadge && in.IconBadgeVisible && (in.HasIcon || in.HasAvatar),
		ShowFallbackIconBadge:   !in.HasAvatar && !in.HasIcon && in.HasIconBadge && in.IconBadgeVisible,
		ShowTrailingBadge:       !in.HasFilterValue && in.HasBadge && in.BadgeVisible,
		ShowToggleCheck:         isToggle && in.CheckedValue && (in.HasIcon || in.HasAvatar),
		ShowRadioCheck:          !hasSubmenu && !isToggle && !isSwitch && in.HasSelected && in.SelectedValue,
		Trailing:                trailing,
	}
}

// MenuEntryDisabled reports whether a submenu entry must be disabled.
// Enabled checkable leaves toggle *Checked even when OnAction is nil; plain
// leaves and radio items without OnAction are disabled.
func MenuEntryDisabled(disabled, hasChildren, hasChecked, hasOnAction bool) bool {
	return disabled || (!hasChildren && !hasChecked && !hasOnAction)
}

// CanDispatchMenuEntry re-validates live leaf eligibility at activation time,
// inheriting any disabled ancestor along the submenu path.
func CanDispatchMenuEntry(ancestorDisabled, entryDisabled, hasChildren, hasChecked, hasOnAction bool) (toggleChecked, invokeAction bool) {
	if ancestorDisabled || MenuEntryDisabled(entryDisabled, hasChildren, hasChecked, hasOnAction) || hasChildren {
		return false, false
	}
	return hasChecked, hasOnAction
}

// CanDispatchOverflowItem re-validates live eligibility for a folded top-level
// toolbar item inside the overflow popup.
func CanDispatchOverflowItem(toolbarDisabled, itemUnavailable, hasChildren, hasChecked bool) (toggleChecked, invokeCallbacks bool) {
	if toolbarDisabled || itemUnavailable || hasChildren {
		return false, false
	}
	return hasChecked, true
}
