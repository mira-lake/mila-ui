package toolbarcore

import (
	"math"
	"unicode/utf8"
)

const (
	// ItemGap is the horizontal spacing in DIP between adjacent inline items.
	ItemGap float32 = 4
	// OverflowPanelFallbackMinWidth is the minimum floor passed to popup styling
	// for the root overflow menu.
	OverflowPanelFallbackMinWidth float32 = 140
	// SubmenuPanelFallbackMinWidth is the minimum floor passed to popup styling
	// for cascaded overflow submenus.
	SubmenuPanelFallbackMinWidth float32 = 120

	// dividerSpace is the horizontal footprint of an inline group divider
	// (1 DIP line + 2 DIP margin on each side).
	dividerSpace float32 = 5
	// groupGap is the total horizontal gap across a non-empty group boundary.
	groupGap float32 = ItemGap + dividerSpace + ItemGap
	// chromeInset is the horizontal inset added by toolbar chrome
	// (3 DIP padding + 1 DIP border on each side).
	chromeInset float32 = 8
	// defaultMenuMaxHeight is the fallback maximum popup height in DIP when
	// callers omit MenuMaxHeight.
	defaultMenuMaxHeight float32 = 360
	// viewportEdgeMargin is the combined horizontal or vertical viewport safety
	// inset (12 DIP on each side) applied when clamping popup dimensions.
	viewportEdgeMargin float32 = 24

	overflowPanelMinWidth float32 = 180
	overflowPanelMaxWidth float32 = 320
	submenuPanelMinWidth  float32 = 160
	submenuPanelMaxWidth  float32 = 340

	// maxRetainedItems and maxRetainedGroups bound reusable Layout scratch
	// slices so a single oversized toolbar never pins large backing arrays.
	maxRetainedItems  = 256
	maxRetainedGroups = 64

	// exactRecomputeThreshold guards incremental float64 subtraction against
	// catastrophic cancellation if a caller passes extreme widths near MaxFloat32.
	exactRecomputeThreshold float32 = 1e9
)

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func nonNegFinite32(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	return v
}

func posFiniteOrDefault32(v, fallback float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return nonNegFinite32(fallback)
	}
	return v
}

func saturateFloat32(v float64) float32 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= math.MaxFloat32 {
		return math.MaxFloat32
	}
	return float32(v)
}

// safeAdd32 preserves float32-primary arithmetic on normal finite inputs and
// saturates via float64 when the float32 sum would overflow to +Inf.
func safeAdd32(a, b float32) float32 {
	a, b = nonNegFinite32(a), nonNegFinite32(b)
	sum := a + b
	if isFinite32(sum) {
		return sum
	}
	return saturateFloat32(float64(a) + float64(b))
}

func safeSubNonNeg32(a, b float32) float32 {
	a, b = nonNegFinite32(a), nonNegFinite32(b)
	if a <= b {
		return 0
	}
	diff := a - b
	if isFinite32(diff) {
		return diff
	}
	return saturateFloat32(float64(a) - float64(b))
}

func finiteCeil32(v float32) float32 {
	v = nonNegFinite32(v)
	if v == 0 {
		return 0
	}
	return saturateFloat32(math.Ceil(float64(v)))
}

// SanitizePositiveWidth returns width if it is finite and strictly positive,
// otherwise 0.
func SanitizePositiveWidth(width float32) float32 {
	return nonNegFinite32(width)
}

// NormalizeFontSize returns fontSize when finite and positive, falling back to
// fallback when zero, negative, NaN, or infinite.
func NormalizeFontSize(fontSize, fallback float32) float32 {
	return posFiniteOrDefault32(fontSize, fallback)
}

// SwitchTrackDims returns the compact inline switch track width, height, and
// thumb diameter in DIP for size.
func SwitchTrackDims(size ControlSize) (width, height, thumb float32) {
	if size == SizeSmall {
		return 32, 18, 14
	}
	return 36, 20, 16
}

