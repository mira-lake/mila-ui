// Package clipboard binds native text-copy actions to their platform receipts.
package clipboard

import (
	"reflect"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	clipboardDisabledProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(0),
		s.Top(0),
		s.Size(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
	clipboardWatchDisabledStyle = s.Of(
		s.Position(s.Absolute),
		s.Size(0),
		s.Disabled(s.Width(1)),
	)
)

func mountClipboardProbe(host ui.Element, style s.Attr) (el ui.Element, ok bool) {
	if !host.Valid() {
		return ui.Element{}, false
	}
	host.Children(func() {
		el = ui.Box().Style(style).AccessHidden(true).DimDisabled(false)
	})
	return el, el.Valid()
}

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
	disabled ui.Reader[bool]
	busy     func() bool
	allow    func() bool
	onCopied func(string)
}

func isNilReader(r any) bool {
	if r == nil {
		return true
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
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
	if !isNilReader(opts.Source) {
		src := opts.Source
		watchSource = func(retire func()) {
			var next, prev T
			watchClipboardSource(func() bool {
				next = src.Get()
				return prev == next
			}, func() {
				retire()
				prev = next
			})
		}
	}
	return bind(b, text, watchSource, rawOptions{
		duration: opts.Duration,
		disabled: opts.Disabled,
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

	disSentinel, _ := mountClipboardProbe(b, clipboardDisabledProbeStyle)
	disLeaf, hasDisLeaf := mountClipboardProbe(b, clipboardWatchDisabledStyle)
	ui.OnCleanup(func() {
		unmounted = true
		attempt++
		cancelPendingTimer()
		disSentinel = ui.Element{}
		disLeaf = ui.Element{}
	})

	busy := func() bool {
		return status.Get() == Pending || (opts.busy != nil && opts.busy())
	}
	blocked := func() bool {
		return busy() || (opts.disabled != nil && opts.disabled.Get())
	}
	disabledNow := func() bool {
		if !b.Valid() {
			return true
		}
		if !disSentinel.Valid() {
			return false
		}
		if _, _, ok := disSentinel.WindowToLocal(0, 0); ok {
			return false
		}
		_, _, ok := b.WindowToLocal(0, 0)
		return ok
	}

	var (
		primaryPressed bool
		pressCanceled  bool
		blockClick     bool
	)
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blockClick = false
			if ev.Button == 0 {
				primaryPressed = !ui.Untrack(blocked) && !disabledNow()
				pressCanceled = !primaryPressed
			} else {
				primaryPressed = false
				pressCanceled = true
			}
		case ui.PointerCancel:
			primaryPressed = false
			pressCanceled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryPressed = false
				return
			}
			ui.Flush()
			wasPrimary := primaryPressed
			wasCanceled := pressCanceled
			primaryPressed = false
			pressCanceled = false
			reject := !wasPrimary || wasCanceled || ui.Untrack(blocked) || disabledNow()
			r := b.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if reject && inBox {
				blockClick = true
				c.Post(func() {
					if !unmounted {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
		}
	})
	b.OnKey(func(ui.KeyEvent) bool {
		pressCanceled = false
		blockClick = false
		return false
	})

	start := func(requireFocus bool) {
		if !requireFocus && blockClick {
			blockClick = false
			return
		}
		ui.Flush()
		if unmounted || !b.Valid() || ui.Untrack(blocked) || disabledNow() || (requireFocus && !b.Focused()) {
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

	b.OnClick(func() { start(false) }).OnShortcut(0, ui.KeyEnter, func() { start(true) })
	// Keep the caller's native Disabled flag entirely independent. The
	// shield takes pointer hits so a blocked press cannot reach a parent.
	b.Busy(busy).AccessDisabled(blocked)
	b.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(100), s.Dynamic(func() s.Attr {
			if busy() {
				return s.Cursor(s.CursorProgress)
			}
			return s.Cursor(s.CursorDefault)
		})).
			Disabled(true).AccessHidden(true).Hidden(func() bool { return !blocked() })
	})
	var disSize ui.Reader[ui.Size]
	if hasDisLeaf {
		disSize = disLeaf.Size()
	}
	ui.Watch(func() bool {
		if blocked() {
			return true
		}
		return disSize != nil && disSize.Get().Width > 0
	}, func(off, _ bool) {
		if !unmounted && off && primaryPressed {
			pressCanceled = true
			primaryPressed = false
		}
	})
	// Keep focus for consecutive copies. A receipt cannot tell
	// whether another control has taken focus, so it never requests it.
	ui.Watch(func() bool {
		if !b.Focused() {
			return false
		}
		return (opts.disabled != nil && opts.disabled.Get()) || (opts.busy != nil && opts.busy())
	}, func(blur, _ bool) {
		if blur && b.Valid() && b.Focused() {
			b.IgnoreInput(true)
			b.IgnoreInput(false)
		}
	})
	return status
}

// BindSimple wires click and Enter activation on b for a static source without
// extra guards or callbacks.
func BindSimple(b ui.Element, text func() string, duration time.Duration) ui.Reader[Status] {
	return bind(b, text, nil, rawOptions{duration: duration})
}
