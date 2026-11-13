package calendar_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func calDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}
func calClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(label, err, tt.Texts())
	}
	if label == "Due" || label == "Period" || label == "Unit" || label == "Report period" {
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
}
func TestCalendarDatePickerKeyboardAndDismiss(t *testing.T) {
	today := calDay(2024, 1, 31)
	day := today
	var state calendar.DateFieldState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("date")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{Label: "Due", Today: today, Confirm: true, Clearable: true})
		})
	}, 390, 650)
	calClick(t, tt, "Due")
	tt.Frame()
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	if !day.Equal(today) {
		t.Fatal("navigation adopted", day)
	}
	calClick(t, tt, "确定")
	if day.Format("2006-01-02") != "2024-02-29" || state.Open {
		t.Fatal("month-end pick", day, state.Open)
	}
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if state.Open || day.Day() != 29 || day.Month() != 2 || !tt.Focused("Due") {
		t.Fatal("escape adopted or lost opener", day, state.Open, tt.Texts())
	}
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	tt.ClickAt(388, 4)
	tt.Frame()
	if state.Open || day.Month() != 2 {
		t.Fatal("outside adopted")
	}
	calClick(t, tt, "清除日期")
	if !day.IsZero() {
		t.Fatal("clear", day)
	}
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyEnter)
	calClick(t, tt, "确定")
	if !day.Equal(today) {
		t.Fatal("empty picker seed", day)
	}
}
func TestCalendarRangeConstraintsAndPresets(t *testing.T) {
	today := calDay(2026, 11, 12)
	value := calendar.DateRange{Start: today, End: today}
	var state calendar.DateFieldState
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("range")
			calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{DatePickerOptions: calendar.DatePickerOptions{Label: "Period", Today: today, Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, -15), Max: today.AddDate(0, 0, 30), MaxDays: 7}}, OnChange: func(r calendar.DateRange) {
				events++
				if !r.Start.Equal(value.Start) || !r.End.Equal(value.End) {
					t.Fatal("range callback before binding")
				}
			}, Months: 2, Presets: []calendar.DateRangePreset{{ID: "last7", Label: "Last seven", Range: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}}}})
		})
	}, 900, 750)
	calClick(t, tt, "Period")
	calClick(t, tt, "November 20, 2026")
	// More than seven days from the start is disabled and cannot be adopted.
	_ = tt.Click("November 28, 2026")
	_ = tt.Click("确定")
	if !state.Open || value.Start.Day() != 12 || events != 0 {
		t.Fatal("partial/invalid range adopted", value)
	}
	calClick(t, tt, "November 16, 2026")
	calClick(t, tt, "确定")
	if value.Start.Day() != 16 || value.End.Day() != 20 {
		t.Fatal("reverse ordering", value)
	}
	calClick(t, tt, "Period")
	calClick(t, tt, "Last seven")
	if value.Start.Day() != 16 {
		t.Fatal("preset adopted without apply")
	}
	calClick(t, tt, "取消")
	calClick(t, tt, "Period")
	calClick(t, tt, "确定")
	if value.Start.Day() != 16 {
		t.Fatal("cancelled preset leaked")
	}
	calClick(t, tt, "Period")
	calClick(t, tt, "Last seven")
	calClick(t, tt, "确定")
	if value.Start.Day() != 6 || value.End.Day() != 12 || events != 3 {
		t.Fatal("preset apply", value)
	}
}
func TestCalendarMultipleAndReadonly(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.CalendarState
	value := calendar.CalendarValue{}
	readonly := false
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("inline")
			calendar.Calendar(c, &state, calendar.CalendarOptions{Today: today, Value: value, Mode: calendar.CalendarMultiple, ReadOnly: readonly, OnChange: func(v calendar.CalendarValue) { value = v; events++ }})
		})
	}, 390, 600)
	calClick(t, tt, "November 12, 2026")
	calClick(t, tt, "November 16, 2026")
	calClick(t, tt, "November 12, 2026")
	if len(value.Days) != 1 || value.Days[0].Day() != 16 || events != 3 {
		t.Fatal("multi toggle", value, events)
	}
	readonly = true
	tt.Frame()
	calClick(t, tt, "November 17, 2026")
	if events != 3 {
		t.Fatal("readonly selection")
	}
}
func TestCalendarUnitSelection(t *testing.T) {
	for _, tc := range []struct {
		mode      calendar.CalendarMode
		label     string
		wantMonth time.Month
		wantDay   int
	}{{calendar.CalendarWeek, "November 12, 2026", 11, 9}, {calendar.CalendarMonth, "May", 5, 1}, {calendar.CalendarQuarter, "Q2", 4, 1}, {calendar.CalendarYear, "2027", 1, 1}} {
		t.Run(tc.label, func(t *testing.T) {
			today := calDay(2026, 11, 12)
			value := today
			first := time.Monday
			var state calendar.DateFieldState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(16).Children(func() {
					c.Key("date")
					calendar.DatePicker(c, &state, &value, calendar.DatePickerOptions{Label: "Unit", Today: today, Mode: tc.mode, WeekStartsOn: &first})
				})
			}, 390, 650)
			calClick(t, tt, "Unit")
			calClick(t, tt, tc.label)
			if value.Month() != tc.wantMonth || value.Day() != tc.wantDay || state.Open {
				t.Fatal("unit", value, state.Open)
			}
		})
	}
}
func TestCalendarRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_CALENDAR_EVIDENCE")
	if dir == "" {
		t.Skip("set MILA_CALENDAR_EVIDENCE to render actual native date controls")
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1000} {
			today := calDay(2026, 11, 12)
			value := calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}
			var state calendar.DateFieldState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Padding(20).Children(func() {
					c.Key("range")
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{DatePickerOptions: calendar.DatePickerOptions{Label: "Report period", Today: today, Clearable: true, ShowToday: true}, Months: 2})
				})
			}, width, 620)
			calClick(t, tt, "Report period")
			tt.Frame()
			name := "light"
			if dark {
				name = "dark"
			}
			if width == 390 {
				name += "-narrow"
			} else {
				name += "-wide"
			}
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestCalendarDisabledDaysAndFieldAvailability(t *testing.T) {
	today := calDay(2026, 11, 13) // Friday.
	day := today
	var state calendar.DateFieldState
	disabled, readonly := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("due")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{Label: "Due", Today: today, Disabled: disabled, ReadOnly: readonly, Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }}})
		})
	}, 390, 650)
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if day.Day() != 16 || state.Open {
		t.Fatal("keyboard did not skip blocked weekend", day)
	}
	readonly = true
	tt.Frame()
	calClick(t, tt, "Due")
	calClick(t, tt, "November 17, 2026")
	if day.Day() != 16 || !state.Open {
		t.Fatal("readonly field changed", day)
	}
	tt.Key(0, ui.KeyEscape)
	disabled = true
	tt.Frame()
	calClick(t, tt, "Due")
	if state.Open {
		t.Fatal("disabled field opened")
	}
}

func TestCalendarUnitRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_CALENDAR_EVIDENCE")
	if dir == "" {
		t.Skip("optional native render evidence")
	}
	for _, item := range []struct {
		name string
		mode calendar.CalendarMode
	}{{"week", calendar.CalendarWeek}, {"month", calendar.CalendarMonth}, {"quarter", calendar.CalendarQuarter}, {"year", calendar.CalendarYear}} {
		value := calDay(2026, 11, 12)
		var state calendar.DateFieldState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Padding(20).Children(func() {
				c.Key("unit")
				calendar.DatePicker(c, &state, &value, calendar.DatePickerOptions{Label: "Unit", Mode: item.mode, Today: calDay(2026, 11, 12)})
			})
		}, 390, 620)
		calClick(t, tt, "Unit")
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, item.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestCalendarMonthGridKeyboard(t *testing.T) {
	day := calDay(2026, 11, 12)
	var state calendar.DateFieldState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("month")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{Label: "Unit", Today: calDay(2026, 11, 12), Mode: calendar.CalendarMonth})
		})
	}, 390, 650)
	calClick(t, tt, "Unit")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if day.Month() != time.August || day.Day() != 1 {
		t.Fatal("month grid vertical navigation", day, tt.Texts())
	}
}

func TestCalendarDateAdoptionCallback(t *testing.T) {
	day := calDay(2026, 11, 12)
	var state calendar.DateFieldState
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Children(func() {
			c.Key("date")
			calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{Label: "Due", Today: calDay(2026, 11, 12), Confirm: true, Clearable: true, OnChange: func(d time.Time) {
				if !d.Equal(day) {
					t.Fatal("callback preceded binding")
				}
				events++
			}})
		})
	}, 390, 650)
	calClick(t, tt, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEscape)
	if events != 0 {
		t.Fatal("browsing emitted adoption")
	}
	calClick(t, tt, "Due")
	calClick(t, tt, "确定")
	if events != 1 {
		t.Fatal("same-value Apply did not emit adoption")
	}
	calClick(t, tt, "清除日期")
	if events != 2 || !day.IsZero() {
		t.Fatal("clear did not emit adoption")
	}
}
