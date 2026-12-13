package button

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
			panic("button: undo ticket sequence exhausted")
		}
		if undoTicketSequence.CompareAndSwap(last, next) {
			return next
		}
	}
}

// UndoButtonPhase describes a waiting window or a caller-reported action result.
type UndoButtonPhase int

const (
	// UndoIdle is ready to open a new waiting window.
	UndoIdle UndoButtonPhase = iota
	// UndoPending allows another activation or focused Escape to cancel.
	UndoPending
	// UndoCommitting waits for the host's receipt and blocks activation.
	UndoCommitting
	// UndoSucceeded displays a success receipt, never inferred from elapsed time.
	UndoSucceeded
	// UndoFailed displays a failed receipt; activation starts a fresh window.
	UndoFailed
)

// UndoButtonState retains one button's state with its original object and window.
// The zero value is ready. Do not copy an active state or share it between
// controls. Methods run on the UI thread. Native unmount resets feedback and
// invalidates outstanding tickets. Host work and authoritative object changes
// remain caller-owned.
type UndoButtonState struct {
	phase      UndoButtonPhase
	ticket     uint64
	start      time.Time
	duration   time.Duration
	feedbackAt time.Time
	settled    bool
	phaseSig   *ui.Signal[UndoButtonPhase]
	settledSig *ui.Signal[bool]
	revSig     *ui.Signal[uint64]
	mount      *undoButtonMount
}

func (st *UndoButtonState) ensureSignals() {
	if st.phaseSig == nil {
		st.phaseSig = ui.NewSignal(st.phase).OwnedWrite()
		st.settledSig = ui.NewSignal(st.settled).OwnedWrite()
		st.revSig = ui.NewSignal(uint64(0)).OwnedWrite()
	}
}

func (st *UndoButtonState) publish() {
	if st.phaseSig == nil {
		return
	}
	st.phaseSig.Set(st.phase)
	st.settledSig.Set(st.settled)
	st.revSig.Set(st.revSig.Peek() + 1)
}

// Phase returns the current phase reactively. A nil state is idle.
func (st *UndoButtonState) Phase() UndoButtonPhase {
	if st == nil {
		return UndoIdle
	}
	st.ensureSignals()
	return st.phaseSig.Get()
}

func (st *UndoButtonState) phasePeek() UndoButtonPhase {
	if st == nil {
		return UndoIdle
	}
	return st.phase
}

// Settled reports reactively that success feedback has finished. The host may
// now collapse the original row, remove its object, or Reset a reusable
// standalone action. It stays true until reset.
func (st *UndoButtonState) Settled() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.settledSig.Get()
}

func (st *UndoButtonState) settledPeek() bool {
	return st != nil && st.settled
}

// Complete accepts only the current committing ticket. A nil error shows
// success; an error shows retryable failure. Stale and duplicate receipts return
// false. This updates presentation only; the host owns the actual result and
// error details.
func (st *UndoButtonState) Complete(ticket uint64, err error) bool {
	if st == nil || st.phase != UndoCommitting || ticket == 0 || st.ticket != ticket {
		return false
	}
	st.phase = UndoSucceeded
	if err != nil {
		st.phase = UndoFailed
	}
	st.feedbackAt = time.Time{}
	st.publish()
	return true
}

// Reset immediately returns to idle and invalidates previous attempt tickets.
// It does not cancel host I/O or reverse an already submitted action.
func (st *UndoButtonState) Reset() {
	if st == nil {
		return
	}
	st.ticket = 0
	st.phase, st.start, st.duration, st.feedbackAt, st.settled = UndoIdle, time.Time{}, 0, time.Time{}, false
	st.publish()
}

// Close detaches the mounted button and invalidates its outstanding ticket.
// Call it on the UI thread when retiring the action. The state can be mounted
// again.
func (st *UndoButtonState) Close() {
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
	state             *UndoButtonState
	announcedPhase    UndoButtonPhase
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
