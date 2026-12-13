package menucore

// Control selects the inline control presentation for a checkable menu entry.
type Control uint8

const (
	// ControlDefault renders the standard leading checkmark or square glyph.
	ControlDefault Control = iota
	// ControlSwitch renders a compact trailing toggle switch.
	ControlSwitch
	// ControlCheckbox renders a rounded leading multi-select checkbox box.
	ControlCheckbox
	// ControlVisibility renders a trailing eye / eye-off visibility toggle.
	ControlVisibility
)

// EntryKind classifies the native menu item role for an entry.
type EntryKind uint8

const (
	// KindAction is a plain clickable leaf menu item.
	KindAction EntryKind = iota
	// KindCheck is a toggleable checkable menu item (Checked != nil).
	KindCheck
	// KindRadio is a read-only radio selection item (Selected != nil, Checked == nil).
	KindRadio
	// KindSubmenu opens a nested submenu panel (len(Children) > 0).
	KindSubmenu
)

// ClassifyEntry resolves the native item role. Children take precedence over
// Checked, and Checked takes precedence over Selected when both are supplied.
func ClassifyEntry(hasChildren, hasChecked, hasSelected bool) EntryKind {
	switch {
	case hasChildren:
		return KindSubmenu
	case hasChecked:
		return KindCheck
	case hasSelected:
		return KindRadio
	default:
		return KindAction
	}
}

// EntryDisabled reports whether a dropdown/context menu entry must be disabled.
// An enabled checkable leaf toggles *Checked even when OnAction is nil; plain
// leaves and radio items without OnAction are disabled.
func EntryDisabled(disabled, hasChildren, hasChecked, hasOnAction bool) bool {
	return disabled || (!hasChildren && !hasChecked && !hasOnAction)
}

// EntryKeepOpen reports whether activating the entry keeps the popup open.
// Non-default inline controls keep the menu open automatically so multiple
// switches, checkboxes, or visibility toggles can be adjusted in one pass.
func EntryKeepOpen(keepOpen, hasChecked bool, control Control) bool {
	return keepOpen || (hasChecked && control != ControlDefault)
}

// EntryHasLeadingSlot reports whether an entry occupies the leading icon/check
// column so sibling rows in the same panel align cleanly.
func EntryHasLeadingSlot(hasIcon, hasAvatar, hasChecked bool, control Control) bool {
	return hasIcon || hasAvatar || (hasChecked && (control == ControlDefault || control == ControlCheckbox))
}

// IconBadgePlacement determines where an entry's IconBadge renders.
type IconBadgePlacement uint8

const (
	// IconBadgeNone omits the icon badge.
	IconBadgeNone IconBadgePlacement = iota
	// IconBadgeLeading overlays the badge onto the leading avatar, icon, or checked mark.
	IconBadgeLeading
	// IconBadgeFallback renders the badge inline after the label when no leading anchor exists.
	IconBadgeFallback
)

// ResolveIconBadgePlacement selects whether IconBadge overlays the leading slot
// or falls back inline so checked iconless rows never duplicate or drop badges.
func ResolveIconBadgePlacement(hasIconBadge, hasAvatar, hasIcon, hasLegacyIcon, hasChecked, checkedVal bool) IconBadgePlacement {
	if !hasIconBadge {
		return IconBadgeNone
	}
	if hasAvatar || hasIcon || hasLegacyIcon || (hasChecked && checkedVal) {
		return IconBadgeLeading
	}
	return IconBadgeFallback
}

// CanDispatchEntry re-validates live leaf eligibility at activation time.
// Promoted search leaves inherit any disabled ancestor along their path.
func CanDispatchEntry(ancestorDisabled, disabled, hasChildren, hasChecked, hasOnAction bool) (toggleChecked, invokeAction bool) {
	if ancestorDisabled || EntryDisabled(disabled, hasChildren, hasChecked, hasOnAction) || hasChildren {
		return false, false
	}
	return hasChecked, hasOnAction
}

// CanDispatchGroupAction reports whether a group header action is live and callable.
func CanDispatchGroupAction(hasActionLabel, hasOnAction bool) bool {
	return hasActionLabel && hasOnAction
}

// CanDispatchFooterAction reports whether a footer action is live and callable.
func CanDispatchFooterAction(disabled, hasOnAction bool) bool {
	return !disabled && hasOnAction
}

// ActionSectionCount is the fixed number of valid row-action menu sections
// (organizing, context/tools, lifecycle, details: 0..3).
const ActionSectionCount = 4

// ValidActionSection reports whether section lies within the rendered 0..3 range.
// Items outside sections 0 through 3 are omitted from layout and dispatch.
func ValidActionSection(section int) bool {
	return section >= 0 && section < ActionSectionCount
}

// ActionItemMeta captures the UI-independent eligibility fields of an ActionItem.
type ActionItemMeta struct {
	ID          string
	Section     int
	Disabled    bool
	HasChildren bool
	HasConfirm  bool
	HasHold     bool
	HasOnInvoke bool
}

// ActionItemDisabled reports whether an ActionItem row must be disabled.
func ActionItemDisabled(meta ActionItemMeta, dispatchedID string) bool {
	return meta.Disabled || (!meta.HasOnInvoke && !meta.HasChildren) || dispatchedID == meta.ID
}

