package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestDaySelectionFeedback(t *testing.T) {
	day := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	for _, reduce := range []bool{false, true} {
		mounted := ui.NewSignal(true)
		value := ui.NewSignalFunc(calendar.CalendarValue{}, nil)
		var state calendar.State
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				calendar.Calendar(&state, value, calendar.Options{Today: func() time.Time { return day }})
			})
		}, testkit.WithSize(380, 400), testkit.WithReduceMotion(reduce))
		h.SetLocale("en")
		h.SettleFrames(4)
		name := "November 16, 2026"
		bounds := h.MustAccessByRole(ui.RoleButton, name).Bounds
		h.MustClick(name)
		h.SettleFrames(2)
		mid := h.Image()
		h.AssertBudget("active date", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, h.Frame)
		if h.MustAccessByRole(ui.RoleButton, name).Bounds != bounds {
			t.Fatal("selection moved the day target")
		}
		h.SettleFrames(24)
		if testkit.ImagesEqual(mid, h.Image()) != reduce || value.Peek().Start.Day() != 16 {
			t.Fatalf("day selection, reduced=%t", reduce)
		}
		h.AssertZeroIdleRepaints(100)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if value.Peek().Start.Day() != 17 || h.Animating() == reduce {
			t.Fatalf("keyboard day selection, reduced=%t", reduce)
		}
		h.AssertCleanUnmount(mounted)
	}
}
