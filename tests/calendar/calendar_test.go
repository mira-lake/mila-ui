package calendar_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func calDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}

func constTime(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

func constConstraints(c calendar.DateConstraints) func() calendar.DateConstraints {
	return func() calendar.DateConstraints { return c }
}

func constRangePresets(p []calendar.DateRangePreset) func() []calendar.DateRangePreset {
	return func() []calendar.DateRangePreset { return p }
}

func constReelPresets(p []calendar.DateReelPreset) func() []calendar.DateReelPreset {
	return func() []calendar.DateReelPreset { return p }
}

func newCalValue(v calendar.CalendarValue) *ui.Signal[calendar.CalendarValue] {
	return ui.NewSignalFunc(v, nil)
}

func calClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(label, err, tt.Texts())
	}
	if label == "Due" || label == "Period" || label == "Unit" || label == "Report period" {
		if _, open := tt.AccessByRole(ui.RolePopup, label); !open {
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
		}
	}
}

func motionPending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating()
}

func TestCalendarDatePickerKeyboardAndDismiss(t *testing.T) {
	today := calDay(2024, 1, 31)
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(today),
				Confirm:   true,
				Clearable: true,
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	calClick(t, tt.Tester, "Due")
	tt.Frame()
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	if !day.Peek().Equal(today) {
		t.Fatal("navigation adopted", day.Peek())
	}
	calClick(t, tt.Tester, "确定")
	if day.Peek().Format("2006-01-02") != "2024-02-29" || state.Open() {
		t.Fatal("month-end pick", day.Peek(), state.Open())
	}
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if state.Open() || day.Peek().Day() != 29 || day.Peek().Month() != 2 || !tt.Focused("Due") {
		t.Fatal("escape adopted or lost opener", day.Peek(), state.Open(), tt.Texts())
	}
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	tt.ClickAt(ui.Point{X: 388, Y: 4})
	tt.Frame()
	if state.Open() || day.Peek().Month() != 2 {
		t.Fatal("outside adopted")
	}
	calClick(t, tt.Tester, "清除日期")
	if !day.Peek().IsZero() {
		t.Fatal("clear", day.Peek())
	}
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyEnter)
	calClick(t, tt.Tester, "确定")
	if !day.Peek().Equal(today) {
		t.Fatal("empty picker seed", day.Peek())
	}
}

func TestCalendarRangeConstraintsAndPresets(t *testing.T) {
	today := calDay(2026, 11, 12)
	value := ui.NewSignal(calendar.DateRange{Start: today, End: today})
	var state calendar.DateFieldState
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
				Label:       prop.Str("Period"),
				Today:       constTime(today),
				Constraints: constConstraints(calendar.DateConstraints{Min: today.AddDate(0, 0, -15), Max: today.AddDate(0, 0, 30), MaxDays: 7}),
				OnChange: func(r calendar.DateRange) {
					events++
					v := value.Peek()
					if !r.Start.Equal(v.Start) || !r.End.Equal(v.End) {
						t.Fatal("range callback before binding")
					}
				},
				Months:  2,
				Presets: constRangePresets([]calendar.DateRangePreset{{ID: "last7", Label: "Last seven", Range: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}}}),
			})
		})
	}, testkit.WithSize(900, 750), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("zh-Hans")
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "2026年11月20日")
	// More than seven days from the start is disabled and cannot be adopted.
	_ = tt.Click("2026年11月28日")
	_ = tt.Click("确定")
	if !state.Open() || value.Peek().Start.Day() != 12 || events != 0 {
		t.Fatal("partial/invalid range adopted", value.Peek())
	}
	calClick(t, tt.Tester, "2026年11月16日")
	calClick(t, tt.Tester, "确定")
	if value.Peek().Start.Day() != 16 || value.Peek().End.Day() != 20 {
		t.Fatal("reverse ordering", value.Peek())
	}
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "Last seven")
	if value.Peek().Start.Day() != 16 {
		t.Fatal("preset adopted without apply")
	}
	calClick(t, tt.Tester, "取消")
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "确定")
	if value.Peek().Start.Day() != 16 {
		t.Fatal("cancelled preset leaked")
	}
	calClick(t, tt.Tester, "Period")
	calClick(t, tt.Tester, "Last seven")
	calClick(t, tt.Tester, "确定")
	if value.Peek().Start.Day() != 6 || value.Peek().End.Day() != 12 || events != 3 {
		t.Fatal("preset apply", value.Peek())
	}
}

