package floatingpanelcore

import (
	"sync/atomic"
	"time"
	"unicode/utf8"
)

var nextKeyToken atomic.Uint64

// Source identifies one host-owned text value edited in a text panel. ID must
// remain stable across renames; advance Revision whenever the host adopts a new
// value or forces a replacement.
type Source struct {
	ID       string
	Revision uint64
	Value    string
}

// Change describes an explicit confirmation request from a text panel. Value is
// preserved verbatim without trimming or normalization.
type Change struct {
	ID       string
	Revision uint64
	Value    string
}

// DraftToken identifies one open editing session for a specific Source ID,
// Source Revision, and open generation.
type DraftToken struct {
	ID         string
	Revision   uint64
	Generation uint64
}

// Valid reports whether the token carries a nonempty Source ID and nonzero
// open generation.
func (t DraftToken) Valid() bool {
	return t.ID != "" && t.Generation != 0
}

type draftSelection uint8

const (
	selectionNone draftSelection = iota
	selectionOnOpen
	selectionAll
	selectionEnd
)

// FocusCandidate describes one candidate handle for focus restoration on close.
type FocusCandidate struct {
	Present   bool
	Duplicate bool
	Resolved  bool
	Disabled  bool
	Bounds    Rect
}

func focusCandidateEligible(c FocusCandidate) bool {
	if !c.Present || c.Duplicate {
		return false
	}
	if c.Resolved {
		return !c.Disabled
	}
	return isFinitePos(c.Bounds.W) || isFinitePos(c.Bounds.H)
}

// TriggerBinding tracks whether a pointer-held trigger control has been rebound
// to a different target before release. Once canceled during a press,
// activation stays suppressed through release even if the target switches back
// to its original value.
type TriggerBinding[T comparable] struct {
	target      T
	initialized bool
	canceled    bool
}

// Sync updates the binding for the current build target and pressed state,
// returning whether activation is permitted when the control is enabled.
func (b *TriggerBinding[T]) Sync(current T, pressed, disabled bool) bool {
	if !b.initialized {
		b.target = current
		b.initialized = true
	}
	accept := b.target == current && !b.canceled
	b.target = current
	b.canceled = !accept && pressed
	return accept && !disabled
}

// State holds the UI-independent open/close lifecycle, anchor snapshots,
// focus-return sequencing, draft/source synchronization, and entrance/exit
// motion state for one floating panel instance.
type State struct {
	Draft string

	keyToken        uint64
	open            bool
	closingUntil    time.Time
	lastAnchor      AnchorSnapshot
	lastOwner       AnchorSnapshot
	anchorLost      bool
	lastPanelH      float32
	returnFocus     bool
	focusReturnNext int
	errorText       string
	source          Source
	hasSource       bool
	awaitingSource  bool
	presetDraft     bool
	epoch           uint64
	focusInput      bool
	selection       draftSelection
	openGeneration  uint64
	enteredGen      uint64
	pendingCloses   int
	exitDX          float32
	exitDY          float32
}

// EnsureKeyToken allocates and returns a process-unique overlay key token for
// this panel state.
func (s *State) EnsureKeyToken() uint64 {
	if s.keyToken == 0 {
		s.keyToken = nextKeyToken.Add(1)
	}
	return s.keyToken
}

// IsOpen reports whether the panel is currently open.
func (s *State) IsOpen() bool {
	return s.open
}

// OpenGeneration returns the monotonic generation counter incremented on each
// Open call.
func (s *State) OpenGeneration() uint64 {
	return s.openGeneration
}

// Epoch returns the monotonic draft epoch incremented whenever the draft is
// replaced or reset.
func (s *State) Epoch() uint64 {
	return s.epoch
}

// MatchesGeneration reports whether the state's open generation still equals gen.
func (s *State) MatchesGeneration(gen uint64) bool {
	return s.openGeneration == gen
}

// MatchesSession reports whether the panel is still open on the exact
// generation and draft epoch without having lost its anchor.
func (s *State) MatchesSession(generation, epoch uint64) bool {
	return s.open && !s.anchorLost && s.openGeneration == generation && s.epoch == epoch
}

