package inputcore

import (
	"strings"
	"unicode/utf8"
)

// AutoDisplayKind identifies the semantic source of resting text shown by
// AutoValue when not actively editing.
type AutoDisplayKind uint8

const (
	// AutoDisplayCustom renders the caller's explicit non-empty custom value.
	AutoDisplayCustom AutoDisplayKind = iota
	// AutoDisplayAuto renders the automatic resting value alongside its badge.
	AutoDisplayAuto
	// AutoDisplayPlaceholder renders placeholder text when both value and AutoValue are empty.
	AutoDisplayPlaceholder
)

// ResolveAutoDisplay selects the resting display text and semantic tone for
// AutoValue.
func ResolveAutoDisplay(value, autoValue, placeholder string) (string, AutoDisplayKind) {
	if value != "" {
		return value, AutoDisplayCustom
	}
	if autoValue != "" {
		return autoValue, AutoDisplayAuto
	}
	return placeholder, AutoDisplayPlaceholder
}

func isAutoValueEmptyOrSeed(draft, seed string) bool {
	trimmed := strings.TrimSpace(draft)
	if trimmed == "" {
		return true
	}
	seedTrimmed := strings.TrimSpace(seed)
	return seedTrimmed != "" && trimmed == seedTrimmed
}

func effectiveAutoValue(draft, seed string) string {
	if isAutoValueEmptyOrSeed(draft, seed) {
		return ""
	}
	return draft
}

// AutoValueState implements the host adoption, click-to-edit seed snapshotting,
// live override resolution, blur/submit commitment, Escape cancellation, and
// reset-to-auto lifecycle for AutoValue.
type AutoValueState struct {
	// Draft holds the editable text bound directly to the native editor.
	Draft string

	initialized         bool
	lastBound           string
	editing             bool
	editOrigin          string
	editSeed            string
	wasEditorFocused    bool
	pendingFocusEditor  bool
	pendingFocusDisplay bool
	editorGen           uint64
}

func (s *AutoValueState) retire() {
	s.editing = false
	s.editOrigin = ""
	s.editSeed = ""
	s.wasEditorFocused = false
	s.pendingFocusEditor = false
	s.pendingFocusDisplay = false
}

func (s *AutoValueState) adoptHost(v string) {
	s.retire()
	s.editorGen++
	s.initialized = true
	s.lastBound = v
	s.Draft = v
}

// SyncHost reconciles AutoValueState with the current caller-owned value and
// availability, adopting external host writes and retiring editing whenever
// the control becomes unavailable.
func (s *AutoValueState) SyncHost(hostValue string, unavailable bool) {
	if !s.initialized || hostValue != s.lastBound {
		s.adoptHost(hostValue)
	}
	if unavailable && s.editing {
		s.retire()
		s.Draft = hostValue
	}
}

// Editing reports whether the in-place text editor session is active.
func (s *AutoValueState) Editing() bool { return s.editing }

// EditorGen returns the monotonic generation counter for active editor sessions.
func (s *AutoValueState) EditorGen() uint64 { return s.editorGen }

// SetWasEditorFocused records whether the editor was focused on this build.
func (s *AutoValueState) SetWasEditorFocused(focused bool) { s.wasEditorFocused = focused }

// blurPending reports whether the active editor just lost focus without Escape.
func (s *AutoValueState) blurPending(escapePressed, focused bool) bool {
	return !escapePressed && s.wasEditorFocused && !focused && s.editing
}

// TakePendingFocusEditor consumes a pending editor focus request and returns
// the end-of-draft rune caret offset so seeded text opens with no selection.
func (s *AutoValueState) TakePendingFocusEditor() (caret int, ok bool) {
	if !s.pendingFocusEditor {
		return 0, false
	}
	s.pendingFocusEditor = false
	return utf8.RuneCountInString(s.Draft), true
}

// TakePendingFocusDisplay consumes a pending request to focus the resting trigger.
func (s *AutoValueState) TakePendingFocusDisplay() bool {
	if !s.pendingFocusDisplay {
		return false
	}
	s.pendingFocusDisplay = false
	return true
}

// EnterEdit switches from resting display mode to in-place editing, snapshotting
// hostValue as the Escape origin and seed as the entry seed prefix.
func (s *AutoValueState) EnterEdit(hostValue, seed string, unavailable bool) bool {
	if unavailable || s.editing {
		return false
	}
	if !s.initialized || hostValue != s.lastBound {
		s.adoptHost(hostValue)
	}
	s.editOrigin = hostValue
	s.editSeed = seed
	if hostValue == "" {
		s.Draft = s.editSeed
	} else {
		s.Draft = hostValue
	}
	s.editing = true
	s.editorGen++
	s.wasEditorFocused = false
	s.pendingFocusEditor = true
	s.pendingFocusDisplay = false
	return true
}

// ApplyDraftChange evaluates Draft against the snapshotted entry seed during
// live typing. If editGen is stale or hostValue was externally superseded, it
// adopts hostValue and reports valid=false without mutating hostValue.
func (s *AutoValueState) ApplyDraftChange(hostValue string, editGen uint64) (nextHost string, changed bool, valid bool) {
	if !s.editing || s.editorGen != editGen {
		return hostValue, false, false
	}
	if hostValue != s.lastBound {
		s.adoptHost(hostValue)
		return hostValue, false, false
	}
	next := effectiveAutoValue(s.Draft, s.editSeed)
	changed = next != hostValue
	s.lastBound = next
	return next, changed, true
}

// FinishEdit completes an editing session on blur or Enter submit. An empty or
// seed-only draft reverts to "" (automatic mode). Stale editGen or superseded
// hostValue cancels commitment cleanly.
func (s *AutoValueState) FinishEdit(hostValue string, editGen uint64, restoreFocus bool) (final string, changed bool, committed bool) {
	if !s.editing || s.editorGen != editGen {
		return hostValue, false, false
	}
	if hostValue != s.lastBound {
		s.adoptHost(hostValue)
		return hostValue, false, false
	}
	final = effectiveAutoValue(s.Draft, s.editSeed)
	changed = final != hostValue
	s.lastBound = final
	s.Draft = final
	s.retire()
	s.editorGen++
	s.pendingFocusDisplay = restoreFocus
	return final, changed, true
}

// CancelEdit aborts active editing on Escape and restores the pre-edit origin
// unless editGen is stale or hostValue was externally superseded.
func (s *AutoValueState) CancelEdit(hostValue string, editGen uint64) (origin string, changed bool, canceled bool) {
	if !s.editing || s.editorGen != editGen {
		return hostValue, false, false
	}
	if hostValue != s.lastBound {
		s.adoptHost(hostValue)
		return hostValue, false, false
	}
	origin = s.editOrigin
	changed = origin != hostValue
	s.lastBound = origin
	s.Draft = origin
	s.retire()
	s.editorGen++
	s.pendingFocusDisplay = true
	return origin, changed, true
}

// ResetToAuto clears any custom value back to automatic mode ("") and requests
// focus on the resting display trigger.
func (s *AutoValueState) ResetToAuto(hostValue string) (changed bool) {
	changed = hostValue != ""
	s.lastBound = ""
	s.Draft = ""
	s.retire()
	s.pendingFocusDisplay = true
	return changed
}
