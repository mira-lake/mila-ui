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
