package editabletext

import "github.com/egoist/mygo/ui"

// Source identifies a host-owned value. ID must be stable and nonempty, never
// derived from Value. Advance Revision for external replacement, even when the
// replacement value is unchanged. Each field needs its own ID and State.
type Source struct {
	ID       string
	Revision uint64
	Value    string
}

// Change requests adoption of Value for ID at the exact Revision that was edited.
// An asynchronous host must check both ID and Revision before adopting a result.
type Change struct {
	ID       string
	Revision uint64
	Value    string
}

// State retains one field's current draft and native focus identity in one window.
// Keep it at a stable address; do not copy it after use or share it across views.
// Its zero value is ready to use.
type State struct {
	source                              Source
	draft                               string
	editing, sawFocus, focus, selectAll bool
	errorText                           string
	showFocus                           bool
	readEpoch                           uint64
	epoch                               uint64
	group, editor                       ui.Handle
}

// Editing reports whether the current field is being edited.
func (s *State) Editing() bool { return s.editing }

// Draft returns the current text, including unconfirmed changes once native
// input has updated the binding. It never represents a persisted business value.
func (s *State) Draft() string { return s.draft }

// Error returns the latest host validation error, cleared by editing or replacement.
func (s *State) Error() string { return s.errorText }

// ReplaceDraft directly replaces or clears the current object's draft. A different
// ID is rejected. It opens editing, clears errors and discards native undo /
// IME state on the next build; it keeps no recovery copy. Call on the UI thread.
func (s *State) ReplaceDraft(id, value string) bool {
	if id == "" || id != s.source.ID {
		return false
	}
	s.draft, s.errorText = value, ""
	s.epoch++
	s.editing, s.focus, s.selectAll, s.sawFocus = true, true, true, false
	return true
}

// Cancel discards the current draft immediately, restoring only the host's current
// display value. It makes no adoption request and keeps no canceled draft.
func (s *State) Cancel() {
	s.draft, s.errorText = s.source.Value, ""
	s.editing, s.sawFocus, s.selectAll, s.focus = false, false, false, false
	s.epoch++
}

func (s *State) retire() {
	if s.editing {
		s.Cancel()
	}
	s.focus, s.showFocus = false, false
	s.editor.CancelFocus()
}

func (s *State) sync(source Source) {
	if s.source == source {
		return
	}
	same := s.source.ID == source.ID
	s.source = source
	s.draft, s.errorText = source.Value, ""
	s.epoch++
	if !same {
		s.editing, s.sawFocus = false, false
	}
	s.focus, s.selectAll, s.sawFocus = same && (s.editing || s.focus), same && s.editing, false
}
