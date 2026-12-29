package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDateReelTypeaheadAcrossClockTicks(t *testing.T) {
	now := func(sec int) time.Time {
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			t.Skipf("time zone data unavailable: %v", err)
		}
		return time.Date(2026, 6, 5, 10, 0, sec, 0, loc)
	}

	clock := ui.NewSignal(now(0))
	val := ui.NewSignal(time.Time{})
	var st calendar.DateReelState
	var calls []time.Time

	h := testkit.New(t, func() {
		calendar.DateReel(&st, val, calendar.DateReelOptions{
			Layout: calendar.DateReelCalendar,
			Clock:  calendar.DateReelClock24,
			Today:  clock.Get,
			OnConfirm: func(d time.Time) {
				if !val.Peek().Equal(d) {
					t.Error("stale binding")
				}
				calls = append(calls, d)
			},
		})
	}, testkit.WithSize(540, 520), testkit.WithReduceMotion(true))

	h.SetLocale("en")
	h.MustClick("Day")
	h.Type("2")

	if st.Draft().Day() != 2 {
		t.Fatal(st.Draft())
	}

	h.Advance(100 * time.Millisecond)
	clock.Set(now(1))
	h.Frame()

	h.Type("1")
	want := now(0).AddDate(0, 0, 16)

	if !st.Draft().Equal(want) {
		t.Errorf("draft=%v", st.Draft())
	}
	if !val.Peek().IsZero() || len(calls) != 0 {
		t.Fatal("early commit")
	}

	h.Key(0, ui.KeyEnter)

	if len(calls) != 1 ||
		!calls[0].Equal(want) ||
		!val.Peek().Equal(want) {
		t.Fatalf("want June 21, value=%v, OnConfirm=%v",
			val.Peek(), calls)
	}
}
