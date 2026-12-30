package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func heldCalendarKey(h *testkit.Harness, key ui.Key) {
	h.KeyPress(0, key)
	h.KeyRepeat(0, key)
	h.KeyRelease(0, key)
}

func TestCalendarUnitActivation(t *testing.T) {
	for _, mode := range []calendar.CalendarMode{calendar.Day, calendar.Month, calendar.Quarter, calendar.Year} {
		var field calendar.DateFieldState
		value := ui.NewSignal(time.Time{})
		h := testkit.New(t, func() {
			calendar.DatePicker(&field, value, calendar.DatePickerOptions{Mode: mode, Today: constTime(calDay(2026, 11, 12))})
		})
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		heldCalendarKey(h, ui.KeyEnter)
		if mode == calendar.Day {
			h.MustFocus("November 2026")
			heldCalendarKey(h, ui.KeyEnter)
			if !h.Focused("Nov") {
				t.Error("held Enter left month zoom")
			}
			h.Key(0, ui.KeyEnter)
		}
		if !field.Open() || !value.Peek().IsZero() {
			t.Errorf("mode %v selected on repeat: %v", mode, value.Peek())
			continue
		}
		h.Key(0, ui.KeyEnter)
		if field.Open() || value.Peek().IsZero() {
			t.Errorf("mode %v lost fresh Enter", mode)
		}
	}
}

func TestCalendarPageHandoff(t *testing.T) {
	for _, mode := range []calendar.CalendarMode{calendar.Day, calendar.Month, calendar.Quarter, calendar.Year} {
		var state calendar.State
		var hits int
		minDay, maxDay := calDay(2026, 1, 1), calDay(2027, 12, 31)
		if mode == calendar.Day {
			minDay, maxDay = calDay(2026, 11, 1), calDay(2026, 12, 31)
		}
		if mode == calendar.Year {
			maxDay = calDay(2039, 12, 31)
		}
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEnter, func() { hits++ })
			calendar.Calendar(&state, newCalValue(calendar.CalendarValue{}), calendar.Options{
				Mode: mode, Today: constTime(calDay(2026, 11, 12)),
				Constraints: constConstraints(calendar.DateConstraints{Min: minDay, Max: maxDay}),
			})
		})
		h.SetLocale("en")
		h.MustFocus("Next page")
		heldCalendarKey(h, ui.KeyEnter)
		if !h.Focused("Previous page") {
			t.Errorf("mode %v missed previous arrow", mode)
		}
		heldCalendarKey(h, ui.KeyEnter)
		if hits != 0 || !h.Focused("Next page") {
			t.Errorf("mode %v fresh Enter failed, shortcuts=%d", mode, hits)
		}
	}
}

func TestCalendarBackToTodayFocus(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: calDay(2026, 12, 15)}})
	h := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{Mode: calendar.Range, ShowToday: true, Today: constTime(calDay(2026, 11, 12)), Constraints: constConstraints(calendar.DateConstraints{MaxDays: 7})})
	})
	h.SetLocale("en")
	h.MustFocus("Back to today")
	heldCalendarKey(h, ui.KeyEnter)
	if !h.Focused("November 2026") {
		t.Error("missing empty month heading")
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Nov") {
		t.Error("fresh Enter did not zoom")
	}
}

func TestCalendarCollapseKeepsHeadingDay(t *testing.T) {
	for _, day := range []time.Time{calDay(2026, 11, 15), calDay(2026, 12, 16)} {
		var state calendar.State
		h := testkit.New(t, func() {
			calendar.Calendar(&state, newCalValue(calendar.CalendarValue{}), calendar.Options{Months: 2, Today: constTime(calDay(2026, 11, 15))})
		}, testkit.WithSize(900, 520))
		h.SetLocale("en")
		h.MustClick(day.Format("January 2, 2006"))
		h.MustFocus(day.Format("January 2006"))
		h.Resize(699, 520)
		h.SettleFrames(2)
		for range 3 {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused(day.Format("January 2, 2006")) {
			t.Errorf("lost day %v", day)
		}
	}
}

func TestCalendarEscapeFromTriggerOrDrag(t *testing.T) {
	for _, kind := range []string{"date", "reel", "inline"} {
		outer := ui.NewSignal(true)
		value := ui.NewSignal(calDay(2026, 11, 12).Add(9 * time.Hour))
		var field calendar.DateFieldState
		var reel calendar.DateReelFieldState
		var inline calendar.DateReelState
		var trigger ui.Element
		h := testkit.New(t, func() {
			ui.Dialog(outer, func(ui.Element) {
				opts := calendar.DateReelOptions{Label: prop.Str("Due"), Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24}
				switch kind {
				case "date":
					trigger = calendar.DatePicker(&field, value, calendar.DatePickerOptions{Label: prop.Str("Due")})
				case "reel":
					trigger = calendar.DateReelPicker(&reel, value, calendar.DateReelPickerOptions{DateReelOptions: opts})
				default:
					calendar.DateReel(&inline, value, opts)
				}
			})
		}, testkit.WithSize(800, 850))
		h.SetLocale("en")
		if kind == "inline" {
			p := h.MustAccessByRole(ui.RoleStepper, "Hour").Bounds.Center()
			h.Press(p, 0)
			p.Y -= 42
			h.MoveTo(p)
			h.Frame()
			if inline.Draft().Hour() != 10 {
				t.Fatal("drag did not start")
			}
			heldCalendarKey(h, ui.KeyEscape)
			h.Release(p)
			if inline.Draft().Hour() != 9 {
				t.Fatal("drag not reverted")
			}
		} else {
			h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Due").Bounds.Center())
			trigger.Focus()
			h.Frame()
			if !trigger.Focused() {
				t.Fatal("trigger not focused")
			}
			if !field.Open() && !reel.Open() {
				t.Fatal("missing open picker")
			}
			heldCalendarKey(h, ui.KeyEscape)
		}
		if !outer.Peek() || field.Open() || reel.Open() {
			t.Errorf("%s: Escape escaped picker", kind)
		}
		h.Key(0, ui.KeyEscape)
		if outer.Peek() {
			t.Errorf("%s: fresh Escape swallowed", kind)
		}
	}
}

func TestCalendarLockedUnitHandoff(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	var hits int
	locked, empty := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { hits++ })
		calendar.Calendar(&state, value, calendar.Options{
			Mode: calendar.Month, Today: constTime(calDay(2026, 11, 12)),
			Constraints: func() calendar.DateConstraints {
				if !locked.Get() {
					return calendar.DateConstraints{}
				}
				return calendar.DateConstraints{Min: calDay(2026, 1, 1), Max: calDay(2026, 12, 31), DisabledDate: func(time.Time) bool { return empty.Get() }}
			},
		})
	})
	h.SetLocale("en")
	h.MustFocus("Next page")
	locked.Set(true)
	h.Frame()
	if !h.Focused("Nov") {
		t.Error("expected an enabled unit")
	}
	h.MustFocus("Nov")
	empty.Set(true)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if hits != 0 {
		t.Error("Enter leaked from the empty page")
	}
}