// ActionItemKeepOpen reports whether an ActionItem keeps the popup open on
// initial activation (two-step confirmation or continuous hold).
func ActionItemKeepOpen(meta ActionItemMeta) bool {
	return meta.HasConfirm || meta.HasHold
}

// ActionItemIsConfirmable reports whether an ActionItem is live, enabled, in a
// valid section, and eligible to remain armed for two-step click confirmation.
func ActionItemIsConfirmable(meta ActionItemMeta) bool {
	return ValidActionSection(meta.Section) && !meta.Disabled && !meta.HasChildren && meta.HasConfirm && !meta.HasHold && meta.HasOnInvoke
}

// ActionItemCanHold reports whether an ActionItem is live and eligible to
// complete a continuous hold activation.
func ActionItemCanHold(meta ActionItemMeta, dispatchedID string) bool {
	return ValidActionSection(meta.Section) && !meta.Disabled && !meta.HasChildren && meta.HasHold && meta.HasOnInvoke && dispatchedID != meta.ID
}

// ActionItemCanClick reports whether an ActionItem is live and eligible for
// click/keyboard activation (either immediate invoke or two-step confirmation).
func ActionItemCanClick(meta ActionItemMeta, dispatchedID string) bool {
	return ValidActionSection(meta.Section) && !meta.Disabled && !meta.HasChildren && !meta.HasHold && meta.HasOnInvoke && dispatchedID != meta.ID
}

// ActionActivation describes the state transition produced by activating a
// clickable ActionItem.
type ActionActivation uint8

const (
	// ActionArm records the item as awaiting its second confirmation click.
	ActionArm ActionActivation = iota
	// ActionInvoke dispatches the host OnInvoke callback for the original ObjectID.
	ActionInvoke
)

// ActionSummary aggregates section presence, nesting, leading-slot presence,
// and height-estimation counts across valid sections (0..3) in one pass.
type ActionSummary struct {
	HasNested   bool
	LeadingSlot bool
	SectionMask uint8
	ItemCount   int
	ReasonCount int
}

// ActionList provides read-only indexed access to a level of action items and
// their nested children without copying host slices.
type ActionList interface {
	Len() int
	ActionMetaAt(i int) ActionItemMeta
	ActionChildrenAt(i int) ActionList
	SliceKey() any
}

// SummarizeActions scans count action items once using inspect, ignoring items
// outside valid sections 0..3.
func SummarizeActions(count int, inspect func(i int) (section int, hasChildren, hasLeadingIcon, hasReason bool)) ActionSummary {
	var sum ActionSummary
	if count <= 0 || inspect == nil {
		return sum
	}
	for i := range count {
		sec, hasChildren, hasLeading, hasReason := inspect(i)
		if !ValidActionSection(sec) {
			continue
		}
		sum.SectionMask |= 1 << uint(sec)
		sum.ItemCount++
		if hasChildren {
			sum.HasNested = true
		}
		if hasLeading {
			sum.LeadingSlot = true
		}
		if hasReason {
			sum.ReasonCount++
		}
	}
	return sum
}

// HasConfirmableAction reports whether any reachable, enabled, non-hold action
// in valid sections (0..3) matches id and can remain armed for confirmation.
// Active-path slice-head cycle detection permits arbitrary finite acyclic
// depths and shared DAG subtrees while terminating cleanly on true cycles.
func HasConfirmableAction(actions ActionList, id string) bool {
	if id == "" || actions == nil || actions.Len() == 0 {
		return false
	}
	type frame struct {
		list   ActionList
		cursor int
		key    any
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{list: actions, key: actions.SliceKey()})
	var activeSet map[any]struct{}

	isActive := func(k any) bool {
		if k == nil {
			return false
		}
		if activeSet != nil {
			_, ok := activeSet[k]
			return ok
		}
		for i := range stack {
			if stack[i].key == k {
				return true
			}
		}
		return false
	}
	pushFrame := func(list ActionList) {
		k := list.SliceKey()
		if activeSet == nil && len(stack) >= 16 {
			activeSet = make(map[any]struct{}, len(stack)*2)
			for i := range stack {
				if stack[i].key != nil {
					activeSet[stack[i].key] = struct{}{}
				}
			}
		}
		if activeSet != nil && k != nil {
			activeSet[k] = struct{}{}
		}
		stack = append(stack, frame{list: list, key: k})
	}

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= top.list.Len() {
			poppedKey := top.key
			*top = frame{}
			stack = stack[:len(stack)-1]
			if activeSet != nil && poppedKey != nil {
				delete(activeSet, poppedKey)
			}
			continue
		}
		idx := top.cursor
		top.cursor++
		meta := top.list.ActionMetaAt(idx)
		if meta.Disabled || !ValidActionSection(meta.Section) {
			continue
		}
		if meta.HasChildren {
			children := top.list.ActionChildrenAt(idx)
			if children != nil && children.Len() > 0 && !isActive(children.SliceKey()) {
				pushFrame(children)
			}
			continue
		}
		if meta.ID == id && ActionItemIsConfirmable(meta) {
			return true
		}
	}
	return false
}
