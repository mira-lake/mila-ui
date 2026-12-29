package calendar

import (
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
)

func TestPausedCalendarClockFollowsBinding(t *testing.T) {
	ui.TakeTurn(t)
	west := time.FixedZone("UTC-10", -10*3600)
	east := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 11, 13, 8, 0, 0, 0, east)
	binding := ui.NewSignal(now.In(west))
	disabled, hidden := ui.NewSignal(true), ui.NewSignal(false)
	var readDay func() time.Time
	tt := ui.NewTesterWith(func() {
		readDay, _ = setupCalendarTodaySource(weak.Make(ui.Current()), nil, disabled, hidden, binding)
	}, 200, 100, ui.TesterOptions{Now: now})
	defer tt.Close()
	check := func(day int, loc *time.Location) {
		t.Helper()
		if got := readDay(); got != time.Date(2026, 11, day, 0, 0, 0, 0, loc) {
			t.Errorf("got %v, want day %d in %v", got, day, loc)
		}
	}
	check(12, west)
	hidden.Set(true)
	disabled.Set(false)
	binding.Set(now)
	tt.Frame()
	check(13, east)
	binding.Set(now.In(west))
	tt.Frame()
	check(12, west)
	hidden.Set(false)
	tt.Frame()
	tt.Advance(10 * time.Hour)
	check(13, west)
}
