package menucore

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Shared menu geometry constants in device-independent pixels.
const (
	ItemGap            float32 = 10
	CommandGap         float32 = 14
	SwitchTrackWidth   float32 = 30
	SwitchTrackHeight  float32 = 17
	SwitchThumbSize    float32 = 13
	AvatarSlotWidth    float32 = 28
	VisibilitySlotSize float32 = 18
	RadioCheckSlotSize float32 = 16

	iconDefaultSize float32 = 16
	iconSmallSize   float32 = 14
	borderWidthBase float32 = 1
)

// TrailingIconMode controls how decorative trailing source or vendor icons
// appear on menu items.
type TrailingIconMode uint8

const (
	// TrailingWatermark renders trailing icons as a quiet watermark at rest
	// and brightens them on hover or keyboard highlight.
	TrailingWatermark TrailingIconMode = iota
	// TrailingHoverOnly hides trailing icons at rest and reveals them only
	// when the row is hovered or highlighted.
	TrailingHoverOnly
	// TrailingOff omits trailing icons completely.
	TrailingOff
)

// TrailingPresentation describes what the trailing column of a menu row should
// render.
type TrailingPresentation uint8

const (
	// TrailingNone omits any trailing chevron or icon slot.
	TrailingNone TrailingPresentation = iota
	// TrailingSubmenuChevron renders a direction-aware submenu disclosure chevron.
	TrailingSubmenuChevron
	// TrailingReserveOnly reserves the trailing icon box without painting a glyph
	// (used by TrailingHoverOnly at rest or when disabled so layout stays stable).
	TrailingReserveOnly
	// TrailingGlyph renders the entry's TrailingIcon glyph.
	TrailingGlyph
)

// ResolveTrailingPresentation decides whether the trailing column renders a
// submenu chevron, a reserved empty hover-only box, a visible trailing glyph,
// or nothing.
func ResolveTrailingPresentation(mode TrailingIconMode, isSubmenu, hasTrailingIcon, highlighted, disabled bool) TrailingPresentation {
	if isSubmenu {
		return TrailingSubmenuChevron
	}
	if !hasTrailingIcon || mode == TrailingOff {
		return TrailingNone
	}
	if mode == TrailingHoverOnly && (!highlighted || disabled) {
		return TrailingReserveOnly
	}
	return TrailingGlyph
}

// SimpleMenuHeader captures the root-level options that disqualify a menu from
// auto-fit simple-leaf width.
type SimpleMenuHeader struct {
	HasTitle          bool
	HasDetail         bool
	HasHeaderIcon     bool
	HasHeaderIdentity bool
	HasFooter         bool
	Placement         Placement
}

// IsSimpleMenuHeader reports whether root menu options still allow auto-fit
// simple-menu width.
func IsSimpleMenuHeader(h SimpleMenuHeader) bool {
	return !h.HasTitle && !h.HasDetail && !h.HasHeaderIcon && !h.HasHeaderIdentity &&
		!h.HasFooter && h.Placement != PlacementAfter && h.Placement != PlacementBefore
}

// IsSimpleEntry reports whether one menu entry still qualifies for simple
// auto-fit menu width.
func IsSimpleEntry(hasDesc, hasValue bool, control Control, hasSearch, hasAvatar, hasPrefix, hasShortcut, hasBadge, hasIconBadge, hasChildren bool) bool {
	return !hasDesc && !hasValue && control == ControlDefault && !hasSearch &&
		!hasAvatar && !hasPrefix && !hasShortcut && !hasBadge && !hasIconBadge && !hasChildren
}

// IsControlSubmenuEntry reports whether an entry triggers control-submenu
// sizing rules.
func IsControlSubmenuEntry(control Control, hasValue, hasSearch bool) bool {
	return control != ControlDefault || hasValue || hasSearch
}

// CommandPrefixWidth rounds a measured monospace prefix width up and adds its
// column breathing room.
func CommandPrefixWidth(measuredW float32) float32 {
	return saturateFloat32(math.Ceil(float64(nonNegFinite(measuredW))) + 8)
}

