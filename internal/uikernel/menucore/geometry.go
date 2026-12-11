package menucore

import (
	"math"
	"math/bits"
)

const (
	defaultPanelWidth    float32 = 280
	defaultMaxHeight     float32 = 360
	panelEdgeMargin      float32 = 12
	panelAnchorGap       float32 = 4
	panelMinWidthCap     float32 = 120
	verticalFlipFloor    float32 = 96
	nestedSubmenuGutter  float32 = 48
	horizontalEdgeMargin float32 = 2 * panelEdgeMargin
)

// Rect describes an axis-aligned rectangle in device-independent pixels.
type Rect struct {
	X, Y, W, H float32
}

// Placement selects the preferred popup side and alignment relative to a
// trigger. Start/End follow layout direction.
type Placement uint8

const (
	// PlacementBelowStart opens below the trigger aligned to its start edge.
	PlacementBelowStart Placement = iota
	// PlacementBelowEnd opens below the trigger aligned to its end edge.
	PlacementBelowEnd
	// PlacementAboveStart opens above the trigger aligned to its start edge.
	PlacementAboveStart
	// PlacementAboveEnd opens above the trigger aligned to its end edge.
	PlacementAboveEnd
	// PlacementAfter opens beside the trigger on its trailing side.
	PlacementAfter
	// PlacementBefore opens beside the trigger on its leading side.
	PlacementBefore
)

// Anchor identifies a corner or edge attachment point on a trigger or panel.
type Anchor uint8

const (
	// AnchorNone indicates an unattached or unrecognized anchor.
	AnchorNone Anchor = iota
	// AnchorBottomStart attaches to the bottom-start corner.
	AnchorBottomStart
	// AnchorBottomEnd attaches to the bottom-end corner.
	AnchorBottomEnd
	// AnchorTopStart attaches to the top-start corner.
	AnchorTopStart
	// AnchorTopEnd attaches to the top-end corner.
	AnchorTopEnd
	// AnchorStart attaches to the leading edge.
	AnchorStart
	// AnchorEnd attaches to the trailing edge.
	AnchorEnd
)

// Margins encodes the attachment offset applied to a menu popup panel.
// Start/End margins are direction-aware (LTR/RTL); Top/Right/Bottom/Left are
// physical edge margins.
type Margins struct {
	Top, Right, Bottom, Left float32
	Start, End               float32
}

// AttachSpec describes a popup's attachment anchors and gap/side margins.
type AttachSpec struct {
	At, Self Anchor
	Margins  Margins
}

func isFinite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func finiteOrZero(v float32) float32 {
	if !isFinite(v) {
		return 0
	}
	return v
}

func nonNegFinite(v float32) float32 {
	if !isFinite(v) || v <= 0 {
		return 0
	}
	return v
}

func saturateFloat32(v float64) float32 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= math.MaxFloat32 {
		return math.MaxFloat32
	}
	return float32(v)
}

func sanitizeRect(r Rect) Rect {
	return Rect{
		X: finiteOrZero(r.X),
		Y: finiteOrZero(r.Y),
		W: finiteOrZero(r.W),
		H: finiteOrZero(r.H),
	}
}

func isFiniteRect(r Rect) bool {
	return isFinite(r.X) && isFinite(r.Y) && isFinite(r.W) && isFinite(r.H)
}

func anchorAxis(at, self Anchor) uint8 {
	switch {
	case (at == AnchorBottomStart || at == AnchorBottomEnd) && (self == AnchorTopStart || self == AnchorTopEnd),
		(at == AnchorTopStart || at == AnchorTopEnd) && (self == AnchorBottomStart || self == AnchorBottomEnd):
		return 1
	case (at == AnchorTopEnd && self == AnchorTopStart) || (at == AnchorTopStart && self == AnchorTopEnd):
		return 2
	default:
		return 0
	}
}

// AnchorMemory tracks requested vs post-layout placed anchors across frames.
// Native parts and callers request anchors on build; on subsequent frames
// AttachedAnchors returns last frame's placed (possibly flipped) anchors when
// the requested AttachTo did not change, or the new requested anchors when
// AttachTo changed. Comparing against last frame's post-layout placed anchors
// keeps the 4 DIP gap across native flips while letting explicit same-axis
// placement changes update the gap immediately.
type AnchorMemory struct {
	set                  bool
	askedAt, askedSelf   Anchor
	placedAt, placedSelf Anchor
	hasPlaced            bool
}

// Resolve reconciles the current build's readback anchors against the last
// post-layout placed anchors and returns the effective anchors for gap sizing.
func (m *AnchorMemory) Resolve(at, self Anchor) (resolvedAt, resolvedSelf Anchor) {
	axis := anchorAxis(at, self)
	readbackMatchesPlaced := m.hasPlaced && at == m.placedAt && self == m.placedSelf
	if !m.set || axis == 0 || anchorAxis(m.askedAt, m.askedSelf) != axis || !readbackMatchesPlaced {
		m.askedAt, m.askedSelf = at, self
		m.set = axis != 0
		m.hasPlaced = false
		return at, self
	}
	return m.askedAt, m.askedSelf
}

