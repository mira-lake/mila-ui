package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarBlockedSeedKeepsGridTabStop(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Children(func() {
			ui.ButtonBase(c).Label("Before").Size(80, 28)
			c.Key("calendar")
			calendar.Calendar(c, &state, calendar.Options{
				Today: today,
				Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
					return d.Day() == 12
				}},
			})
			ui.ButtonBase(c).Label("After").Size(80, 28)
		})
	}, 390, 650)
	calClick(t, tt, "Before")
	for range 4 { // Previous, month heading, next, then the grid's single stop.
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
	day := today
	var state calendar.DateFieldState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("month")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
				Label: "Unit", Today: today, Mode: calendar.CalendarMonth,
				Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, 3), Max: calDay(2026, 12, 31)},
			})
		})
	}, 390, 650)
	calClick(t, tt, "Unit")
	if !tt.Focused("Dec") {
		t.Fatal("popup focus targeted the blocked partial November instead of December")
	}
	tt.Key(0, ui.KeyEnter)
	if !day.Equal(calDay(2026, 12, 1)) || state.Open {
		t.Fatal("enabled whole unit was not keyboard-selectable", day, state.Open)
	}
}

func TestCalendarHeaderNavigationRetainsFocusWithBlockedCursor(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("calendar")
		calendar.Calendar(c, &state, calendar.Options{
			Today: today,
			Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
				return d.Month() == time.December && d.Day() == 12
			}},
		})
	}, 390, 650)
	calClick(t, tt, "下一页")
	if !tt.Focused("下一页") {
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
	value := calendar.DateRange{Start: today, End: today}
	var state calendar.DateFieldState
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("range")
			calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
				DatePickerOptions: calendar.DatePickerOptions{Label: "Period", Today: today},
				Presets:           []calendar.DateRangePreset{{ID: "period", Label: "Next period", Range: preset}},
				OnChange: func(r calendar.DateRange) {
					events++
					if r != value {
						t.Fatal("callback preceded binding")
					}
				},
			})
		})
	}, 390, 650)
	calClick(t, tt, "Period")
	calClick(t, tt, "Next period")
	if value.Start != today || value.End != today || events != 0 {
		t.Fatal("preset adopted before Apply")
	}
	calClick(t, tt, "确定")
	for _, d := range []time.Time{value.Start, value.End} {
		if d.Hour() != 0 || d.Location() != loc {
			t.Error("range adoption retained time-of-day or changed location", d)
		}
	}
	if value.Start.Day() != 12 || value.End.Day() != 14 || events != 1 {
		t.Fatal("preset adoption", value, events)
	}
}

func TestCalendarApplyRevalidatesCurrentConstraints(t *testing.T) {
	today := calDay(2026, 11, 12)
	day := today
	var state calendar.DateFieldState
	block := false
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("date")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
				Label: "Due", Today: today, Confirm: true,
				Constraints: calendar.DateConstraints{DisabledDate: func(time.Time) bool { return block }},
				OnChange:    func(time.Time) { events++ },
			})
		})
	}, 390, 650)
	calClick(t, tt, "Due")
	block = true
	// Input is sent against the previous enabled frame; the current build must
	// still validate before adopting, just as day selection does.
	_ = tt.Click("确定")
	if day != today || events != 0 || !state.Open {
		t.Fatal("invalid Apply adopted or erased host value", day, events, state.Open)
	}
}

