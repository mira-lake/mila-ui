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

// verifyAnchorLiveForClose verifies synchronously at popup-commit time that
// anchor is mounted, enabled across all ancestors, shown, and not inert.
// Closing commits already return keyboard focus to the trigger, so focusing
// with PreventScroll performs an exact zero-frame SDK disabledIn/shown/inert
// check without side-effects when the commit succeeds.
func verifyAnchorLiveForClose(anchor ui.Element) bool {
	if !anchor.Valid() {
		return false
	}
	anchor.Focus(ui.FocusOptions{PreventScroll: true})
	return ui.Untrack(anchor.Focused)
}
