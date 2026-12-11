package pickercore

import "cmp"

// SubmitMode classifies how a combobox Enter confirmation should be resolved
// for the current frame.
type SubmitMode uint8

const (
	// SubmitNone indicates no explicit Enter key was intercepted yet.
	SubmitNone SubmitMode = iota
	// SubmitNative defers to the native combobox choice event.
	SubmitNative
	// SubmitKeepEditing suppresses submission while IME composition is active.
	SubmitKeepEditing
	// SubmitConfirmFiltered confirms the highlighted or first enabled filtered
	// option after the current query reaches the rendered rows.
	SubmitConfirmFiltered
	// SubmitConfirmKeepOpen confirms the highlighted option in multi-select mode
	// without dismissing the popup.
	SubmitConfirmKeepOpen
)

// ComboFrameDecision reports the submit mode and popup filtering adjustments
// resolved at the start of one combobox frame.
type ComboFrameDecision struct {
	Mode         SubmitMode
	Reopen       bool
	FilterActive bool
}

// ComboResolution holds the outcome of resolving a combobox confirmation.
type ComboResolution struct {
	ID          string
	Chosen      bool
	ShouldClose bool
}

// ComboState tracks IME-safe combobox Enter submission, post-toggle pinned
// highlight navigation, query change detection, and deferred confirmation
// delivery across frames.
type ComboState struct {
	pending        SubmitMode
	filterOnReopen bool
	lastQuery      string
	confirmedID    string
	pinnedID       string
	pinnedStep     int
	pinnedScroll   bool
	pinnedPtr      [2]float32
	hasPinnedPtr   bool
}

// Reset clears all combobox submission, pin, and confirmation state (for
// example when the caller rebinds the query pointer).
func (s *ComboState) Reset() {
	*s = ComboState{}
}

// ClearPin clears the post-toggle pinned highlight and pointer tracking.
func (s *ComboState) ClearPin() {
	s.pinnedID = ""
	s.pinnedStep = 0
	s.pinnedScroll = false
	s.hasPinnedPtr = false
}

// PinnedID returns the currently pinned highlight ID, or "" when unpinned.
func (s *ComboState) PinnedID() string { return s.pinnedID }

// PinnedScroll reports whether the pinned option should scroll into view.
func (s *ComboState) PinnedScroll() bool { return s.pinnedScroll }

// ClearPinnedScroll clears the pending scroll-into-view request for the pinned
// option after rendering.
func (s *ComboState) ClearPinnedScroll() { s.pinnedScroll = false }

// ClearFilterOnReopen clears the reopen-filtering override after a selection
// commits.
func (s *ComboState) ClearFilterOnReopen() { s.filterOnReopen = false }

// RecordPinnedArrow records an Up (-1) or Down (+1) key press while a
// multi-select combobox holds a pinned highlight. Returns true when the caller
// should request a rebuild.
func (s *ComboState) RecordPinnedArrow(keepOpen, wasOpen, marked bool, delta int) bool {
	if !keepOpen || !wasOpen || s.pinnedID == "" || marked || delta == 0 {
		return false
	}
	if delta > 0 {
		s.pinnedStep++
	} else {
		s.pinnedStep--
	}
	return true
}

// HandleEnterKey processes a plain or Shift+Enter key press in a combobox
// editor before the next build, guarding against IME composition and same-batch
// edits whose filtered rows have not been rendered yet.
func (s *ComboState) HandleEnterKey(composing bool, editorText, query string, keepOpen, wasOpen bool) (consume, invalidate bool) {
	switch {
	case composing:
		if s.pending == SubmitNone {
			s.pending = SubmitKeepEditing
		}
		return false, false
	case editorText != query:
		// The editor is ahead of the rendered rows. Let the edit and any
		// arrow navigation reach the popup before resolving this Enter.
		s.pending = SubmitConfirmFiltered
		return true, true
	case keepOpen && wasOpen:
		// Keep multi-select open across Enter confirmation so the active
		// keyboard highlight position is preserved.
		s.pending = SubmitConfirmKeepOpen
		return true, true
	default:
		s.pending = SubmitNative
		return false, false
	}
}

