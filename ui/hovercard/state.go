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
	activeToken      uint64
	activeID         string
	activeY          float32
	warmUntil        time.Time
	lastClosed       uint64
	lastClosedY      float32
	lastClosedAt     time.Time
	pendingToken     uint64
	pendingDue       time.Time
	pendingClaimedAt time.Time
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
	s.lastClosedY = 0
	s.lastClosedAt = time.Time{}
	s.pendingToken = 0
	s.pendingDue = time.Time{}
	s.pendingClaimedAt = time.Time{}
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
	s.pendingClaimedAt = time.Time{}
	return notify
}

func (s *Scope) clearPending(token uint64) {
	if s == nil || s.pendingToken != token {
		return
	}
	s.pendingToken = 0
	s.pendingDue = time.Time{}
	s.pendingClaimedAt = time.Time{}
}

func (s *Scope) preempted(token uint64, now time.Time) bool {
	if s == nil || s.pendingToken == 0 || s.pendingToken == token || now.IsZero() {
		return false
	}
	if now.Before(s.pendingDue) {
		return false
	}
	if !s.pendingClaimedAt.IsZero() && !s.pendingClaimedAt.Equal(now) {
		s.pendingToken = 0
		s.pendingDue = time.Time{}
		s.pendingClaimedAt = time.Time{}
		return false
	}
	s.pendingClaimedAt = now
	return true
}

func (s *Scope) hasPendingOther(token uint64) bool {
	return s != nil && s.pendingToken != 0 && s.pendingToken != token
}

// claim marks token as the active card in s and returns whether an active
// sibling card still needs invalidation (evicted), whether a sibling was
// replaced on this frame (swapped), whether warm timing applies, and the
// replaced sibling's anchor Y coordinate.
func (s *Scope) claim(token uint64, id string, anchorY float32, now time.Time, warmWindow time.Duration) (evicted bool, swapped bool, warm bool, prevY float32) {
	if s == nil {
		return false, false, false, 0
	}
	evicted = s.activeToken != 0 && s.activeToken != token
	justPreempted := !evicted && s.lastClosed != 0 && s.lastClosed != token && !now.IsZero() && s.lastClosedAt.Equal(now)
	swapped = evicted || justPreempted
	if evicted {
		prevY = s.activeY
	} else if justPreempted {
		prevY = s.lastClosedY
	}
	warm = swapped || (!s.warmUntil.IsZero() && !now.After(s.warmUntil))
	s.activeToken = token
	s.activeID = id
	s.activeY = anchorY
	if s.pendingToken == token || (!s.pendingDue.IsZero() && !now.Before(s.pendingDue)) {
		s.pendingToken = 0
		s.pendingDue = time.Time{}
		s.pendingClaimedAt = time.Time{}
	}
	if warmWindow > 0 && !now.IsZero() {
		s.warmUntil = now.Add(warmWindow)
	} else {
		s.warmUntil = time.Time{}
	}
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
	}
}

func (s *Scope) release(token uint64, now time.Time, warmWindow time.Duration, clearWarm bool) {
	if s == nil {
		return
	}
	if s.pendingToken == token {
		s.pendingToken = 0
		s.pendingDue = time.Time{}
		s.pendingClaimedAt = time.Time{}
	}
	if s.activeToken != token {
		return
	}
	s.lastClosed = token
	s.lastClosedY = s.activeY
	s.lastClosedAt = now
	s.activeToken = 0
	s.activeID = ""
	s.activeY = 0
	if clearWarm || warmWindow <= 0 || now.IsZero() {
		s.warmUntil = time.Time{}
		return
	}
	s.warmUntil = now.Add(warmWindow)
}