// BeginOpen starts a fresh open session, clearing prior anchor snapshots,
// anchor-loss state, closing timers, and pending input focus/selection flags.
func (s *State) BeginOpen() {
	s.lastAnchor = AnchorSnapshot{}
	s.lastOwner = AnchorSnapshot{}
	s.anchorLost = false
	s.open = true
	s.closingUntil = time.Time{}
	s.returnFocus = false
	s.openGeneration++
	s.awaitingSource = true
	s.presetDraft = false
	s.focusInput = false
	s.selection = selectionNone
}

// OpenDraft starts a fresh open session and immediately binds and resets the
// draft from source.
func (s *State) OpenDraft(source Source) {
	s.BeginOpen()
	s.awaitingSource = false
	s.resetDraft(source)
}

// Close closes an open panel, schedules focus return, and increments the
// pending close-notification count once per open-to-close transition.
func (s *State) Close() {
	if s.open {
		s.open = false
		s.returnFocus = true
		s.pendingCloses++
	}
	s.focusInput = false
	s.selection = selectionNone
}

func (s *State) suspend() {
	s.returnFocus = false
	s.closingUntil = time.Time{}
}

// SuspendHidden suspends native presentation while a window is hidden and marks
// the current generation entered so reopening the window does not replay
// entrance motion.
func (s *State) SuspendHidden() {
	s.suspend()
	s.enteredGen = s.openGeneration
}

// MarkOwnerUnavailable closes and suspends the panel when its owning route or
// ancestor becomes disabled, hidden, or unmounted.
func (s *State) MarkOwnerUnavailable() {
	s.Close()
	s.suspend()
}

// MarkAnchorLost closes the panel immediately without an exit glide and marks
// the active anchor lost so focus return skips directly to the fallback target.
func (s *State) MarkAnchorLost() {
	s.Close()
	s.anchorLost = true
	s.closingUntil = time.Time{}
}

// AnchorLost reports whether the active anchor became unavailable during the
// current session.
func (s *State) AnchorLost() bool {
	return s.anchorLost
}

// LastAnchor returns the last committed anchor snapshot for the active session.
func (s *State) LastAnchor() AnchorSnapshot {
	return s.lastAnchor
}

// SetLastAnchor records the latest committed anchor snapshot.
func (s *State) SetLastAnchor(snap AnchorSnapshot) {
	s.lastAnchor = snap
}

// LastOwner returns the last committed owner snapshot for the active session.
func (s *State) LastOwner() AnchorSnapshot {
	return s.lastOwner
}

// SetLastOwner records the latest committed owner snapshot.
func (s *State) SetLastOwner(snap AnchorSnapshot) {
	s.lastOwner = snap
}

// EffectiveAnchor returns measured when it has finite positive dimensions, or
// falls back to the last committed anchor bounds.
func (s *State) EffectiveAnchor(measured Rect) Rect {
	if measured.validPositive() {
		return measured
	}
	return s.lastAnchor.Bounds
}

// LastPanelHeight returns the most recently measured positive panel height.
func (s *State) LastPanelHeight() float32 {
	return s.lastPanelH
}

// RecordPanelHeight stores a finite positive measured height while open so
// subsequent frames can flip placement accurately against actual panel height.
func (s *State) RecordPanelHeight(height float32) {
	if s.open && isFinitePos(height) {
		s.lastPanelH = height
	}
}

func normalizeMeasuredHeight(h float32) float32 {
	if !isFinitePos(h) {
		return 0
	}
	return h
}

func normalizeRect(r Rect) Rect {
	if !r.allFinite() {
		return Rect{}
	}
	return r
}

