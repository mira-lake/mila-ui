package calendar_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func pairedInline(t *testing.T, o calendar.Options) (*testkit.Harness, *ui.Signal[calendar.CalendarValue]) {
	t.Helper()
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	o.Months = 2
	o.Today = constTime(calDay(2026, 11, 12))
	h := testkit.New(t, func() {
		ui.Button("Before")
		calendar.Calendar(&state, value, o).Label("Calendar")
		ui.Button("After")
	}, testkit.WithSize(940, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	return h, value
}

func TestPairedZoomHighlight(t *testing.T) {
	h, _ := pairedInline(t, calendar.Options{})
	h.MustClick("November 14, 2026")
	h.MustClick("December 2026")
	check := func(selected string) {
		t.Helper()
		for _, label := range []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"} {
			if h.MustAccessByRole(ui.RoleButton, label).Selected != (label == selected) {
				t.Errorf("unexpected highlight on %s, want %q", label, selected)
			}
		}
	}
	check("Dec")
	if !h.Focused("Dec") {
		t.Fatal("expected focus on December")
	}
	h.MustClick("Next page · Year 2027")
	check("")
	h.MustClick("Previous page · Year 2026")
	check("Dec")
}

func TestPairedZoomHeldEscape(t *testing.T) {
	var st calendar.State
	value := newCalValue(calendar.CalendarValue{})
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Dialog(open, func(ui.Element) {
			calendar.Calendar(&st, value, calendar.Options{Months: 2, Today: constTime(calDay(2026, 11, 12))})
		})
	}, testkit.WithSize(940, 720))
	h.SetLocale("en")
	h.MustClick("December 2026")
	heldCalendarKey(h, ui.KeyEscape)
	if !open.Peek() || !h.HasText("December 2026") {
		t.Fatal("held Escape closed parent")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("second Escape did not close parent")
	}
}

func TestPairedZoomDragOut(t *testing.T) {
	for _, tc := range []struct {
		key    ui.Key
		target string
	}{{ui.KeyRight, "December 16, 2026"}, {ui.KeyPageDown, "January 15, 2027"}} {
		h, v := pairedInline(t, calendar.Options{})
		h.MustClick("November 2026")
		day := "December 15, 2026"
		h.Drag(h.MustAccessByRole(ui.RoleButton, day).Bounds.Center(), ui.Point{X: 850, Y: 450})
		if !h.Focused(day) || !h.HasExactText("Nov") {
			t.Fatal("drag did not leave day focused")
		}
		h.Key(0, tc.key)
		if !h.Focused(tc.target) || h.HasExactText("Nov") || !v.Peek().Start.IsZero() {
			t.Errorf("expected %s after drag", tc.target)
		}
	}
}

func TestPairedZoomHostUpdate(t *testing.T) {
	h, value := pairedInline(t, calendar.Options{})
	h.MustClick("December 2026")
	d := calDay(2027, 3, 15)
	value.Set(calendar.CalendarValue{DateRange: calendar.DateRange{Start: d, End: d}})
	h.SettleFrames(2)
	if !h.Focused("March 15, 2027") {
		t.Fatal("lost day focus on host update")
	}
}

func TestPairedZoomFlush(t *testing.T) {
	changes := 0
	h, _ := pairedInline(t, calendar.Options{OnChange: func(calendar.CalendarValue) { changes++; ui.Flush() }})
	h.MustClick("November 2026")
	h.MustClick("December 15, 2026")
	if changes != 1 || !h.HasText("November 2026") || !h.Focused("December 15, 2026") {
		t.Fatal("changed page or unexpected callback count", changes)
	}
}

func TestPairedZoomTabChain(t *testing.T) {
	for _, left := range []bool{true, false} {
		h, _ := pairedInline(t, calendar.Options{})
		chain := []string{"Before", "November 2026", "2026", "Previous page · Year 2025", "Next page · Year 2027", "Dec", "After"}
		if left {
			h.MustClick("December 15, 2026")
			h.MustClick("November 2026")
			chain = []string{"Before", "2026", "Nov", "December 2026", "Previous page · Year 2025", "Next page · Year 2027", "After"}
		} else {
			h.MustClick("December 2026")
		}
		h.MustFocus("Before")
		for _, name := range chain[1:] {
			h.Key(0, ui.KeyTab)
			if !h.Focused(name) {
				t.Fatalf("left=%v Tab wanted %s", left, name)
			}
		}
		for i := len(chain) - 2; i >= 0; i-- {
			h.Key(ui.Shift, ui.KeyTab)
			if !h.Focused(chain[i]) {
				t.Fatalf("left=%v reverse Tab wanted %s", left, chain[i])
			}
		}
	}
}

