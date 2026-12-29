package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

type panelLink = shortcutcore.PanelLink[ui.Element]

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
	// ID is the stable caller identifier of the conflicting binding.
	ID string
	// Label is the human-readable command title of the conflicting binding.
	Label string
	// Scope is the context expression in which the conflicting binding applies.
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

func toCoreChangeReason(r ChangeReason) shortcutcore.ChangeReason {
	switch r {
	case ChangeUseAnyway:
		return shortcutcore.ChangeUseAnyway
	case ChangeCleared:
		return shortcutcore.ChangeCleared
	case ChangeReset:
		return shortcutcore.ChangeReset
	default:
		return shortcutcore.ChangeRecorded
	}
}

// ChangeDetail reports a completed shortcut change to the caller.
type ChangeDetail struct {
	// ID is the BindingID of the recorder that changed.
	ID string
	// Scope is the target scope of the change, including any scope restored
	// by the same row reset.
	Scope string
	// Previous is the normalized chord before the change.
	Previous Chord
	// Current is the normalized chord after the change (zero when cleared).
	Current Chord
	// Reason explains how the change was triggered (recorded, confirmed, cleared, or reset).
	Reason ChangeReason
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

func fromCoreNotice(n shortcutcore.Notice) RecorderNotice {
	switch n {
	case shortcutcore.NoticeModifierRequired:
		return NoticeModifierRequired
	case shortcutcore.NoticeReservedSystem:
		return NoticeReservedSystem
	case shortcutcore.NoticeReservedBrowser:
		return NoticeReservedBrowser
	default:
		return NoticeNone
	}
}

// RecorderState retains transient capture, pending conflict, and feedback state for one Recorder.
// Retain it in caller state across frames; the zero value is ready to use.
// Each mounted Recorder requires its own RecorderState instance; do not copy an active
// RecorderState by value or share one pointer across multiple mounted controls or windows.
//
// Recording, HasConflict, Candidate, Conflict, and Notice track internal state
// reactively when read inside MyGo reactive scopes (memos, watches, ui.Show)
// and may also be queried directly in handlers and tests.
type RecorderState struct {
	panelLink
	core       shortcutcore.Recorder
	pendingUI  *pendingConflictUI
	mount      *recorderMount
	handoff    *recorderController
	generation uint64
	rev        *ui.Signal[uint64]
	modRev     *ui.Signal[uint64]
}

type recorderMount struct {
	state *RecorderState
	owner *recorderController
}

func (s *RecorderState) ensureRev() *ui.Signal[uint64] {
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.rev
}

func (s *RecorderState) ensureModRev() *ui.Signal[uint64] {
	if s.modRev == nil {
		s.modRev = ui.NewSignal[uint64](0).OwnedWrite()
	}
	return s.modRev
}

func (s *RecorderState) bump() {
	if s == nil {
		return
	}
	s.generation++
	s.refresh()
}

// Notice changes repaint the recorder without retiring a captured chord.
func (s *RecorderState) refresh() {
	r := s.ensureRev()
	r.Set(r.Peek() + 1)
}

func (s *RecorderState) bumpMods() {
	if s == nil {
		return
	}
	r := s.ensureModRev()
	r.Set(r.Peek() + 1)
}

func (s *RecorderState) track() {
	if s == nil {
		return
	}
	_ = s.ensureRev().Get()
}

func (s *RecorderState) trackMods() {
	if s == nil {
		return
	}
	_ = s.ensureModRev().Get()
}

// detach cancels active capture when the native recorder owner is removed.
func (m *recorderMount) detach() {
	s := m.state
	if s != nil && s.mount == m {
		s.Cancel()
		s.mount = nil
		if next := s.handoff; next != nil && next.alive {
			s.handoff = nil
			next.promoteOwner(s)
		}
	}
	m.state = nil
	m.owner = nil
}

// Reset ends active capture, clears pending handoff, and detaches the current
// mount on the UI thread while keeping the bound chord intact and the state
// reusable on subsequent mounts. Safe on a nil receiver and idempotent.
func (s *RecorderState) Reset() {
	if s == nil {
		return
	}
	s.Cancel()
	s.panelLink = panelLink{}
	s.handoff = nil
	if s.mount != nil {
		if owner := s.mount.owner; owner != nil {
			owner.alive = false
			owner.duplicateMount = true
			owner.mountedValue = nil
			owner.mountedState = &owner.defaultState
			owner.stateSig.Set(owner.mountedState)
			owner.dupSig.Set(true)
		}
		s.mount.state = nil
		s.mount.owner = nil
		s.mount = nil
	}
}

// Recording reports whether the recorder is actively listening for a shortcut chord.
func (s *RecorderState) Recording() bool {
	if s == nil {
		return false
	}
	s.track()
	return s.core.Recording()
}

func (s *RecorderState) recordingPeek() bool {
	return s != nil && s.core.Recording()
}

// Start arms capture mode and requests focus on the recorder trigger.
func (s *RecorderState) Start() {
	if s == nil {
		return
	}
	s.pendingUI = nil
	s.core.Start()
	s.bump()
}

// Cancel ends active capture, clears any pending focus request, and discards any unconfirmed
// conflict candidate without changing the bound Chord.
func (s *RecorderState) Cancel() {
	if s == nil {
		return
	}
	s.pendingUI = nil
	s.core.Cancel()
	s.bump()
}

func (s *RecorderState) cancelRestoreFocus() {
	if s == nil {
		return
	}
	s.pendingUI = nil
	s.core.CancelRestoreFocus()
	s.bump()
}

func (s *RecorderState) cancelWithEscape(restoreFocus bool) {
	if s == nil {
		return
	}
	s.pendingUI = nil
	s.core.CancelWithEscape(restoreFocus)
	s.bump()
}

// HasConflict reports whether a recorded candidate is awaiting conflict confirmation.
func (s *RecorderState) HasConflict() bool {
	if s == nil {
		return false
	}
	s.track()
	return s.core.HasConflict()
}

func (s *RecorderState) hasConflictPeek() bool {
	return s != nil && s.core.HasConflict()
}

// Candidate returns the unconfirmed chord awaiting conflict resolution, or a zero Chord.
func (s *RecorderState) Candidate() Chord {
	if s == nil {
		return Chord{}
	}
	s.track()
	p, ok := s.core.Pending()
	if !ok {
		return Chord{}
	}
	return fromCoreChord(p.Candidate)
}

// Conflict returns the active conflict metadata and true when HasConflict is true.
func (s *RecorderState) Conflict() (Conflict, bool) {
	if s == nil {
		return Conflict{}, false
	}
	s.track()
	p, ok := s.core.Pending()
	if !ok {
		return Conflict{}, false
	}
	if shortcutcore.PanelFor(s).Enabled && s.pendingUI != nil {
		return fromCoreConflict(s.pendingUI.first), true
	}
	return fromCoreConflict(p.Conflict), true
}

// Notice returns the current inline guidance or platform-reservation notice.
func (s *RecorderState) Notice() RecorderNotice {
	if s == nil {
		return NoticeNone
	}
	s.track()
	return fromCoreNotice(s.core.Notice())
}

func (s *RecorderState) noticePeek() RecorderNotice {
	if s == nil {
		return NoticeNone
	}
	return fromCoreNotice(s.core.Notice())
}

// DismissNotice clears any transient guidance or reserved-shortcut notice.
func (s *RecorderState) DismissNotice() {
	if s == nil {
		return
	}
	if s.core.Notice() != shortcutcore.NoticeNone {
		s.core.DismissNotice()
		s.refresh()
	}
}