// NeedsRelayout reports whether committed panel height or anchor bounds drifted
// from the values used during the build pass while the panel remains open.
// Non-finite or non-positive heights normalize identically so repeated invalid
// measurements do not trigger an infinite invalidation loop, while recovering
// to a valid measurement still requests relayout.
func (s *State) NeedsRelayout(measuredHeight, buildHeight float32, measuredAnchor, buildAnchor Rect) bool {
	if !s.open {
		return false
	}
	return normalizeMeasuredHeight(measuredHeight) != normalizeMeasuredHeight(buildHeight) ||
		normalizeRect(measuredAnchor) != normalizeRect(buildAnchor)
}

// DrainPendingCloses returns the number of undelivered OnClose notifications
// and resets the counter to zero.
func (s *State) DrainPendingCloses() int {
	n := s.pendingCloses
	s.pendingCloses = 0
	return n
}

// NeedsReturnFocus reports whether a recent Close awaits focus-return setup.
func (s *State) NeedsReturnFocus() bool {
	return s.returnFocus
}

// BeginClose arms focus restoration and starts the exit glide timer when motion
// is enabled and the current open generation has already entered. Returns the
// first candidate slot to try (1 when the active anchor was lost, 0 otherwise).
func (s *State) BeginClose(reduceMotion bool, now time.Time, exitDuration time.Duration) int {
	first := 0
	if s.anchorLost {
		first = 1
	} else if !reduceMotion && s.enteredGen == s.openGeneration && exitDuration > 0 {
		s.closingUntil = now.Add(exitDuration)
	}
	s.returnFocus = false
	return first
}

// ClosingRemaining reports whether the panel is still finishing its inert exit
// glide at now and returns the remaining wait duration. When closed without an
// active glide, ClosingUntil is cleared.
func (s *State) ClosingRemaining(reduceMotion bool, now time.Time) (time.Duration, bool) {
	if !s.open && !reduceMotion && now.Before(s.closingUntil) {
		return s.closingUntil.Sub(now), true
	}
	if !s.open {
		s.closingUntil = time.Time{}
	}
	return 0, false
}

// FocusReturnNext returns the next fallback focus candidate index to attempt if
// a previously requested focus target failed to receive focus.
func (s *State) FocusReturnNext() int {
	return s.focusReturnNext
}

// SelectFocusCandidate picks the first eligible focus candidate at or after
// first and advances FocusReturnNext past the chosen slot.
func (s *State) SelectFocusCandidate(candidates [3]FocusCandidate, first int) (int, bool) {
	if first < 0 {
		first = 0
	}
	for i := first; i < len(candidates); i++ {
		if focusCandidateEligible(candidates[i]) {
			s.focusReturnNext = i + 1
			return i, true
		}
	}
	return -1, false
}

// MarkEntered records that the current open generation has painted its first
// open frame and reports whether this call represents that first frame.
func (s *State) MarkEntered() bool {
	if !s.open || s.enteredGen == s.openGeneration {
		return false
	}
	s.enteredGen = s.openGeneration
	return true
}

// RecordMorphOffset caches the current entrance morph offset while open so the
// exit glide can retract smoothly along the same vector.
func (s *State) RecordMorphOffset(dx, dy float32) {
	if s.open {
		s.exitDX, s.exitDY = dx, dy
	}
}

// ExitMorph returns the scaled and clamped closing glide offset derived from
// the cached entrance morph offset.
func (s *State) ExitMorph() (float32, float32) {
	return exitMorphOffset(s.exitDX, s.exitDY)
}

// SetDraft updates the unconfirmed text draft, clears stale errors, advances
// the draft epoch, and schedules input focus with caret-at-end selection when
// open.
func (s *State) SetDraft(text string) {
	s.Draft = text
	s.errorText = ""
	s.epoch++
	if s.open {
		s.presetDraft = s.awaitingSource
		s.focusInput = true
		s.selection = selectionEnd
	}
}

// DraftToken returns a token capturing the open editing session's Source ID,
// Revision, and open generation, or a zero token when closed or unbound.
func (s *State) DraftToken() DraftToken {
	if !s.open || s.awaitingSource || !s.hasSource || s.source.ID == "" {
		return DraftToken{}
	}
	return DraftToken{
		ID:         s.source.ID,
		Revision:   s.source.Revision,
		Generation: s.openGeneration,
	}
}

