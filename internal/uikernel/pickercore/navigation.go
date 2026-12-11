package pickercore

import "math"

// NavAction identifies a keyboard navigation command across flat picker rows.
type NavAction uint8

const (
	// NavNext moves highlight forward to the next enabled option.
	NavNext NavAction = iota
	// NavPrev moves highlight backward to the previous enabled option.
	NavPrev
	// NavFirst jumps highlight to the first enabled option.
	NavFirst
	// NavLast jumps highlight to the last enabled option.
	NavLast
	// NavPageDown advances highlight by one page, landing on an enabled option.
	NavPageDown
	// NavPageUp retreats highlight by one page, landing on an enabled option.
	NavPageUp
)

// Placement specifies the preferred side and edge alignment for an anchored
// picker popup.
type Placement uint8

const (
	// PlacementAuto chooses whichever vertical side offers more room.
	PlacementAuto Placement = iota
	// PlacementBelowStart anchors below the trigger aligned to its leading edge.
	PlacementBelowStart
	// PlacementBelowEnd anchors below the trigger aligned to its trailing edge.
	PlacementBelowEnd
	// PlacementAboveStart anchors above the trigger aligned to its leading edge.
	PlacementAboveStart
	// PlacementAboveEnd anchors above the trigger aligned to its trailing edge.
	PlacementAboveEnd
)

// FirstEnabledIndex returns the position within indices of the first enabled
// option in catalog, or -1 if none exists.
func FirstEnabledIndex(catalog OptionCatalog, indices []int) int {
	if catalog == nil {
		return -1
	}
	for i, idx := range indices {
		if !catalog.OptionAt(idx).Disabled {
			return i
		}
	}
	return -1
}

// FirstEnabledID returns the ID of the first enabled option in indices, or ""
// if none exists.
func FirstEnabledID(catalog OptionCatalog, indices []int) string {
	if i := FirstEnabledIndex(catalog, indices); i >= 0 {
		return catalog.OptionAt(indices[i]).ID
	}
	return ""
}

// IndexByEnabledID returns the position within indices whose option matches id
// and is enabled, or -1 if absent or disabled.
func IndexByEnabledID(catalog OptionCatalog, indices []int, id string) int {
	if catalog == nil || id == "" {
		return -1
	}
	for i, idx := range indices {
		opt := catalog.OptionAt(idx)
		if opt.ID == id && !opt.Disabled {
			return i
		}
	}
	return -1
}

// InitialHighlightID picks the initial highlighted ID when opening a searchable
// popup: it prefers selectedID when non-empty, matching q, and enabled;
// otherwise it falls back to the first matching enabled option.
func InitialHighlightID(catalog OptionCatalog, unique []int, selectedID string, q Query) string {
	if catalog == nil {
		return ""
	}
	first := ""
	for _, idx := range unique {
		opt := catalog.OptionAt(idx)
		if !q.MatchOption(opt) || opt.Disabled {
			continue
		}
		if first == "" {
			first = opt.ID
		}
		if selectedID != "" && opt.ID == selectedID {
			return opt.ID
		}
	}
	return first
}

// StepHighlight advances from by delta (+1 or -1) within indices, skipping
// disabled options. When from < 0, delta > 0 starts from index 0 and delta < 0
// starts from the end. Returns from when no enabled option exists in that
// direction, or -1 when indices is empty.
func StepHighlight(catalog OptionCatalog, indices []int, from, delta int) int {
	if catalog == nil || len(indices) == 0 || delta == 0 {
		if len(indices) == 0 {
			return -1
		}
		return from
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	start := from + step
	if from < 0 {
		if step > 0 {
			start = 0
		} else {
			start = len(indices) - 1
		}
	}
	for i := start; i >= 0 && i < len(indices); i += step {
		if !catalog.OptionAt(indices[i]).Disabled {
			return i
		}
	}
	return from
}

// StepHighlightRepeat applies steps single-row highlight steps in sequence
// (positive steps advance forward; negative steps move backward).
func StepHighlightRepeat(catalog OptionCatalog, indices []int, from, steps int) int {
	if steps == 0 {
		return from
	}
	delta := 1
	count := steps
	if count < 0 {
		delta, count = -1, -count
	}
	cur := from
	for range count {
		next := StepHighlight(catalog, indices, cur, delta)
		if next < 0 || next == cur {
			break
		}
		cur = next
	}
	return cur
}

// NavigateHighlight applies action to the active position within indices,
// skipping disabled options. pageSize controls the stride for NavPageDown and
// NavPageUp (clamped to at least 1).
func NavigateHighlight(catalog OptionCatalog, indices []int, from int, action NavAction, pageSize int) int {
	if catalog == nil || len(indices) == 0 {
		return -1
	}
	if pageSize < 1 {
		pageSize = 1
	}
	switch action {
	case NavNext:
		return StepHighlight(catalog, indices, from, 1)
	case NavPrev:
		return StepHighlight(catalog, indices, from, -1)
	case NavFirst:
		return FirstEnabledIndex(catalog, indices)
	case NavLast:
		for i := len(indices) - 1; i >= 0; i-- {
			if !catalog.OptionAt(indices[i]).Disabled {
				return i
			}
		}
		return -1
	case NavPageDown:
		if from < 0 {
			return FirstEnabledIndex(catalog, indices)
		}
		target := min(len(indices)-1, from+pageSize)
		for i := target; i > from; i-- {
			if !catalog.OptionAt(indices[i]).Disabled {
				return i
			}
		}
		return StepHighlight(catalog, indices, from, 1)
	case NavPageUp:
		if from < 0 {
			return NavigateHighlight(catalog, indices, -1, NavLast, pageSize)
		}
		target := max(0, from-pageSize)
		for i := target; i < from; i++ {
			if !catalog.OptionAt(indices[i]).Disabled {
				return i
			}
		}
		return StepHighlight(catalog, indices, from, -1)
	default:
		return from
	}
}

// PointerMoved reports whether (x, y) differs from (prevX, prevY) by more than
// tolerance on either axis.
func PointerMoved(x, y, prevX, prevY float32, tolerance float64) bool {
	if tolerance <= 0 {
		return x != prevX || y != prevY
	}
	return math.Abs(float64(x-prevX)) > tolerance || math.Abs(float64(y-prevY)) > tolerance
}

func finiteOrZero(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0
	}
	return v
}

