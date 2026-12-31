package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDateRangePickerTabOutClosesAndPreservesValue(t *testing.T) {
	today := calDay(2026, time.November, 12)
	initial := calendar.DateRange{Start: calDay(2026, time.November, 6), End: today}

	t.Run("forward-tab-out-closes-and-keeps-committed-range", func(t *testing.T) {
		var state calendar.DateFieldState
		var trigger ui.Element
		value := ui.NewSignal(initial)
		changes := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
				ui.Button("Before")
				trigger = calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
					Label:     prop.Str("Period"),
					Today:     constTime(today),
					Months:    2,
					Clearable: true,
					ShowToday: true,
					Presets: constRangePresets([]calendar.DateRangePreset{
						{ID: "today", Label: "Today", Range: calendar.DateRange{Start: today, End: today}},
					}),
					OnChange: func(calendar.DateRange) { changes++ },
				})
				ui.Button("After")
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceDark))
		tt.SetLocale("en")

		// Open by keyboard and start a partial draft (Apply disabled), then Tab out of the panel.
		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if !state.Open() {
			t.Fatal("picker did not open on Enter")
		}
		// Pick a new start date so Apply is disabled and draft differs from committed value.
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)

		leftPanel := false
		for range 12 {
			tt.Key(0, ui.KeyTab)
			if tt.Focused("Clear date") || tt.Focused("After") {
				leftPanel = true
				break
			}
		}
		if !leftPanel {
			t.Fatal("Tab never left the open range panel")
		}
		if state.Open() {
			t.Fatal("date range panel stayed open after Tab left the panel")
		}
		if value.Peek() != initial || changes != 0 {
			t.Fatalf("Tab-out mutated committed range: got %+v changes=%d", value.Peek(), changes)
		}
		if !tt.Focused("Clear date") && !tt.Focused("After") {
			t.Fatal("Tab-out lost focus on the destination control")
		}

		// Shift+Tab back onto trigger stays open; one more Shift+Tab past trigger closes panel.
		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if !state.Open() {
			t.Fatal("picker did not reopen on Enter")
		}
		reachedTrigger := false
		for range 10 {
			tt.Key(ui.Shift, ui.KeyTab)
			if trigger.Focused() {
				reachedTrigger = true
				break
			}
		}
		if !reachedTrigger || !state.Open() {
			t.Fatalf("Shift+Tab to trigger: reached=%v open=%v", reachedTrigger, state.Open())
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.Focused("Before") || state.Open() {
			t.Fatalf("Shift+Tab past trigger: beforeFocused=%v open=%v", tt.Focused("Before"), state.Open())
		}
		if value.Peek() != initial || changes != 0 {
			t.Fatalf("Shift+Tab-out mutated committed range: got %+v changes=%d", value.Peek(), changes)
		}
	})

	t.Run("tab-out-inside-dialog-closes-only-picker", func(t *testing.T) {
		dialogOpen := ui.NewSignal(true)
		var state calendar.DateFieldState
		var trigger ui.Element
		value := ui.NewSignal(initial)
		tt := testkit.New(t, func() {
			ui.Dialog(dialogOpen, func(ui.Element) {
				trigger = calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
					Label: prop.Str("Period"),
					Today: constTime(today),
				})
				ui.Button("Next field")
			})
		}, testkit.WithSize(900, 720), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if !state.Open() {
			t.Fatal("picker inside dialog did not open")
		}
		for range 12 {
			tt.Key(0, ui.KeyTab)
			if tt.Focused("Next field") {
				break
			}
		}
		if !tt.Focused("Next field") || state.Open() || !dialogOpen.Peek() {
			t.Fatalf("Tab inside dialog: nextFocused=%v pickerOpen=%v dialogOpen=%v",
				tt.Focused("Next field"), state.Open(), dialogOpen.Peek())
		}
	})

	t.Run("normal-interactions-blank-click-window-blur-and-apply", func(t *testing.T) {
		var state calendar.DateFieldState
		var trigger ui.Element
		value := ui.NewSignal(initial)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
				trigger = calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
					Label:  prop.Str("Period"),
					Today:  constTime(today),
					Months: 2,
				})
				ui.Button("After")
			})
		}, testkit.WithSize(1024, 760), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")

		// Clicking blank space inside the popup or blurring the window must NOT close it.
		clickDateField(t, tt.Tester, "Period")
		popup := tt.MustAccessByRole(ui.RolePopup, "Period")
		tt.ClickAt(ui.Point{X: popup.Bounds.X + 4, Y: popup.Bounds.Y + 4})
		if !state.Open() {
			t.Fatal("clicking blank area inside range popup closed it")
		}
		tt.SetWindowActive(false)
		tt.Frame()
		tt.SetWindowActive(true)
		tt.Frame()
		if !state.Open() {
			t.Fatal("window blur closed range popup")
		}

		// Normal click pick start -> click pick end -> Apply commits once.
		calClick(t, tt.Tester, "November 15, 2026")
		calClick(t, tt.Tester, "November 18, 2026")
		calClick(t, tt.Tester, "Apply")
		if state.Open() || value.Peek().Start.Day() != 15 || value.Peek().End.Day() != 18 {
			t.Fatalf("normal click range apply failed: open=%v value=%+v", state.Open(), value.Peek())
		}

		// Normal keyboard held-arrow navigation -> Enter -> arrow -> Enter -> Tab to Apply -> Enter commits.
		trigger.Focus(ui.FocusOptions{FocusVisible: true})
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.KeyPress(0, ui.KeyRight)
		tt.KeyRepeat(0, ui.KeyRight)
		tt.KeyRelease(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		for range 12 {
			if tt.Focused("Apply") {
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused("Apply") {
			t.Fatal("could not reach Apply via Tab")
		}
		tt.Key(0, ui.KeyEnter)
		if state.Open() || value.Peek().Start.Day() != 17 || value.Peek().End.Day() != 18 {
			t.Fatalf("keyboard range apply failed: open=%v value=%+v", state.Open(), value.Peek())
		}
	})

	t.Run("date-picker-and-reel-picker-tab-out-close", func(t *testing.T) {
		for _, reel := range []bool{false, true} {
			name := "date"
			if reel {
				name = "reel"
			}
			t.Run(name, func(t *testing.T) {
				var dayState calendar.DateFieldState
				var reelState calendar.DateReelFieldState
				var trigger ui.Element
				seed := today.Add(9 * time.Hour)
				val := ui.NewSignal(seed)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
						if reel {
							trigger = calendar.DateReelPicker(&reelState, val, calendar.DateReelPickerOptions{
								DateReelOptions: calendar.DateReelOptions{
									Label:  prop.Str("Due"),
									Today:  constTime(seed),
									Layout: calendar.DateReelTime,
									Clock:  calendar.DateReelClock24,
								},
							})
						} else {
							trigger = calendar.DatePicker(&dayState, val, calendar.DatePickerOptions{
								Label:   prop.Str("Due"),
								Today:   constTime(today),
								Confirm: true,
							})
						}
						ui.Button("After")
					})
				}, testkit.WithSize(800, 720), testkit.WithMode(theme.AppearanceLight))
				tt.SetLocale("en")

				trigger.Focus(ui.FocusOptions{FocusVisible: true})
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				for range 12 {
					tt.Key(0, ui.KeyTab)
					if tt.Focused("After") {
						break
					}
				}
				open := dayState.Open()
				if reel {
					open = reelState.Open()
				}
				if !tt.Focused("After") || open || !val.Peek().Equal(seed) {
					t.Fatalf("%s: afterFocused=%v open=%v value=%v", name, tt.Focused("After"), open, val.Peek())
				}
			})
		}
	})
}

