package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func noopCancel() {}

// ScheduleAction posts action to run once on the UI thread after the current
// build or handler batch settles, outside owned reactive scopes. When called
// inside a reactive owner, unmounting cancels the pending action automatically.
// A nil action is a no-op and touches no UI state. The returned cancel function
// discards the pending action if it has not yet run.
func ScheduleAction(action func()) (cancel func()) {
	if action == nil {
		return noopCancel
	}
	c := ui.Current()
	canceled := false
	cancel = func() { canceled = true }
	ui.OnCleanup(cancel)
	c.Post(func() {
		if canceled {
			return
		}
		canceled = true
		action()
	})
	return cancel
}

type scheduledAction struct {
	gen      uint64
	fn       func()
	canceled bool
}

// SchedulerOptions configures optional live gating for a Scheduler.
type SchedulerOptions struct {
	// Disabled optionally supplies the host's live disabled or unavailable
	// state. When provided, Scheduler checks Disabled.Peek() immediately
	// before each queued action runs, so changes between Schedule and Post
	// delivery—or made by an earlier action in the same batch—suppress later
	// actions even when the host is offscreen.
	Disabled ui.Reader[bool]
}

// Scheduler dispatches deferred one-shot UI-thread actions bound to a mounted
// component's lifetime via Context.Post without overwriting the host's own
// Draw, DrawOver, or ObserveInput callbacks. Delivery never blocks on painting
// so actions on offscreen elements still drain cleanly.
type Scheduler struct {
	c             *ui.Context
	host          ui.Element
	hasHost       bool
	disabledSrc   ui.Reader[bool]
	paintDisabled bool
	disposed      bool
	postScheduled bool
	gen           uint64
	pending       []*scheduledAction
}

// NewScheduler creates a deferred action scheduler tied to the active reactive
// owner's lifetime. Actions always drain via Context.Post at batch end (never
// gated on paint), checking live mount/host validity and live disabled state
// right before each action executes. Pass SchedulerOptions{Disabled: reader}
// for synchronous availability gating across offscreen, pre-paint, and
// same-batch transitions. When Disabled is omitted and host is valid,
// NewScheduler mounts a lightweight passive probe child to observe inherited
// ancestor Disabled state once painted.
func NewScheduler(host ui.Element, opts ...SchedulerOptions) *Scheduler {
	if len(opts) > 1 {
		panic("mount: NewScheduler takes at most one SchedulerOptions")
	}
	c := ui.Current()
	sc := &Scheduler{c: c}
	if len(opts) == 1 && !readers.IsNil(opts[0].Disabled) {
		sc.disabledSrc = opts[0].Disabled
	}
	ui.OnCleanup(func() { sc.Close() })
	if !host.Valid() {
		return sc
	}
	sc.host = host
	sc.hasHost = true
	host.Children(func() {
		ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Insets(0),
				s.MinWidth(1),
				s.MinHeight(1),
			).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(p *ui.Painter, _ ui.Rect) {
				if sc.disposed {
					return
				}
				hostDisabled := sc.disabledSrc != nil && sc.disabledSrc.Peek()
				sc.paintDisabled = p.Disabled() && !hostDisabled
			})
	})
	return sc
}

func (sc *Scheduler) isDisabled() bool {
	if sc.disabledSrc != nil && sc.disabledSrc.Peek() {
		return true
	}
	return sc.paintDisabled
}

func (sc *Scheduler) drain() {
	sc.postScheduled = false
	if sc.disposed || len(sc.pending) == 0 {
		return
	}
	batch := sc.pending
	sc.pending = nil
	for _, item := range batch {
		if sc.disposed || item.canceled || item.gen != sc.gen {
			continue
		}
		if sc.hasHost && !sc.host.Valid() {
			continue
		}
		if sc.isDisabled() {
			continue
		}
		item.canceled = true
		item.fn()
	}
}

// Schedule queues action to run once on the UI thread via Context.Post outside
// owned scopes. It may be called from a view body, a Watch apply, an event
// handler, or a timer. A nil action or a call on a nil or closed Scheduler is
// a no-op.
func (sc *Scheduler) Schedule(action func()) (cancel func()) {
	if sc == nil || action == nil || sc.disposed || sc.c == nil {
		return noopCancel
	}
	item := &scheduledAction{gen: sc.gen, fn: action}
	cancel = func() { item.canceled = true }
	sc.pending = append(sc.pending, item)
	if !sc.postScheduled {
		sc.postScheduled = true
		sc.c.Post(func() { sc.drain() })
	}
	return cancel
}

// Disabled reports whether the scheduler currently observes a disabled host,
// combining the live Disabled reader (if configured) with the most recently
// painted inherited disabled state.
func (sc *Scheduler) Disabled() bool {
	if sc == nil {
		return false
	}
	return sc.isDisabled()
}

// CancelAll discards all queued and posted actions that have not yet run
// without closing the scheduler.
func (sc *Scheduler) CancelAll() {
	if sc == nil {
		return
	}
	sc.gen++
	clear(sc.pending)
	sc.pending = sc.pending[:0]
}

// Close cancels all pending actions and permanently disposes sc. Calling Close
// more than once is a no-op.
func (sc *Scheduler) Close() {
	if sc == nil || sc.disposed {
		return
	}
	sc.disposed = true
	sc.CancelAll()
	sc.host = ui.Element{}
	sc.disabledSrc = nil
	sc.c = nil
}