// DividerLength returns the vertical group divider length in DIP for size.
func DividerLength(size ControlSize) float32 {
	if size == SizeSmall {
		return 16
	}
	return 20
}

// FilterBadgeWidth returns the measured trailing filter count width rounded up
// to whole DIPs, sanitizing non-finite and negative inputs.
func FilterBadgeWidth(measuredTextW float32) float32 {
	return finiteCeil32(measuredTextW)
}

// SmallBadgeMetrics carries the measured inputs needed to compute the width of
// a small decorative badge pill or dot.
type SmallBadgeMetrics struct {
	Visible       bool
	Dot           bool
	HasIcon       bool
	Subtle        bool
	Text          string
	MeasuredTextW float32
	BorderWidth   float32
}

// SmallBadgeWidth returns the horizontal footprint in DIP of a small toolbar
// badge, accounting for dot mode, icon-only pills, single-rune pills, and
// subtle borders.
func SmallBadgeWidth(m SmallBadgeMetrics) float32 {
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
		bw := nonNegFinite32(m.BorderWidth)
		borderPad = safeAdd32(bw, bw)
	}
	var contentW float32
	if m.Text != "" {
		contentW = finiteCeil32(m.MeasuredTextW)
		if m.HasIcon {
			contentW = safeAdd32(contentW, iconSize+iconGap)
		}
	} else if m.HasIcon {
		contentW = iconSize
	}
	return max(pillH, safeAdd32(safeAdd32(contentW, safeAdd32(padX, padX)), borderPad))
}

// InlineItemMetrics carries the pre-measured component widths of one inline
// toolbar item.
type InlineItemMetrics struct {
	Height          float32
	PadX            float32
	Gap             float32
	IconSize        float32
	IconOnly        bool
	HasIcon         bool
	ShowLabel       bool
	HasLabel        bool
	HasSubmenu      bool
	IsSwitch        bool
	MeasuredLabelW  float32
	FallbackBadgeW  float32
	TrailingBadgeW  float32
	SubmenuChevronW float32
	SwitchTrackW    float32
}

// InlineItemWidth computes the inline width in DIP of a toolbar item from its
// measured text, badge, icon, and accessory parts.
func InlineItemWidth(m InlineItemMetrics) float32 {
	h := nonNegFinite32(m.Height)
	if m.IconOnly {
		return h
	}
	pad := nonNegFinite32(m.PadX)
	gap := nonNegFinite32(m.Gap)

	parts := 0
	contentW := float32(0)
	addPart := func(w float32) {
		w = nonNegFinite32(w)
		if w <= 0 {
			return
		}
		if parts > 0 {
			contentW = safeAdd32(contentW, gap)
		}
		contentW = safeAdd32(contentW, w)
		parts++
	}

	if m.HasIcon {
		addPart(m.IconSize)
	}
	if (m.ShowLabel || !m.HasIcon) && m.HasLabel {
		addPart(safeAdd32(finiteCeil32(m.MeasuredLabelW), 2))
	}
	if m.FallbackBadgeW > 0 {
		addPart(m.FallbackBadgeW)
	}
	if m.TrailingBadgeW > 0 {
		addPart(m.TrailingBadgeW)
	}
	if m.HasSubmenu {
		addPart(m.SubmenuChevronW)
	} else if m.IsSwitch {
		addPart(m.SwitchTrackW)
	}

	return max(h, safeAdd32(safeAdd32(contentW, safeAdd32(pad, pad)), 2))
}

// ClampPopupWidth clamps width to the available horizontal viewport after
// reserving the 12 DIP viewport margin on each side.
func ClampPopupWidth(width, windowW float32) float32 {
	return min(nonNegFinite32(width), safeSubNonNeg32(windowW, viewportEdgeMargin))
}

// PopupMaxHeight resolves the popup maximum height, applying the 360 DIP
// default when requestedMaxH is non-positive or non-finite and clamping
// against the viewport height minus viewport margins.
func PopupMaxHeight(requestedMaxH, windowH float32) float32 {
	maxH := posFiniteOrDefault32(requestedMaxH, defaultMenuMaxHeight)
	return min(maxH, safeSubNonNeg32(windowH, viewportEdgeMargin))
}

