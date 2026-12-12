package codechrome

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// CopyTool builds the reading toolbar's compact copy action. Each caller
// supplies an optional reactive source identity reader (nil or typed-nil when
// unversioned), lazy payload text callback, localized idle/copied keys, and
// an optional label suffix for compact blocks.
func CopyTool[T comparable](source ui.Reader[T], text func() string, idleKey, copiedKey, suffix string) (ui.Element, ui.Reader[clipboard.Status]) {
	c := ui.Current()
	var b ui.Element
	// Isolate in-flight Pending disable on an outer host wrapper so completing
	// a clipboard write never clears caller-chained b.Disabled(true).
	pendingHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	pendingHost.Children(func() {
		b = quietIconBase()
	})
	sentinel := mountDisabledSentinel(b)

	var src ui.Reader[T]
	if !readers.IsNil(source) {
		src = source
	}
	if text == nil {
		text = constEmptyString
	}

	const feedbackDuration = 2 * time.Second
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	var (
		attempt             uint64
		unmounted           bool
		restoreFocusPending bool
		cancelTimer         func()
	)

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
		status.Set(clipboard.Idle)
	}

	if src != nil {
		initialized := false
		ui.Watch(src.Get, func(_, _ T) {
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
		if unmounted || status.Peek() == clipboard.Pending {
			return
		}
		// Guard synchronously against zero-frame ancestor or caller disabling
		// before evaluating payload text or writing to the platform clipboard.
		if sentinelDisabledNow(b, sentinel) {
			return
		}
		cancelPendingTimer()
		restoreFocusPending = ui.Untrack(b.Focused)
		attempt++
		myAttempt := attempt
		val := text()
		status.Set(clipboard.Pending)
		c.WriteClipboardThen(val, func(err error) {
			if unmounted || myAttempt != attempt {
				return
			}
			next := clipboard.Succeeded
			if err != nil {
				next = clipboard.Failed
			}
			status.Set(next)
			cancelTimer = c.After(feedbackDuration, func() {
				if !unmounted && myAttempt == attempt {
					cancelTimer = nil
					status.Set(clipboard.Idle)
				}
			})
		})
	}

	b.OnClick(start).OnShortcut(0, ui.KeyEnter, start)
	b.Busy(func() bool { return status.Get() == clipboard.Pending })
	pendingHost.Disabled(func() bool { return status.Get() == clipboard.Pending })
	// Register after pendingHost.Disabled so the pending lock clears before
	// checking live inherited disabled state to restore keyboard focus.
	ui.Watch(status.Get, func(next, prev clipboard.Status) {
		if prev == clipboard.Pending && next != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !sentinelDisabledNow(b, sentinel) {
				b.Focus()
			}
		}
	})

	label := ui.NewMemo(func() string {
		key := idleKey
		switch status.Get() {
		case clipboard.Succeeded:
			key = copiedKey
		case clipboard.Failed:
			key = "copyFailed"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) + suffix
	})
	glyph := ui.NewMemo(func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		default:
			return icons.Copy()
		}
	})
	b.Label(label).Tooltip(label)
	button.RenderContent(b, label, button.Options{
		Style:    quietIconStyle,
		IconFunc: glyph.Get,
	})
	return b, status
}

// CopyBufferTool exports the current normalized buffer only on activation and
// highlights the action while the clipboard receipt reports Succeeded.
// Pass a reactive version/source reader (for example ui.NewMemo(st.Version))
// to retire receipts on buffer edits, or nil when unmanaged.
func CopyBufferTool[T comparable](buffer func() *editor.Buffer, source ui.Reader[T], idleKey, copiedKey string) (ui.Element, ui.Reader[clipboard.Status]) {
	readText := func() string {
		if buffer == nil {
			return ""
		}
		buf := buffer()
		if buf == nil {
			return ""
		}
		return buf.String()
	}
	b, status := CopyTool(source, readText, idleKey, copiedKey, "")
	StyleActiveToolWhen(b, func() bool { return status.Get() == clipboard.Succeeded }, .1)
	return b, status
}
