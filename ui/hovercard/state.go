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
	services     ui.Services

	// Alternate bindings so a successor can hide a panel already built
	// in this pass. Reuse the pair across triggers in this scope.
	panels       [2]ui.Handle
	panelIndex   int
	exitingToken uint64
	exitLayer    ui.Handle
}

// IsOpen reports whether any HoverCard in s is currently open.
func (s *Scope) IsOpen() bool {
	return s != nil && s.activeToken != 0
}

// ActiveID returns the Options.ID (or generated local identifier) of the
// currently open HoverCard in s, or the empty string when none is open.
func (s *Scope) ActiveID() string {
	if s == nil || s.activeToken == 0 {
		return ""
	}
	return s.activeID
}

// Close immediately dismisses any open HoverCard in s, cancels pending hover,
// and clears the warm handoff window.
func (s *Scope) Close() {
	if s == nil {
		return
	}
	if s.activeToken != 0 || s.pendingToken != 0 {
		s.closeEpoch++
		s.services.Invalidate()
	}
	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	s.pendingToken = 0
	s.exitingToken = 0
	s.clearWarmth()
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

func (s *Scope) armPending(token uint64, services ui.Services) bool {
	if s == nil {
		return false
	}
	notify := s.pendingToken != token && s.activeToken != 0 && s.activeToken != token
	s.pendingToken = token
	s.services = services
	return notify
}

func (s *Scope) clearPending(token uint64) {
	if s == nil || s.pendingToken != token {
		return
	}
	s.pendingToken = 0
}

func (s *Scope) hasPendingOther(token uint64) bool {
	return s != nil && s.pendingToken != 0 && s.pendingToken != token
}

func (s *Scope) markExiting(token uint64) {
	if s != nil && token != 0 && s.activeToken == 0 {
		s.exitingToken = token
	}
}

func (s *Scope) clearExiting(token uint64) {
	if s != nil && s.exitingToken == token {
		s.exitingToken = 0
	}
}

// claim makes token active and hides any previous panel or exit fade layer
// already built in this pass. evicted tells the caller to rebuild so the
// previous trigger observes the loss of ownership and drops any residual exit
// layer. swapped selects warm motion for a direct active-to-active handoff.
func (s *Scope) claim(c *ui.Context, token uint64, id string, anchorY float32, now time.Time, warmWindow time.Duration) (evicted bool, swapped bool, warm bool, prevY float32) {
	if s == nil {
		return false, false, false, 0
	}
	wasActive := s.activeToken != 0 && s.activeToken != token
	hadExiting := s.exitingToken != 0 && s.exitingToken != token
	evicted = wasActive || hadExiting
	if previous := c.Resolve(s.panels[s.panelIndex]); previous.Valid() {
		previous.Hidden(true).Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		s.panelIndex = 1 - s.panelIndex
	}
	if hadExiting {
		if prevExit := c.Resolve(s.exitLayer); prevExit.Valid() {
			prevExit.Hidden(true).Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}
	}
	s.exitingToken = 0
	warm = warmWindow > 0 && s.isWarm(token, now)
	swapped = wasActive && warm
	if swapped {
		prevY = s.activeY
	}
	s.activeToken = token
	s.activeY = anchorY
	s.services = c.Services()
	s.clearPending(token)
	s.touch(token, id, anchorY, now, warmWindow)
	return evicted, swapped, warm, prevY
}

func (s *Scope) touch(token uint64, id string, anchorY float32, now time.Time, warmWindow time.Duration) {
	if s == nil || s.activeToken != token {
		return
	}
	s.activeID = id
	if anchorY > 0 {
		s.activeY = anchorY
	}
	if warmWindow > 0 && !now.IsZero() {
		s.warmUntil = now.Add(warmWindow)
	} else {
		s.warmUntil = time.Time{}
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
	if clearWarm || warmWindow <= 0 || now.IsZero() {
		s.warmUntil = time.Time{}
		return
	}
	s.warmUntil = now.Add(warmWindow)
}