// OverflowRowMetrics carries the measured part widths of one folded toolbar
// item row inside the root overflow menu.
type OverflowRowMetrics struct {
	IsSwitch             bool
	HasIcon              bool
	LeadSlot             bool
	HasDescription       bool
	HasTrailingBadge     bool
	HasFallbackIconBadge bool
	HasShortcutHint      bool
	HasSubmenu           bool
	HasCheckedIcon       bool
	IconDefault          float32
	IconSmall            float32
	SpaceInline          float32
	MeasuredLabelW       float32
	MeasuredDescW        float32
	TrailingBadgeW       float32
	FallbackIconBadgeW   float32
	MeasuredShortcutW    float32
}

// OverflowWidthCalc accumulates folded overflow row widths on the stack with
// zero heap allocations.
type OverflowWidthCalc struct {
	width float32
}

// ResolveExplicit returns the viewport-clamped explicit MenuWidth when callers
// supplied a positive finite override.
func (OverflowWidthCalc) ResolveExplicit(explicitW, windowW float32) (float32, bool) {
	if !isFinite32(explicitW) || explicitW <= 0 {
		return 0, false
	}
	return ClampPopupWidth(explicitW, windowW), true
}

// AddRow folds one overflow item's measured parts into the panel width estimate.
func (c *OverflowWidthCalc) AddRow(m OverflowRowMetrics) {
	iconDefault := nonNegFinite32(m.IconDefault)
	iconSmall := nonNegFinite32(m.IconSmall)
	spaceInline := nonNegFinite32(m.SpaceInline)

	rowW := float32(28) // panel + row horizontal padding
	if m.IsSwitch {
		if m.HasIcon {
			rowW = safeAdd32(rowW, safeAdd32(iconDefault, spaceInline))
		}
	} else if m.LeadSlot {
		rowW = safeAdd32(rowW, safeAdd32(iconDefault, spaceInline))
	}

	textColW := safeAdd32(finiteCeil32(m.MeasuredLabelW), 4)
	if m.HasDescription {
		descW := min(float32(210), safeAdd32(finiteCeil32(m.MeasuredDescW), 4))
		textColW = max(textColW, descW)
	}
	rowW = safeAdd32(rowW, textColW)

	if m.HasTrailingBadge {
		rowW = safeAdd32(rowW, safeAdd32(nonNegFinite32(m.TrailingBadgeW), spaceInline))
	}
	if m.HasFallbackIconBadge {
		rowW = safeAdd32(rowW, safeAdd32(nonNegFinite32(m.FallbackIconBadgeW), spaceInline))
	}
	if m.HasShortcutHint {
		rowW = safeAdd32(rowW, safeAdd32(finiteCeil32(m.MeasuredShortcutW), 14))
	}
	if m.IsSwitch {
		rowW = safeAdd32(rowW, 36+12)
	} else if m.HasSubmenu || m.HasCheckedIcon {
		rowW = safeAdd32(rowW, safeAdd32(iconSmall, spaceInline))
	}
	c.width = max(c.width, rowW)
}

// Finish clamps the accumulated panel width into [180, 320] and the available
// viewport width minus viewport margins.
func (c OverflowWidthCalc) Finish(windowW float32) float32 {
	w := max(overflowPanelMinWidth, c.width)
	return min(w, overflowPanelMaxWidth, safeSubNonNeg32(windowW, viewportEdgeMargin))
}

// SubmenuControlKind mirrors the inline control presentation used when sizing
// cascaded submenu rows.
type SubmenuControlKind uint8

const (
	// SubmenuControlDefault is the standard check/checkbox presentation.
	SubmenuControlDefault SubmenuControlKind = iota
	// SubmenuControlSwitch reserves space for a compact switch track.
	SubmenuControlSwitch
	// SubmenuControlVisibility reserves space for a visibility toggle icon.
	SubmenuControlVisibility
)

