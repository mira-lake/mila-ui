// Package clipboard binds native text-copy actions to their platform receipts.
package clipboard

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Status is the current platform receipt for a mounted copy action.
type Status uint8

const (
	Idle Status = iota
	Pending
	Succeeded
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

// Bind handles native activation on a current-build button and returns its
// feedback state. Use a comparable identity for the source snapshot, including
// the buffer and version for editable text. It calls text only on activation.
// A new source, a new attempt or removing the button retires the old receipt.
// Feedback lasts for duration after delivery.
func Bind[T comparable](c *ui.Context, b ui.Element, source T, text func() string, duration time.Duration) Status {
	return BindWhen(c, b, source, text, duration, nil)
}

type copyAttempt[T comparable] struct {
	source   T
	value    string
	status   Status
	until    time.Time
	notified bool
}

type copyBinding[T comparable] struct {
	active *copyAttempt[T]
}

// Close retires any in-flight clipboard receipt when the bound element unmounts.
func (b *copyBinding[T]) Close() error {
	b.active = nil
	return nil
}

// BindWhen runs a copy action only if its optional activation guard allows it.
// The guard is evaluated at activation, before retrieving the text.
func BindWhen[T comparable](c *ui.Context, b ui.Element, source T, text func() string, duration time.Duration, allow func() bool) Status {
	return BindWhenNotify(c, b, source, text, duration, allow, nil)
}

// BindWhenNotify behaves like BindWhen and optionally invokes onCopied after
// the platform confirms the write succeeded for the still-current, still-mounted
// source. Refused writes, replaced sources, newer attempts, and unmounted
// elements never invoke onCopied.
func BindWhenNotify[T comparable](c *ui.Context, b ui.Element, source T, text func() string, duration time.Duration, allow func() bool, onCopied func(string)) Status {
	binding := ui.Local(b, "mila-copy", func() copyBinding[T] { return copyBinding[T]{} })
	a := binding.active
	if a != nil && a.source != source {
		a, binding.active = nil, nil
	}
	started := false
	start := func() {
		if started || b.IsDisabled() || (binding.active != nil && binding.active.status == Pending) || (allow != nil && !allow()) {
			return
		}
		started = true
		val := text()
		next := &copyAttempt[T]{source: source, value: val, status: Pending}
		binding.active = next
		// Each callback holds only its own attempt, even after a replacement or unmount.
		c.WriteClipboardThen(val, func(err error) {
			if err != nil {
				next.status = Failed
			} else {
				next.status = Succeeded
			}
		})
	}
	// Defer activation to post-build actions so chained or late ancestor
	// Disabled(true) calls can block the write before it runs, while keeping
	// Enter priority ahead of enclosing lists.
	b.OnClick(start).OnShortcut(0, ui.KeyEnter, start)
	if a == nil {
		return Idle
	}
	if a.status == Pending {
		if !b.IsDisabled() {
			b.DimDisabled(false)
		}
		b.Busy(true).Disabled(true)
		return Pending
	}
	if a.status == Succeeded && !a.notified && onCopied != nil {
		a.notified = true
		copiedValue := a.value
		ui.Box(c.Key("mila-copy-notify")).Absolute().Size(0, 0).AccessHidden(true).
			SetChanged().OnChange(func() {
			onCopied(copiedValue)
		})
	}
	if a.until.IsZero() {
		a.until = c.Now().Add(duration)
	}
	if !c.Now().Before(a.until) {
		binding.active = nil
		return Idle
	}
	c.After(a.until.Sub(c.Now()))
	return a.status
}
