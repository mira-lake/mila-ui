package pickercore

// PopupSearchState owns the UI-independent open/close lifecycle, active
// highlight tracking, query synchronization, and pointer hover suppression for
// a popup-hosted search picker.
type PopupSearchState struct {
	open          bool
	hadPopupFocus bool
	activeID      string
	lastQuery     string
	pointer       [2]float32
	hasPointer    bool
	scrollToHL    bool
}

// IsOpen reports whether the popup search overlay is currently open.
func (s *PopupSearchState) IsOpen() bool { return s.open }

// ActiveID returns the currently highlighted enabled option ID, or "".
func (s *PopupSearchState) ActiveID() string { return s.activeID }

// setHadPopupFocus records whether the popup held focus at the end of a frame.
func (s *PopupSearchState) setHadPopupFocus(focused bool) { s.hadPopupFocus = focused }

// Open transitions the popup to open, initializes active highlight from
// singleID and query against unique catalog indices, and records the window
// pointer position so initial hover under a stationary cursor does not hijack
// keyboard highlight. Returns true if the popup transitioned from closed to open.
func (s *PopupSearchState) Open(catalog OptionCatalog, unique []int, singleID, query string, inWindow bool, wx, wy float32) bool {
	if s.open {
		return false
	}
	s.open = true
	s.lastQuery = query
	s.activeID = InitialHighlightID(catalog, unique, singleID, CompileQuery(query))
	s.scrollToHL = true
	if inWindow {
		s.pointer, s.hasPointer = [2]float32{wx, wy}, true
	} else {
		s.hasPointer = false
	}
	return true
}

// Close resets open, highlight, query, focus, and pointer tracking. Returns
// true if the popup was open.
func (s *PopupSearchState) Close() bool {
	wasOpen := s.open
	s.open = false
	s.lastQuery = ""
	s.activeID = ""
	s.hadPopupFocus = false
	s.hasPointer = false
	s.scrollToHL = false
	return wasOpen
}

// shouldDismissOnBlur reports whether focus left the popup without a pointer
// press inside the trigger frame.
func (s *PopupSearchState) shouldDismissOnBlur(popupFocusWithin, framePressedInside bool) bool {
	return s.hadPopupFocus && !popupFocusWithin && !framePressedInside
}

// trackPointer updates window pointer coordinates and reports whether the
// pointer moved beyond tolerance while over the popup panel.
func (s *PopupSearchState) trackPointer(hasPtr, inWindow bool, wx, wy float32) bool {
	moved := hasPtr && inWindow && s.hasPointer && pointerMoved(wx, wy, s.pointer[0], s.pointer[1], 1e-3)
	if inWindow {
		s.pointer, s.hasPointer = [2]float32{wx, wy}, true
	}
	return moved
}

// SyncFilter reconciles activeID with the current query and filtered catalog
// indices. When query changes, highlight resets to the first enabled filtered
// option and requests scroll-into-view. Returns the highlighted position within
// filtered, or -1 if none is valid.
func (s *PopupSearchState) SyncFilter(catalog OptionCatalog, filtered []int, query string) int {
	if query != s.lastQuery {
		s.lastQuery = query
		s.activeID = FirstEnabledID(catalog, filtered)
		s.scrollToHL = true
	}
	hlIdx := IndexByEnabledID(catalog, filtered, s.activeID)
	if hlIdx < 0 {
		s.activeID = ""
	}
	return hlIdx
}

// Step advances highlight within filtered according to action, updating
// activeID and requesting scroll-into-view when a valid enabled target exists.
func (s *PopupSearchState) Step(catalog OptionCatalog, filtered []int, hlIdx int, action NavAction, pageSize int) int {
	next := NavigateHighlight(catalog, filtered, hlIdx, action, pageSize)
	if next >= 0 && next < len(filtered) {
		s.activeID = catalog.OptionAt(filtered[next]).ID
		s.scrollToHL = true
		return next
	}
	return hlIdx
}

// Hover updates activeID when pointer hover enters a different enabled row and
// reports whether activeID changed.
func (s *PopupSearchState) Hover(id string) bool {
	if !s.open || id == "" || s.activeID == id {
		return false
	}
	s.activeID = id
	return true
}

// ResetAfterClearQuery clears lastQuery and moves activeID to the first enabled
// option in unique after an explicit search-query clear action.
func (s *PopupSearchState) ResetAfterClearQuery(catalog OptionCatalog, unique []int) {
	if !s.open {
		return
	}
	s.lastQuery = ""
	s.activeID = FirstEnabledID(catalog, unique)
}

// ConfirmMulti clears lastQuery and keeps activeID pinned on the toggled multi-
// select option while requesting scroll-into-view.
func (s *PopupSearchState) ConfirmMulti(id string) {
	if !s.open {
		return
	}
	s.lastQuery = ""
	s.activeID = id
	s.scrollToHL = true
}

// scrollToHighlight reports whether the active row should scroll into view on
// this frame.
func (s *PopupSearchState) scrollToHighlight() bool { return s.scrollToHL }

// clearScrollToHighlight clears the scroll-into-view flag after rendering.
func (s *PopupSearchState) clearScrollToHighlight() { s.scrollToHL = false }
