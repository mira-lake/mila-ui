package calendar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPairedZoomPopup(t *testing.T) {
	for _, shortcuts := range []bool{false, true} {
		var state calendar.DateFieldState
		today := calDay(2026, 11, 12)
		value := ui.NewSignal(calendar.DateRange{Start: today, End: today})
		h := testkit.New(t, func() {
			o := calendar.DateRangePickerOptions{Label: prop.Str("Period"), Today: constTime(today), Months: 2, ShowToday: true}
			if shortcuts {
				o.Presets = constRangePresets([]calendar.DateRangePreset{{ID: "one", Label: "One day", Range: value.Peek()}})
			}
			calendar.DateRangePicker(&state, value, o)
		}, testkit.WithSize(940, 760))
		h.SetLocale("en")
		clickDateField(t, h.Tester, "Period")
		bounds := func(label string) ui.Rect { return h.MustAccessByRole(ui.RoleButton, label).Bounds }
		frame := func() [5]ui.Rect {
			f := [5]ui.Rect{h.MustAccessByRole(ui.RolePopup, "Period").Bounds, bounds("Cancel"), bounds("Apply"), bounds("Back to today")}
			if shortcuts {
				f[4] = bounds("One day")
			}
			return f
		}
		before := frame()
		next := bounds("Next page")
		prev := bounds("Previous page")
		for _, title := range []string{"November 2026", "December 2026"} {
			r := bounds(title)
			p := ui.Point{X: r.X + r.W - 2, Y: r.Center().Y}
			h.ClickAt(p)
			h.Frame()
			if got := frame(); got != before || !h.HasText("Jan") {
				t.Fatalf("enter %s: %v -> %v", title, before, got)
			}
			if bounds("Next page · Year 2027") != next || bounds("Previous page · Year 2025") != prev {
				t.Fatal("year paging arrows moved")
			}
			h.ClickAt(p)
			h.Frame()
			if !state.Open() || !h.HasText(title) || frame() != before {
				t.Fatalf("second click failed for %s", title)
			}
		}
		h.MustClick("December 2026")
		titleWidth := bounds("2026").W
		for _, width := range []float32{699, 940} {
			h.Resize(width, 760)
			h.SettleFrames(2)
			if !h.Focused("Dec") || !state.Open() {
				t.Fatalf("lost popup focus at %v", width)
			}
		}
		if bounds("2026").W != titleWidth {
			t.Fatalf("year title width changed: %v to %v", titleWidth, bounds("2026").W)
		}
		heldCalendarKey(h, ui.KeyEscape)
		if !state.Open() || !h.HasText("December 2026") {
			t.Fatal("first Escape should return to days")
		}
		h.Key(0, ui.KeyEscape)
		if state.Open() {
			t.Fatal("second Escape should dismiss")
		}
		clickDateField(t, h.Tester, "Period")
		h.MustClick("December 2026")
		h.MustClick("Cancel")
		clickDateField(t, h.Tester, "Period")
		if !h.HasText("December 2026") {
			t.Fatal("reopened in month view")
		}
	}
}

func TestPairedZoomSwitch(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	h := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{Mode: calendar.Range, Months: 2, Today: constTime(calDay(2026, 12, 12))})
	}, testkit.WithSize(900, 520))
	h.SetLocale("en")
	h.MustClick("December 11, 2026")
	h.MustClick("January 2027")
	if !h.Focused("Jan") || !h.HasText("December 2026") {
		t.Fatal("right month did not open in place")
	}
	h.MustClick("Next page · Year 2028")
	if !h.HasText("December 2026") || !h.HasText("2028") {
		t.Fatal("paging moved adjacent month")
	}
	h.MustClick("December 2026")
	if !h.Focused("Dec") || !h.HasText("January 2027") {
		t.Fatal("month grid did not switch sides")
	}
	h.MustClick("January 4, 2027")
	if got := value.Peek(); !got.Start.Equal(calDay(2026, 12, 11)) || !got.End.Equal(calDay(2027, 1, 4)) || !h.HasText("December 2026") {
		t.Fatal("adjacent day pick", got)
	}
}

func TestPairedZoomKeys(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	h := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{Months: 2, Today: constTime(calDay(2026, 10, 12))})
	}, testkit.WithSize(900, 520))
	h.SetLocale("en")
	h.SetDirection(ui.RightToLeft)
	h.MustFocus("November 2026")
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyPageDown)
	for _, w := range []float32{900, 699, 900} {
		h.Resize(w, 520)
		h.SettleFrames(2)
		if !h.Focused("Dec") || !h.HasText("2027") {
			t.Fatalf("lost cursor at %v", w)
		}
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("December 1, 2027") || !h.HasText("November 2027") {
		t.Fatal("day focus or pair lost")
	}
}

func TestPairedZoomBoundsAndTab(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{Months: 2, Today: constTime(calDay(2026, 6, 15)), ReadOnly: prop.Flag(true),
			Constraints: constConstraints(calendar.DateConstraints{Min: calDay(2026, 3, 10), Max: calDay(2026, 10, 21)})}).Disabled(disabled)
		ui.Button("Outside")
	}, testkit.WithSize(900, 520))
	h.SetLocale("en")
	h.MustFocus("June 2026")
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Jun") {
		t.Fatal("missing month focus")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("July 2026") {
		t.Fatal("Tab skipped the adjacent heading")
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Outside") {
		t.Fatal("extra stop inside mixed grid")
	}
	h.MustClick("Jan")
	if !h.HasText("March 2026") || !h.HasText("April 2026") {
		t.Fatal("lower bound")
	}
	h.MustClick("March 2026")
	h.MustClick("Dec")
	if !h.HasText("September 2026") || !h.HasText("October 2026") {
		t.Fatal("upper bound")
	}
	h.MustClick("September 2026")
	h.MustClick("October 10, 2026")
	if !value.Peek().Start.IsZero() || !h.HasText("September 2026") {
		t.Fatal("read-only adjacent pick")
	}
	disabled.Set(true)
	h.Frame()
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, "October 2026").Bounds.Center())
	if h.HasText("Jan") {
		t.Fatal("disabled heading opened")
	}
}

func TestPairedZoomSelectLeft(t *testing.T) {
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	h := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{Months: 2, Today: constTime(calDay(2026, 6, 15))})
	}, testkit.WithSize(900, 520))
	h.SetLocale("en")
	h.MustClick("June 2026")
	h.MustClick("Dec")
	if !h.HasText("December 2026") || !h.HasText("January 2027") || !h.Focused("December 1, 2026") {
		t.Fatal("left month selection")
	}
}