func TestCalendarReadOnlyNavigationAndDisabledKeys(t *testing.T) {
	today := calDay(2024, 1, 31)
	day := today
	var state calendar.DateFieldState
	readOnly, disabled := true, false
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("date")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
				Label: "Due", Today: today, ReadOnly: readOnly, Disabled: disabled,
				OnChange: func(time.Time) { events++ },
			})
		})
	}, 390, 650)
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyPageDown)
	if !tt.Focused("February 29, 2024") {
		t.Fatal("read-only month navigation failed to clamp leap day")
	}
	tt.Key(ui.Shift, ui.KeyPageDown)
	if !tt.Focused("February 28, 2025") {
		t.Fatal("read-only year navigation failed to clamp leap day")
	}
	tt.Key(0, ui.KeyEnter)
	if day != today || events != 0 || !state.Open {
		t.Fatal("read-only keyboard selection adopted a value")
	}
	disabled = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if state.Open || day != today || events != 0 {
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
		{"Week", "February 29, 2024", calendar.CalendarWeek, today.AddDate(0, 0, -3), today.AddDate(0, 0, 3), 28},
		{"Month", "Feb", calendar.CalendarMonth, calDay(2024, 2, 1), today, 15},
		{"Quarter", "Q1", calendar.CalendarQuarter, calDay(2024, 1, 1), calDay(2024, 3, 31), 15},
		{"Year", "2024", calendar.CalendarYear, calDay(2024, 1, 1), calDay(2024, 12, 31), 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			var value calendar.CalendarValue
			blocked := false
			events := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				c.Key("unit")
				calendar.Calendar(c, &state, calendar.Options{
					Today: today, Mode: tc.mode, WeekStartsOn: &first,
					Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
						return blocked && d.Month() == time.February && d.Day() == tc.block
					}},
					OnChange: func(v calendar.CalendarValue) { value = v; events++ },
				})
			}, 390, 650)
			calClick(t, tt, tc.label)
			if !value.Start.Equal(tc.start) || !value.End.Equal(tc.end) || events != 1 {
				t.Fatal("incorrect inclusive unit boundaries", value)
			}
			blocked = true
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
		day    time.Time
		events int
	}
	windows := [2]window{{day: today}, {day: today.AddDate(0, 0, 1)}}
	testers := [2]*ui.Tester{}
	for i := range windows {
		w := &windows[i]
		testers[i] = ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Padding(16).Children(func() {
				// The same key is intentional: identities are window-scoped.
				c.Key("due")
				calendar.DatePicker(c, &w.state, &w.day, calendar.DatePickerOptions{
					Label: "Due", Today: today, Confirm: true,
					OnChange: func(d time.Time) {
						w.events++
						if d != w.day {
							t.Fatal("callback no longer targets its original binding")
						}
					},
				})
			})
		}, 390, 480)
	}
	calClick(t, testers[0], "Due")
	calClick(t, testers[1], "Due")
	calClick(t, testers[0], "November 16, 2026")
	calClick(t, testers[1], "November 17, 2026")
	testers[0].Key(0, ui.KeyEscape)
	calClick(t, testers[1], "确定")
	for _, tt := range testers {
		tt.Frame()
		tt.Frame()
	}
	if windows[0].day != today || windows[0].events != 0 || windows[1].day.Day() != 17 || windows[1].events != 1 {
		t.Fatal("windows shared draft/adoption state", windows)
	}
	if !testers[0].Focused("Due") || !testers[1].Focused("Due") {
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
		{"day across month", calendar.CalendarDay, calDay(2026, 1, 31), "January 31, 2026", ui.KeyLeft, calDay(2026, 2, 1)},
		{"day backward across year", calendar.CalendarDay, calDay(2026, 1, 1), "January 1, 2026", ui.KeyRight, calDay(2025, 12, 31)},
		{"month across row", calendar.CalendarMonth, calDay(2026, 3, 1), "Mar", ui.KeyLeft, calDay(2026, 4, 1)},
		{"quarter across row", calendar.CalendarQuarter, calDay(2026, 7, 1), "Q3", ui.KeyRight, calDay(2026, 4, 1)},
		{"year across row", calendar.CalendarYear, calDay(2024, 1, 1), "2024", ui.KeyLeft, calDay(2025, 1, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: tc.start, End: tc.start}}
			var state calendar.State
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(16).Children(func() {
					calendar.Calendar(c, &state, calendar.Options{
						Value: value, Mode: tc.mode, Today: tc.start, OnChange: func(v calendar.CalendarValue) { value = v },
					})
				})
			}, 650, 600)
			tt.SetLocale("en")
			tt.SetDirection(ui.RightToLeft)
			calClick(t, tt, tc.label)
			if !tt.Focused(tc.label) {
				t.Fatalf("RTL starting cell %q did not take focus", tc.label)
			}
			tt.Key(0, tc.key)
			tt.Key(0, ui.KeyEnter)
			if !value.Start.Equal(tc.want) {
				t.Fatalf("RTL selection = %v, want %v", value.Start, tc.want)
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
