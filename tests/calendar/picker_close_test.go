package calendar_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPickerCloseOrder(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		for _, kind := range []string{"date", "range", "reel"} {
			for _, action := range []string{"escape", "outside", "cancel", "apply", "set", "signal", "dialog", "picker", "refuse", "reopen", "rapid", "unmount", "batch"} {
				t.Run(fmt.Sprintf("%s/%s/reduced=%v", kind, action, reduced), func(t *testing.T) {
					checkPickerClose(t, kind, action, reduced)
				})
			}
		}
	}
}

func checkPickerClose(t *testing.T, kind, action string, reduced bool) {
	var field, other calendar.DateFieldState
	var reel calendar.DateReelFieldState
	open, set, signal := field.Open, field.SetOpen, field.OpenSignal
	if kind == "reel" {
		open, set, signal = reel.Open, reel.SetOpen, reel.OpenSignal
	}
	start := calDay(2026, 11, 12).Add(9 * time.Hour)
	value := ui.NewSignal(start)
	span := ui.NewSignal(calendar.DateRange{Start: start, End: start})
	visible, dialog := ui.NewSignal(true), ui.NewSignal(false)
	var events []string
	var armed bool
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Show(visible, func() {
				var trigger ui.Element
				switch kind {
				case "date":
					trigger = calendar.DatePicker(&field, value, calendar.DatePickerOptions{Label: prop.Str("Due"), Confirm: true})
				case "range":
					trigger = calendar.DateRangePicker(&field, span, calendar.DateRangePickerOptions{Label: prop.Str("Due")})
				case "reel":
					trigger = calendar.DateReelPicker(&reel, value, calendar.DateReelPickerOptions{DateReelOptions: calendar.DateReelOptions{Label: prop.Str("Due"), Layout: calendar.DateReelTime, Clock: calendar.DateReelClock24}})
				}
				trigger.OnFocus(func(on bool) {
					if armed && on {
						events = append(events, fmt.Sprint("focus=", open()))
					}
				})
			})
			calendar.DatePicker(&other, ui.NewSignal(start), calendar.DatePickerOptions{Label: prop.Str("Other")})
		})
		ui.Dialog(dialog, func(ui.Element) { ui.Button("Continue") })
		ui.Watch(open, func(on, prev bool) {
			if !armed || on == prev {
				return
			}
			events = append(events, fmt.Sprint("watch=", on))
			if !on {
				switch action {
				case "dialog":
					dialog.Set(true)
				case "picker":
					other.SetOpen(true)
				case "refuse":
					set(true)
				}
			}
		})
	}, testkit.WithSize(900, 760), testkit.WithReduceMotion(reduced))
	h.SetLocale("en")
	point := h.MustAccessByRole(ui.RolePopUpButton, "Due").Bounds.Center()
	if action == "batch" {
		armed = true
		set(true)
		set(false)
		h.Frame()
		t.Log("events", events)
		if open() || strings.Join(events, ",") != "watch=true,watch=false" {
			t.Fatal("unmounted picker remained open")
		}
		return
	}
	h.ClickAt(point)
	if !open() {
		t.Fatal("picker did not open")
	}
	if kind == "reel" {
		h.Key(0, ui.KeyDown)
	} else {
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)
		if kind == "range" {
			h.Key(0, ui.KeyRight)
			h.Key(0, ui.KeyEnter)
		}
	}
	armed = true
	switch action {
	case "outside":
		h.ClickOutside(h.MustAccessByRole(ui.RolePopup, "Due").Bounds)
	case "cancel":
		h.MustClick("Cancel")
	case "apply":
		if kind == "reel" {
			h.MustClick("Confirm")
		} else {
			h.MustClick("Apply")
		}
	case "set":
		set(false)
	case "signal":
		signal().Set(false)
	case "unmount":
		visible.Set(false)
	case "rapid":
		for range 4 {
			h.ClickAt(point)
			h.Advance(40 * time.Millisecond)
		}
	default:
		h.Key(0, ui.KeyEscape)
	}
	h.Frame()
	got := strings.Join(events, ",")
	t.Log("events", got)
	switch action {
	case "dialog", "picker":
		if got != "watch=false" || !(dialog.Peek() || other.Open()) {
			t.Error("host overlay lost focus")
		}
	case "refuse":
		if got != "watch=false,watch=true" || !open() {
			t.Error("refused dismissal remounted panel")
		}
		armed = false
		if kind == "reel" {
			if !h.Focused("Hour") || reel.Draft().Hour() != 10 {
				t.Fatal("refused draft", reel.Draft())
			}
			h.Key(0, ui.KeyEnter)
			if value.Peek().Hour() != 10 {
				t.Fatal("reel draft not committed")
			}
		} else {
			h.MustClick("Apply")
			if kind == "range" && span.Peek().End.Day() != 14 || kind == "date" && value.Peek().Day() != 13 {
				t.Fatal("lost draft", span.Peek(), value.Peek())
			}
		}
		if open() {
			t.Error("accepted confirmation left picker open")
		}
	case "apply":
		if got != "watch=false,focus=false" || open() {
			t.Error("unexpected confirmation order")
		}
	case "rapid":
		if !open() || got != "focus=true,watch=false,watch=true,focus=true,watch=false,watch=true" {
			t.Error("lost trigger click")
		}
	case "unmount":
		if open() || got != "watch=false" {
			t.Error("unmounted picker remained open")
		}
	default:
		if got != "watch=false,focus=false" || open() {
			t.Error("unexpected dismissal order")
		}
		if action == "reopen" {
			armed = false
			h.ClickAt(point)
			h.Advance(300 * time.Millisecond)
			if !open() || kind == "reel" && reel.Draft().Hour() != 9 || kind != "reel" && !h.Focused("November 12, 2026") {
				t.Error("stale draft on reopen")
			}
		}
	}
}