// ReplaceDraft updates the current draft when the panel is open and bound to
// the matching nonempty source ID.
func (s *State) ReplaceDraft(id, text string) bool {
	if !s.open || s.awaitingSource || id == "" || !s.hasSource || s.source.ID != id {
		return false
	}
	s.SetDraft(text)
	return true
}

// ReplaceDraftForToken updates the current draft only when token is valid and
// still matches the active editing session's Source ID, Revision, and open
// generation.
func (s *State) ReplaceDraftForToken(token DraftToken, text string) bool {
	if !token.Valid() || token != s.DraftToken() {
		return false
	}
	s.SetDraft(text)
	return true
}

// SelectDraft schedules selecting the entire draft and focusing the text input
// on the next build while open.
func (s *State) SelectDraft() {
	if !s.open {
		return
	}
	s.focusInput = true
	s.selection = selectionAll
}

// Error returns the current inline validation message, if any.
func (s *State) Error() string {
	return s.errorText
}

// SetError records an inline validation message and schedules input focus when
// open and message is nonempty.
func (s *State) SetError(message string) {
	s.errorText = message
	if s.open && message != "" {
		s.focusInput = true
	}
}

// ClearError clears any displayed inline validation message.
func (s *State) ClearError() {
	s.errorText = ""
}

// ClearErrorForSession clears the inline validation message when the panel is
// still open on the matching generation and draft epoch.
func (s *State) ClearErrorForSession(generation, epoch uint64) {
	if s.errorText != "" && s.MatchesSession(generation, epoch) {
		s.errorText = ""
	}
}

// ActiveSource returns the currently bound Source, or a zero Source while an
// open session is awaiting its initial source binding.
func (s *State) ActiveSource() Source {
	if s.open && s.awaitingSource {
		return Source{}
	}
	return s.source
}

// SyncSource reconciles caller-supplied Source changes against the active panel
// session: binding freshly opened sessions (preserving any pre-filled draft),
// closing when Source.ID changes while open, and resetting the draft when
// Revision advances or when a closed source's Value changes.
func (s *State) SyncSource(source Source) {
	if s.open && s.awaitingSource {
		s.awaitingSource = false
		if s.presetDraft {
			s.source, s.hasSource = source, true
			s.presetDraft = false
		} else {
			s.resetDraft(source)
		}
		return
	}
	if !s.hasSource {
		s.source = source
		s.hasSource = true
		s.Draft = source.Value
		return
	}
	if s.source.ID != source.ID {
		if s.open {
			s.Close()
		}
		s.resetDraft(source)
		return
	}
	if s.source.Revision != source.Revision || (!s.open && s.source.Value != source.Value) {
		s.resetDraft(source)
	}
}

func (s *State) resetDraft(source Source) {
	s.source = source
	s.hasSource = true
	s.Draft = source.Value
	s.errorText = ""
	s.epoch++
	if s.open {
		s.focusInput = true
		s.selection = selectionOnOpen
	}
}

// HasFocusInput reports whether input focus has been scheduled for the next
// build without consuming the flag.
func (s *State) HasFocusInput() bool {
	return s.focusInput
}

// ConsumeFocusInput returns true once when an open panel has a pending request
// to focus its text editor, clearing the request.
func (s *State) ConsumeFocusInput() bool {
	if !s.open || !s.focusInput {
		return false
	}
	s.focusInput = false
	return true
}

// ConsumeTextSelection resolves and clears any pending caret or full-draft
// selection for an open text panel, returning rune offsets (start, end) and
// whether a selection update should be applied.
func (s *State) ConsumeTextSelection(multiline bool) (start, end int, apply bool) {
	if !s.open || s.selection == selectionNone {
		return 0, 0, false
	}
	sel := s.selection
	s.selection = selectionNone
	n := utf8.RuneCountInString(s.Draft)
	end = n
	if sel == selectionAll || (sel == selectionOnOpen && !multiline) {
		end = 0
	}
	return n, end, true
}
