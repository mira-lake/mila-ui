package messagenavcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// SummaryKind classifies which status summary Navigator displays in its
// directory header.
type SummaryKind uint8

const (
	// SummaryFull displays indexed, total, and saved turn counts.
	SummaryFull SummaryKind = iota
	// SummaryIndexed displays only the indexed turn count when totals are unknown.
	SummaryIndexed
	// SummaryPartial indicates an incomplete local turn index.
	SummaryPartial
	// SummaryRefreshing indicates a host refresh is in progress.
	SummaryRefreshing
	// SummaryError displays a host-supplied error string verbatim.
	SummaryError
)

// SummarySpec describes the resolved header summary state for Navigator.
type SummarySpec struct {
	Kind       SummaryKind
	ErrorText  string
	Indexed    int
	TotalTurns int
	SavedTurns int
}

// ResolveSummary selects the highest-priority header summary according to
// Error > Refreshing > Incomplete > unknown totals > full index.
func ResolveSummary(indexed, totalTurns, savedTurns int, incomplete, refreshing bool, errText string) SummarySpec {
	spec := SummarySpec{
		Kind:       SummaryFull,
		Indexed:    indexed,
		TotalTurns: totalTurns,
		SavedTurns: savedTurns,
	}
	if totalTurns < 0 || savedTurns < 0 {
		spec.Kind = SummaryIndexed
	}
	if incomplete {
		spec.Kind = SummaryPartial
	}
	if refreshing {
		spec.Kind = SummaryRefreshing
	}
	if errText != "" {
		spec.Kind = SummaryError
		spec.ErrorText = errText
	}
	return spec
}

// NavigatorState holds the UI-independent open/focus lifecycle, local fallback
// preferences, and reusable reverted-history index scratch for Navigator.
type NavigatorState struct {
	WasOpen        bool
	ReturnFocus    bool
	FallbackPrefs  Prefs
	historyIndices []int
}

// Retire clears open/focus tracking and cached history filter indices on
// unmount or anchor retirement.
func (s *NavigatorState) Retire(open *bool) {
	if open != nil {
		*open = false
	}
	s.WasOpen = false
	s.ReturnFocus = false
	s.historyIndices = nil
}

// Dismiss closes the directory panel and marks trigger focus for restoration.
func (s *NavigatorState) Dismiss(open *bool) {
	if open != nil {
		*open = false
	}
	s.ReturnFocus = true
}

// SyncClosed resolves trigger focus restoration when the panel is closed and
// clears open and pending focus-return state.
func (s *NavigatorState) SyncClosed(windowHidden, layerFocusWithin bool) (focusTrigger bool) {
	if !windowHidden && (s.ReturnFocus || (s.WasOpen && layerFocusWithin)) {
		focusTrigger = true
	}
	s.ReturnFocus = false
	s.WasOpen = false
	return focusTrigger
}

// BeginOpen marks the panel open and reports whether this frame is the opening
// transition.
func (s *NavigatorState) BeginOpen() (opening bool) {
	opening = !s.WasOpen
	s.WasOpen = true
	return opening
}

// FilterSources excludes reverted entries unless includeReverted is true, and
// counts non-reverted Turn entries as indexedTurns. When filtered is false,
// callers can use entries directly without copying. Returned indices are
// borrowed until the next call on this state. Use slices.Clone to keep them.
// A state must not be shared between concurrent callers.
func (s *NavigatorState) FilterSources(entries EntryCatalog, includeReverted bool) (indices []int, filtered bool, indexedTurns int) {
	if entries == nil || entries.EntryCount() == 0 {
		s.historyIndices = nil
		return nil, false, 0
	}
	n := entries.EntryCount()
	var out []int
	for i := range n {
		e := entries.EntryAt(i)
		if e.Reverted {
			if !includeReverted && out == nil {
				out = resize(s.historyIndices, n)[:i]
				for j := range i {
					out[j] = j
				}
			}
			continue
		}
		if e.Kind == KindTurn {
			indexedTurns++
		}
		if out != nil {
			out = append(out, i)
		}
	}
	s.historyIndices = out
	if out == nil {
		return nil, false, indexedTurns
	}
	return out, true, indexedTurns
}

// PanelSize resolves and clamps the Navigator popup dimensions inside (winW, winH).
func PanelSize(optWidth, optHeight, winW, winH float32) (width, height float32) {
	width = kernelbase.FiniteOrZero32(optWidth)
	height = kernelbase.FiniteOrZero32(optHeight)
	winW = kernelbase.FiniteOrZero32(winW)
	winH = kernelbase.FiniteOrZero32(winH)
	if width <= 0 {
		width = 380
	}
	if height <= 0 {
		height = 500
	}
	width = min(width, max(float32(1), winW-24))
	height = min(height, max(float32(1), winH-24))
	return width, height
}

// PanelAlignStart reports whether the Navigator popup should align to the
// anchor's start edge instead of placing beside it.
// Native placement flips beside an anchor but only slides along it.
// An aligned attachment allows narrow windows to slide fully inside.
func PanelAlignStart(anchorX, anchorW, panelW, winW float32) bool {
	anchorX = kernelbase.FiniteOrZero32(anchorX)
	anchorW = kernelbase.FiniteOrZero32(anchorW)
	panelW = kernelbase.FiniteOrZero32(panelW)
	winW = kernelbase.FiniteOrZero32(winW)
	return anchorX+anchorW+10+panelW > winW-12 && anchorX-10-panelW < 12
}

// ScrollEdgeStops computes top/bottom fade flags and the normalized gradient
// edge stop for a numbered directory scroll viewport.
func ScrollEdgeStops(viewportY, viewportMaxY, viewportH float32) (topFade, bottomFade bool, edgeStop float32, active bool) {
	viewportY = kernelbase.FiniteOrZero32(viewportY)
	viewportMaxY = kernelbase.FiniteOrZero32(viewportMaxY)
	viewportH = kernelbase.FiniteOrZero32(viewportH)
	if viewportH <= 0 || viewportMaxY <= 0 {
		return false, false, 0, false
	}
	return viewportY > 0, viewportY < viewportMaxY, min(float32(.5), 40/viewportH), true
}

// DirectoryMinRowHeight returns the minimum row height for numbered directory
// entries based on pointer coarseness.
func DirectoryMinRowHeight(coarsePointer bool) float32 {
	if coarsePointer {
		return 44
	}
	return 38
}

// ActiveMarkerRect computes the active-row indicator bar bounds inside a
// directory row for the given reading direction.
func ActiveMarkerRect(rowX, rowY, rowW, rowH float32, rtl bool) (x, y, w, h float32) {
	rowX = kernelbase.FiniteOrZero32(rowX)
	rowY = kernelbase.FiniteOrZero32(rowY)
	rowW = kernelbase.FiniteOrZero32(rowW)
	rowH = kernelbase.FiniteOrZero32(rowH)
	rowW = max(0, rowW)
	rowH = max(0, rowH)
	h = min(rowH, 16, max(12, rowH-20))
	w = min(rowW, 2.5)
	space := float64(rowW) - float64(w)
	offset := min(3, space)
	if rtl {
		offset = space - offset
	}
	left := float64(rowX) + offset
	top := float64(rowY) + (float64(rowH)-float64(h))/2
	return rowPaintRect(rowX, rowY, left, top, w, h)
}