// SubmenuEntryMetrics carries the measured part widths of one submenu entry.
type SubmenuEntryMetrics struct {
	HasPrefix            bool
	HasDescription       bool
	InlineDescription    bool
	HasAvatar            bool
	HasFallbackIconBadge bool
	HasBadge             bool
	HasValue             bool
	HasShortcutHint      bool
	HasChecked           bool
	HasSelected          bool
	HasChildren          bool
	HasTrailingIcon      bool
	Control              SubmenuControlKind
	IconDefault          float32
	IconSmall            float32
	MeasuredLabelW       float32
	MeasuredDescW        float32
	FallbackIconBadgeW   float32
	BadgeW               float32
	MeasuredValueW       float32
	MeasuredShortcutW    float32
}

// SubmenuWidthCalc measures a child submenu panel and its aligned command
// prefixes. Horizontal insets match ui/menu's popup panel (border + padding +
// scrollbar allowance = 24 DIP), row padding (20 DIP), and item gaps (10 DIP,
// 12 DIP for command prefixes) so inline popups and cascaded submenus never
// clip labels beside shortcuts or trailing selection/check indicators.
type SubmenuWidthCalc struct {
	prefixW float32
	width   float32
}

// ObservePrefix incorporates a measured monospace command prefix width.
func (c *SubmenuWidthCalc) ObservePrefix(measuredPrefixW float32) {
	c.prefixW = max(c.prefixW, finiteCeil32(measuredPrefixW))
}

// ResolveExplicit returns explicitW and the observed prefix width when callers
// provided a positive finite MenuWidth override.
func (c SubmenuWidthCalc) ResolveExplicit(explicitW float32) (width, prefixW float32, ok bool) {
	if !isFinite32(explicitW) || explicitW <= 0 {
		return 0, c.prefixW, false
	}
	return explicitW, c.prefixW, true
}

// AddGroupHeader incorporates a submenu group's heading and action label widths.
func (c *SubmenuWidthCalc) AddGroupHeader(hasLabel, hasActionLabel bool, measuredLabelW, measuredActionLabelW float32) {
	if !hasLabel && !hasActionLabel {
		return
	}
	const menuRowPaddingX float32 = 20
	hw := menuRowPaddingX + 14
	if hasLabel {
		hw = safeAdd32(hw, finiteCeil32(measuredLabelW))
	}
	if hasActionLabel {
		hw = safeAdd32(hw, safeAdd32(finiteCeil32(measuredActionLabelW), 20))
	}
	c.width = max(c.width, hw)
}

// AddEntry folds one submenu entry's measured parts into the panel width estimate.
func (c *SubmenuWidthCalc) AddEntry(m SubmenuEntryMetrics) {
	const (
		menuItemGap      float32 = 10
		menuCommandGap   float32 = 12
		menuRowPaddingX  float32 = 20
		menuPanelSlackX  float32 = 24
		menuTrailingMark float32 = 16
		menuSwitchTrackW float32 = 30
		menuVisibilityW  float32 = 18
	)
	textW := safeAdd32(finiteCeil32(m.MeasuredLabelW), 4)
	if m.HasPrefix {
		textW = safeAdd32(textW, safeAdd32(c.prefixW, menuCommandGap))
	}
	if m.InlineDescription && m.HasDescription {
		textW = safeAdd32(textW, finiteCeil32(m.MeasuredDescW))
	} else if m.HasDescription {
		textW = max(textW, min(float32(210), finiteCeil32(m.MeasuredDescW)))
	}
	leading := nonNegFinite32(m.IconDefault)
	if m.HasAvatar {
		leading = 28
	}
	rowW := safeAdd32(safeAdd32(safeAdd32(menuRowPaddingX+menuPanelSlackX, leading), menuItemGap), textW)
	if m.HasFallbackIconBadge {
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, nonNegFinite32(m.FallbackIconBadgeW)))
	}
	if m.HasBadge {
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, nonNegFinite32(m.BadgeW)))
	}
	if m.HasValue {
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, finiteCeil32(m.MeasuredValueW)))
	}
	if m.HasShortcutHint {
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, finiteCeil32(m.MeasuredShortcutW)))
	}
	if m.HasChecked && m.Control == SubmenuControlSwitch {
		rowW = safeAdd32(rowW, menuItemGap+menuSwitchTrackW)
	} else if m.HasChecked && m.Control == SubmenuControlVisibility {
		rowW = safeAdd32(rowW, menuItemGap+menuVisibilityW)
	} else if (m.HasSelected && !m.HasChecked) || (m.HasChecked && m.HasAvatar) {
		rowW = safeAdd32(rowW, menuItemGap+menuTrailingMark)
	}
	if m.HasChildren || m.HasTrailingIcon {
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, nonNegFinite32(m.IconSmall)))
	}
	c.width = max(c.width, rowW)
}

