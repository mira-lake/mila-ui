package undobutton

import (
	"sync/atomic"
	"time"
	"weak"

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
	// Pending commits automatically when its timer expires unless the user
	// activates the button again or the host calls Reset.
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

// State retains one button's countdown, commit ticket, and receipt lifecycle
// with its original object and window. The zero value is ready. Do not copy an
// active state or share it between distinct controls. Methods run on the UI
// thread. Unmounting the button detaches presentation without cancelling an
// active countdown or invalidating an in-flight ticket; remounting the same
// state resumes showing the remaining progress or current phase. Closing the
// window drops pending timers without committing. Host work and authoritative
// object changes remain caller-owned.
type State struct {
	phase          Phase
	ticket         uint64
	start          time.Time
	duration       time.Duration
	feedbackDur    time.Duration
	feedbackAt     time.Time
	settled        bool
	ctx            weak.Pointer[ui.Context]
	onCommit       func(uint64)
	cancelDeadline func()
	cancelFeedback func()
	phaseSig       *ui.Signal[Phase]
	settledSig     *ui.Signal[bool]
	revSig         *ui.Signal[uint64]
	mount          *undoButtonMount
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

func (st *State) stopTimers() {
	if st.cancelDeadline != nil {
		st.cancelDeadline()
		st.cancelDeadline = nil
	}
	if st.cancelFeedback != nil {
		st.cancelFeedback()
		st.cancelFeedback = nil
	}
}

func (st *State) startCountdown(c *ui.Context, dur, fbDur time.Duration, onCommit func(uint64)) {
	st.stopTimers()
	st.settled = false
	st.feedbackAt = time.Time{}
	st.ticket = allocateUndoTicket()
	st.phase = Pending
	st.start = c.Now()
	st.duration = dur
	st.feedbackDur = fbDur
	st.ctx = weak.Make(c)
	st.onCommit = onCommit
	st.scheduleDeadline()
	st.publish()
}

func (st *State) scheduleDeadline() {
	if st.phase != Pending || st.cancelDeadline != nil {
		return
	}
	c := st.ctx.Value()
	if c == nil {
		return
	}
	ticket := st.ticket
	remaining := st.duration - c.Now().Sub(st.start)
	fire := func() {
		st.cancelDeadline = nil
		st.commit(ticket)
	}
	if remaining <= 0 {
		fire()
		return
	}
	st.cancelDeadline = c.After(remaining, fire)
}

func (st *State) commit(ticket uint64) {
	if st == nil || st.phase != Pending || ticket == 0 || st.ticket != ticket {
		return
	}
	onCommit := st.onCommit
	st.onCommit = nil
	st.phase = Committing
	st.publish()
	if st.phase != Committing || st.ticket != ticket {
		return
	}
	if onCommit != nil {
		onCommit(ticket)
	}
}

func (st *State) scheduleFeedback() {
	if st.phase != Succeeded || st.settled || st.cancelFeedback != nil {
		return
	}
	c := st.ctx.Value()
	if c == nil {
		return
	}
	if st.feedbackAt.IsZero() {
		st.feedbackAt = c.Now().Add(st.feedbackDur)
	}
	remaining := st.feedbackAt.Sub(c.Now())
	ticket := st.ticket
	finish := func() {
		st.cancelFeedback = nil
		if st.phase != Succeeded || st.settled || st.ticket != ticket {
			return
		}
		st.settled = true
		st.publish()
	}
	if remaining <= 0 {
		finish()
		return
	}
	st.cancelFeedback = c.After(remaining, finish)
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
// standalone action. It settles even while unmounted and stays true until reset.
func (st *State) Settled() bool {
	if st == nil {
		return false
	}
	st.ensureSignals()
	return st.settledSig.Get()
}

// Complete accepts only the current committing ticket, whether the button is
// currently mounted or unmounted. A nil error shows success and schedules
// settlement; an error shows retryable failure. Stale, reset, and duplicate
// receipts return false. This updates presentation and settlement only; the
// host owns the actual result and error details.
func (st *State) Complete(ticket uint64, err error) bool {
	if st == nil || st.phase != Committing || ticket == 0 || st.ticket != ticket {
		return false
	}
	st.phase = Succeeded
	if err != nil {
		st.phase = Failed
	}
	st.feedbackAt = time.Time{}
	if st.phase == Succeeded {
		st.scheduleFeedback()
	}
	st.publish()
	return true
}

// Reset stops active countdown and feedback timers owned by the state,
// immediately returns to Idle, and invalidates previous attempt tickets while
// keeping the state reusable. It does not cancel host I/O or reverse an already
// submitted action. Safe on a nil receiver and idempotent.
func (st *State) Reset() {
	if st == nil {
		return
	}
	st.stopTimers()
	st.ticket = 0
	st.phase, st.start, st.duration, st.feedbackDur, st.feedbackAt, st.settled = Idle, time.Time{}, 0, 0, time.Time{}, false
	st.onCommit = nil
	st.ctx = weak.Pointer[ui.Context]{}
	st.publish()
}

type undoButtonMount struct {
	button         ui.Element
	state          *State
	announcedPhase Phase
	drain          hold.RetractTracker
	drainColor     s.Color
}

func (m *undoButtonMount) attach(st *State) {
	if prev := st.mount; prev != nil && prev != m {
		prev.state = nil
		prev.drain.Clear()
	}
	m.state = st
	m.announcedPhase = st.phasePeek()
	st.mount = m
}

func (m *undoButtonMount) detach() {
	if m.state != nil && m.state.mount == m {
		m.state.mount = nil
	}
	m.state = nil
	m.drain.Clear()
}
