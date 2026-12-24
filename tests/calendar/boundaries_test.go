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

func TestCalendarBlockedSeedKeepsGridTabStop(t *testing.T) {
	today := calDay(2026, 11, 12)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.ButtonBase().Label("Before").Style(s.Width(80), s.Height(28))
			calendar.Calendar(&state, val, calendar.Options{
				Today: constTime(today),
				Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
					return d.Day() == 12
				}}),
			})
			ui.ButtonBase().Label("After").Style(s.Width(80), s.Height(28))
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Before")
	for range 4 { // Month heading, previous, next, then the grid's single stop.
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("November 13, 2026") {
		t.Fatal("blocked seed removed the grid's enabled Tab stop")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave the roving grid")
	}
}

func TestCalendarUnitFocusSkipsBlockedCurrentUnit(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:       prop.Str("Unit"),
				Today:       constTime(today),
				Mode:        calendar.Month,
				Constraints: constConstraints(calendar.DateConstraints{Min: today.AddDate(0, 0, 3), Max: calDay(2026, 12, 31)}),
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Unit")
	if !tt.Focused("Dec") {
		t.Fatal("popup focus targeted the blocked partial November instead of December")
	}
	tt.Key(0, ui.KeyEnter)
	if !day.Peek().Equal(calDay(2026, 12, 1)) || state.Open() {
		t.Fatal("enabled whole unit was not keyboard-selectable", day.Peek(), state.Open())
	}
}

func TestCalendarHeaderNavigationRetainsFocusWithBlockedCursor(t *testing.T) {
	today := calDay(2026, 11, 12)
	val := newCalValue(calendar.CalendarValue{})
	var state calendar.State
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Today: constTime(today),
			Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
				return d.Month() == time.December && d.Day() == 12
			}}),
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Next page")
	if !tt.Focused("Next page") {
		t.Fatal("repairing the grid stop stole the navigation button's focus")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("December 13, 2026") {
		t.Fatal("navigated grid has no enabled roving stop")
	}
}

func TestCalendarRangePresetAdoptsMidnightInOriginalLocation(t *testing.T) {
	today := calDay(2026, 11, 12)
	loc := today.Location()
	preset := calendar.DateRange{Start: today.Add(15 * time.Hour), End: today.AddDate(0, 0, 2).Add(9 * time.Hour)}
	value := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	var state calendar.DateFieldState
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
				Label:   prop.Str("Period"),
				Today:   constTime(today),
				Presets: constRangePresets([]calendar.DateRangePreset{{ID: "period", Label: "Next period", Range: preset}}),
				OnChange: func(r calendar.DateRange) {
					events++
					if r != value.Peek() {
						t.Fatal("callback preceded binding")
					}
				},
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "Next period")
	if value.Peek().Start != today || value.Peek().End != today || events != 0 {
		t.Fatal("preset adopted before Apply")
	}
	calClick(t, tt.Tester, "Apply")
	for _, d := range []time.Time{value.Peek().Start, value.Peek().End} {
		if d.Hour() != 0 || d.Location() != loc {
			t.Error("range adoption retained time-of-day or changed location", d)
		}
	}
	if value.Peek().Start.Day() != 12 || value.Peek().End.Day() != 14 || events != 1 {
		t.Fatal("preset adoption", value.Peek(), events)
	}
	calClick(t, tt.Tester, "Period")
	if !tt.MustAccessByRole(ui.RoleButton, "Next period").Checked {
		t.Fatal("normalized endpoints no longer match the preset's civil dates")
	}
}

func TestCalendarApplyRevalidatesCurrentConstraints(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	block := false
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:       prop.Str("Due"),
				Today:       constTime(today),
				Confirm:     true,
				Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(time.Time) bool { return block }}),
				OnChange:    func(time.Time) { events++ },
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Due")
	block = true
	// Input is sent against the previous enabled frame; Apply must still
	// revalidate constraints before adopting.
	_ = tt.Click("Apply")
	if day.Peek() != today || events != 0 || !state.Open() {
		t.Fatal("invalid Apply adopted or erased host value", day.Peek(), events, state.Open())
	}
}

func TestCalendarReadOnlyNavigationAndDisabledKeys(t *testing.T) {
	today := calDay(2024, 1, 31)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	readOnly := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:    prop.Str("Due"),
				Today:    constTime(today),
				ReadOnly: readOnly.Get,
				OnChange: func(time.Time) { events++ },
			}).Disabled(disabled)
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyPageDown)
	if !tt.Focused("February 29, 2024") {
		t.Fatal("read-only month navigation failed to clamp leap day")
	}
	tt.Key(ui.Shift, ui.KeyPageDown)
	if !tt.Focused("February 28, 2025") {
		t.Fatal("read-only year navigation failed to clamp leap day")
	}
	tt.Key(0, ui.KeyEnter)
	if day.Peek() != today || events != 0 || !state.Open() {
		t.Fatal("read-only keyboard selection adopted a value")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if state.Open() || day.Peek() != today || events != 0 {
		t.Fatal("disabled field remained open or adopted")
	}
}