// Finish clamps the accumulated submenu width into [160, 340] and returns it
// along with the aligned command prefix width.
func (c SubmenuWidthCalc) Finish() (width, prefixW float32) {
	return min(max(submenuPanelMinWidth, c.width), submenuPanelMaxWidth), c.prefixW
}

// ItemFit records one item's resolved inline width, visibility, and whether a
// pinned label compacted to icon-only.
type ItemFit struct {
	Width   float32
	Kept    bool
	Compact bool
}

// ItemFitInput supplies the measured width and collapse eligibility for one
// item before Partition runs.
type ItemFitInput struct {
	Width      float32
	Pinned     bool
	CanCompact bool
}

// GroupSpan locates one group's items within a Layout's flat item slice and
// tracks how many folded into overflow.
type GroupSpan struct {
	Start  int
	Count  int
	Folded int
}

// Kept returns the number of items in the group that remain inline.
func (g GroupSpan) Kept() int {
	return g.Count - g.Folded
}

// Layout stores the per-frame width-fitting and priority-collapse partition
// across toolbar groups, reusing bounded scratch storage for zero steady-state
// allocations.
type Layout struct {
	groups      []GroupSpan
	items       []ItemFit
	inputs      []ItemFitInput
	foldedTotal int
	maxWidth    float32
}

// reset clears the layout and releases oversized scratch slices back to the GC.
func (l *Layout) reset() {
	if cap(l.items) > maxRetainedItems {
		l.items = nil
		l.inputs = nil
	} else {
		l.items = l.items[:0]
		l.inputs = l.inputs[:0]
	}
	if cap(l.groups) > maxRetainedGroups {
		l.groups = nil
	} else {
		l.groups = l.groups[:0]
	}
	l.foldedTotal = 0
	l.maxWidth = 0
}

// Begin prepares the layout for a new build pass with groupCount groups and
// itemCount total items, shrinking retained buffers after oversized bursts.
func (l *Layout) Begin(groupCount, itemCount int) {
	if groupCount < 0 {
		groupCount = 0
	}
	if itemCount < 0 {
		itemCount = 0
	}
	if cap(l.items) > maxRetainedItems && itemCount < cap(l.items)/4 {
		l.items = nil
		l.inputs = nil
	}
	if cap(l.groups) > maxRetainedGroups && groupCount < cap(l.groups)/4 {
		l.groups = nil
	}
	if cap(l.groups) < groupCount {
		l.groups = make([]GroupSpan, 0, groupCount)
	} else {
		l.groups = l.groups[:0]
	}
	if cap(l.items) < itemCount {
		l.items = make([]ItemFit, 0, itemCount)
		l.inputs = make([]ItemFitInput, 0, itemCount)
	} else {
		l.items = l.items[:0]
		l.inputs = l.inputs[:0]
	}
	l.foldedTotal = 0
	l.maxWidth = 0
}

