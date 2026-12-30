package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDatePickerWeekEdges(t *testing.T) {
	for key, want := range map[ui.Key]int{ui.KeyHome: 9, ui.KeyEnd: 13} {
		var state calendar.DateFieldState
		value := ui.NewSignal(calDay(2026, 11, 11))
		first := time.Sunday
		h := testkit.New(t, func() {
			calendar.DatePicker(&state, value, calendar.DatePickerOptions{
				WeekStartsOn: &first,
				Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
					return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
				}}),
			})
		})
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Key(0, key)
		h.Key(0, ui.KeyEnter)
		if got := value.Peek(); got.Day() != want || state.Open() {
			t.Errorf("%v selected %v, want day %d", key, got, want)
		}
	}
}
