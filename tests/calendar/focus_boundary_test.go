package calendar_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCalendarPageBoundaryFocus(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	var hits int
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { hits++ })
		calendar.Calendar(&state, value, calendar.Options{
			Today:       constTime(calDay(2026, 11, 11)),
			Constraints: constConstraints(calendar.DateConstraints{Min: calDay(2026, 11, 1), Max: calDay(2026, 12, 11)}),
		})
		ui.Button("Outside")
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Next page").Bounds.Center())
	h.Frame()
	heading := h.MustAccessByRole(ui.RoleButton, "December 2026").Bounds
	heading.X -= 3
	heading.Y -= 3
	heading.W += 6
	heading.H += 6
	pointer := captureRectPixels(t, h, heading)
	h.MustFocus("Outside")
	h.Frame()
	if !bytes.Equal(pointer, captureRectPixels(t, h, heading)) {
		t.Error("pointer paging drew a focus ring")
	}
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Previous page").Bounds.Center())
	h.MustFocus("Next page")
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Previous page") && !h.Focused("December 2026") {
		t.Error("lost focus at last month")
	}
	h.Key(0, ui.KeyEnter)
	if hits != 0 || !value.Peek().Start.IsZero() {
		t.Fatal("shortcut or selection", hits, value.Peek())
	}
}

func TestDateRangeEmptyMonthFocus(t *testing.T) {
	var state calendar.DateFieldState
	value := ui.NewSignal(calendar.DateRange{})
	var hits int
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { hits++ })
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
			Today: constTime(calDay(2026, 11, 11)), Label: prop.Str("Due"),
			Constraints: constConstraints(calendar.DateConstraints{MaxDays: 7}),
		})
	}, testkit.WithSize(920, 760))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	if !h.Focused("Due") {
		t.Fatal("opener not focused")
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	for range 3 {
		h.Key(ui.Shift, ui.KeyTab)
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyRight)
	if !h.Focused("Dec") {
		t.Fatal("missing December zoom target")
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("December 2026") {
		t.Error("missing empty month heading focus")
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Dec") {
		t.Fatal("Enter on the heading did not return to the month grid")
	}
	h.Key(0, ui.KeyEscape)
	if hits != 0 || state.Open() || !h.Focused("Due") {
		t.Fatal("shortcut or failed dismissal", hits, state.Open(), h.Focused("Due"))
	}
}

func TestDateRangeCollapseKeepsApply(t *testing.T) {
	var state calendar.DateFieldState
	value := ui.NewSignal(calendar.DateRange{})
	h := testkit.New(t, func() {
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
			Months: 2, Today: constTime(calDay(2026, 11, 30)),
		})
	}, testkit.WithSize(920, 760))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnter)
	h.MustFocus("Apply")
	for _, width := range []float32{620, 920} {
		h.Resize(width, 760)
		h.Frame()
		if !h.Focused("Apply") || !value.Peek().Start.IsZero() {
			t.Fatalf("lost Apply or committed at width %v", width)
		}
	}
	h.Key(0, ui.KeyEnter)
	if got := value.Peek(); got.Start.Day() != 30 || got.End.Day() != 1 || state.Open() {
		t.Fatal("applied range", got)
	}
}