// CommandMinPanelWidth computes the minimum width floor that keeps the leading
// command prefix column untruncated alongside minimal label room.
func CommandMinPanelWidth(prefixWidth float32, leadingSlot bool) float32 {
	pw := nonNegFinite(prefixWidth)
	if pw <= 0 {
		return 0
	}
	// Panel padding/border (14) + row horizontal padding (20) + optional leading icon +
	// full untruncated command + command gap + minimal room for trailing label.
	w := 14.0 + 20.0 + float64(pw) + float64(CommandGap) + 68.0
	if leadingSlot {
		w += float64(iconDefaultSize) + float64(ItemGap)
	}
	return saturateFloat32(w)
}

// BadgeMetrics carries the UI-independent dimensions needed to estimate a small
// menu badge's horizontal footprint.
type BadgeMetrics struct {
	Visible       bool
	Dot           bool
	HasIcon       bool
	Subtle        bool
	Text          string
	MeasuredTextW float32
}

// BadgeWidth computes the horizontal width of a small menu badge (dot, icon,
// text, count, or subtle bordered pill).
func BadgeWidth(m BadgeMetrics) float32 {
	if !m.Visible {
		return 0
	}
	if m.Dot || (m.Text == "" && !m.HasIcon) {
		return 7
	}
	const (
		pillH    float32 = 15
		iconSize float32 = 9
		iconGap  float32 = 2
	)
	iconOnly := m.HasIcon && m.Text == ""
	padX := float32(4)
	if iconOnly || (!m.HasIcon && utf8.RuneCountInString(m.Text) <= 1) {
		padX = 0
	}
	borderPad := float32(0)
	if m.Subtle {
		borderPad = 2 * borderWidthBase
	}
	var contentW float64
	if m.Text != "" {
		contentW = math.Ceil(float64(nonNegFinite(m.MeasuredTextW)))
		if m.HasIcon {
			contentW += float64(iconSize) + float64(iconGap)
		}
	} else if m.HasIcon {
		contentW = float64(iconSize)
	}
	return saturateFloat32(max(float64(pillH), contentW+2*float64(padX)+float64(borderPad)))
}

// CategoryBadgeWidth computes the pill width for a promoted search category tag.
func CategoryBadgeWidth(measuredW float32) float32 {
	return saturateFloat32(max(15.0, math.Ceil(float64(nonNegFinite(measuredW)))+8.0))
}

// RowWidthInput carries the pre-measured text spans and column flags for one
// menu row.
type RowWidthInput struct {
	MeasuredLabelW      float32
	PrefixWidth         float32
	MeasuredInlineDescW float32
	BadgeW              float32
	MeasuredValueW      float32
	MeasuredShortcutW   float32
	LeadingSlot         bool
	HasAvatar           bool
	HasPrefix           bool
	HasInlineDesc       bool
	HasValue            bool
	HasShortcut         bool
	HasChildren         bool
	HasTrailingIcon     bool
	HasChecked          bool
	HasSelected         bool
	Control             Control
	TrailingMode        TrailingIconMode
}

