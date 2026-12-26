package menucore

import (
	"math/bits"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	defaultPanelWidth   float32 = 280
	defaultMaxHeight    float32 = 360
	panelEdgeMargin     float32 = 12
	panelAnchorGap      float32 = 4
	panelMinWidthCap    float32 = 120
	verticalFlipFloor   float32 = 96
	nestedSubmenuGutter float32 = 48
	totalEdgeMargin     float32 = 2 * panelEdgeMargin
)

// Rect describes an axis-aligned rectangle in device-independent pixels.
type Rect = kernelbase.Rect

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

func saturateNonNeg32(v float64) float32 {
	if v <= 0 {
		return 0
	}
	return kernelbase.Saturate32(v)
}

func verticalRoom(viewportH float32, anchor Rect, edge, gap float32) (above, below float32) {
	vh := float64(kernelbase.ClampNonNeg32(viewportH))
	above = saturateNonNeg32(float64(anchor.Y) - float64(edge) - float64(gap))
	below = saturateNonNeg32(vh - float64(anchor.Y) - float64(anchor.H) - float64(edge) - float64(gap))
	return above, below
}

// PopupMaxHeight computes the maximum height for a dropdown or context menu
// popup within viewportH, clamping to edge margins and flipping between above
// and below the trigger when the preferred side has fewer than 96 DIP.
func PopupMaxHeight(viewportH float32, anchor Rect, isButton bool, p Placement, requested float32) float32 {
	base := kernelbase.PopupMaxHeight(requested, viewportH, defaultMaxHeight, totalEdgeMargin)
	if !isButton || p == PlacementAfter || p == PlacementBefore {
		return base
	}
	if !kernelbase.IsFiniteRect(anchor) || (anchor.W <= 0 && anchor.H <= 0) {
		return base
	}
	up, down := verticalRoom(viewportH, anchor, panelEdgeMargin, panelAnchorGap)
	// Respect the native layer's float32 rounding at the flip boundary.
	up = min(up, saturateNonNeg32(float64(anchor.Y-panelAnchorGap-panelEdgeMargin)))
	down = min(down, saturateNonNeg32(float64(viewportH-panelEdgeMargin-(anchor.Y+anchor.H+panelAnchorGap))))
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
	return min(base, avail)
}

// PanelWidthWithFloor clamps a menu panel's width to viewportW while keeping
// adjacent native submenu levels narrow enough to fit together and allowing
// minFloor to relax the nested half-width cap without enlarging width.
func PanelWidthWithFloor(viewportW, width, minFloor float32, nested bool) float32 {
	vw := kernelbase.ClampNonNeg32(viewportW)
	width = kernelbase.PosFiniteOrDefault32(width, defaultPanelWidth)
	floor := kernelbase.ClampNonNeg32(minFloor)
	if nested {
		half := max(float32(0), (vw-nestedSubmenuGutter)/2)
		width = min(width, max(half, floor))
	}
	return kernelbase.ClampPopupWidth(width, vw, totalEdgeMargin)
}

// StylePanelWidthLimits returns the default min and max width caps for
// StyleMenuPanel so short menus fit content between 120 and 280 DIP while
// narrow windows reserve half the viewport for a sibling submenu.
func StylePanelWidthLimits(viewportW float32) (minW, maxW float32) {
	vw := kernelbase.ClampNonNeg32(viewportW)
	limit := max(float32(0), min(defaultPanelWidth, (vw-nestedSubmenuGutter)/2))
	return min(panelMinWidthCap, limit), limit
}

// ClampPopupBounds clamps explicit width and height limits against viewport
// edge margins. A non-positive or non-finite width keeps clampedW at 0 so
// simple vertical menus continue to auto-fit content.
func ClampPopupBounds(viewportW, viewportH, width, height float32) (clampedW, minW, maxH float32) {
	maxH = kernelbase.PopupMaxHeight(height, viewportH, 0, totalEdgeMargin)
	if kernelbase.PosFinite32(width) {
		clampedW = kernelbase.ClampPopupWidth(width, viewportW, totalEdgeMargin)
		minW = min(panelMinWidthCap, clampedW)
	}
	return clampedW, minW, maxH
}

// ActionMenuMaxHeight resolves ActionMenu's max-height budget, falling back to
// the viewport-constrained panel height when requested is non-positive or non-finite.
// Explicit requests are capped separately by ClampPopupBounds.
func ActionMenuMaxHeight(viewportH, requested float32) float32 {
	maxPanel := max(float32(0), kernelbase.ClampNonNeg32(viewportH)-totalEdgeMargin)
	if !kernelbase.PosFinite32(requested) {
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
	return saturateNonNeg32(h)
}

// ShouldAttachActionMenuAfter reports whether a button-triggered ActionMenu
// lacks enough vertical room above or below its trigger and should attach
// beside it with PlacementAfter.
func ShouldAttachActionMenuAfter(viewportH float32, anchor Rect, requestedMaxH, estH float32) bool {
	if !kernelbase.IsFiniteRect(anchor) || (anchor.W <= 0 && anchor.H <= 0) {
		return false
	}
	vh := kernelbase.ClampNonNeg32(viewportH)
	maxPanel := max(float32(0), vh-totalEdgeMargin)
	capH := min(ActionMenuMaxHeight(vh, requestedMaxH), maxPanel)
	up, down := verticalRoom(vh, anchor, panelEdgeMargin, panelAnchorGap)
	return min(kernelbase.ClampNonNeg32(estH), capH) > max(up, down)
}
