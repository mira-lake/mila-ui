package messagenavcore

import "time"

// ScrollCommand describes how a directory or rail viewport should align the
// active anchor on the current frame.
type ScrollCommand uint8

const (
	// scrollNone leaves the current scroll position untouched.
	scrollNone ScrollCommand = iota
	// ScrollIntoView reveals the active anchor with minimal scroll movement.
	ScrollIntoView
	// ScrollCenter centers the active anchor in the viewport (used on initial
	// mount or panel open for numbered directories).
	ScrollCenter
)

// PreviewMode identifies the active rail preview source for the current frame.
type PreviewMode uint8

const (
	// PreviewNone indicates no preview tooltip should be visible.
	PreviewNone PreviewMode = iota
	// PreviewKeyboard displays the keyboard-selected entry preview.
	PreviewKeyboard
	// PreviewHover displays the hovered entry preview after dwell or warm handoff.
	PreviewHover
	// PreviewGrace keeps the previous hovered preview alive during leave grace.
	PreviewGrace
)

// PreviewInput supplies the current frame's hover, keyboard, and timing inputs
// to State.StepPreview.
type PreviewInput struct {
	Now            time.Time
	OpenDelay      time.Duration
	CloseDelay     time.Duration
	WarmWindow     time.Duration
	Suppress       bool
	KeyboardActive bool
	HasKB          bool
	KBEntry        Entry
	HasHover       bool
	HoverEntry     Entry
	HasGrace       bool
	GraceEntry     Entry
}

// PreviewDecision is the pure-Go output of State.StepPreview. When Wait > 0,
// the UI layer should schedule a wakeup after Wait.
type PreviewDecision struct {
	Mode  PreviewMode
	Entry Entry
	Wait  time.Duration
}

// State holds the UI-independent inspection, search projection, focus
// arbitration, and preview timing state for one Rail or Directory surface.
type State struct {
	Cursor            int
	Inspected         string
	hasInspected      bool
	Revealed          string
	RevealedIndex     int
	CenterActive      bool
	Mounted           bool
	LastQuery         string
	PointerFocus      bool
	KeyboardFocus     bool
	DismissedHover    string
	hasDismissedHover bool
	HoveredID         string
	hasHovered        bool
	HoverSince        time.Time
	LastPreviewAt     time.Time
	PreviewShowing    bool
	PreviewEntry      Entry
	hasPreviewEntry   bool
	LeaveGraceSince   time.Time
	Directory         DirectoryProjection
	TextScratch       TextScratch
}

func (s *State) isDismissed(id string) bool {
	return (s.hasDismissedHover || s.DismissedHover != "") && s.DismissedHover == id
}

func (s *State) hasHoveredID() bool {
	return s.hasHovered || s.HoveredID != ""
}

// HasPreviewEntry reports whether PreviewEntry holds a hover or leave-grace
// preview target, including one with an empty ID.
func (s *State) HasPreviewEntry() bool {
	return s.hasPreviewEntry || s.PreviewEntry.ID != ""
}

// SetInspected records the inspected row index and entry ID, including a valid
// empty ID, so subsequent Inspect calls preserve the cursor across source updates.
func (s *State) SetInspected(cursor int, id string) {
	s.Cursor = cursor
	s.Inspected = id
	s.hasInspected = true
}

// ResetPreview clears all hover, dwell, warm-window, and leave-grace preview
// state.
func (s *State) ResetPreview() {
	s.PreviewShowing = false
	s.DismissedHover, s.HoveredID = "", ""
	s.hasDismissedHover, s.hasHovered = false, false
	s.HoverSince, s.LastPreviewAt = time.Time{}, time.Time{}
	s.PreviewEntry = Entry{}
	s.hasPreviewEntry = false
	s.LeaveGraceSince = time.Time{}
}

// RetireRail resets rail-owned preview, focus, and revealed anchor state on
// unmount.
func (s *State) RetireRail() {
	s.ResetPreview()
	s.PointerFocus, s.KeyboardFocus = false, false
	s.Revealed, s.RevealedIndex = "", -1
}

// ResetDirectory clears directory mount flags, cached search snapshots, and
// text scratch buffers on unmount.
func (s *State) ResetDirectory() {
	s.Mounted = false
	s.CenterActive = false
	s.Directory.Reset()
	s.TextScratch.Reset()
}

// BeginDirectoryMount marks the directory mounted and schedules active-row
// centering on first mount when numbered is true.
func (s *State) BeginDirectoryMount(numbered bool) {
	if !s.Mounted {
		s.Mounted = true
		if numbered {
			s.CenterActive = true
		}
	}
}

// SyncQuery normalizes rawQuery when searchEnabled is true and reports whether
// the normalized query changed since the previous build.
func (s *State) SyncQuery(searchEnabled bool, rawQuery string) (query string, changed bool) {
	if searchEnabled {
		query = normalizeQuery(rawQuery)
	}
	changed = query != s.LastQuery
	s.LastQuery = query
	return query, changed
}