// CommandRowWidth computes the total horizontal width needed by one menu row
// including panel/row padding, optional leading slot, prefix column, capped
// inline description, badges, value readout, shortcut hint, inline controls,
// radio/avatar check slot, and trailing chevron or trailing icon.
func CommandRowWidth(in RowWidthInput) float32 {
	// Row padding, optional leading slot, panel padding/border and scrollbar allowance.
	w := 20.0 + math.Ceil(float64(nonNegFinite(in.MeasuredLabelW))) + 24.0
	if in.LeadingSlot || in.HasAvatar {
		leading := float64(iconDefaultSize)
		if in.HasAvatar {
			leading = float64(AvatarSlotWidth)
		}
		w += leading + float64(ItemGap)
	}
	if in.HasPrefix {
		w += float64(nonNegFinite(in.PrefixWidth)) + float64(CommandGap)
	}
	if in.HasInlineDesc {
		w += min(math.Ceil(float64(nonNegFinite(in.MeasuredInlineDescW))), 180.0)
	}
	if bw := nonNegFinite(in.BadgeW); bw > 0 {
		w += float64(bw) + float64(ItemGap)
	}
	if in.HasValue {
		w += math.Ceil(float64(nonNegFinite(in.MeasuredValueW))) + float64(ItemGap)
	}
	if in.HasShortcut {
		w += math.Ceil(float64(nonNegFinite(in.MeasuredShortcutW))) + float64(ItemGap)
	}
	if in.HasChecked && in.Control == ControlSwitch {
		w += float64(SwitchTrackWidth) + float64(ItemGap)
	} else if in.HasChecked && in.Control == ControlVisibility {
		w += float64(VisibilitySlotSize) + float64(ItemGap)
	}
	if in.HasChildren || (in.HasTrailingIcon && in.TrailingMode != TrailingOff) {
		w += float64(iconSmallSize) + float64(ItemGap)
	}
	if (in.HasSelected && !in.HasChecked) || (in.HasAvatar && in.HasChecked) {
		w += float64(RadioCheckSlotSize) + float64(ItemGap)
	}
	return saturateFloat32(w)
}

// GroupHeaderWidth computes the horizontal width needed for a menu group header
// with optional label and trailing action button.
func GroupHeaderWidth(hasLabel bool, measuredLabelW float32, hasAction bool, measuredActionW float32) float32 {
	if !hasLabel && !hasAction {
		return 0
	}
	hw := 28.0
	if hasLabel {
		hw += float64(nonNegFinite(measuredLabelW))
	}
	if hasAction {
		hw += float64(nonNegFinite(measuredActionW)) + 20.0
	}
	return saturateFloat32(hw)
}

func controlSubmenuMinWidth(hasSearch bool) float32 {
	if hasSearch {
		return 228
	}
	return 160
}

// ControlSubmenuWidth computes the desired panel width for a control or
// searchable submenu, clamping early once maxWidth is reached and caching
// category badge measurements across promoted descendant leaves. Active-path
// slice-head cycle detection allows arbitrary finite acyclic depths and shared
// DAG subtrees while stopping cleanly on true cycles.
func ControlSubmenuWidth[G, E any](
	groups []G,
	hasSearch bool,
	leadingSlot bool,
	maxWidth float32,
	groupHeader func(*G) (width float32, items []E),
	entryInfo func(*E) (label string, hasLeadingSlot bool, children []G),
	rowWidth func(e *E, leading bool) float32,
	categoryBadgeW func(category string) float32,
) float32 {
	w := controlSubmenuMinWidth(hasSearch)
	capW := nonNegFinite(maxWidth)
	if groupHeader == nil || entryInfo == nil || rowWidth == nil {
		if capW > 0 && w >= capW {
			return capW
		}
		return w
	}
	var catWidths map[string]float32
	var activeBuf [16]*G
	var active []*G
	var activeSet map[*G]struct{}
	if len(groups) > 0 {
		active = append(activeBuf[:0], &groups[0])
	}
	for gi := range groups {
		hw, items := groupHeader(&groups[gi])
		w = max(w, nonNegFinite(hw))
		for ii := range items {
			e := &items[ii]
			w = max(w, nonNegFinite(rowWidth(e, leadingSlot)))
			if capW > 0 && w >= capW {
				return capW
			}
			if !hasSearch {
				continue
			}
			label, _, children := entryInfo(e)
			if len(children) == 0 {
				continue
			}
			if catWidths == nil {
				catWidths = make(map[string]float32, len(items))
			}
			w = max(w, descendantSearchWidth(children, label, capW, groupHeader, entryInfo, rowWidth, categoryBadgeW, catWidths, &active, &activeSet))
			if capW > 0 && w >= capW {
				return capW
			}
		}
	}
	return w
}