// BeginGroup registers the next source group starting at the current flat item
// offset.
func (l *Layout) BeginGroup(itemCount int) {
	if itemCount < 0 {
		itemCount = 0
	}
	l.groups = append(l.groups, GroupSpan{Start: len(l.items), Count: itemCount})
}

// AddItem appends one item's measured width and priority metadata in source order.
func (l *Layout) AddItem(in ItemFitInput) {
	in.Width = nonNegFinite32(in.Width)
	if in.Width > l.maxWidth {
		l.maxWidth = in.Width
	}
	l.items = append(l.items, ItemFit{Width: in.Width, Kept: true})
	l.inputs = append(l.inputs, in)
}

// GroupCount returns the number of registered source groups.
func (l *Layout) GroupCount() int {
	return len(l.groups)
}

// HasOverflow reports whether at least one item folded into the overflow menu.
func (l *Layout) HasOverflow() bool {
	return l.foldedTotal > 0
}

// Group returns the span metadata for group index gi.
func (l *Layout) Group(gi int) GroupSpan {
	return l.groups[gi]
}

// Item returns the resolved fit decision for flat item index flatIdx.
func (l *Layout) Item(flatIdx int) ItemFit {
	return l.items[flatIdx]
}

// widthBucket maps any positive finite float32 into one of 32 binary exponent
// buckets (8 exponent bits per bucket). Within a bucket values differ by at
// most 2^8, leaving 21 guard bits in float64 so folding or compacting extreme
// widths alongside small widths stays O(1) without catastrophic cancellation.
func widthBucket(w float32) int {
	return int((math.Float32bits(w)>>23)&0xff) >> 3
}

