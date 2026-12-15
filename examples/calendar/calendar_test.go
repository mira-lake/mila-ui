package calendarexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	calendarexamples "github.com/mira-lake/mila-ui/examples/calendar"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleToday() time.Time {
	return time.Date(2026, time.November, 12, 0, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}

func TestInlineCalendarExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	today := sampleToday()

	for _, tc := range []struct {
		name string
		init calendar.CalendarValue
		view func(*calendarexamples.CalendarModel)
	}{
		{"Calendar01", calendar.CalendarValue{DateRange: calendar.DateRange{Start: today, End: today}}, calendarexamples.Calendar01},
		{"Calendar02", calendar.CalendarValue{Days: []time.Time{today, today.AddDate(0, 0, 3)}}, calendarexamples.Calendar02},
		{"Calendar03", calendar.CalendarValue{DateRange: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}}, calendarexamples.Calendar03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := &calendarexamples.CalendarModel{
				Value: ui.NewSignalFunc(tc.init, nil),
				Today: today,
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(360), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 400, 420)
			defer tt.Close()
			tt.SetLocale("en")

			if err := tt.Click("November 18, 2026"); err != nil {
				t.Fatalf("click November 18, 2026: %v", err)
			}
		})
	}
}

func TestDatePickerExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	today := sampleToday()

	for _, tc := range []struct {
		name  string
		label string
		view  func(*calendarexamples.DatePickerModel)
	}{
		{"DatePicker01", "Basic Date Picker", calendarexamples.DatePicker01},
		{"DatePicker02", "Clearable Date Picker", calendarexamples.DatePicker02},
		{"DatePicker03", "Constrained Date Picker", calendarexamples.DatePicker03},
		{"DatePicker04", "Confirmed Date Picker", calendarexamples.DatePicker04},
		{"DatePicker05", "Week Picker", calendarexamples.DatePicker05},
		{"DatePicker06", "Month Picker", calendarexamples.DatePicker06},
		{"DatePicker07", "Quarter Picker", calendarexamples.DatePicker07},
		{"DatePicker08", "Year Picker", calendarexamples.DatePicker08},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := &calendarexamples.DatePickerModel{
				Day:   ui.NewSignal(today),
				Today: today,
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 560, 560)
			defer tt.Close()
			tt.SetLocale("en")

			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, tc.label)
			if !ok {
				t.Fatalf("missing trigger %q", tc.label)
			}
			tt.ClickAt(trigger.Bounds.Center())
			tt.Frame()
			if !model.Field.Open() {
				t.Fatalf("%s did not open popup", tc.name)
			}
		})
	}
}

func TestDateRangePickerExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	today := sampleToday()
	span := calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}

	for _, tc := range []struct {
		name  string
		label string
		view  func(*calendarexamples.DateRangeModel)
	}{
		{"DateRangePicker01", "Two Month Range Picker", calendarexamples.DateRangePicker01},
		{"DateRangePicker02", "Preset Range Picker", calendarexamples.DateRangePicker02},
		{"DateRangePicker03", "Date Ranges up to Seven Days", calendarexamples.DateRangePicker03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := &calendarexamples.DateRangeModel{
				Range: ui.NewSignal(span),
				Today: today,
			}
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(model)
				})
			}, 900, 620)
			defer tt.Close()
			tt.SetLocale("en")

			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, tc.label)
			if !ok {
				t.Fatalf("missing trigger %q", tc.label)
			}
			tt.ClickAt(trigger.Bounds.Center())
			tt.Frame()
			if !model.Field.Open() {
				t.Fatalf("%s did not open popup", tc.name)
			}
			if tc.name == "DateRangePicker02" {
				if err := tt.Click("This month"); err != nil {
					t.Fatalf("click preset This month: %v", err)
				}
				if err := tt.Click("Apply"); err != nil {
					t.Fatalf("click Apply: %v", err)
				}
				if got := model.Range.Peek(); got.Start.Day() != 1 || got.End.Day() != 30 {
					t.Fatalf("unexpected committed range: %+v", got)
				}
			}
		})
	}
}