// Inspect reconciles the active reading anchor and keyboard inspection cursor
// against entries, returning the resolved active index (or -1) and any scroll
// command required to reveal it.
func (s *State) Inspect(entries EntryCatalog, active string) (activeIndex int, scroll ScrollCommand) {
	index := s.RevealedIndex
	n := 0
	if entries != nil {
		n = entries.EntryCount()
	}
	if active == "" {
		index = -1
	} else if active != s.Revealed || index < 0 || index >= n || entries.EntryAt(index).ID != active {
		index = findIndexByID(entries, active)
	}
	if index >= 0 && (s.CenterActive || active != s.Revealed || s.RevealedIndex < 0) {
		if s.CenterActive {
			scroll = ScrollCenter
			s.CenterActive = false
		} else {
			scroll = ScrollIntoView
		}
	}
	s.Revealed, s.RevealedIndex = active, index
	if !s.hasInspected && s.Inspected == "" {
		s.Cursor = index
	} else if s.Cursor < 0 || s.Cursor >= n || entries.EntryAt(s.Cursor).ID != s.Inspected {
		s.Cursor = findIndexByID(entries, s.Inspected)
	}
	return index, scroll
}

// SelectMatchingByID checks the live target and records its source position.
// The caller resolves the displayed position from its snapshot. Projected
// catalogs own text matching, which may include undisplayed fields.
func (s *State) SelectMatchingByID(fullEntries EntryCatalog, id, query string, numbered, chapters, excludeReverted bool) (string, bool) {
	i, e := lookupEntry(fullEntries, id)
	if i < 0 {
		return "", false
	}
	_, projected := fullEntries.(projectedCatalog)
	if !matchesEntry(e, query, numbered, chapters, excludeReverted, projected) {
		return "", false
	}
	s.Cursor, s.Inspected, s.hasInspected = i, id, true
	return id, true
}

func (s *State) selectDisplayed(display, live EntryCatalog, target int, query string, numbered, chapters, excludeReverted bool) (string, bool) {
	id := display.EntryAt(target).ID
	if _, ok := s.SelectMatchingByID(live, id, query, numbered, chapters, excludeReverted); !ok {
		return "", false
	}
	s.Cursor = target
	return id, true
}

// ChooseCursor resolves the displayed row at the current Cursor against
// displayEntries and re-validates both its identity and active filter
// eligibility against live fullEntries.
func (s *State) ChooseCursor(displayEntries, fullEntries EntryCatalog, query string, numbered, chapters, excludeReverted bool) (string, bool) {
	if displayEntries == nil || s.Cursor < 0 || s.Cursor >= displayEntries.EntryCount() {
		return "", false
	}
	return s.selectDisplayed(displayEntries, fullEntries, s.Cursor, query, numbered, chapters, excludeReverted)
}

// SearchEnter selects the first displayed match (when query is non-empty or
// cursor is invalid) or the current cursor row on Enter/Down from the search
// field, re-validating both identity and filter eligibility against live
// fullEntries before emitting navigation.
func (s *State) SearchEnter(displayEntries, fullEntries EntryCatalog, query string, numbered, chapters, excludeReverted bool) (navID string, cursor int, ok bool) {
	if displayEntries == nil || displayEntries.EntryCount() == 0 {
		return "", -1, false
	}
	target := s.Cursor
	if query != "" || target < 0 || target >= displayEntries.EntryCount() {
		target = 0
	}
	navID, ok = s.selectDisplayed(displayEntries, fullEntries, target, query, numbered, chapters, excludeReverted)
	if !ok {
		return "", -1, false
	}
	return navID, s.Cursor, true
}

// SyncListFocus clears pointer and keyboard focus markers once the list loses
// focus.
func (s *State) SyncListFocus(focused bool) {
	if !focused {
		s.PointerFocus = false
		s.KeyboardFocus = false
	}
}

// RestoreKeyboardFocus switches a focused rail list back to keyboard focus
// visibility and reports whether focus state changed.
func (s *State) RestoreKeyboardFocus() bool {
	if s.PointerFocus || !s.KeyboardFocus {
		s.PointerFocus = false
		s.KeyboardFocus = true
		return true
	}
	return false
}

// ShouldShowNativeFocusRing reports whether the native list focus ring should
// be visible.
func (s *State) ShouldShowNativeFocusRing(focusVisible bool) bool {
	return focusVisible && !s.PointerFocus
}

// ShouldApplyKeyboardFocusRing reports whether the explicit keyboard focus ring
// fallback should be painted when native FocusVisible is not set.
func (s *State) ShouldApplyKeyboardFocusRing(focused, focusVisible bool) bool {
	return focused && !focusVisible && !s.PointerFocus && s.KeyboardFocus
}

// SyncHoverPresence clears any dismissed-hover suppression once the pointer
// leaves the rail.
func (s *State) SyncHoverPresence(over bool) {
	if !over {
		s.DismissedHover = ""
		s.hasDismissedHover = false
	}
}

// NoteHoveredID clears a previously dismissed hover ID once the pointer moves
// onto a different entry.
func (s *State) NoteHoveredID(entryID string) {
	if !s.isDismissed(entryID) {
		s.DismissedHover = ""
		s.hasDismissedHover = false
	}
}

