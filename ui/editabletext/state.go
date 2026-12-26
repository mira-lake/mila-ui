package editabletext

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

// Source identifies a host-owned value. ID must be stable and nonempty, never
// derived from Value. Advance Revision for external replacement, even when the
// replacement value is unchanged. Each field needs its own ID and State.
type Source struct {
	// ID uniquely identifies the host-owned field across updates.
	ID string
	// Revision monotonically identifies the host value version being edited.
	Revision uint64
	// Value holds the host's current text.
	Value string
}

// Change requests adoption of Value for ID at the exact Revision that was edited.
// An asynchronous host must check both ID and Revision before adopting a result.
type Change struct {
	// ID identifies the edited field from Source.ID.
	ID string
	// Revision matches the Source.Revision that was edited.
	Revision uint64
	// Value is the exact untrimmed draft text confirmed by the user.
	Value string
}

// SourceValue is a static or reactive source of an editabletext Source.
type SourceValue interface {
	Source | func() Source
}

// State retains one field's current draft and native focus identity in one window.
// Keep it at a stable address; do not copy it after use or share it across views.
// Its zero value is ready to use.
type State struct {
	source              Source
	draft               string
	editing             bool
	sawFocus            bool
	focus               bool
	focusPend           bool
	selectAll           bool
	errorText           string
	showFocus           bool
	readEpoch           uint64
	epoch               uint64
	editorSlot          handlepool.Slot
	draftSig            *ui.Signal[string]
	editingSig          *ui.Signal[bool]
	errorSig            *ui.Signal[string]
	epochSig            *ui.Signal[uint64]
	showFocusSg         *ui.Signal[bool]
	focusReqSig         *ui.Signal[uint64]
	syncing             bool
	publishing          bool
	inConfirm           bool
	suppressEnterRepeat bool
}

func (s *State) ensureSignals() {
	if s.draftSig != nil {
		return
	}
	s.draftSig = ui.NewSignal(s.draft).OwnedWrite()
	s.editingSig = ui.NewSignal(s.editing).OwnedWrite()
	s.errorSig = ui.NewSignal(s.errorText).OwnedWrite()
	s.epochSig = ui.NewSignal(s.epoch).OwnedWrite()
	s.showFocusSg = ui.NewSignal(s.showFocus).OwnedWrite()
	s.focusReqSig = ui.NewSignal(uint64(0)).OwnedWrite()
}

func (s *State) publish() {
	if s.draftSig == nil {
		return
	}
	prevPub := s.publishing
	s.publishing = true
	prevSync := s.syncing
	s.syncing = true
	if s.draftSig.Peek() != s.draft {
		s.draftSig.Set(s.draft)
	}
	s.syncing = prevSync
	if s.errorSig.Peek() != s.errorText {
		s.errorSig.Set(s.errorText)
	}
	if s.showFocusSg.Peek() != s.showFocus {
		s.showFocusSg.Set(s.showFocus)
	}
	if s.editingSig.Peek() != s.editing {
		s.editingSig.Set(s.editing)
	}
	if s.epochSig.Peek() != s.epoch {
		s.epochSig.Set(s.epoch)
	}
	s.publishing = prevPub
	// Always bump once after publishing finishes so watchers see the settled
	// snapshot rather than an intermediate signal write.
	s.focusReqSig.Set(s.focusReqSig.Peek() + 1)
}

func (s *State) draftPeek() string {
	if s == nil {
		return ""
	}
	if s.draftSig != nil {
		return s.draftSig.Peek()
	}
	return s.draft
}

func (s *State) setError(msg string) {
	if s == nil || s.errorText == msg {
		return
	}
	s.errorText = msg
	if s.errorSig != nil && s.errorSig.Peek() != msg {
		s.errorSig.Set(msg)
	}
}

func (s *State) setShowFocus(show bool) {
	if s == nil || s.showFocus == show {
		return
	}
	s.showFocus = show
	if s.showFocusSg != nil && s.showFocusSg.Peek() != show {
		s.showFocusSg.Set(show)
	}
}

// Editing reports whether the current field is being edited.
func (s *State) Editing() bool {
	if s == nil {
		return false
	}
	s.ensureSignals()
	return s.editingSig.Get()
}

// Draft returns the current text, including unconfirmed changes once native
// input has updated the binding. It never represents a persisted business value.
func (s *State) Draft() string {
	if s == nil {
		return ""
	}
	s.ensureSignals()
	return s.draftSig.Get()
}

// Error returns the latest host validation error, cleared by editing or replacement.
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	s.ensureSignals()
	return s.errorSig.Get()
}

// ReplaceDraft directly replaces or clears the current object's draft. A different
// ID is rejected. It opens editing, clears errors and discards native undo /
// IME state; it keeps no recovery copy. Call on the UI thread.
func (s *State) ReplaceDraft(id, value string) bool {
	if s == nil || id == "" || id != s.source.ID {
		return false
	}
	s.ensureSignals()
	s.draft, s.errorText = value, ""
	s.epoch++
	s.editing, s.focus, s.focusPend, s.selectAll, s.sawFocus, s.showFocus, s.suppressEnterRepeat = true, true, false, true, false, false, false
	s.publish()
	return true
}

// Cancel discards the current draft immediately, restoring only the host's current
// display value. It makes no adoption request and keeps no canceled draft.
func (s *State) Cancel() {
	if s == nil {
		return
	}
	s.ensureSignals()
	s.draft, s.errorText = s.source.Value, ""
	s.editing, s.sawFocus, s.selectAll, s.focus, s.focusPend, s.suppressEnterRepeat = false, false, false, false, false, false
	s.epoch++
	s.publish()
}

func (s *State) retire() {
	if s == nil {
		return
	}
	if s.editing {
		s.Cancel()
	}
	s.focus, s.focusPend, s.showFocus = false, false, false
	s.editorSlot.CancelFocus()
	s.publish()
}

func (s *State) sync(source Source) {
	if s == nil || s.source == source {
		return
	}
	s.ensureSignals()
	same := s.source.ID == source.ID
	s.source = source
	s.draft, s.errorText = source.Value, ""
	s.epoch++
	if !same {
		s.editing = false
		s.showFocus = false
	}
	s.focus = same && (s.editing || s.focus)
	s.focusPend = false
	s.selectAll = same && s.editing
	s.sawFocus = false
	s.suppressEnterRepeat = false
	s.publish()
}
