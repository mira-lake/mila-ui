package pickercore

// PopupSearchState owns the UI-independent open/close lifecycle, active
// highlight tracking, and query synchronization for a popup-hosted search picker.
type PopupSearchState struct {
	open          bool
	activeID      string
	activePos     int
	lastQuery     string
	awaitingMatch bool
	pendingSelect string
}

// IsOpen reports whether the popup search overlay is currently open.
func (s *PopupSearchState) IsOpen() bool { return s.open }

// ActiveID returns the currently highlighted enabled option ID, or "".
func (s *PopupSearchState) ActiveID() string { return s.activeID }

// Open transitions the popup to open and initializes active highlight from
// singleID and query against unique catalog indices. Returns true if the popup
// transitioned from closed to open.
func (s *PopupSearchState) Open(catalog OptionCatalog, unique []int, singleID, query string) bool {
	if s.open {
		return false
	}
	s.open = true
	s.activePos = -1
	s.lastQuery = query
	s.activeID = InitialHighlightID(catalog, unique, singleID, CompileQuery(query))
	s.awaitingMatch = s.activeID == ""
	if s.awaitingMatch {
		s.pendingSelect = singleID
	} else {
		s.pendingSelect = ""
	}
	return true
}

// Close resets open, highlight, and query tracking. Returns true if the popup
// was open.
func (s *PopupSearchState) Close() bool {
	wasOpen := s.open
	*s = PopupSearchState{}
	return wasOpen
}

// SyncFilter reconciles activeID with the current query and filtered catalog
// indices. When query changes, highlight resets to the first enabled filtered
// option. Returns the highlighted position within filtered, or -1 if none is
// valid.
func (s *PopupSearchState) SyncFilter(catalog OptionCatalog, filtered []int, query string) int {
	if !s.open {
		return -1
	}
	if query != s.lastQuery {
		s.lastQuery = query
		s.pendingSelect = ""
		pos := s.highlightFirst(catalog, filtered)
		s.awaitingMatch = pos < 0
		return pos
	}
	if s.activeID == "" && s.awaitingMatch {
		if s.pendingSelect != "" {
			if pos := IndexByEnabledID(catalog, filtered, s.pendingSelect); pos >= 0 {
				s.activePos = pos
				s.activeID = s.pendingSelect
				s.awaitingMatch = false
				s.pendingSelect = ""
				return pos
			}
		}
		pos := s.highlightFirst(catalog, filtered)
		if pos >= 0 {
			s.awaitingMatch = false
			s.pendingSelect = ""
		}
		return pos
	}
	// Filter storage can be reused across catalog and query changes.
	if i := s.activePos; catalog != nil && i >= 0 && i < len(filtered) {
		opt := catalog.OptionAt(filtered[i])
		if opt.ID == s.activeID && !opt.Disabled {
			return i
		}
	}
	s.activePos = IndexByEnabledID(catalog, filtered, s.activeID)
	if s.activePos < 0 {
		s.activeID = ""
	}
	return s.activePos
}

func (s *PopupSearchState) highlightFirst(catalog OptionCatalog, indices []int) int {
	s.activePos = FirstEnabledIndex(catalog, indices)
	s.activeID = ""
	if s.activePos >= 0 {
		s.activeID = catalog.OptionAt(indices[s.activePos]).ID
	}
	return s.activePos
}

// Step advances highlight within filtered according to action, updating
// activeID when a valid enabled target exists.
func (s *PopupSearchState) Step(catalog OptionCatalog, filtered []int, hlIdx int, action NavAction, pageSize int) int {
	if !s.open {
		return -1
	}
	next := NavigateHighlight(catalog, filtered, hlIdx, action, pageSize)
	if next >= 0 && next < len(filtered) {
		opt := catalog.OptionAt(filtered[next])
		if !opt.Disabled {
			s.activePos = next
			s.activeID = opt.ID
			s.awaitingMatch = false
			s.pendingSelect = ""
			return next
		}
	}
	return -1
}

// Hover updates activeID when pointer hover enters a different enabled row and
// reports whether activeID changed.
func (s *PopupSearchState) Hover(id string) bool {
	if !s.open || id == "" || s.activeID == id {
		return false
	}
	s.activeID = id
	s.activePos = -1
	s.awaitingMatch = false
	s.pendingSelect = ""
	return true
}

// ResetAfterClearQuery clears lastQuery and moves activeID to the first enabled
// option in unique after an explicit search-query clear action.
func (s *PopupSearchState) ResetAfterClearQuery(catalog OptionCatalog, unique []int) {
	if !s.open {
		return
	}
	s.lastQuery = ""
	s.pendingSelect = ""
	s.awaitingMatch = s.highlightFirst(catalog, unique) < 0
}

// ConfirmMulti clears lastQuery and keeps activeID pinned on the toggled multi-
// select option.
func (s *PopupSearchState) ConfirmMulti(id string) {
	if !s.open {
		return
	}
	s.lastQuery = ""
	s.activeID = id
	s.activePos = -1
	s.awaitingMatch = false
	s.pendingSelect = ""
}
