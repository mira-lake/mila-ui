package menucore

import (
	"math"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
	return saturateNonNeg32(math.Ceil(float64(kernelbase.ClampNonNeg32(measuredW))) + 8)
}

// CommandMinPanelWidth computes the minimum width floor that keeps the leading
// command prefix column untruncated alongside minimal label room.
func CommandMinPanelWidth(prefixWidth float32, leadingSlot bool) float32 {
	pw := kernelbase.ClampNonNeg32(prefixWidth)
	if pw <= 0 {
		return 0
	}
	// Panel padding/border (14) + row horizontal padding (20) + optional leading icon +
	// full untruncated command + command gap + minimal room for trailing label.
	w := 14.0 + 20.0 + float64(pw) + float64(CommandGap) + 68.0
	if leadingSlot {
		w += float64(iconDefaultSize) + float64(ItemGap)
	}
	return saturateNonNeg32(w)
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
		contentW = math.Ceil(float64(kernelbase.ClampNonNeg32(m.MeasuredTextW)))
		if m.HasIcon {
			contentW += float64(iconSize) + float64(iconGap)
		}
	} else if m.HasIcon {
		contentW = float64(iconSize)
	}
	return saturateNonNeg32(max(float64(pillH), contentW+2*float64(padX)+float64(borderPad)))
}

