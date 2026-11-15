package hovercard

import (
	"sync/atomic"
	"time"
)

const (
	// DefaultOpenDelay is the hover rest duration before a cold preview opens.
	DefaultOpenDelay = 450 * time.Millisecond
	// DefaultCloseDelay is the pointer grace window allowing transit between trigger and card.
	DefaultCloseDelay = 150 * time.Millisecond
	// DefaultWarmWindow is how long after closing a scoped card sibling triggers stay warm.
	DefaultWarmWindow = 320 * time.Millisecond
	// DefaultWarmDelay is the short hover intent delay used during a warm handoff.
	DefaultWarmDelay = 60 * time.Millisecond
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
	lastClosed   uint64
	pendingToken uint64
	pendingDue   time.Time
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

// Close immediately dismisses any open HoverCard in s and clears its warm
// handoff window.
func (s *Scope) Close() {
	if s == nil {
		return
	}
	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	s.warmUntil = time.Time{}
	s.lastClosed = 0
	s.pendingToken = 0
	s.pendingDue = time.Time{}
}

func (s *Scope) owns(token uint64) bool {
	return s != nil && token != 0 && s.activeToken == token
}

func (s *Scope) isWarm(token uint64, now time.Time) bool {
	if s == nil || now.IsZero() {
		return false
	}
	if s.activeToken != 0 && s.activeToken != token {
		return true
	}
	return !s.warmUntil.IsZero() && !now.After(s.warmUntil) && s.lastClosed != token
}

func (s *Scope) armPending(token uint64, due time.Time) bool {
	if s == nil {
		return false
	}
	notify := s.pendingToken != token && s.activeToken != 0 && s.activeToken != token
	s.pendingToken = token
	s.pendingDue = due
	return notify
}

func (s *Scope) clearPending(token uint64) {
	if s == nil || s.pendingToken != token {
		return
	}
	s.pendingToken = 0
	s.pendingDue = time.Time{}
}

func (s *Scope) preempted(token uint64, now time.Time) bool {
	if s == nil || s.pendingToken == 0 || s.pendingToken == token || now.IsZero() {
		return false
	}
	return !now.Before(s.pendingDue)
}

func (s *Scope) hasPendingOther(token uint64) bool {
	return s != nil && s.pendingToken != 0 && s.pendingToken != token
}

// claim marks token as the active card in s and returns whether another open
// sibling card was evicted along with its previous vertical anchor coordinate.
func (s *Scope) claim(token uint64, id string, anchorY float32, now time.Time, warmWindow time.Duration) (evicted bool, warm bool, prevY float32) {
	if s == nil {
		return false, false, 0
	}
	evicted = s.activeToken != 0 && s.activeToken != token
	prevY = s.activeY
	warm = evicted || (!s.warmUntil.IsZero() && !now.After(s.warmUntil))
	s.activeToken = token
	s.activeID = id
	s.activeY = anchorY
	if s.pendingToken == token {
		s.pendingToken = 0
		s.pendingDue = time.Time{}
	}
	if warmWindow > 0 && !now.IsZero() {
		s.warmUntil = now.Add(warmWindow)
	} else {
		s.warmUntil = time.Time{}
	}
	return evicted, warm, prevY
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
	}
}

func (s *Scope) release(token uint64, now time.Time, warmWindow time.Duration, clearWarm bool) {
	if s == nil {
		return
	}
	if s.pendingToken == token {
		s.pendingToken = 0
		s.pendingDue = time.Time{}
	}
	if s.activeToken != token {
		return
	}
	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	s.lastClosed = token
	if clearWarm || warmWindow <= 0 || now.IsZero() {
		s.warmUntil = time.Time{}
		return
	}
	s.warmUntil = now.Add(warmWindow)
}
