package shortcut

import "github.com/egoist/mygo/ui"

// Binding describes a caller-owned shortcut entry for scope-aware conflict checks.
type Binding struct {
	// ID is the stable caller identifier for this binding (never a filtered row index).
	ID string
	// Label is the human-readable action title shown when reporting conflicts.
	Label string
	// Scope identifies the context or "When" condition in which the shortcut applies.
	Scope string
	// Chord is the currently assigned shortcut for this binding.
	Chord Chord
}

// Conflict identifies an existing binding that overlaps a newly recorded candidate chord.
type Conflict struct {
	ID    string
	Label string
	Scope string
}

// ChangeReason distinguishes how a Recorder modified its bound Chord.
type ChangeReason uint8

const (
	// ChangeRecorded indicates a direct, non-conflicting key combination was recorded.
	ChangeRecorded ChangeReason = iota
	// ChangeUseAnyway indicates the user confirmed a candidate chord after a conflict prompt.
	ChangeUseAnyway
	// ChangeCleared indicates the binding was explicitly cleared to the zero Chord.
	ChangeCleared
	// ChangeReset indicates the binding was restored to ResetValue.
	ChangeReset
)

// ChangeDetail reports a completed shortcut change to the caller.
type ChangeDetail struct {
	ID       string
	Scope    string
	Previous Chord
	Current  Chord
	Reason   ChangeReason
	// Conflict is populated when Reason == ChangeUseAnyway so the host can decide
	// whether to retain both bindings or update the conflicting entry.
	Conflict *Conflict
}

// RecorderNotice identifies inline guidance or platform-availability feedback on a Recorder.
type RecorderNotice uint8

const (
	// NoticeNone indicates no active validation or availability notice.
	NoticeNone RecorderNotice = iota
	// NoticeModifierRequired indicates a bare non-function key was pressed when modifiers are required.
	NoticeModifierRequired
	// NoticeReservedSystem indicates the shortcut is commonly intercepted by the operating system.
	NoticeReservedSystem
	// NoticeReservedBrowser indicates the shortcut is commonly intercepted by web browsers.
	NoticeReservedBrowser
)

// RecorderState retains transient capture, pending conflict, and feedback state for one Recorder.
// Retain it in caller state across frames; the zero value is ready to use.
// Each mounted Recorder requires its own RecorderState instance; do not copy an active
// RecorderState by value or share one pointer across multiple mounted controls or windows.
type RecorderState struct {
	recording       bool
	justStarted     bool
	focusTrigger    bool
	escapeHeld      bool
	composing       bool
	heldModCodes    heldModifierCodes
	lastRuntimeMods ui.Modifiers
	presses         []recorderPress
	pending         *pendingConflict
	notice          RecorderNotice
	mount           *recorderMount
}

type recorderBinding struct {
	value     *Chord
	state     *RecorderState
	id, scope string
}

type recorderMount struct {
	recorderBinding
	gen uint64
}

// Close cancels active capture when the native recorder owner is removed.
func (m *recorderMount) Close() error {
	if m.state != nil && m.state.mount == m {
		m.state.Close()
	}
	m.recorderBinding = recorderBinding{}
	return nil
}

// Close ends capture and detaches the native owner when retiring the recorder.
// Call it on the UI thread. The bound chord stays intact and the state can be
// mounted again.
func (s *RecorderState) Close() {
	if s == nil {
		return
	}
	s.Cancel()
	if s.mount != nil {
		s.mount.recorderBinding = recorderBinding{}
		s.mount = nil
	}
}

// Recording reports whether the recorder is actively listening for a shortcut chord.
func (s *RecorderState) Recording() bool {
	return s != nil && s.recording
}

// Start arms capture mode for the next build and requests focus on the recorder trigger.
func (s *RecorderState) Start() {
	if s == nil {
		return
	}
	s.Cancel()
	s.recording = true
	s.justStarted = true
	s.focusTrigger = true
}

// Cancel ends active capture, clears any pending focus request, and discards any unconfirmed
// conflict candidate without changing the bound Chord.
func (s *RecorderState) Cancel() {
	if s == nil {
		return
	}
	s.recording = false
	s.justStarted = false
	s.focusTrigger = false
	s.escapeHeld = false
	s.composing = false
	s.heldModCodes = 0
	s.lastRuntimeMods = 0
	s.presses = nil
	s.pending = nil
	if s.notice == NoticeModifierRequired {
		s.notice = NoticeNone
	}
}

func (s *RecorderState) cancelWithEscape(restoreFocus bool) {
	s.Cancel()
	s.escapeHeld = true
	s.focusTrigger = restoreFocus
}

// HasConflict reports whether a recorded candidate is awaiting conflict confirmation.
func (s *RecorderState) HasConflict() bool {
	return s != nil && s.pending != nil
}

// Candidate returns the unconfirmed chord awaiting conflict resolution, or a zero Chord.
func (s *RecorderState) Candidate() Chord {
	if !s.HasConflict() {
		return Chord{}
	}
	return s.pending.candidate
}

// Conflict returns the active conflict metadata and true when HasConflict is true.
func (s *RecorderState) Conflict() (Conflict, bool) {
	if !s.HasConflict() {
		return Conflict{}, false
	}
	return s.pending.conflict, true
}

// Notice returns the current inline guidance or platform-reservation notice.
func (s *RecorderState) Notice() RecorderNotice {
	if s == nil {
		return NoticeNone
	}
	return s.notice
}

// DismissNotice clears any transient guidance or reserved-shortcut notice.
func (s *RecorderState) DismissNotice() {
	if s == nil {
		return
	}
	s.notice = NoticeNone
}

func (s *RecorderState) applyReservedNotice(chord Chord, platform Platform, suppress bool) {
	if s == nil {
		return
	}
	if suppress || chord.IsZero() {
		s.notice = NoticeNone
		return
	}
	switch chord.Reserved(platform) {
	case ReservedSystem:
		s.notice = NoticeReservedSystem
	case ReservedBrowser:
		s.notice = NoticeReservedBrowser
	default:
		s.notice = NoticeNone
	}
}
