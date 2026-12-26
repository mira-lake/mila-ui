package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Presence coordinates a modal or anchored overlay's presentation signal
// against a host open signal, availability predicate, refusable dismissal, and
// optional exit-animation hold.
type Presence struct {
	open      *ui.Signal[bool]
	available func() bool
	onDismiss func()
	present   *ui.Signal[bool]
	desired   bool
	deciding  bool
	hold      bool
	alive     bool
}

// NewPresence creates a Presence controller bound to the active reactive owner.
// When available is non-nil and reports false, the presentation layer hides
// without mutating open or invoking onDismiss. Native or explicit dismissal
// follows the refusable-dismiss order: set open false, invoke onDismiss, then
// reconcile against live open, availability, and Hold state.
func NewPresence(open *ui.Signal[bool], available func() bool, onDismiss func()) *Presence {
	p := &Presence{
		open:      open,
		available: available,
		onDismiss: onDismiss,
		alive:     true,
	}
	initOpen := open != nil && open.Peek() && p.isAvailablePeek()
	p.present = ui.NewSignal(initOpen)
	p.desired = initOpen
	ui.OnCleanup(func() { p.alive = false })

	if open != nil || available != nil {
		readers.WatchInt(func() int {
			bits := 0
			if open != nil && open.Get() {
				bits |= 1
			}
			if available == nil || available() {
				bits |= 2
			}
			return bits
		}, func(next, _ int) {
			if !p.alive || p.deciding {
				return
			}
			wantOpen := next&1 != 0
			avail := next&2 != 0
			if !avail {
				p.hold = false
				p.Set(false)
				return
			}
			if wantOpen {
				p.Set(true)
				return
			}
			if !p.hold {
				p.Set(false)
			}
		})
	}

	ui.Watch(p.present.Get, func(cur, prev bool) {
		if !p.alive || cur == p.desired {
			return
		}
		if prev && !cur && p.desired {
			p.RequestDismiss()
		}
	})
	return p
}

func (p *Presence) isAvailablePeek() bool {
	if p.available == nil {
		return true
	}
	return ui.Untrack(p.available)
}

// Signal returns the presentation signal suitable for ui.DialogBase or
// ui.PopoverBase.
func (p *Presence) Signal() *ui.Signal[bool] {
	if p == nil {
		return ui.NewSignal(false)
	}
	return p.present
}

// Set explicitly updates the presentation signal and desired mounted state.
func (p *Presence) Set(on bool) {
	if p == nil || p.present == nil {
		return
	}
	p.desired = on
	if p.present.Peek() != on {
		p.present.Set(on)
	}
}

// Hold keeps the presentation layer mounted while an exit animation runs.
// Calling Hold(false) reconciles presentation with the live open and
// availability state.
func (p *Presence) Hold(on bool) {
	if p == nil || !p.alive {
		return
	}
	p.hold = on
	avail := p.isAvailablePeek()
	if !avail {
		p.hold = false
		p.Set(false)
		return
	}
	if on {
		p.Set(true)
		return
	}
	want := p.open != nil && p.open.Peek()
	p.Set(want)
}

// RequestDismiss runs the refusable dismissal cycle: when available and open,
// it clears open, calls onDismiss, and reconciles presentation against live
// open, availability, and Hold state so synchronous open.Set(true) or Hold(true)
// keeps the layer mounted.
func (p *Presence) RequestDismiss() {
	if p == nil || !p.alive || p.deciding {
		return
	}
	if !p.isAvailablePeek() {
		p.hold = false
		p.Set(false)
		return
	}
	if p.open == nil || !p.open.Peek() {
		p.Set(p.hold)
		return
	}
	// A direct call between handlers may synchronously flush the open
	// watcher. Defer presentation changes until the owner has decided.
	p.deciding = true
	defer func() { p.deciding = false }()
	p.open.Set(false)
	if p.alive && p.onDismiss != nil {
		p.onDismiss()
	}
	if !p.alive {
		return
	}
	if !p.isAvailablePeek() {
		p.hold = false
		p.Set(false)
		return
	}
	if p.open.Peek() || p.hold {
		p.Set(true)
		return
	}
	p.Set(false)
}