func TestCalendarWholeUnitBoundariesAndBlockedInteriors(t *testing.T) {
	today := calDay(2024, 2, 29)
	first := time.Monday
	for _, tc := range []struct {
		name, label string
		mode        calendar.CalendarMode
		start, end  time.Time
		block       int
	}{
		{"Week", "February 29, 2024", calendar.Week, today.AddDate(0, 0, -3), today.AddDate(0, 0, 3), 28},
		{"Month", "Feb", calendar.Month, calDay(2024, 2, 1), today, 15},
		{"Quarter", "Q1", calendar.Quarter, calDay(2024, 1, 1), calDay(2024, 3, 31), 15},
		{"Year", "2024", calendar.Year, calDay(2024, 1, 1), calDay(2024, 12, 31), 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			valSig := newCalValue(calendar.CalendarValue{})
			var value calendar.CalendarValue
			blocked := ui.NewSignal(false)
			events := 0
			tt := testkit.New(t, func() {
				calendar.Calendar(&state, valSig, calendar.Options{
					Today:        constTime(today),
					Mode:         tc.mode,
					WeekStartsOn: &first,
					Constraints: func() calendar.DateConstraints {
						b := blocked.Get()
						return calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
							return b && d.Month() == time.February && d.Day() == tc.block
						}}
					},
					OnChange: func(v calendar.CalendarValue) { value = v; events++ },
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, tc.label)
			if !value.Start.Equal(tc.start) || !value.End.Equal(tc.end) || events != 1 {
				t.Fatal("incorrect inclusive unit boundaries", value)
			}
			blocked.Set(true)
			tt.Frame()
			_ = tt.Click(tc.label)
			if events != 1 {
				t.Fatal("whole unit crossed a blocked interior day")
			}
		})
	}
}

func TestCalendarPickerStatesAndCallbacksStayWithTheirWindow(t *testing.T) {
	today := calDay(2026, 11, 12)
	type window struct {
		state  calendar.DateFieldState
		day    *ui.Signal[time.Time]
		events int
	}
	windows := [2]window{{day: ui.NewSignal(today)}, {day: ui.NewSignal(today.AddDate(0, 0, 1))}}
	harnesses := [2]*testkit.Harness{}
	for i := range windows {
		w := &windows[i]
		harnesses[i] = testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				calendar.DatePicker(&w.state, w.day, calendar.DatePickerOptions{
					Label:   prop.Str("Due"),
					Today:   constTime(today),
					Confirm: true,
					OnChange: func(d time.Time) {
						w.events++
						if d != w.day.Peek() {
							t.Fatal("callback no longer targets its original binding")
						}
					},
				})
			})
		}, testkit.WithSize(390, 480), testkit.WithMode(theme.AppearanceLight))
		harnesses[i].SetLocale("en")
	}
	calClick(t, harnesses[0].Tester, "Due")
	calClick(t, harnesses[1].Tester, "Due")
	calClick(t, harnesses[0].Tester, "November 16, 2026")
	calClick(t, harnesses[1].Tester, "November 17, 2026")
	harnesses[0].Key(0, ui.KeyEscape)
	calClick(t, harnesses[1].Tester, "Apply")
	for _, h := range harnesses {
		h.Frame()
		h.Frame()
	}
	if windows[0].day.Peek() != today || windows[0].events != 0 || windows[1].day.Peek().Day() != 17 || windows[1].events != 1 {
		t.Fatal("windows shared draft/adoption state", windows)
	}
	if !harnesses[0].Focused("Due") || !harnesses[1].Focused("Due") {
		t.Fatal("popup dismissal did not return focus to each window's trigger")
	}
}

func TestCalendarHorizontalKeysFollowRTLGrid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  calendar.CalendarMode
		start time.Time
		label string
		key   ui.Key
		want  time.Time
	}{
		{"day across month", calendar.Day, calDay(2026, 1, 31), "January 31, 2026", ui.KeyLeft, calDay(2026, 2, 1)},
		{"day backward across year", calendar.Day, calDay(2026, 1, 1), "January 1, 2026", ui.KeyRight, calDay(2025, 12, 31)},
		{"month across row", calendar.Month, calDay(2026, 3, 1), "Mar", ui.KeyLeft, calDay(2026, 4, 1)},
		{"quarter across row", calendar.Quarter, calDay(2026, 7, 1), "Q3", ui.KeyRight, calDay(2026, 4, 1)},
		{"year across row", calendar.Year, calDay(2024, 1, 1), "2024", ui.KeyLeft, calDay(2025, 1, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: tc.start, End: tc.start}})
			var state calendar.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.Calendar(&state, value, calendar.Options{
						Mode:  tc.mode,
						Today: constTime(tc.start),
					})
				})
			}, testkit.WithSize(650, 600), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.SetDirection(ui.RightToLeft)
			calClick(t, tt.Tester, tc.label)
			if !tt.Focused(tc.label) {
				t.Fatalf("RTL starting cell %q did not take focus", tc.label)
			}
			tt.Key(0, tc.key)
			tt.Key(0, ui.KeyEnter)
			if !value.Peek().Start.Equal(tc.want) {
				t.Fatalf("RTL selection = %v, want %v", value.Peek().Start, tc.want)
			}
		})
	}
}

func TestAllowsRangeBoundsDisabledDateScans(t *testing.T) {
	start := calDay(2026, 1, 1)
	span := calendar.DateRange{Start: start, End: start.AddDate(1000, 0, 0)}
	calls := 0
	limits := calendar.DateConstraints{DisabledDate: func(time.Time) bool {
		calls++
		return false
	}}
	if limits.AllowsRange(span) || calls > 2 {
		t.Fatalf("very large predicate scan: calls=%d, want at most the two endpoints", calls)
	}
	if !(calendar.DateConstraints{}).AllowsRange(span) {
		t.Fatal("unrestricted range without a predicate should still be allowed")
	}
	calls = 0
	if !limits.AllowsRange(calendar.DateRange{Start: start, End: start.AddDate(0, 0, 3659)}) || calls != 3660 {
		t.Fatalf("boundary-sized predicate scan made %d calls", calls)
	}
}
