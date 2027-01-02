package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type fieldDisplay struct {
	text        string
	placeholder bool
}

func readConstraints(fn func() DateConstraints) DateConstraints {
	if fn == nil {
		return DateConstraints{}
	}
	return fn()
}

func peekConstraints(fn func() DateConstraints) DateConstraints {
	if fn == nil {
		return DateConstraints{}
	}
	return ui.Untrack(fn)
}

func readToday(fn func() time.Time) time.Time {
	if fn == nil {
		return time.Time{}
	}
	return fn()
}

func peekToday(fn func() time.Time) time.Time {
	if fn == nil {
		return time.Time{}
	}
	return ui.Untrack(fn)
}

func copyWeekdayPtr(w *time.Weekday) *time.Weekday {
	if w == nil {
		return nil
	}
	cp := *w
	return &cp
}

func calendarValueMemo(read func() CalendarValue) *ui.Memo[*CalendarValue] {
	return ui.NewMemoFunc(func() *CalendarValue { return new(cloneCalendarValue(read())) }, func(a, b *CalendarValue) bool {
		return calendarValueEqual(*a, *b)
	})
}

func stampInit() uint64 {
	return 14695981039346656037
}

func stampUint64(h, v uint64) uint64 {
	h ^= v
	return h * 1099511628211
}

func stampBool(h uint64, b bool) uint64 {
	if b {
		return stampUint64(h, 1)
	}
	return stampUint64(h, 0)
}

func stampString(h uint64, str string) uint64 {
	for i := 0; i < len(str); i++ {
		h = stampUint64(h, uint64(str[i]))
	}
	return stampUint64(h, uint64(len(str)))
}

func windowHasFocus(c *ui.Context) bool {
	if c == nil {
		return false
	}
	root := c.Root()
	return (root.Valid() && ui.Untrack(root.FocusWithin)) || c.FocusInOverlay()
}

// verifyAnchorLive verifies synchronously at popup-commit time that anchor is
// still mounted, enabled across all ancestors, and in a visible window without
// moving keyboard focus.
func verifyAnchorLive(c *ui.Context, anchor ui.Element, disabled ui.Reader[bool]) bool {
	ui.Flush()
	if !anchor.Valid() || (disabled != nil && disabled.Peek()) {
		return false
	}
	if c != nil && c.WindowHidden().Peek() {
		return false
	}
	return true
}

// finishPopupClose flushes the dismissed popover so native layer teardown
// returns focus to its recorded target first, falling back to anchor only when
// the popup owned focus and no control remains focused afterwards. If fallback
// focus cannot take hold (for example because an ancestor became hidden or
// ignores input), the commit is aborted.
func finishPopupClose(c *ui.Context, anchor ui.Element, disabled ui.Reader[bool], hadPanelFocus bool, stillValid func() bool) bool {
	if !verifyAnchorLive(c, anchor, disabled) || !stillValid() {
		return false
	}
	if hadPanelFocus && !windowHasFocus(c) {
		anchor.Focus(ui.FocusOptions{PreventScroll: true})
		if !verifyAnchorLive(c, anchor, disabled) || !stillValid() || !windowHasFocus(c) {
			return false
		}
	}
	return true
}
