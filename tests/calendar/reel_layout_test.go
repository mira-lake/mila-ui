package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestTimeOnlyReelPreservesBoundDateAfterRelativeLayout(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	today := time.Date(2026, time.November, 12, 9, 0, 0, 0, loc)
	initial := today.AddDate(0, -2, 0) // 2026-09-12 09:00 +0800
	value := ui.NewSignal(initial)
	layout := ui.NewSignal(calendar.DateReelRelative)
	var state calendar.DateReelState
	var confirmed []time.Time

	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(8), s.Padding(12)).Children(func() {
			ui.Button("Edit time only").OnClick(func() {
				layout.Set(calendar.DateReelTime)
			})
			ui.DynamicOn(layout.Get, func(l calendar.DateReelLayout) {
				calendar.DateReel(&state, value, calendar.DateReelOptions{
					Layout:     l,
					Clock:      calendar.DateReelClock24,
					MinuteStep: 5,
					Today:      func() time.Time { return today },
					OnConfirm: func(m time.Time) {
						confirmed = append(confirmed, m)
					},
				})
			})
		})
	}, testkit.WithSize(520, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Edit time only")
	h.Frame()

	h.MustClickRole(ui.RoleStepper, "Hour")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	h.Frame()

	want := time.Date(2026, time.September, 12, 10, 0, 0, 0, loc)
	got := value.Peek()
	if got != want || len(confirmed) != 1 || confirmed[0] != want {
		t.Fatalf("time-only edit mutated original date: got=%v want=%v confirmed=%v", got, want, confirmed)
	}
}