func isActiveGroupPtr[G any](k *G, active []*G, activeSet map[*G]struct{}) bool {
	if activeSet != nil {
		_, ok := activeSet[k]
		return ok
	}
	for _, p := range active {
		if p == k {
			return true
		}
	}
	return false
}

func descendantSearchWidth[G, E any](
	groups []G,
	category string,
	capW float32,
	groupHeader func(*G) (width float32, items []E),
	entryInfo func(*E) (label string, hasLeadingSlot bool, children []G),
	rowWidth func(e *E, leading bool) float32,
	categoryBadgeW func(category string) float32,
	catWidths map[string]float32,
	active *[]*G,
	activeSet *map[*G]struct{},
) float32 {
	if len(groups) == 0 {
		return 0
	}
	key := &groups[0]
	if isActiveGroupPtr(key, *active, *activeSet) {
		return 0
	}
	if *activeSet == nil && len(*active) >= activeSetPromoteThreshold {
		m := make(map[*G]struct{}, len(*active)*2)
		for _, p := range *active {
			m[p] = struct{}{}
		}
		*activeSet = m
	}
	if *activeSet != nil {
		(*activeSet)[key] = struct{}{}
	}
	*active = append(*active, key)
	defer func() {
		last := len(*active) - 1
		(*active)[last] = nil
		*active = (*active)[:last]
		if *activeSet != nil {
			delete(*activeSet, key)
		}
	}()

	var w float32
	var catW float64
	if category != "" && categoryBadgeW != nil {
		cached, ok := catWidths[category]
		if !ok {
			cached = nonNegFinite(categoryBadgeW(category))
			catWidths[category] = cached
		}
		if cached > 0 {
			catW = float64(cached) + float64(ItemGap)
		}
	}
	for gi := range groups {
		_, items := groupHeader(&groups[gi])
		for ii := range items {
			child := &items[ii]
			label, hasLead, children := entryInfo(child)
			if len(children) > 0 {
				nextCat := category
				if label != "" {
					nextCat = label
				}
				w = max(w, descendantSearchWidth(children, nextCat, capW, groupHeader, entryInfo, rowWidth, categoryBadgeW, catWidths, active, activeSet))
				if capW > 0 && w >= capW {
					return capW
				}
				continue
			}
			rowW := saturateFloat32(float64(nonNegFinite(rowWidth(child, hasLead))) + catW)
			w = max(w, rowW)
			if capW > 0 && w >= capW {
				return capW
			}
		}
	}
	return w
}

// AccessibleMetaSummary joins optional supporting accessible metadata parts
// (value, avatar presence status, icon badge, deduplicated trailing badge, and
// deduplicated search category) separated by " · ". Single or empty results
// allocate zero heap memory.
func AccessibleMetaSummary(value, presenceStatus, iconBadgeSummary, badgeSummary, searchCategory string) string {
	var parts [5]string
	n := 0
	add := func(s string, dedupLast bool) {
		if s == "" {
			return
		}
		if dedupLast && n > 0 && parts[n-1] == s {
			return
		}
		parts[n] = s
		n++
	}
	add(value, false)
	add(presenceStatus, false)
	add(iconBadgeSummary, false)
	add(badgeSummary, true)
	add(searchCategory, true)
	switch n {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		return strings.Join(parts[:n], " · ")
	}
}

// ResolveAccessibleDescription decides the accessible item.Description string
// and whether a stacked description node should be linked via DescribedBy
// instead of hiding the text node.
func ResolveAccessibleDescription(entryDesc, metaSummary string, inlineDesc bool) (itemDesc string, useDescribedBy bool) {
	if entryDesc == "" {
		return metaSummary, false
	}
	if inlineDesc {
		if metaSummary != "" {
			return entryDesc + " · " + metaSummary, false
		}
		return entryDesc, false
	}
	if metaSummary != "" {
		return entryDesc + " · " + metaSummary, false
	}
	return "", true
}