// CategoryBadgeWidth computes the pill width for a promoted search category tag.
func CategoryBadgeWidth(measuredW float32) float32 {
	return saturateNonNeg32(max(15.0, math.Ceil(float64(kernelbase.ClampNonNeg32(measuredW)))+8.0))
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
	w := 20.0 + math.Ceil(float64(kernelbase.ClampNonNeg32(in.MeasuredLabelW))) + 24.0
	if in.LeadingSlot || in.HasAvatar {
		leading := float64(iconDefaultSize)
		if in.HasAvatar {
			leading = float64(AvatarSlotWidth)
		}
		w += leading + float64(ItemGap)
	}
	if in.HasPrefix {
		w += float64(kernelbase.ClampNonNeg32(in.PrefixWidth)) + float64(CommandGap)
	}
	if in.HasInlineDesc {
		w += min(math.Ceil(float64(kernelbase.ClampNonNeg32(in.MeasuredInlineDescW))), 180.0)
	}
	if bw := kernelbase.ClampNonNeg32(in.BadgeW); bw > 0 {
		w += float64(bw) + float64(ItemGap)
	}
	if in.HasValue {
		w += math.Ceil(float64(kernelbase.ClampNonNeg32(in.MeasuredValueW))) + float64(ItemGap)
	}
	if in.HasShortcut {
		w += math.Ceil(float64(kernelbase.ClampNonNeg32(in.MeasuredShortcutW))) + float64(ItemGap)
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
	return saturateNonNeg32(w)
}

// GroupHeaderWidth computes the horizontal width needed for a menu group header
// with optional label and trailing action button.
func GroupHeaderWidth(hasLabel bool, measuredLabelW float32, hasAction bool, measuredActionW float32) float32 {
	if !hasLabel && !hasAction {
		return 0
	}
	hw := 28.0
	if hasLabel {
		hw += float64(kernelbase.ClampNonNeg32(measuredLabelW))
	}
	if hasAction {
		hw += float64(kernelbase.ClampNonNeg32(measuredActionW)) + 20.0
	}
	return saturateNonNeg32(hw)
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
// slice-view cycle detection allows arbitrary finite acyclic depths and shared
// DAG subtrees while stopping cleanly on true cycles. rowWidth returns the
// row including any command gap, plus the prefix column measured separately
// (zero for rows without a command).
func ControlSubmenuWidth(
	groups GroupList,
	hasSearch bool,
	leadingSlot bool,
	maxWidth float32,
	groupHeaderW func(g GroupList, gi int) float32,
	entryInfo func(g GroupList, gi, ii int) (label string, hasLeadingSlot bool),
	rowWidth func(g GroupList, gi, ii int, leading bool) (body, prefix float32),
	categoryBadgeW func(category string) float32,
) float32 {
	w := controlSubmenuMinWidth(hasSearch)
	capW := kernelbase.ClampNonNeg32(maxWidth)
	if capW > 0 && w >= capW {
		return capW
	}
	if groups == nil || groupHeaderW == nil || entryInfo == nil || rowWidth == nil {
		return w
	}
	var activeBuf [activeSetPromoteThreshold]listKey
	scan := widthScan{
		entryInfo: entryInfo, rowWidth: rowWidth, categoryBadgeW: categoryBadgeW,
		leading: leadingSlot, capW: capW, w: w,
	}
	scan.remaining = expansionBudget
	scan.activePath = activeBuf[:0]
	scan.pushActiveKey(listKey{groups.SliceKey(), groups.GroupCount()})
	gCount := groups.GroupCount()
	for gi := range gCount {
		hw := groupHeaderW(groups, gi)
		scan.w = max(scan.w, kernelbase.ClampNonNeg32(hw))
		if scan.capped() {
			return capW
		}
		for ii := range groups.EntryCount(gi) {
			scan.measure(groups, gi, ii, leadingSlot, 0)
			if scan.capped() {
				return capW
			}
			if hasSearch && scan.remaining > 0 {
				children := groups.EntryChildren(gi, ii)
				if children != nil {
					label, _ := entryInfo(groups, gi, ii)
					scan.descendants(children, label)
					if scan.capped() {
						return capW
					}
				}
			}
		}
	}
	return scan.width()
}

type widthKey struct {
	level    listKey
	category string
}

type widthScan struct {
	activeLevels
	entryInfo                          func(GroupList, int, int) (string, bool)
	rowWidth                           func(GroupList, int, int, bool) (float32, float32)
	categoryBadgeW                     func(string) float32
	categories                         map[string]float32
	leading, hasPlain, hasPlainCommand bool
	capW, w, plain                     float32
	prefix, command, plainCommand      float32
	measured                           map[widthKey]struct{}
}

// Promoted rows can widen both columns for earlier rows. Only commands
// reserve the prefix, while every row must allow for a shared leading icon.
func (s *widthScan) measure(g GroupList, gi, ii int, leading bool, extra float64) {
	body, prefix := s.rowWidth(g, gi, ii, leading)
	w := saturateNonNeg32(float64(kernelbase.ClampNonNeg32(body)) + extra)
	s.leading = s.leading || leading
	if prefix = kernelbase.ClampNonNeg32(prefix); prefix > 0 {
		s.prefix = max(s.prefix, prefix)
		if leading {
			s.command = max(s.command, w)
		} else {
			s.hasPlainCommand = true
			s.plainCommand = max(s.plainCommand, w)
		}
	} else if leading {
		s.w = max(s.w, w)
	} else {
		s.hasPlain = true
		s.plain = max(s.plain, w)
	}
}

func (s *widthScan) width() float32 {
	plain, command := s.plain, s.plainCommand
	if s.leading {
		if s.hasPlain {
			plain += iconDefaultSize + ItemGap
		}
		if s.hasPlainCommand {
			command += iconDefaultSize + ItemGap
		}
	}
	body := max(s.command, command)
	return max(s.w, plain, saturateNonNeg32(float64(s.prefix)+float64(body)))
}

func (s *widthScan) capped() bool { return s.capW > 0 && s.width() >= s.capW }

func (s *widthScan) descendants(g GroupList, category string) {
	s.remaining--
	key := listKey{g.SliceKey(), g.GroupCount()}
	if key.count == 0 || s.remaining <= 0 {
		return
	}
	if s.isActiveKey(key) {
		s.cycles++
		return
	}
	view := widthKey{key, category}
	if _, ok := s.measured[view]; ok {
		return
	}
	cycles := s.cycles
	s.pushActiveKey(key)
	defer s.popActiveKey(key)
	var extra float64
	if category != "" && s.categoryBadgeW != nil {
		w, ok := s.categories[category]
		if !ok {
			if s.categories == nil {
				s.categories = make(map[string]float32)
			}
			w = kernelbase.ClampNonNeg32(s.categoryBadgeW(category))
			s.categories[category] = w
		}
		if w > 0 {
			extra = float64(w) + float64(ItemGap)
		}
	}
	for gi := range key.count {
		if s.remaining <= 0 {
			return
		}
		for ii := range g.EntryCount(gi) {
			if s.remaining <= 0 {
				return
			}
			s.remaining--
			label, lead := s.entryInfo(g, gi, ii)
			if children := g.EntryChildren(gi, ii); children != nil && children.GroupCount() > 0 {
				if label == "" {
					label = category
				}
				if s.remaining > 0 {
					s.descendants(children, label)
				}
			} else {
				s.measure(g, gi, ii, lead || s.leading, extra)
			}
			if s.capped() {
				return
			}
		}
	}
	if key.head != nil && cycles == s.cycles && s.remaining > 0 {
		if s.measured == nil {
			s.measured = make(map[widthKey]struct{})
		}
		s.measured[view] = struct{}{}
	}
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
	return kernelbase.JoinMiddleDot(parts[:n]...)
}

// ResolveAccessibleDescription decides the accessible item.Description string
// and whether a stacked description node should be linked via DescribedBy
// instead of hiding the text node.
func ResolveAccessibleDescription(entryDesc, metaSummary string, inlineDesc bool) (itemDesc string, useDescribedBy bool) {
	if entryDesc == "" {
		return metaSummary, false
	}
	if metaSummary != "" {
		return kernelbase.JoinPairMiddleDot(entryDesc, metaSummary), false
	}
	if inlineDesc {
		return entryDesc, false
	}
	return "", true
}