// Partition decides which items stay inline, which pinned labels compact to
// icon-only, and which items fold into overflow under budget and moreW.
// Items fold from the trailing end: unpinned items fold first, then pinned
// labels compact lazily via compactWidth, and finally compact pinned items fold
// if the toolbar still cannot fit alongside the overflow trigger.
func (l *Layout) Partition(budget, moreW float32, compactWidth func(groupIdx, itemIdx int) float32) {
	l.foldedTotal = 0
	totalItems := len(l.items)
	if totalItems == 0 {
		for gi := range l.groups {
			l.groups[gi].Count = 0
			l.groups[gi].Folded = 0
		}
		return
	}

	// Normalize group spans defensively against mismatched BeginGroup/AddItem counts
	// and reset fit state so repeated Partition calls on the same inputs stay idempotent.
	keptItems := 0
	keptGroups := 0
	var itemWidths float64
	var buckets [32]float64
	bucketsActive := l.maxWidth >= exactRecomputeThreshold

	for gi := range l.groups {
		g := &l.groups[gi]
		g.Folded = 0
		if g.Start > totalItems {
			g.Start = totalItems
		}
		if g.Start+g.Count > totalItems {
			g.Count = totalItems - g.Start
		}
		if g.Count > 0 {
			keptGroups++
			keptItems += g.Count
			for i := g.Start; i < g.Start+g.Count; i++ {
				w := nonNegFinite32(l.inputs[i].Width)
				l.items[i] = ItemFit{Width: w, Kept: true}
				if bucketsActive {
					if w > 0 {
						buckets[widthBucket(w)] += float64(w)
					}
				} else {
					itemWidths += float64(w)
				}
			}
		}
	}
	if keptItems == 0 {
		return
	}
	sumBuckets := func() float64 {
		var total float64
		for _, b := range buckets {
			total += b
		}
		return total
	}
	if bucketsActive {
		itemWidths = sumBuckets()
	}

	budget64 := float64(nonNegFinite32(budget))
	moreW64 := float64(nonNegFinite32(moreW))

	// Each adjacent pair takes an item gap. Crossing a nonempty group
	// boundary adds a divider and one extra gap, regardless of which groups
	// survived. Keep totals so folding each item costs constant time.
	rowWidth := func() float64 {
		return itemWidths +
			float64(max(0, keptItems-1))*float64(ItemGap) +
			float64(max(0, keptGroups-1))*float64(groupGap-ItemGap)
	}
	if rowWidth() <= budget64 {
		return
	}

	activateBuckets := func() {
		bucketsActive = true
		clear(buckets[:])
		for gi := range l.groups {
			g := l.groups[gi]
			for i := g.Start; i < g.Start+g.Count; i++ {
				if l.items[i].Kept && l.items[i].Width > 0 {
					buckets[widthBucket(l.items[i].Width)] += float64(l.items[i].Width)
				}
			}
		}
		itemWidths = sumBuckets()
	}

	drop := func(gi, flatIdx int) {
		prevW := l.items[flatIdx].Width
		l.groups[gi].Folded++
		l.foldedTotal++
		if l.groups[gi].Folded == l.groups[gi].Count {
			keptGroups--
		}
		l.items[flatIdx].Kept = false
		keptItems--
		if keptItems == 0 {
			itemWidths = 0
			if bucketsActive {
				clear(buckets[:])
			}
			return
		}
		if bucketsActive {
			if prevW > 0 {
				b := widthBucket(prevW)
				buckets[b] -= float64(prevW)
				if buckets[b] < 0 {
					buckets[b] = 0
				}
			}
			itemWidths = sumBuckets()
		} else {
			itemWidths -= float64(prevW)
			if itemWidths < 0 {
				itemWidths = 0
			}
		}
	}

	fitsMore := func() bool {
		width := rowWidth() + moreW64
		if keptItems > 0 {
			width += float64(ItemGap)
		}
		return width <= budget64
	}

	// Phase 1: Fold unpinned actions before compacting pinned labels.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if l.inputs[flatIdx].Pinned {
				continue
			}
			drop(gi, flatIdx)
			if fitsMore() {
				return
			}
		}
	}

	// Phase 2: Compact kept pinned labels lazily from the trailing end.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if !l.items[flatIdx].Kept || !l.inputs[flatIdx].CanCompact {
				continue
			}
			prevW := l.items[flatIdx].Width
			nextW := prevW
			if compactWidth != nil {
				nextW = nonNegFinite32(compactWidth(gi, ii))
			}
			l.items[flatIdx].Width = nextW
			l.items[flatIdx].Compact = true
			if !bucketsActive && nextW >= exactRecomputeThreshold {
				activateBuckets()
			} else if bucketsActive {
				if prevW > 0 {
					b := widthBucket(prevW)
					buckets[b] -= float64(prevW)
					if buckets[b] < 0 {
						buckets[b] = 0
					}
				}
				if nextW > 0 {
					buckets[widthBucket(nextW)] += float64(nextW)
				}
				itemWidths = sumBuckets()
			} else {
				itemWidths += float64(nextW) - float64(prevW)
				if itemWidths < 0 {
					itemWidths = 0
				}
			}
			// The trigger and its gap take space only after the first fold.
			if l.foldedTotal == 0 {
				if rowWidth() <= budget64 {
					return
				}
			} else if fitsMore() {
				return
			}
		}
	}

	// Phase 3: Even compact pinned actions may have to fold to leave room for More.
	for gi := len(l.groups) - 1; gi >= 0; gi-- {
		g := l.groups[gi]
		for ii := g.Count - 1; ii >= 0; ii-- {
			flatIdx := g.Start + ii
			if !l.items[flatIdx].Kept {
				continue
			}
			drop(gi, flatIdx)
			if fitsMore() {
				return
			}
		}
	}
}

// GroupSeparatorTracker prunes empty groups and emits a separator only between
// adjacent non-empty groups (never leading, trailing, or consecutive).
type GroupSeparatorTracker struct {
	shown int
}

// Next advances the tracker for one group. When nonEmpty is true, show is true,
// separator is true iff an earlier non-empty group was shown, and index is the
// 0-based visible group ordinal.
func (t *GroupSeparatorTracker) Next(nonEmpty bool) (show, separator bool, index int) {
	if !nonEmpty {
		return false, false, 0
	}
	index = t.shown
	t.shown++
	return true, index > 0, index
}
