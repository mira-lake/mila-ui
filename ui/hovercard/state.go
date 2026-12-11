package hovercard

import (
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

const (
	// DefaultOpenDelay is the hover rest duration before a cold preview opens.
	DefaultOpenDelay = overlay.HoverOpenDelay
	// SlowOpenDelay is the deliberate cold-hover dwell before opening heavy
	// intelligence hover cards in dense navigation lists.
	SlowOpenDelay = overlay.HoverSlowOpenDelay
	// SlowWarmDelay is the calm warm-handoff debounce between adjacent heavy
	// intelligence hover cards once one is open.
	SlowWarmDelay = overlay.HoverSlowWarmDelay
	// DefaultCloseDelay is the pointer grace window allowing transit between trigger and card.
	DefaultCloseDelay = overlay.HoverPanelCloseDelay
	// DefaultWarmWindow is how long after closing a scoped card sibling triggers stay warm.
	DefaultWarmWindow = overlay.HoverWarmWindow
	// DefaultWarmDelay is the hover intent delay used during a warm handoff (0 switches immediately).
	DefaultWarmDelay time.Duration = 0
)

var nextCardToken atomic.Uint64

type scopeView struct {
	activeToken  uint64
	activeID     string
	pendingToken uint64
	closeEpoch   uint64
}

type scopeCallbacks struct {
	token           uint64
	onEvict         func()
	onKillExit      func()
	onClose         func()
	onPending       func()
	onCancelPending func()
}

// Scope coordinates multiple HoverCard instances within a single window, list,
// or document region so at most one preview is open at a time and rapid pointer
// movement across sibling triggers hands off smoothly.
//
// The zero value is ready for use. Keep each Scope on the owning window or view
// model rather than in package-global state.
type Scope struct {
	activeToken  uint64
	activeID     string
	activeY      float32
	warmUntil    time.Time
	lastNow      time.Time
	lastClosed   uint64
	pendingToken uint64
	closeEpoch   uint64
	exitingToken uint64

	activeCB  *scopeCallbacks
	pendingCB *scopeCallbacks
	exitCB    *scopeCallbacks

	viewSig *ui.Signal[scopeView]
}

func (s *Scope) ensureSig() *ui.Signal[scopeView] {
	if s.viewSig == nil {
		s.viewSig = ui.NewSignal(scopeView{
			activeToken:  s.activeToken,
			activeID:     s.activeID,
			pendingToken: s.pendingToken,
			closeEpoch:   s.closeEpoch,
		}).OwnedWrite()
	}
	return s.viewSig
}

func (s *Scope) publish() {
	if s == nil || s.viewSig == nil {
		return
	}
	next := scopeView{
		activeToken:  s.activeToken,
		activeID:     s.activeID,
		pendingToken: s.pendingToken,
		closeEpoch:   s.closeEpoch,
	}
	if s.viewSig.Peek() != next {
		s.viewSig.Set(next)
	}
}

// IsOpen reports whether any HoverCard in s is currently open. Reading it
// inside a reactive binding or memo subscribes to open/close transitions.
func (s *Scope) IsOpen() bool {
	if s == nil {
		return false
	}
	return s.ensureSig().Get().activeToken != 0
}

// ActiveID returns the Options.ID (or generated local identifier) of the
// currently open HoverCard in s, or the empty string when none is open.
// Reading it inside a reactive binding or memo subscribes to active-card changes.
func (s *Scope) ActiveID() string {
	if s == nil {
		return ""
	}
	v := s.ensureSig().Get()
	if v.activeToken == 0 {
		return ""
	}
	return v.activeID
}

// Close immediately dismisses any open HoverCard in s, cancels pending hover,
// and clears the warm handoff window.
func (s *Scope) Close() {
	if s == nil {
		return
	}
	s.closeEpoch++
	activeCB := s.activeCB
	pendingCB := s.pendingCB
	exitCB := s.exitCB

	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	s.pendingToken = 0
	s.exitingToken = 0
	s.activeCB = nil
	s.pendingCB = nil
	s.exitCB = nil
	s.clearWarmth()
	s.publish()

	if exitCB != nil && exitCB.onKillExit != nil {
		exitCB.onKillExit()
	}
	if pendingCB != nil && pendingCB != activeCB && pendingCB.onClose != nil {
		pendingCB.onClose()
	}
	if activeCB != nil && activeCB.onClose != nil {
		activeCB.onClose()
	}
}

func (s *Scope) epoch() uint64 {
	if s == nil {
		return 0
	}
	return s.closeEpoch
}

func (s *Scope) isPending(token uint64, epoch uint64) bool {
	if s == nil {
		return true
	}
	return s.closeEpoch == epoch && s.pendingToken == token
}

func (s *Scope) clearWarmth() {
	if s != nil {
		s.warmUntil = time.Time{}
		s.lastClosed = 0
	}
}

func (s *Scope) owns(token uint64) bool {
	return s != nil && token != 0 && s.activeToken == token
}

func (s *Scope) isWarm(token uint64, now time.Time) bool {
	if s == nil || now.IsZero() || s.warmUntil.IsZero() {
		return false
	}
	if s.activeToken != 0 {
		return s.activeToken != token
	}
	return !now.After(s.warmUntil) && s.lastClosed != token
}

func (s *Scope) armPending(cb *scopeCallbacks) {
	if s == nil || cb == nil {
		return
	}
	if s.pendingToken == cb.token && s.pendingCB == cb {
		return
	}
	prevPending := s.pendingCB
	s.pendingToken = cb.token
	s.pendingCB = cb
	s.publish()
	if prevPending != nil && prevPending != cb && prevPending.onCancelPending != nil {
		prevPending.onCancelPending()
	}
	if s.activeCB != nil && s.activeCB.token != cb.token && s.activeCB.onPending != nil {
		s.activeCB.onPending()
	}
}

func (s *Scope) clearPending(token uint64) {
	if s == nil || s.pendingToken != token {
		return
	}
	s.pendingToken = 0
	s.pendingCB = nil
	s.publish()
}

func (s *Scope) hasPendingOther(token uint64) bool {
	return s != nil && s.pendingToken != 0 && s.pendingToken != token
}

func (s *Scope) markExiting(cb *scopeCallbacks) {
	if s == nil || cb == nil || cb.token == 0 || s.activeToken != 0 {
		return
	}
	if s.exitCB != nil && s.exitCB != cb && s.exitCB.onKillExit != nil {
		prev := s.exitCB
		s.exitCB = nil
		s.exitingToken = 0
		prev.onKillExit()
	}
	s.exitingToken = cb.token
	s.exitCB = cb
}

func (s *Scope) clearExiting(token uint64) {
	if s == nil || s.exitingToken != token {
		return
	}
	s.exitingToken = 0
	s.exitCB = nil
}

// claim makes cb active and synchronously evicts any previous open card or
// active exit fade so sibling handoffs never ghost regardless of mount order.
func (s *Scope) claim(cb *scopeCallbacks, id string, anchorY float32, now time.Time, warmWindow time.Duration) (swapped bool, warm bool, prevY float32) {
	if s == nil || cb == nil {
		return false, false, 0
	}
	token := cb.token
	wasActive := s.activeToken != 0 && s.activeToken != token
	prevActive := s.activeCB
	prevPending := s.pendingCB
	prevExit := s.exitCB
	if prevActive != nil && prevActive.token == token {
		prevActive = nil
	}
	if prevPending != nil && prevPending.token == token {
		prevPending = nil
	}
	if prevExit != nil && prevExit.token == token {
		prevExit = nil
	}

	warm = warmWindow > 0 && s.isWarm(token, now)
	swapped = wasActive && warm
	if swapped {
		prevY = s.activeY
	}

	s.activeToken = token
	s.activeCB = cb
	s.activeY = anchorY
	s.exitingToken = 0
	s.exitCB = nil
	s.pendingToken = 0
	s.pendingCB = nil
	s.touch(token, id, anchorY, now, warmWindow)
	s.publish()

	if prevPending != nil && prevPending.onCancelPending != nil {
		prevPending.onCancelPending()
	}
	if prevExit != nil && prevExit.onKillExit != nil {
		prevExit.onKillExit()
	}
	if prevActive != nil && prevActive.onEvict != nil {
		prevActive.onEvict()
	}
	return swapped, warm, prevY
}

func (s *Scope) touch(token uint64, id string, anchorY float32, now time.Time, warmWindow time.Duration) {
	if s == nil || s.activeToken != token {
		return
	}
	changed := s.activeID != id
	s.activeID = id
	if anchorY > 0 {
		s.activeY = anchorY
	}
	if !now.IsZero() {
		s.lastNow = now
	}
	if warmWindow > 0 && !now.IsZero() {
		s.warmUntil = now.Add(warmWindow)
	} else {
		s.warmUntil = time.Time{}
	}
	if changed {
		s.publish()
	}
}

func (s *Scope) release(token uint64, now time.Time, warmWindow time.Duration, clearWarm bool) {
	if s == nil {
		return
	}
	s.clearPending(token)
	if s.activeToken != token {
		return
	}
	s.lastClosed = token
	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	s.activeCB = nil
	if clearWarm || warmWindow <= 0 || now.IsZero() {
		s.warmUntil = time.Time{}
	} else {
		s.warmUntil = now.Add(warmWindow)
	}
	s.publish()
}
