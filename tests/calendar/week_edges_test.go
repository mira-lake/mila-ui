package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDatePickerWeekEdges(t *testing.T) {
	for _, tc := range []struct {
		first            time.Weekday
		start, home, end time.Time
	}{
		{time.Sunday, calDay(2026, 11, 11), calDay(2026, 11, 9), calDay(2026, 11, 13)},
		{time.Monday, calDay(2026, 11, 30), calDay(2026, 11, 30), calDay(2026, 12, 4)},
		{time.Saturday, calDay(2026, 12, 1), calDay(2026, 11, 30), calDay(2026, 12, 4)},
	} {
		t.Run(tc.first.String(), func(t *testing.T) {
			for key, want := range map[ui.Key]time.Time{ui.KeyHome: tc.home, ui.KeyEnd: tc.end} {
				var state calendar.DateFieldState
				value := ui.NewSignal(tc.start)
				h := testkit.New(t, func() {
					calendar.DatePicker(&state, value, calendar.DatePickerOptions{
						WeekStartsOn: &tc.first,
						Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
							return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
						}}),
					})
				})
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
				h.Key(0, key)
				h.Key(0, ui.KeyEnter)
				if got := value.Peek(); !got.Equal(want) || state.Open() {
					t.Errorf("%v selected %v, want %v", key, got, want)
				}
			}
		})
	}
}
