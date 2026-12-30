package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDatePickerHeldEnter(t *testing.T) {
	for _, reel := range []bool{false, true} {
		var day calendar.DateFieldState
		var wheel calendar.DateReelFieldState
		value := ui.NewSignal(time.Time{})
		today := constTime(calDay(2026, 11, 12).Add(9 * time.Hour))
		var changes, cancels, confirms int
		change := func(time.Time) { changes++ }
		h := testkit.New(t, func() {
			if reel {
				calendar.DateReelPicker(&wheel, value, calendar.DateReelPickerOptions{
					DateReelOptions: calendar.DateReelOptions{Today: today, Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
						OnCancel: func() { cancels++ }, OnConfirm: func(time.Time) { confirms++ }},
					OnChange: change,
				})
			} else {
				calendar.DatePicker(&day, value, calendar.DatePickerOptions{Today: today, OnChange: change})
			}
		}, testkit.WithSize(540, 640))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		hold := func() {
			h.KeyPress(0, ui.KeyEnter)
			h.Advance(600 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
		}
		hold()
		if !(day.Open() || wheel.Open()) || changes != 0 || confirms != 0 || !value.Peek().IsZero() {
			t.Errorf("opening reel=%v changes=%d confirms=%d value=%v", reel, changes, confirms, value.Peek())
			continue
		}
		if reel {
			h.Key(0, ui.KeyDown)
			h.MustFocus("Cancel")
			hold()
			if wheel.Open() || cancels != 1 || changes != 0 || confirms != 0 || !value.Peek().IsZero() {
				t.Fatal("held cancel", wheel.Open(), cancels, changes, confirms, value.Peek())
			}
			h.Key(0, ui.KeyEnter)
			h.KeyPress(0, ui.KeyDown)
			h.KeyRepeat(0, ui.KeyDown)
			h.KeyRelease(0, ui.KeyDown)
			if wheel.Draft().Hour() != 11 {
				t.Fatal("hour after repeated Down", wheel.Draft())
			}
		}
		hold()
		if day.Open() || wheel.Open() || changes != 1 || value.Peek().Day() != 12 || reel && (confirms != 1 || value.Peek().Hour() != 11) {
			t.Errorf("confirmation reel=%v changes=%d confirms=%d value=%v", reel, changes, confirms, value.Peek())
		}
	}
}

func TestDateReelSingleConfirmationPerPress(t *testing.T) {
	for _, target := range []string{"Hour", "Confirm"} {
		var st calendar.DateReelState
		value := ui.NewSignal(calDay(2026, 11, 12).Add(9 * time.Hour))
		var confirms, hits int
		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEnter, func() { hits++ })
			calendar.DateReel(&st, value, calendar.DateReelOptions{
				Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24, OnConfirm: func(time.Time) { confirms++ },
			})
		})
		h.SetLocale("en")
		h.MustFocus(target)
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Key(0, ui.KeyEnter)
		if confirms != 2 || hits != 0 {
			t.Errorf("%s confirmations=%d shortcuts=%d", target, confirms, hits)
		}
	}
}

func TestDatePickerEscapeLayers(t *testing.T) {
	for _, reel := range []bool{false, true} {
		outer := ui.NewSignal(true)
		var day calendar.DateFieldState
		var wheel calendar.DateReelFieldState
		value := ui.NewSignal(calDay(2026, 11, 12).Add(9 * time.Hour))
		h := testkit.New(t, func() {
			ui.Dialog(outer, func(ui.Element) {
				if reel {
					calendar.DateReelPicker(&wheel, value, calendar.DateReelPickerOptions{DateReelOptions: calendar.DateReelOptions{
						Label: prop.Str("Due"), Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24,
					}})
				} else {
					calendar.DateRangePicker(&day, ui.NewSignal(calendar.DateRange{}), calendar.DateRangePickerOptions{Label: prop.Str("Due")})
				}
			})
		}, testkit.WithSize(800, 850))
		h.SetLocale("en")
		h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Due").Bounds.Center())
		escape := func() {
			h.KeyPress(0, ui.KeyEscape)
			h.Advance(650 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
		}
		if reel {
			p := h.MustAccessByRole(ui.RoleStepper, "Hour").Bounds.Center()
			h.Press(p, 0)
			p.Y -= 42
			h.MoveTo(p)
			h.Frame()
			if wheel.Draft().Hour() != 10 {
				t.Fatal("drag preview", wheel.Draft())
			}
			escape()
			h.Release(p)
			if !wheel.Open() || wheel.Draft().Hour() != 9 {
				t.Fatal("drag cancellation", wheel.Open(), wheel.Draft())
			}
		}
		escape()
		if !outer.Peek() || day.Open() || wheel.Open() {
			t.Errorf("reel=%v dialog=%v date=%v wheel=%v", reel, outer.Peek(), day.Open(), wheel.Open())
		}
		h.Key(0, ui.KeyEscape)
		if outer.Peek() {
			t.Error("fresh Escape did not close dialog")
		}
	}
}
