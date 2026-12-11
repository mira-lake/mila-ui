// Package clipboard binds native text-copy actions to their platform receipts.
package clipboard

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Status is the current platform receipt for a mounted copy action.
type Status uint8

const (
	// Idle indicates no copy attempt is currently in flight or displaying feedback.
	Idle Status = iota
	// Pending indicates a platform clipboard write is awaiting confirmation.
	Pending
	// Succeeded indicates the last clipboard write succeeded within its feedback window.
	Succeeded
	// Failed indicates the last clipboard write was refused within its feedback window.
	Failed
)

// FeedbackKey returns the generic localization key for a completed receipt.
func (s Status) FeedbackKey() string {
	switch s {
	case Succeeded:
		return "copyCopied"
	case Failed:
		return "copyFailed"
	default:
		return ""
	}
}

// Options configures a reactive clipboard copy binding.
type Options[T comparable] struct {
	// Source optionally tracks the comparable identity of the copied payload
	// (for example a document ID or revision). Changing Source retires any
	// in-flight or displayed receipt.
	Source ui.Reader[T]
	// Duration is how long Succeeded or Failed feedback persists before
	// returning to Idle. Non-positive values transition straight to Idle.
	Duration time.Duration
	// Disabled optionally reports whether the caller has disabled the bound
	// element. Bind combines it with Pending so in-flight writes disable
	// activation without overwriting caller disabled state.
	Disabled ui.Reader[bool]
	// Allow is an optional guard evaluated on activation before reading text.
	Allow func() bool
	// OnCopied is invoked once after the platform confirms a write succeeded
	// for a still-mounted, unretired attempt.
	OnCopied func(string)
}

// Bind wires click and Enter activation on b to platform clipboard writes and
// returns a reactive Status reader. It evaluates text only on activation, marks
// b Busy and Disabled while a write is pending, retires stale receipts on
// Source change or unmount, and cancels feedback timers cleanly on cleanup.
func Bind[T comparable](b ui.Element, text func() string, opts Options[T]) ui.Reader[Status] {
	c := ui.Current()
	status := ui.NewSignal(Idle)

	var attempt uint64
	var unmounted bool
	var restoreFocusPending bool
	var cancelTimer func()

	cancelPendingTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}

	retire := func() {
		attempt++
		restoreFocusPending = false
		cancelPendingTimer()
		status.Set(Idle)
	}

	if opts.Source != nil {
		initialized := false
		ui.Watch(opts.Source.Get, func(_, _ T) {
			if initialized {
				retire()
			}
			initialized = true
		})
	}

	ui.OnCleanup(func() {
		unmounted = true
		attempt++
		cancelPendingTimer()
	})

	start := func() {
		if unmounted || status.Peek() == Pending {
			return
		}
		if opts.Disabled != nil && opts.Disabled.Peek() {
			return
		}
		if opts.Allow != nil && !opts.Allow() {
			return
		}
		cancelPendingTimer()
		restoreFocusPending = b.Focused()
		attempt++
		myAttempt := attempt
		var val string
		if text != nil {
			val = text()
		}
		status.Set(Pending)
		c.WriteClipboardThen(val, func(err error) {
			if unmounted || myAttempt != attempt {
				return
			}
			if err != nil {
				if opts.Duration <= 0 {
					status.Set(Idle)
					return
				}
				status.Set(Failed)
				cancelTimer = c.After(opts.Duration, func() {
					if !unmounted && myAttempt == attempt {
						cancelTimer = nil
						status.Set(Idle)
					}
				})
				return
			}
			if opts.Duration <= 0 {
				status.Set(Idle)
			} else {
				status.Set(Succeeded)
				cancelTimer = c.After(opts.Duration, func() {
					if !unmounted && myAttempt == attempt {
						cancelTimer = nil
						status.Set(Idle)
					}
				})
			}
			if opts.OnCopied != nil {
				opts.OnCopied(val)
			}
		})
	}

	b.OnClick(start).OnShortcut(0, ui.KeyEnter, start)
	b.Busy(func() bool { return status.Get() == Pending })
	b.Disabled(func() bool {
		return status.Get() == Pending || (opts.Disabled != nil && opts.Disabled.Get())
	})
	// Register after b.Disabled so Disabled clears before focus is restored
	// when a keyboard-activated copy finishes.
	ui.Watch(status.Get, func(next, prev Status) {
		if prev == Pending && next != Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !(opts.Disabled != nil && opts.Disabled.Peek()) {
				b.Focus()
			}
		}
	})
	return status
}

// BindSimple wires click and Enter activation on b for a static source without
// extra guards or callbacks.
func BindSimple(b ui.Element, text func() string, duration time.Duration) ui.Reader[Status] {
	return Bind(b, text, Options[struct{}]{Duration: duration})
}