// PopupRoom computes the inner scrollable viewport height available for an
// anchored picker popup inside viewportH, honoring edge insets, anchor gap,
// panel chrome, preferred placement side, and maxHeight.
func PopupRoom(viewportH, anchorY, anchorW, anchorH, pad, border, edge, gap, maxHeight float32, placement Placement) float32 {
	const verticalFlipThreshold float32 = 80
	viewportH = finiteOrZero(viewportH)
	anchorY = finiteOrZero(anchorY)
	anchorW = finiteOrZero(anchorW)
	anchorH = finiteOrZero(anchorH)
	pad = finiteOrZero(pad)
	border = finiteOrZero(border)
	edge = finiteOrZero(edge)
	gap = finiteOrZero(gap)
	maxHeight = finiteOrZero(maxHeight)

	chrome := 2 * (pad + border)
	maxPanel := max(float32(0), viewportH-2*edge)
	var panelAvail float32
	if anchorW <= 0 && anchorH <= 0 {
		panelAvail = maxPanel
	} else {
		up := max(float32(0), anchorY-edge-gap)
		down := max(float32(0), viewportH-anchorY-anchorH-edge-gap)
		switch placement {
		case PlacementAboveStart, PlacementAboveEnd:
			if up >= verticalFlipThreshold || up >= down {
				panelAvail = up
			} else {
				panelAvail = down
			}
		case PlacementBelowStart, PlacementBelowEnd:
			if down >= verticalFlipThreshold || down >= up {
				panelAvail = down
			} else {
				panelAvail = up
			}
		default:
			panelAvail = max(up, down)
		}
		panelAvail = min(maxPanel, panelAvail)
	}
	return max(float32(1), min(maxHeight, max(float32(0), panelAvail-chrome)))
}

// PopupWidth computes the clamped floating panel width for a picker popup.
func PopupWidth(viewportW, anchorW, explicitWidth, minWidth, edge float32) float32 {
	viewportW = finiteOrZero(viewportW)
	anchorW = finiteOrZero(anchorW)
	explicitWidth = finiteOrZero(explicitWidth)
	minWidth = finiteOrZero(minWidth)
	edge = finiteOrZero(edge)

	avail := max(float32(80), viewportW-2*edge)
	if explicitWidth > 0 {
		return min(explicitWidth, avail)
	}
	return min(max(minWidth, anchorW), avail)
}

// TreePopupRoom computes the inner vertical height available for a tree picker
// popup anchored at (anchorY, anchorH) inside viewportH.
func TreePopupRoom(viewportH, anchorY, anchorH, edge, gap, pad, border, maxHeight float32) float32 {
	viewportH = finiteOrZero(viewportH)
	anchorY = finiteOrZero(anchorY)
	anchorH = finiteOrZero(anchorH)
	inset := edge + gap + 2*(pad+border)
	return max(float32(1), min(maxHeight, max(anchorY, viewportH-anchorY-anchorH)-inset))
}

// TreeMultiTagHeight returns the vertical height needed to fit rows of
// selected-value chips without clipping through a partial row.
func TreeMultiTagHeight(rows int, chipHeight, tagGap, tagPad float32) float32 {
	if rows <= 0 {
		return 0
	}
	return float32(rows)*chipHeight + float32(rows-1)*tagGap + 2*tagPad
}

// TreeMultiPopupBudget computes the selected-tag viewport cap and whether both
// the tag strip and at least one full tree row fit inside room.
func TreeMultiPopupBudget(selectedCount int, room, rowMinHeight, chipHeight, tagGap, tagPad, regionGap, borderWidth float32) (maxTagHeight float32, fitsBoth bool) {
	if selectedCount <= 0 {
		return 0, false
	}
	separator := 2*regionGap + borderWidth
	maxTagHeight = TreeMultiTagHeight(2, chipHeight, tagGap, tagPad)
	if selectedCount == 1 || maxTagHeight+separator+rowMinHeight > room {
		maxTagHeight = TreeMultiTagHeight(1, chipHeight, tagGap, tagPad)
	}
	fitsBoth = maxTagHeight+separator+rowMinHeight <= room
	return maxTagHeight, fitsBoth
}