// RecordPlaced stores the post-layout anchors observed during paint so the
// next build can distinguish native edge flips from caller placement changes.
func (m *AnchorMemory) RecordPlaced(at, self Anchor) {
	m.placedAt, m.placedSelf = at, self
	m.hasPlaced = true
}

// PanelGap computes the 4 DIP separation margin for an attached menu panel.
func PanelGap(at, self Anchor) Margins {
	switch {
	case (at == AnchorBottomStart || at == AnchorBottomEnd) && (self == AnchorTopStart || self == AnchorTopEnd):
		return Margins{Top: panelAnchorGap}
	case (at == AnchorTopStart || at == AnchorTopEnd) && (self == AnchorBottomStart || self == AnchorBottomEnd):
		return Margins{Bottom: panelAnchorGap}
	case at == AnchorTopEnd && self == AnchorTopStart:
		return Margins{Start: panelAnchorGap}
	case at == AnchorTopStart && self == AnchorTopEnd:
		return Margins{End: panelAnchorGap}
	default:
		return Margins{}
	}
}

func placementAnchors(p Placement) (Anchor, Anchor) {
	switch p {
	case PlacementBelowEnd:
		return AnchorBottomEnd, AnchorTopEnd
	case PlacementAboveStart:
		return AnchorTopStart, AnchorBottomStart
	case PlacementAboveEnd:
		return AnchorTopEnd, AnchorBottomEnd
	default:
		return AnchorBottomStart, AnchorTopStart
	}
}

// MenuAttachment computes the anchors and margins for a button-anchored menu.
// Equal edge anchors plus the panel width place side menus beside the trigger
// while retaining native flip-and-shift on that axis; opposite side anchors
// only flip in native layout and can overflow when neither side fits,
// especially after window resize.
func MenuAttachment(p Placement, width float32) AttachSpec {
	w := nonNegFinite(width)
	switch p {
	case PlacementAfter:
		return AttachSpec{
			At:      AnchorEnd,
			Self:    AnchorEnd,
			Margins: Margins{Start: saturateFloat32(float64(w) + float64(panelAnchorGap))},
		}
	case PlacementBefore:
		return AttachSpec{
			At:      AnchorStart,
			Self:    AnchorStart,
			Margins: Margins{End: saturateFloat32(float64(w) + float64(panelAnchorGap))},
		}
	default:
		at, self := placementAnchors(p)
		return AttachSpec{
			At:      at,
			Self:    self,
			Margins: PanelGap(at, self),
		}
	}
}

// SubmenuAttachment computes the equal-edge attachment for a nested submenu
// panel so native positioning can shift the panel when neither side of the
// parent item has enough room.
func SubmenuAttachment(width, gap float32) AttachSpec {
	return AttachSpec{
		At:      AnchorTopEnd,
		Self:    AnchorTopEnd,
		Margins: Margins{Start: saturateFloat32(float64(nonNegFinite(width)) + float64(nonNegFinite(gap)))},
	}
}

// PopupTrack records the viewport size and trigger rectangle across builds to
// detect geometry changes that require a follow-up invalidation pass.
type PopupTrack struct {
	size   [2]float32
	bounds Rect
}

// Update compares the sanitized viewport size and trigger bounds against the
// last observed geometry and reports whether they changed.
func (t *PopupTrack) Update(viewportW, viewportH float32, bounds Rect) bool {
	nextSize := [2]float32{finiteOrZero(viewportW), finiteOrZero(viewportH)}
	nextBounds := sanitizeRect(bounds)
	if t.size != nextSize || t.bounds != nextBounds {
		t.size = nextSize
		t.bounds = nextBounds
		return true
	}
	return false
}

func verticalRoom(viewportH float32, anchor Rect, edge, gap float32) (above, below float32) {
	vh := float64(nonNegFinite(viewportH))
	above = saturateFloat32(float64(anchor.Y) - float64(edge) - float64(gap))
	below = saturateFloat32(vh - float64(anchor.Y) - float64(anchor.H) - float64(edge) - float64(gap))
	return above, below
}

