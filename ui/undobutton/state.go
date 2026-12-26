package undobutton

import (
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
)

var undoTicketSequence atomic.Uint64

func allocateUndoTicket() uint64 {
	for {
		last := undoTicketSequence.Load()
		next := last + 1
		if next == 0 {
			panic("undobutton: undo ticket sequence exhausted")
		}
		if undoTicketSequence.CompareAndSwap(last, next) {
			return next
		}
	}
}

// Phase describes a waiting window or a caller-reported action result.
type Phase int

const (
	// Idle is ready to open a new waiting window.
	Idle Phase = iota
	// Pending allows another activation or focused Escape to cancel.
	Pending
	// Committing waits for the host's receipt and blocks activation.
	Committing
	// Succeeded displays a success receipt, never inferred from elapsed time.
	Succeeded
	// Failed displays a failed receipt; activation starts a fresh window.
	Failed
	phaseCount
)

type undoLabels [phaseCount]string

// State retains one button's state with its original object and window.
// The zero value is ready. Do not copy an active state or share it between
// controls. Methods run on the UI thread. Native unmount resets feedback and
// invalidates outstanding tickets. Host work and authoritative object changes
// remain caller-owned.
type State struct {
	phase      Phase
	ticket     uint64
	start      time.Time
	duration   time.Duration
	feedbackAt time.Time
	settled    bool
	phaseSig   *ui.Signal[Phase]
	settledSig *ui.Signal[bool]
	revSig     *ui.Signal[uint64]
	mount      *undoButtonMount
}

func (st *State) ensureSignals() {
	if st.phaseSig == nil {
		st.phaseSig = ui.NewSignal(st.phase).OwnedWrite()
		st.settledSig = ui.NewSignal(st.settled).OwnedWrite()
		st.revSig = ui.NewSignal(uint64(0)).OwnedWrite()
	}
}

func (st *State) publish() {
	if st.phaseSig == nil {
		return
	}
	st.phaseSig.Set(st.phase)
	st.settledSig.Set(st.settled)
	st.revSig.Set(st.revSig.Peek() + 1)
}

// Phase returns the current phase reactively. A nil state is idle.
func (st *State) Phase() Phase {
	if st == nil {
		return Idle
	}
	st.ensureSignals()
	return st.phaseSig.Get()
}

func (st *State) phasePeek() Phase {
	if st == nil {
		return Idle
	}
	return st.phase
}

// Settled reports reactively that success feedback has finished. The host may
// now collapse the original row, remove its object, or Reset a reusable
// standalone action. It stays true until reset.
func (st *State) Settled() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.settledSig.Get()
}

func (st *State) settledPeek() bool {
	return st != nil && st.settled
}

// Complete accepts only the current committing ticket. A nil error shows
// success; an error shows retryable failure. Stale and duplicate receipts return
// false. This updates presentation only; the host owns the actual result and
// error details.
func (st *State) Complete(ticket uint64, err error) bool {
	if st == nil || st.phase != Committing || ticket == 0 || st.ticket != ticket {
		return false
	}
	if st.mount == nil || !st.mount.button.Valid() {
		st.detachMount()
		return false
	}
	st.phase = Succeeded
	if err != nil {
		st.phase = Failed
	}
	st.feedbackAt = time.Time{}
	st.publish()
	return true
}

// Reset stops active countdown and feedback timers on the mounted button,
// immediately returns to Idle, and invalidates previous attempt tickets while
// keeping the state mounted and reusable. It does not cancel host I/O or
// reverse an already submitted action. Safe on a nil receiver and idempotent.
func (st *State) Reset() {
	if st == nil {
		return
	}
	if st.mount != nil && st.mount.state == st {
		st.mount.stopTimers()
	}
	st.ticket = 0
	st.phase, st.start, st.duration, st.feedbackAt, st.settled = Idle, time.Time{}, 0, time.Time{}, false
	st.publish()
}

func (st *State) detachMount() {
	if st == nil {
		return
	}
	if st.mount != nil {
		m := st.mount
		st.mount = nil
		if m.state == st {
			m.state = nil
			m.stopTimers()
		}
	}
	st.Reset()
}

type undoButtonMount struct {
	button            ui.Element
	state             *State
	announcedPhase    Phase
	drain             hold.RetractTracker
	drainColor        s.Color
	cancelDeadline    func()
	cancelFeedback    func()
	deadlineScheduled uint64
}

func (m *undoButtonMount) stopTimers() {
	if m.cancelDeadline != nil {
		m.cancelDeadline()
		m.cancelDeadline = nil
	}
	if m.cancelFeedback != nil {
		m.cancelFeedback()
		m.cancelFeedback = nil
	}
	m.deadlineScheduled = 0
}

func (m *undoButtonMount) detach() {
	m.stopTimers()
	if m.state != nil && m.state.mount == m {
		st := m.state
		m.state = nil
		st.mount = nil
		st.Reset()
	}
	m.state = nil
	m.drain.Clear()
}