// BeginFrame reconciles any pending Enter action with the current frame's
// query, open state, native filtering state, native choice, and submit signal.
func (s *ComboState) BeginFrame(query string, open, filtering, nativeChosen, submitted bool) ComboFrameDecision {
	mode := s.pending
	s.pending = SubmitNone
	if mode == SubmitNone {
		mode = SubmitNative
	}
	// Before the popup builds, a native choice reflects the previous frame's
	// rows. If the query changed since then, confirm against the newly filtered
	// rows instead.
	if query != s.lastQuery && (mode == SubmitConfirmKeepOpen || (nativeChosen && mode == SubmitNative)) {
		mode = SubmitConfirmFiltered
	}
	s.lastQuery = query

	reopen := (nativeChosen && mode != SubmitNative) || (mode == SubmitConfirmFiltered && !filtering)
	if reopen {
		s.filterOnReopen = true
		open = true
	}
	if !open || filtering {
		s.filterOnReopen = false
	}
	if mode == SubmitConfirmKeepOpen && s.filterOnReopen {
		mode = SubmitConfirmFiltered
	}
	if mode == SubmitNative && s.filterOnReopen && submitted {
		mode = SubmitConfirmFiltered
	}
	return ComboFrameDecision{
		Mode:         mode,
		Reopen:       reopen,
		FilterActive: filtering || s.filterOnReopen,
	}
}

// TakePinnedStep returns and clears the accumulated pinned arrow step delta
// for the current frame.
func (s *ComboState) TakePinnedStep() int {
	step := s.pinnedStep
	s.pinnedStep = 0
	return step
}

// SyncPin validates the pinned highlight against unique catalog indices,
// applies pending arrow steps, and reports whether window pointer coordinates
// moved beyond tolerance so hover can transfer the pin.
func (s *ComboState) SyncPin(catalog OptionCatalog, unique []int, hasNonEmptyQuery, hasPtr, inWindow bool, wx, wy float32, steps int) (ptrMoved bool) {
	if s.pinnedID == "" {
		return false
	}
	if hasNonEmptyQuery {
		s.ClearPin()
		return false
	}
	ptrMoved = hasPtr && inWindow && s.hasPinnedPtr && PointerMoved(wx, wy, s.pinnedPtr[0], s.pinnedPtr[1], 1e-3)
	if inWindow {
		s.pinnedPtr, s.hasPinnedPtr = [2]float32{wx, wy}, true
	}
	pinnedIdx := IndexByEnabledID(catalog, unique, s.pinnedID)
	if pinnedIdx < 0 {
		s.ClearPin()
		return false
	}
	if steps != 0 {
		nextIdx := StepHighlightRepeat(catalog, unique, pinnedIdx, steps)
		if nextIdx >= 0 {
			s.pinnedID = catalog.OptionAt(unique[nextIdx]).ID
			s.pinnedScroll = true
		}
	}
	return ptrMoved
}

// HoverPinned updates the pinned highlight ID on pointer hover and reports
// whether it changed.
func (s *ComboState) HoverPinned(id string) bool {
	if s.pinnedID == "" || id == "" || s.pinnedID == id {
		return false
	}
	s.pinnedID = id
	return true
}

// PinAfterToggle pins the multi-select highlight to id after toggling so
// repeated Enter presses act on the same option and arrow navigation continues
// from that position.
func (s *ComboState) PinAfterToggle(id string, inWindow bool, wx, wy float32) {
	s.pinnedID = id
	s.pinnedScroll = true
	if inWindow {
		s.pinnedPtr, s.hasPinnedPtr = [2]float32{wx, wy}, true
	} else {
		s.hasPinnedPtr = false
	}
}

// SetConfirmed records a confirmed ID to be delivered on the next build once
// ancestor availability checks accept the change notification.
func (s *ComboState) SetConfirmed(id string) {
	s.confirmedID = id
}

// TakeConfirmed returns and clears any confirmed ID queued from the previous
// change notification.
func (s *ComboState) TakeConfirmed() (string, bool) {
	ready := s.confirmedID
	s.confirmedID = ""
	return ready, ready != ""
}

// ResolveComboSubmit determines the selected option ID and popup close intent
// from a frame's SubmitMode, rendered highlight state, and native choice state.
func ResolveComboSubmit(mode SubmitMode, highlighted, firstEnabled, nativeID string, nativeChosen, filtering, keepOpen bool) ComboResolution {
	switch mode {
	case SubmitKeepEditing:
		return ComboResolution{}
	case SubmitConfirmKeepOpen:
		candidate := highlighted
		if candidate == "" && filtering {
			candidate = firstEnabled
		}
		if candidate == "" {
			return ComboResolution{}
		}
		return ComboResolution{ID: candidate, Chosen: true}
	case SubmitConfirmFiltered:
		candidate := cmp.Or(highlighted, firstEnabled)
		if candidate == "" {
			return ComboResolution{}
		}
		return ComboResolution{ID: candidate, Chosen: true, ShouldClose: !keepOpen}
	default:
		if !nativeChosen {
			return ComboResolution{}
		}
		return ComboResolution{ID: nativeID, Chosen: true}
	}
}
