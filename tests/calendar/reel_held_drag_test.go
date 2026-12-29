package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDateReelHeldDragTracksDisabledDate(t *testing.T) {
	for _, start := range []int{24, 25} {
		date := func(d int) time.Time { return time.Date(2026, 6, d, 10, 0, 0, 0, time.UTC) }
		t.Run(date(start).Format("Jan2"), func(t *testing.T) {
			blocked := ui.NewSignal(true)
			value := ui.NewSignal(date(start))
			var state calendar.DateReelState
			var confirmed []time.Time
			h := testkit.New(t, func() {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Layout: calendar.DateReelRelative, Clock: calendar.DateReelClock24, Today: constTime(date(24)),
					Constraints: constConstraints(calendar.DateConstraints{
						DisabledDate: func(d time.Time) bool { return d.Day() == 23 && blocked.Get() },
					}),
					OnConfirm: func(d time.Time) { confirmed = append(confirmed, d) },
				})
			}, testkit.WithSize(520, 520))
			h.SetLocale("en")
			h.Frame()
			pt := h.MustAccessByRole(ui.RoleStepper, "Day").Bounds.Center()
			h.Press(pt, 0)
			pt.Y += float32(42 * (start - 23))
			h.MoveTo(pt)
			h.Frame()
			if !state.Draft().Equal(date(24)) || !h.Focused("Day") {
				t.Fatal("clamped draft", state.Draft())
			}
			blocked.Set(false)
			h.Advance(300 * time.Millisecond)
			h.Frame()
			if !state.Draft().Equal(date(23)) || !value.Peek().Equal(date(start)) {
				t.Errorf("held draft=%v value=%v", state.Draft(), value.Peek())
			}
			h.Key(0, ui.KeyEnter)
			h.Release(pt)
			if !value.Peek().Equal(date(23)) || len(confirmed) != 1 || !confirmed[0].Equal(date(23)) {
				t.Errorf("value=%v confirmed=%v want June 23", value.Peek(), confirmed)
			}
		})
	}
}
