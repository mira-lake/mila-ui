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

// verifyAnchorLiveForClose verifies synchronously at popup-commit time that
// anchor is mounted, enabled across all ancestors, shown, and not inert by
// returning keyboard focus to anchor with PreventScroll and flushing any
// synchronous updates triggered by focus callbacks. Callers must guard
// in-flight drag state and re-validate session identity, editability, and
// current constraints after this returns.
func verifyAnchorLiveForClose(anchor ui.Element) bool {
	if !anchor.Valid() {
		return false
	}
	anchor.Focus(ui.FocusOptions{PreventScroll: true})
	ui.Flush()
	return anchor.Valid() && ui.Untrack(anchor.Focused)
}
