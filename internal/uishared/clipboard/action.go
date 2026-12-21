// Package clipboard binds native text-copy actions to their platform receipts.
package clipboard

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	// Busy optionally reports external work that blocks activation and
	// keeps the busy indicator active across clipboard receipts.
	Busy func() bool
	// Allow is an optional guard evaluated on activation before reading text.
	Allow func() bool
	// OnCopied is invoked once after the platform confirms a write succeeded
	// for a still-mounted, unretired attempt.
	OnCopied func(string)
}

type rawOptions struct {
	duration time.Duration
	disabled func() bool
	busy     func() bool
	allow    func() bool
	onCopied func(string)
}

func watchClipboardSource(sample func() bool, retire func()) {
	var same bool
	ui.WatchFunc(func() struct{} {
		same = sample()
		return struct{}{}
	}, func(_, _ struct{}) {
		retire()
	}, func(_, _ struct{}) bool {
		return same
	})
}

// Bind wires click and Enter activation on b to platform clipboard writes and
// returns a reactive Status reader. It evaluates text only on activation, marks
// b busy and blocks activation while a write is pending, retires stale receipts on
// Source change or unmount, and cancels feedback timers cleanly on cleanup.
func Bind[T comparable](b ui.Element, text func() string, opts Options[T]) ui.Reader[Status] {
	var watchSource func(func())
	if src := mount.OptionalGetter(opts.Source); src != nil {
		watchSource = func(retire func()) {
			var next, prev T
			watchClipboardSource(func() bool {
				next = src()
				return prev == next
			}, func() {
				retire()
				prev = next
			})
		}
	}
	return bind(b, text, watchSource, rawOptions{
		duration: opts.Duration,
		disabled: mount.OptionalGetter(opts.Disabled),
		busy:     opts.Busy,
		allow:    opts.Allow,
		onCopied: opts.OnCopied,
	})
}

func bind(b ui.Element, text func() string, watchSource func(func()), opts rawOptions) ui.Reader[Status] {
	c := ui.Current()
	status := ui.NewSignal(Idle)

	var attempt uint64
	var unmounted bool
	var cancelTimer func()

	cancelPendingTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}

	if watchSource != nil {
		watchSource(func() {
			// An async source can publish its first value after a write
			// has started or its receipt has already arrived.
			if status.Peek() == Idle {
				return
			}
			attempt++
			cancelPendingTimer()
			status.Set(Idle)
		})
	}

	ui.OnCleanup(func() {
		unmounted = true
		attempt++
		cancelPendingTimer()
		b = ui.Element{}
	})

	externalBusy := func() bool { return opts.busy != nil && opts.busy() }
	externalLock := func() bool { return externalBusy() || (opts.disabled != nil && opts.disabled()) }
	busy := func() bool { return status.Get() == Pending || externalBusy() }
	blocked := func() bool { return status.Get() == Pending || externalLock() }

	start := func(requireFocus bool) {
		ui.Flush()
		if unmounted || !b.Valid() || ui.Untrack(blocked) || (requireFocus && !b.Focused()) {
			return
		}
		if opts.allow != nil && !opts.allow() {
			return
		}
		cancelPendingTimer()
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
				if opts.duration <= 0 {
					status.Set(Idle)
					return
				}
				status.Set(Failed)
				cancelTimer = c.After(opts.duration, func() {
					if !unmounted && myAttempt == attempt {
						cancelTimer = nil
						status.Set(Idle)
					}
				})
				return
			}
			if opts.duration <= 0 {
				status.Set(Idle)
			} else {
				status.Set(Succeeded)
				cancelTimer = c.After(opts.duration, func() {
					if !unmounted && myAttempt == attempt {
						cancelTimer = nil
						status.Set(Idle)
					}
				})
			}
			if opts.onCopied != nil {
				opts.onCopied(val)
			}
		})
	}

	mount.BindAvailableClick(b, blocked, func() { start(false) })
	b.OnShortcut(0, ui.KeyEnter, func() { start(true) })
	// Keep the caller's native Disabled flag entirely independent. The
	// shield takes pointer hits so a blocked press cannot reach a parent.
	b.Busy(busy).AccessDisabled(blocked)
	shield, ok := paintutil.PassiveLeaf(b, s.Of(s.Position(s.Absolute), s.Insets(0), s.ZIndex(100), s.Dynamic(func() s.Attr {
		if busy() {
			return s.Cursor(s.CursorProgress)
		}
		return s.Cursor(s.CursorDefault)
	})))
	if ok {
		shield.Disabled(true).Hidden(func() bool { return !blocked() })
	}
	// Release focus only for external locks. Pending writes keep keyboard
	// focus for retries, and the caller owns IgnoreInput and Disabled.
	if opts.disabled != nil || opts.busy != nil {
		focused := ui.NewSignal(false).OwnedWrite()
		b.FocusBind(focused, true)
		ui.Watch(func() bool {
			return focused.Get() && externalLock()
		}, func(blur, _ bool) {
			if blur {
				c.Post(func() {
					if !unmounted && b.Valid() && ui.Untrack(b.Focused) && ui.Untrack(externalLock) {
						focused.Set(false)
					}
				})
			}
		})
	}
	return status
}
