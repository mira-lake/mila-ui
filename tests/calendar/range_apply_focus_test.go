package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateRangePickerKeyboardEndFocusesApply(t *testing.T) {
	today := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)

	t.Run("keyboard-end-moves-focus-to-apply-and-enter-commits", func(t *testing.T) {
		var state calendar.DateFieldState
		val := ui.NewSignal(calendar.DateRange{})
		changes := 0
		var trigger ui.Element

		tt := testkit.New(t, func() {
			trigger = calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label:    prop.Str("Period"),
				Today:    constTime(today),
				OnChange: func(calendar.DateRange) { changes++ },
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceDark))
		tt.SetLocale("en")

		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if !state.Open() {
			t.Fatal("picker did not open on Enter")
		}

		// Pick start on May 15, navigate with held Right arrow to May 18, pick end.
		tt.Key(0, ui.KeyEnter)
		if tt.Focused("Apply") {
			t.Fatal("picking start date moved focus to Apply prematurely")
		}
		tt.KeyPress(0, ui.KeyRight)
		tt.KeyRepeat(0, ui.KeyRight)
		tt.KeyRepeat(0, ui.KeyRight)
		tt.KeyRelease(0, ui.KeyRight)
		tt.Frame()

		// Pick end on May 18; held Enter repeat must not prematurely submit.
		tt.KeyPress(0, ui.KeyEnter)
		tt.KeyRepeat(0, ui.KeyEnter)
		tt.KeyRelease(0, ui.KeyEnter)
		tt.Frame()
		if !state.Open() {
			t.Fatal("picking end date closed picker before confirming Apply")
		}
		if !tt.Focused("Apply") {
			t.Fatal("picking range end by keyboard did not move focus to Apply")
		}

		// Next Enter confirms Apply instead of clearing the selected range.
		tt.Key(0, ui.KeyEnter)
		want := calendar.DateRange{
			Start: time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 18, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || changes != 1 || val.Peek() != want {
			t.Fatalf("Enter on Apply did not commit range: open=%v changes=%d got=%+v want=%+v", state.Open(), changes, val.Peek(), want)
		}
	})

	t.Run("shift-tab-returns-to-day-grid-for-new-range", func(t *testing.T) {
		var state calendar.DateFieldState
		val := ui.NewSignal(calendar.DateRange{})
		var trigger ui.Element

		tt := testkit.New(t, func() {
			trigger = calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label: prop.Str("Period"),
				Today: constTime(today),
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter) // start: May 15
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter) // end: May 16 -> focus moves to Apply
		if !tt.Focused("Apply") {
			t.Fatal("expected focus on Apply after picking end")
		}

		// Shift+Tab steps back through Cancel to the day grid on May 16.
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.Focused("Cancel") {
			t.Fatal("first Shift+Tab from Apply did not move to Cancel")
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if tt.Focused("Apply") || tt.Focused("Cancel") || !state.Open() {
			t.Fatalf("second Shift+Tab did not return to day grid: open=%v apply=%v cancel=%v", state.Open(), tt.Focused("Apply"), tt.Focused("Cancel"))
		}

		// Navigating in the day grid and picking starts a new range from May 17..19.
		tt.Key(0, ui.KeyRight) // May 17
		tt.Key(0, ui.KeyEnter) // starts new range at May 17
		if tt.Focused("Apply") {
			t.Fatal("starting a fresh range moved focus to Apply")
		}
		tt.Key(0, ui.KeyRight) // May 18
		tt.Key(0, ui.KeyRight) // May 19
		tt.Key(0, ui.KeyEnter) // completes May 17..19 -> focus moves to Apply
		if !tt.Focused("Apply") {
			t.Fatal("completing fresh range did not move focus to Apply")
		}
		tt.Key(0, ui.KeyEnter)
		want := calendar.DateRange{
			Start: time.Date(2026, time.May, 17, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 19, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want {
			t.Fatalf("fresh range did not commit: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want)
		}
	})

	t.Run("mouse-clicks-keep-existing-third-pick-contract", func(t *testing.T) {
		var state calendar.DateFieldState
		val := ui.NewSignal(calendar.DateRange{})

		tt := testkit.New(t, func() {
			calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label: prop.Str("Period"),
				Today: constTime(today),
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		tt.MustClick("Select date")
		if !state.Open() {
			t.Fatal("mouse click did not open picker")
		}
		calClick(t, tt.Tester, "10")
		calClick(t, tt.Tester, "14")
		if tt.Focused("Apply") {
			t.Fatal("mouse range pick should not jump focus to Apply")
		}
		// Third mouse click starts a fresh range (18..20), then Apply commits it.
		calClick(t, tt.Tester, "18")
		calClick(t, tt.Tester, "20")
		if tt.Focused("Apply") {
			t.Fatal("second mouse range pick should not jump focus to Apply")
		}
		calClick(t, tt.Tester, "Apply")
		want := calendar.DateRange{
			Start: time.Date(2026, time.May, 18, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want {
			t.Fatalf("mouse range commit mismatch: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want)
		}
	})

	t.Run("mixed-pointer-and-keyboard-picks", func(t *testing.T) {
		var state calendar.DateFieldState
		val := ui.NewSignal(calendar.DateRange{})
		var trigger ui.Element

		tt := testkit.New(t, func() {
			trigger = calendar.DateRangePicker(&state, val, calendar.DateRangePickerOptions{
				Label: prop.Str("Period"),
				Today: constTime(today),
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceDark))
		tt.SetLocale("en")

		// 1) Pointer moves across calendar before Enter picks end -> focuses Apply.
		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter) // start: May 15
		tt.Key(0, ui.KeyRight) // focus: May 16
		day19 := tt.MustFind("May 19, 2026")
		tt.MoveTo(day19.Center())
		tt.Frame()
		tt.Key(0, ui.KeyEnter) // end: May 16
		if !tt.Focused("Apply") {
			t.Fatal("Enter after pointer motion did not move focus to Apply")
		}
		tt.Key(0, ui.KeyEnter)
		want1 := calendar.DateRange{
			Start: time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 16, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want1 {
			t.Fatalf("Enter after pointer motion did not commit: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want1)
		}

		// 2) Mouse clicks start, then Enter picks same-day end -> focuses Apply.
		tt.ClickAt(trigger.Bounds().Center())
		calClick(t, tt.Tester, "10")
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused("Apply") {
			t.Fatal("Enter after mouse-clicked start did not move focus to Apply")
		}
		tt.Key(0, ui.KeyEnter)
		want2 := calendar.DateRange{
			Start: time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want2 {
			t.Fatalf("mouse start + Enter end did not commit: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want2)
		}

		// 3) Mouse clicks start, then Space picks end -> focuses Apply.
		tt.ClickAt(trigger.Bounds().Center())
		calClick(t, tt.Tester, "11")
		tt.Key(0, ui.KeyRight) // May 12
		tt.Key(0, ui.KeySpace)
		if !tt.Focused("Apply") {
			t.Fatal("Space picking range end did not move focus to Apply")
		}
		tt.Key(0, ui.KeyEnter)
		want3 := calendar.DateRange{
			Start: time.Date(2026, time.May, 11, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 12, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want3 {
			t.Fatalf("mouse start + Space end did not commit: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want3)
		}

		// 4) Keyboard navigation + start, then mouse clicks end -> must NOT jump to Apply.
		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight) // May 12
		tt.Key(0, ui.KeyEnter) // keyboard start
		calClick(t, tt.Tester, "14")
		if tt.Focused("Apply") {
			t.Fatal("mouse click on range end after keyboard navigation jumped focus to Apply")
		}
		// Third mouse click still starts a fresh range (18..19) rather than committing.
		calClick(t, tt.Tester, "18")
		calClick(t, tt.Tester, "19")
		if tt.Focused("Apply") {
			t.Fatal("mouse click on replacement range end jumped focus to Apply")
		}
		calClick(t, tt.Tester, "Apply")
		want4 := calendar.DateRange{
			Start: time.Date(2026, time.May, 18, 0, 0, 0, 0, time.UTC),
			End:   time.Date(2026, time.May, 19, 0, 0, 0, 0, time.UTC),
		}
		if state.Open() || val.Peek() != want4 {
			t.Fatalf("keyboard nav + mouse end did not preserve mouse contract: open=%v got=%+v want=%+v", state.Open(), val.Peek(), want4)
		}
	})
}