func TestPairedZoomPreset(t *testing.T) {
	var state calendar.DateFieldState
	value := ui.NewSignal(calendar.DateRange{})
	h := testkit.New(t, func() {
		calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{Label: prop.Str("Period"), Months: 2, Today: constTime(calDay(2026, 11, 12)),
			Constraints: constConstraints(calendar.DateConstraints{Max: calDay(2026, 12, 31)}),
			Presets:     constRangePresets([]calendar.DateRangePreset{{ID: "early", Label: "Early Dec", Range: calendar.DateRange{Start: calDay(2026, 12, 1), End: calDay(2026, 12, 5)}}})})
	}, testkit.WithSize(940, 760))
	h.SetLocale("en")
	for _, zoom := range []bool{false, true} {
		clickDateField(t, h.Tester, "Period")
		if zoom {
			h.MustClick("December 2026")
		}
		h.MustClick("Early Dec")
		if !h.HasText("November 2026") || !h.HasText("December 2026") || !h.MustAccessByRole(ui.RoleButton, "December 5, 2026").Selected {
			t.Fatalf("preset shifted window, zoom=%v", zoom)
		}
		h.MustClick("Cancel")
	}
}

func TestPairedZoomEscapeEmptyPage(t *testing.T) {
	h, _ := pairedInline(t, calendar.Options{Mode: calendar.Range, Constraints: constConstraints(calendar.DateConstraints{MaxDays: 7})})
	h.MustClick("November 12, 2026")
	h.MustClick("Previous page")
	h.MustClick("Previous page")
	h.MustClick("October 2026")
	h.Key(0, ui.KeyEscape)
	if !h.HasText("September 2026") || !h.HasText("October 2026") || (!h.Focused("September 2026") && !h.Focused("October 2026")) {
		t.Fatal("Escape left empty page")
	}
}

func TestPairedZoomEscapeFocusRing(t *testing.T) {
	h, _ := pairedInline(t, calendar.Options{})
	h.MustClick("December 2026")
	h.Key(0, ui.KeyEscape)
	h.Frame()
	day := "November 12, 2026"
	if !h.Focused(day) {
		t.Fatal("missing day focus")
	}
	bounds := h.MustAccessByRole(ui.RoleButton, day).Bounds
	focused := captureRectPixels(t, h, bounds)
	h.MustFocus("After")
	h.Frame()
	if bytes.Equal(focused, captureRectPixels(t, h, bounds)) {
		t.Fatal("missing day focus ring")
	}
}

func TestPairedZoomNarrowBounds(t *testing.T) {
	h, _ := pairedInline(t, calendar.Options{Constraints: constConstraints(calendar.DateConstraints{Min: calDay(2026, 11, 6), Max: calDay(2026, 11, 14)})})
	h.MustClick("December 2026")
	h.MustClick("Dec")
	if !h.HasText("November 2026") || !h.HasText("December 2026") || !h.MustAccessByRole(ui.RoleButton, "December 1, 2026").Disabled {
		t.Fatal("invalid constrained window")
	}
}

func TestPairedZoomInlineSizeAndRepeat(t *testing.T) {
	changes := 0
	h, _ := pairedInline(t, calendar.Options{OnChange: func(calendar.CalendarValue) { changes++ }})
	bounds := func() ui.Rect { return h.MustAccessByRole(ui.RoleTable, "Calendar").Bounds }
	before := bounds()
	for _, title := range []string{"November 2026", "December 2026"} {
		h.MustFocus(title)
		heldCalendarKey(h, ui.KeyEnter)
		if !h.HasText("Jan") || bounds() != before {
			t.Fatal("held Enter left month grid or changed size")
		}
		heldCalendarKey(h, ui.KeyEnter)
		if h.HasText("Jan") || bounds() != before || changes != 0 {
			t.Fatal("held Enter picked a date or changed size")
		}
	}
}
