package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type fieldDisplay struct {
	text        string
	placeholder bool
}

func constraintsMemo(value DateConstraints, override func() DateConstraints) *ui.Memo[*DateConstraints] {
	read := readers.Live(value, override)
	return ui.NewMemoFunc(func() *DateConstraints { return new(read()) }, nil)
}

func todayMemo(value time.Time, override func() time.Time) *ui.Memo[*time.Time] {
	read := readers.Live(value, override)
	return ui.NewMemoFunc(func() *time.Time { return new(read()) }, func(a, b *time.Time) bool { return *a == *b })
}

func calendarValueMemo(read func() CalendarValue) *ui.Memo[*CalendarValue] {
	return ui.NewMemoFunc(func() *CalendarValue { return new(read()) }, func(a, b *CalendarValue) bool {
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
