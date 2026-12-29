package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarCollapseKeepsDay(t *testing.T) {
	for _, tc := range []struct {
		name, focus string
		want        time.Time
	}{
		{"selected", "December 16, 2026", calDay(2026, 12, 16)},
		{"after zoom", "August 2, 2026", calDay(2026, 8, 2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			value := newCalValue(calendar.CalendarValue{})
			var changes []time.Time
			h := testkit.New(t, func() {
				calendar.Calendar(&state, value, calendar.Options{
					Months: 2, Today: constTime(calDay(2026, 11, 12)),
					OnChange: func(v calendar.CalendarValue) { changes = append(changes, v.Start) },
				})
			}, testkit.WithSize(900, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if tc.name == "selected" {
				h.MustClick(tc.focus)
			} else {
				h.MustClick("December 2026")
				h.MustClick("Aug")
				h.Key(0, ui.KeyRight)
			}
			h.Frame()
			if !h.Focused(tc.focus) {
				t.Fatalf("missing focus on %s before resize", tc.focus)
			}
			before := value.Peek().Start
			changes = nil
			h.Resize(699, 520)
			h.SettleFrames(2)
			if !h.Focused(tc.focus) || value.Peek().Start != before || len(changes) != 0 {
				t.Errorf("resize: focused %s=%t, value=%v, changes=%v", tc.focus, h.Focused(tc.focus), value.Peek().Start, changes)
			}
			h.Key(0, ui.KeyEnter)
			if len(changes) != 1 || !changes[0].Equal(tc.want) || !value.Peek().Start.Equal(tc.want) {
				t.Errorf("Enter: value=%v, changes=%v, want %v", value.Peek().Start, changes, tc.want)
			}
		})
	}
}

func TestCalendarCollapseKeepsHeaderFocus(t *testing.T) {
	for _, target := range []string{"December 2026", "Next page", "Today"} {
		t.Run(target, func(t *testing.T) {
			var state calendar.State
			value := newCalValue(calendar.CalendarValue{})
			h := testkit.New(t, func() {
				calendar.Calendar(&state, value, calendar.Options{
					Months: 2, ShowToday: true, Today: constTime(calDay(2026, 11, 12)),
				})
			}, testkit.WithSize(900, 520))
			h.SetLocale("en")
			h.MustFocus(target)
			h.Frame()
			h.Resize(699, 520)
			h.SettleFrames(2)
			if !h.Focused("November 2026") {
				t.Fatalf("lost header focus after removing %s", target)
			}
		})
	}
}