// DismissRailPreview handles Escape on the rail list, suppressing the active
// or resting hovered entry from immediately reopening its preview.
func (s *State) DismissRailPreview(hoveredID string, hasHover bool) {
	switch {
	case hasHover:
		s.DismissedHover = hoveredID
		s.hasDismissedHover = true
	case s.HasPreviewEntry():
		s.DismissedHover = s.PreviewEntry.ID
		s.hasDismissedHover = true
	case s.hasHoveredID():
		s.DismissedHover = s.HoveredID
		s.hasDismissedHover = true
	}
	s.PreviewEntry = Entry{}
	s.hasPreviewEntry = false
	s.LeaveGraceSince = time.Time{}
}

// DismissActivePreview handles Escape from the floating preview surface.
func (s *State) DismissActivePreview(entryID string) {
	s.DismissedHover = entryID
	s.hasDismissedHover = true
	s.PreviewEntry = Entry{}
	s.hasPreviewEntry = false
	s.LeaveGraceSince = time.Time{}
}

// HandleRailClick processes a pointer click on an immutable entryID, dismissing
// hover preview, switching focus to pointer mode, and re-validating entryID
// against live fullEntries.
func (s *State) HandleRailClick(fullEntries EntryCatalog, entryID string, excludeReverted bool) (string, bool) {
	s.DismissActivePreview(entryID)
	s.PointerFocus = true
	s.KeyboardFocus = false
	return s.SelectMatchingByID(fullEntries, entryID, "", false, false, excludeReverted)
}

// StepPreview arbitrates keyboard inspection, cold/warm pointer hover dwell,
// leave grace, and suppression for the rail preview tooltip.
func (s *State) StepPreview(in PreviewInput) PreviewDecision {
	hoveredID := ""
	if in.HasHover {
		hoveredID = in.HoverEntry.ID
	}
	if s.hasHoveredID() != in.HasHover || s.HoveredID != hoveredID {
		s.HoverSince = time.Time{}
	}
	s.HoveredID = hoveredID
	s.hasHovered = in.HasHover
	if in.Suppress {
		if s.PreviewShowing {
			s.PreviewShowing = false
			s.LastPreviewAt = in.Now
		}
		s.HoverSince = time.Time{}
		s.PreviewEntry = Entry{}
		s.hasPreviewEntry = false
		s.LeaveGraceSince = time.Time{}
		return PreviewDecision{}
	}

	var decision PreviewDecision
	switch {
	case in.KeyboardActive && in.HasKB:
		s.LeaveGraceSince = time.Time{}
		s.PreviewEntry = Entry{}
		s.hasPreviewEntry = false
		decision = PreviewDecision{Mode: PreviewKeyboard, Entry: in.KBEntry}
	case !in.KeyboardActive && in.HasHover && !s.isDismissed(in.HoverEntry.ID):
		s.LeaveGraceSince = time.Time{}
		warmElapsed := in.Now.Sub(s.LastPreviewAt)
		warm := s.PreviewShowing || (!s.LastPreviewAt.IsZero() && warmElapsed >= 0 && warmElapsed <= in.WarmWindow)
		if s.HoverSince.IsZero() || in.Now.Before(s.HoverSince) {
			s.HoverSince = in.Now
		}
		if wait := in.OpenDelay - in.Now.Sub(s.HoverSince); !warm && wait > 0 {
			s.PreviewEntry = Entry{}
			s.hasPreviewEntry = false
			decision.Wait = wait
		} else {
			decision = PreviewDecision{Mode: PreviewHover, Entry: in.HoverEntry}
			s.PreviewEntry = in.HoverEntry
			s.hasPreviewEntry = true
		}
	case !in.KeyboardActive && s.PreviewShowing && s.HasPreviewEntry() && !s.isDismissed(s.PreviewEntry.ID) && in.HasGrace:
		if in.CloseDelay <= 0 {
			s.LeaveGraceSince = time.Time{}
			s.PreviewEntry = Entry{}
			s.hasPreviewEntry = false
		} else {
			if s.LeaveGraceSince.IsZero() || in.Now.Before(s.LeaveGraceSince) {
				s.LeaveGraceSince = in.Now
			}
			if wait := in.CloseDelay - in.Now.Sub(s.LeaveGraceSince); wait > 0 {
				decision = PreviewDecision{Mode: PreviewGrace, Entry: in.GraceEntry, Wait: wait}
				s.PreviewEntry = in.GraceEntry
				s.hasPreviewEntry = true
			} else {
				s.LeaveGraceSince = time.Time{}
				s.PreviewEntry = Entry{}
				s.hasPreviewEntry = false
			}
		}
	default:
		s.LeaveGraceSince = time.Time{}
		s.PreviewEntry = Entry{}
		s.hasPreviewEntry = false
	}

	if decision.Mode != PreviewNone {
		s.PreviewShowing = true
		s.LastPreviewAt = in.Now
	} else if s.PreviewShowing {
		s.PreviewShowing = false
		s.LastPreviewAt = in.Now
	}
	return decision
}