func TestDatePickerInertClicksKeepDayNavigation(t *testing.T) {
	for _, label := range []string{"November 14, 2026", "Mo"} {
		t.Run(label, func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, 11, 12)
			value := ui.NewSignal(today)
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Before")
					calendar.DatePicker(&state, value, calendar.DatePickerOptions{
						Label: prop.Str("Due"), Today: constTime(today),
						Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(day time.Time) bool {
							return day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
						}}),
					})
					ui.Button("After")
				})
			}, testkit.WithSize(800, 600))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Due")
			tt.Key(0, ui.KeyRight)
			tt.MustClick(label)
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("November 16, 2026") || value.Peek() != today {
				t.Errorf("lost day navigation after pressing %s, value=%v", label, value.Peek())
			}
			tt.Key(0, ui.KeyTab)
			if state.Open() || !tt.Focused("After") {
				t.Fatal("Tab did not dismiss to the following control")
			}
		})
	}
}

func TestDatePickerInertHeaderAndUnitsKeepNavigation(t *testing.T) {
	for _, tc := range []struct {
		mode          calendar.CalendarMode
		month         time.Month
		blocked, next string
	}{
		{calendar.Day, time.November, "Previous page", "November 13, 2026"},
		{calendar.Month, time.November, "Oct", "Dec"},
		{calendar.Quarter, time.July, "Q2", "Q4"},
		{calendar.Year, time.January, "2025", "2027"},
	} {
		t.Run(tc.blocked, func(t *testing.T) {
			var state calendar.DateFieldState
			today := calDay(2026, tc.month, 12)
			minimum := calDay(2026, tc.month, 1)
			value := ui.NewSignal(today)
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Before")
					calendar.DatePicker(&state, value, calendar.DatePickerOptions{
						Mode: tc.mode, Label: prop.Str("Due"), Today: constTime(today),
						Constraints: constConstraints(calendar.DateConstraints{Min: minimum}),
					})
					ui.Button("After")
				})
			}, testkit.WithSize(800, 600))
			tt.SetLocale("en")
			clickDateField(t, tt.Tester, "Due")
			tt.MustClick(tc.blocked)
			tt.Key(0, ui.KeyRight)
			if !tt.Focused(tc.next) || !value.Peek().Equal(today) {
				t.Errorf("expected navigation to %s after clicking %s, got value %v", tc.next, tc.blocked, value.Peek())
			}
			tt.Key(0, ui.KeyTab)
			if state.Open() || !tt.Focused("After") {
				t.Fatal("Tab did not dismiss to the following control")
			}
		})
	}
}
