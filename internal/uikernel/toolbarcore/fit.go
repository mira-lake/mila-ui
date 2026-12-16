package toolbarcore

import (
	"math"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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

func safeAdd32(a, b float32) float32 {
	return kernelbase.FiniteAdd32(kernelbase.ClampNonNeg32(a), kernelbase.ClampNonNeg32(b))
}

func safeSubNonNeg32(a, b float32) float32 {
	a, b = kernelbase.ClampNonNeg32(a), kernelbase.ClampNonNeg32(b)
	if a <= b {
		return 0
	}
	return kernelbase.ClampNonNeg32(kernelbase.FiniteSub32(a, b))
}

func finiteCeil32(v float32) float32 {
	v = kernelbase.ClampNonNeg32(v)
	if v == 0 {
		return 0
	}
	return kernelbase.ClampNonNeg32(kernelbase.Saturate32(math.Ceil(float64(v))))
}

// SanitizePositiveWidth returns width if it is finite and strictly positive,
// otherwise 0.
func SanitizePositiveWidth(width float32) float32 {
	return kernelbase.ClampNonNeg32(width)
}

// NormalizeFontSize returns fontSize when finite and positive, falling back to
// fallback when zero, negative, NaN, or infinite.
func NormalizeFontSize(fontSize, fallback float32) float32 {
	return kernelbase.PosFiniteOrDefault32(fontSize, kernelbase.ClampNonNeg32(fallback))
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
		bw := kernelbase.ClampNonNeg32(m.BorderWidth)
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
	h := kernelbase.ClampNonNeg32(m.Height)
	if m.IconOnly {
		return h
	}
	pad := kernelbase.ClampNonNeg32(m.PadX)
	gap := kernelbase.ClampNonNeg32(m.Gap)

	parts := 0
	contentW := float32(0)
	addPart := func(w float32) {
		w = kernelbase.ClampNonNeg32(w)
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
	return kernelbase.ClampPopupWidth(width, windowW, viewportEdgeMargin)
}

// PopupMaxHeight resolves the popup maximum height, applying the 360 DIP
// default when requestedMaxH is non-positive or non-finite and clamping
// against the viewport height minus viewport margins.
func PopupMaxHeight(requestedMaxH, windowH float32) float32 {
	return kernelbase.PopupMaxHeight(requestedMaxH, windowH, defaultMenuMaxHeight, viewportEdgeMargin)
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
	if !kernelbase.PosFinite32(explicitW) {
		return 0, false
	}
	return ClampPopupWidth(explicitW, windowW), true
}

// AddRow folds one overflow item's measured parts into the panel width estimate.
func (c *OverflowWidthCalc) AddRow(m OverflowRowMetrics) {
	// Panel border (2) + panel horizontal padding (12) + row horizontal padding (20).
	const overflowRowChromeX float32 = 34
	iconDefault := kernelbase.ClampNonNeg32(m.IconDefault)
	iconSmall := kernelbase.ClampNonNeg32(m.IconSmall)
	spaceInline := kernelbase.ClampNonNeg32(m.SpaceInline)

	rowW := overflowRowChromeX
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
		if bw := kernelbase.ClampNonNeg32(m.TrailingBadgeW); bw > 0 {
			rowW = safeAdd32(rowW, safeAdd32(bw, spaceInline))
		}
	}
	if m.HasFallbackIconBadge {
		if bw := kernelbase.ClampNonNeg32(m.FallbackIconBadgeW); bw > 0 {
			rowW = safeAdd32(rowW, safeAdd32(bw, spaceInline))
		}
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
	if !kernelbase.PosFinite32(explicitW) {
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
	leading := kernelbase.ClampNonNeg32(m.IconDefault)
	if m.HasAvatar {
		leading = 28
	}
	rowW := safeAdd32(safeAdd32(safeAdd32(menuRowPaddingX+menuPanelSlackX, leading), menuItemGap), textW)
	if m.HasFallbackIconBadge {
		if bw := kernelbase.ClampNonNeg32(m.FallbackIconBadgeW); bw > 0 {
			rowW = safeAdd32(rowW, safeAdd32(menuItemGap, bw))
		}
	}
	if m.HasBadge {
		if bw := kernelbase.ClampNonNeg32(m.BadgeW); bw > 0 {
			rowW = safeAdd32(rowW, safeAdd32(menuItemGap, bw))
		}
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
		rowW = safeAdd32(rowW, safeAdd32(menuItemGap, kernelbase.ClampNonNeg32(m.IconSmall)))
	}
	c.width = max(c.width, rowW)
}

// Finish clamps the accumulated submenu width into [160, 340] and returns it
// along with the aligned command prefix width.
func (c SubmenuWidthCalc) Finish() (width, prefixW float32) {
	return min(max(submenuPanelMinWidth, c.width), submenuPanelMaxWidth), c.prefixW
}