func TestCalendarMultipleAndReadonly(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	readonly := ui.NewSignal(false)
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.Calendar(&state, value, calendar.Options{
				Today:    constTime(today),
				Mode:     calendar.CalendarMultiple,
				ReadOnly: readonly.Get,
				OnChange: func(_ calendar.CalendarValue) { events++ },
			})
		})
	}, testkit.WithSize(390, 600), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "November 12, 2026")
	calClick(t, tt.Tester, "November 16, 2026")
	calClick(t, tt.Tester, "November 12, 2026")
	if len(value.Peek().Days) != 1 || value.Peek().Days[0].Day() != 16 || events != 3 {
		t.Fatal("multi toggle", value.Peek(), events)
	}
	readonly.Set(true)
	tt.Frame()
	calClick(t, tt.Tester, "November 17, 2026")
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
			value := ui.NewSignal(today)
			first := time.Monday
			var state calendar.DateFieldState
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.DatePicker(&state, value, calendar.DatePickerOptions{
						Label:        prop.Str("Unit"),
						Today:        constTime(today),
						Mode:         tc.mode,
						WeekStartsOn: &first,
					})
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Unit")
			calClick(t, tt.Tester, tc.label)
			if value.Peek().Month() != tc.wantMonth || value.Peek().Day() != tc.wantDay || state.Open() {
				t.Fatal("unit", value.Peek(), state.Open())
			}
		})
	}
}

func TestCalendarRenderEvidence(t *testing.T) {
	dir := os.Getenv("MILA_CALENDAR_EVIDENCE")
	if dir == "" {
		t.Skip("set MILA_CALENDAR_EVIDENCE to render actual native date controls")
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []float32{390, 1000} {
			today := calDay(2026, 11, 12)
			value := ui.NewSignal(calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today})
			var state calendar.DateFieldState
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:     prop.Str("Report period"),
						Today:     constTime(today),
						Clearable: true,
						ShowToday: true,
						Months:    2,
					})
				})
			}, testkit.WithSize(width, 620), testkit.WithMode(mode))
			calClick(t, tt.Tester, "Report period")
			tt.Frame()
			name := "light"
			if mode == theme.AppearanceDark {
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
	day := ui.NewSignal(today)
	var state calendar.DateFieldState
	disabled := ui.NewSignal(false)
	readonly := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:       prop.Str("Due"),
				Today:       constTime(today),
				ReadOnly:    readonly.Get,
				Constraints: constConstraints(calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }}),
			}).Disabled(disabled)
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if day.Peek().Day() != 16 || state.Open() {
		t.Fatal("keyboard did not skip blocked weekend", day.Peek())
	}
	readonly.Set(true)
	tt.Frame()
	calClick(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "November 17, 2026")
	if day.Peek().Day() != 16 || !state.Open() {
		t.Fatal("readonly field changed", day.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	_ = tt.Click("Due")
	if state.Open() {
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
		value := ui.NewSignal(calDay(2026, 11, 12))
		var state calendar.DateFieldState
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				calendar.DatePicker(&state, value, calendar.DatePickerOptions{
					Label: prop.Str("Unit"),
					Mode:  item.mode,
					Today: constTime(calDay(2026, 11, 12)),
				})
			})
		}, testkit.WithSize(390, 620), testkit.WithMode(theme.AppearanceLight))
		calClick(t, tt.Tester, "Unit")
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
	day := ui.NewSignal(calDay(2026, 11, 12))
	var state calendar.DateFieldState
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label: prop.Str("Unit"),
				Today: constTime(calDay(2026, 11, 12)),
				Mode:  calendar.CalendarMonth,
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	calClick(t, tt.Tester, "Unit")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if day.Peek().Month() != time.August || day.Peek().Day() != 1 {
		t.Fatal("month grid vertical navigation", day.Peek(), tt.Texts())
	}
}

func TestCalendarDateAdoptionCallback(t *testing.T) {
	day := ui.NewSignal(calDay(2026, 11, 12))
	var state calendar.DateFieldState
	events := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			calendar.DatePicker(&state, day, calendar.DatePickerOptions{
				Label:     prop.Str("Due"),
				Today:     constTime(calDay(2026, 11, 12)),
				Confirm:   true,
				Clearable: true,
				OnChange: func(d time.Time) {
					if !d.Equal(day.Peek()) {
						t.Fatal("callback preceded binding")
					}
					events++
				},
			})
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	calClick(t, tt.Tester, "Due")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEscape)
	if events != 0 {
		t.Fatal("browsing emitted adoption")
	}
	calClick(t, tt.Tester, "Due")
	calClick(t, tt.Tester, "确定")
	if events != 1 {
		t.Fatal("same-value Apply did not emit adoption")
	}
	calClick(t, tt.Tester, "清除日期")
	if events != 2 || !day.Peek().IsZero() {
		t.Fatal("clear did not emit adoption")
	}
}