// PopupMaxHeight computes the maximum height for a dropdown or context menu
// popup within viewportH, clamping to edge margins and flipping between above
// and below the trigger when the preferred side has fewer than 96 DIP.
func PopupMaxHeight(viewportH float32, anchor Rect, isButton bool, p Placement, requested float32) float32 {
	vh := nonNegFinite(viewportH)
	if !isFinite(requested) || requested <= 0 {
		requested = defaultMaxHeight
	}
	maxPanel := max(float32(0), vh-horizontalEdgeMargin)
	if !isButton || p == PlacementAfter || p == PlacementBefore {
		return min(requested, maxPanel)
	}
	if !isFiniteRect(anchor) || (anchor.W <= 0 && anchor.H <= 0) {
		return min(requested, maxPanel)
	}
	up, down := verticalRoom(vh, anchor, panelEdgeMargin, panelAnchorGap)
	var avail float32
	switch p {
	case PlacementAboveStart, PlacementAboveEnd:
		if up >= verticalFlipFloor || up >= down {
			avail = up
		} else {
			avail = down
		}
	default:
		if down >= verticalFlipFloor || down >= up {
			avail = down
		} else {
			avail = up
		}
	}
	return min(requested, maxPanel, avail)
}

// PanelWidthWithFloor clamps a menu panel's width to viewportW while keeping
// adjacent native submenu levels narrow enough to fit together and honoring an
// optional minimum width floor (such as full leading commands).
func PanelWidthWithFloor(viewportW, width, minFloor float32, nested bool) float32 {
	vw := nonNegFinite(viewportW)
	if !isFinite(width) || width <= 0 {
		width = defaultPanelWidth
	}
	floor := nonNegFinite(minFloor)
	if nested {
		half := max(float32(0), (vw-nestedSubmenuGutter)/2)
		width = min(width, max(half, floor))
	}
	return min(width, max(float32(0), vw-horizontalEdgeMargin))
}

// StylePanelWidthLimits returns the default min and max width caps for
// StyleMenuPanel so short menus fit content between 120 and 280 DIP while
// narrow windows reserve half the viewport for a sibling submenu.
func StylePanelWidthLimits(viewportW float32) (minW, maxW float32) {
	vw := nonNegFinite(viewportW)
	limit := max(float32(0), min(defaultPanelWidth, (vw-nestedSubmenuGutter)/2))
	return min(panelMinWidthCap, limit), limit
}

// ClampPopupBounds clamps explicit width and height limits against viewport
// edge margins. A non-positive or non-finite width keeps clampedW at 0 so
// simple vertical menus continue to auto-fit content.
func ClampPopupBounds(viewportW, viewportH, width, height float32) (clampedW, minW, maxH float32) {
	vw := nonNegFinite(viewportW)
	vh := nonNegFinite(viewportH)
	maxH = min(nonNegFinite(height), max(float32(0), vh-horizontalEdgeMargin))
	if isFinite(width) && width > 0 {
		clampedW = min(width, max(float32(0), vw-horizontalEdgeMargin))
		minW = min(panelMinWidthCap, clampedW)
	}
	return clampedW, minW, maxH
}

// ActionMenuMaxHeight resolves ActionMenu's max-height budget, falling back to
// the viewport-constrained panel height when requested is non-positive or non-finite.
func ActionMenuMaxHeight(viewportH, requested float32) float32 {
	maxPanel := max(float32(0), nonNegFinite(viewportH)-horizontalEdgeMargin)
	if !isFinite(requested) || requested <= 0 {
		return maxPanel
	}
	return requested
}

// ActionMenuEstimatedHeight estimates the vertical height of an ActionMenu
// panel to decide whether a button-triggered panel should flip beside the
// trigger (PlacementAfter) when neither vertical side fits.
func ActionMenuEstimatedHeight(hasTitle, hasDetail, armed, hasOutcome bool, sectionMask uint8, itemCount, reasonCount int) float32 {
	h := 14.0 // panel top/bottom padding + border
	if hasTitle || hasDetail {
		if hasTitle && hasDetail {
			h += 76
		} else {
			h += 56
		}
	}
	sections := bits.OnesCount8(sectionMask & ((1 << ActionSectionCount) - 1))
	if itemCount > 0 {
		h += float64(itemCount) * 36
	}
	if reasonCount > 0 {
		h += float64(reasonCount) * 24
	}
	if sections > 1 {
		h += float64(sections-1) * 13
	}
	if armed {
		h += 36
	}
	if hasOutcome {
		h += 36
	}
	return saturateFloat32(h)
}

// ShouldAttachActionMenuAfter reports whether a button-triggered ActionMenu
// lacks enough vertical room above or below its trigger and should attach
// beside it with PlacementAfter.
func ShouldAttachActionMenuAfter(viewportH float32, anchor Rect, requestedMaxH, estH float32) bool {
	if !isFiniteRect(anchor) || (anchor.W <= 0 && anchor.H <= 0) {
		return false
	}
	vh := nonNegFinite(viewportH)
	maxPanel := max(float32(0), vh-horizontalEdgeMargin)
	capH := min(ActionMenuMaxHeight(vh, requestedMaxH), maxPanel)
	up, down := verticalRoom(vh, anchor, panelEdgeMargin, panelAnchorGap)
	return min(nonNegFinite(estH), capH) > max(up, down)
}
