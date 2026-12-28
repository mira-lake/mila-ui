package calendar_test

import (
	"bytes"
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

func TestCalendarCellPulseSkipsCrossMonthFlipAndMultipleDeselect(t *testing.T) {
	t.Run("multiple-deselect-does-not-pulse", func(t *testing.T) {
		may15 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
		value := ui.NewSignalFunc(calendar.CalendarValue{Days: []time.Time{may15}}, nil)
		var state calendar.State
		h := testkit.New(t, func() {
			calendar.Calendar(&state, value, calendar.Options{
				Mode:  calendar.Multiple,
				Today: func() time.Time { return may15 },
			})
		}, testkit.WithSize(380, 400), testkit.WithReduceMotion(false))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustClick("May 15, 2026")
		h.Frame()
		if len(value.Peek().Days) != 0 {
			t.Fatalf("expected May 15 deselected, got %v", value.Peek().Days)
		}
		if h.Animating() {
			t.Fatal("deselecting a day in ModeMultiple started a wasted pulse animation")
		}
	})

	t.Run("cross-month-flip-does-not-pulse-new-month-slot", func(t *testing.T) {
		may15 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
		apr02 := time.Date(2026, time.April, 2, 0, 0, 0, 0, time.UTC)
		// In May 2026 (Sunday start), slot 4 is outside day April 30, 2026.
		// After clicking April 30, the grid flips to April 2026 where slot 4 is
		// already-selected April 2, 2026; slot 4 must not play a pulse on April 2.
		value := ui.NewSignalFunc(calendar.CalendarValue{Days: []time.Time{apr02}}, nil)
		var state calendar.State
		h := testkit.New(t, func() {
			calendar.Calendar(&state, value, calendar.Options{
				Mode:  calendar.Multiple,
				Today: func() time.Time { return may15 },
			})
		}, testkit.WithSize(380, 400), testkit.WithReduceMotion(false))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustClick("April 30, 2026")
		h.Frame()
		if !h.HasText("April 2026") {
			t.Fatalf("expected cross-month click to flip to April 2026, texts=%v", h.Texts())
		}
		if h.Animating() {
			t.Fatal("cross-month click started pulse animation on reused slot holding April 2")
		}
	})
}

func TestCalendarRapidClickCrossMonthCancelsPreviousSlotPulse(t *testing.T) {
	may15 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	apr03 := time.Date(2026, time.April, 3, 0, 0, 0, 0, time.UTC)

	t.Run("rapid-click-leading-outside-day", func(t *testing.T) {
		// English Sunday-start: in May 2026, slot 5 is May 1 and slot 4 is April 30.
		// After flipping to April 2026, slot 5 holds pre-selected April 3.
		value := ui.NewSignalFunc(calendar.CalendarValue{Days: []time.Time{apr03}}, nil)
		var state calendar.State
		h := testkit.New(t, func() {
			calendar.Calendar(&state, value, calendar.Options{
				Mode:  calendar.Multiple,
				Today: func() time.Time { return may15 },
			})
		}, testkit.WithSize(380, 400), testkit.WithReduceMotion(false))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustClick("May 1, 2026")
		h.Advance(16 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("expected initial click on May 1 to start cell pulse animation")
		}

		// While May 1's pulse is still active on slot 5, click April 30 to flip to April.
		h.MustClick("April 30, 2026")
		h.Advance(16 * time.Millisecond)
		if !h.HasText("April 2026") {
			t.Fatalf("expected April 2026 after cross-month click, texts=%v", h.Texts())
		}
		apr3 := h.MustAccessByRole(ui.RoleButton, "April 3, 2026")
		afterFlip := captureRectPixels(t, h, apr3.Bounds)
		stillAnimating := h.Animating()
		h.Advance(time.Second)
		settled := captureRectPixels(t, h, apr3.Bounds)
		if stillAnimating || !bytes.Equal(afterFlip, settled) {
			t.Fatalf("April 3 inherited active pulse from May 1 on reused slot 5 (animating=%v)", stillAnimating)
		}
	})

	t.Run("previous-month-arrow-cancels-active-pulse", func(t *testing.T) {
		value := ui.NewSignalFunc(calendar.CalendarValue{Days: []time.Time{apr03}}, nil)
		var state calendar.State
		h := testkit.New(t, func() {
			calendar.Calendar(&state, value, calendar.Options{
				Mode:  calendar.Multiple,
				Today: func() time.Time { return may15 },
			})
		}, testkit.WithSize(380, 400), testkit.WithReduceMotion(false))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustClick("May 1, 2026")
		h.Advance(16 * time.Millisecond)
		if !h.Animating() {
			t.Fatal("expected initial click on May 1 to start cell pulse animation")
		}

		h.MustClick("Previous page")
		h.Advance(16 * time.Millisecond)
		if !h.HasText("April 2026") {
			t.Fatalf("expected April 2026 after clicking Previous month, texts=%v", h.Texts())
		}
		apr3 := h.MustAccessByRole(ui.RoleButton, "April 3, 2026")
		afterFlip := captureRectPixels(t, h, apr3.Bounds)
		stillAnimating := h.Animating()
		h.Advance(time.Second)
		settled := captureRectPixels(t, h, apr3.Bounds)
		if stillAnimating || !bytes.Equal(afterFlip, settled) {
			t.Fatalf("April 3 inherited active pulse from May 1 after month arrow navigation (animating=%v)", stillAnimating)
		}
	})
}
