package calendarexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// DatePickerModel holds host-owned state for date picker examples.
type DatePickerModel struct {
	Field calendar.DateFieldState
	Day   *ui.Signal[time.Time]
	Today time.Time
}

// DatePicker01 demonstrates a basic single-day date picker.
//
//mila:example DatePicker-01
func DatePicker01(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{}) (zero means empty)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Basic Date Picker"),
		Mode:         calendar.Day,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
	})
}

// DatePicker02 demonstrates a clearable single-day date picker.
//
//mila:example DatePicker-02
func DatePicker02(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Clearable Date Picker"),
		Mode:         calendar.Day,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Clearable:    true,
	})
}

// DatePicker03 demonstrates a date picker with min/max bounds and disabled weekends.
//
//mila:example DatePicker-03
func DatePicker03(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Constrained Date Picker"),
		Mode:         calendar.Day,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Constraints: func() calendar.DateConstraints {
			return calendar.DateConstraints{
				Min: model.Today.AddDate(0, 0, -3),
				Max: model.Today.AddDate(0, 1, 0),
				DisabledDate: func(d time.Time) bool {
					return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
				},
			}
		},
	})
}

// DatePicker04 demonstrates a date picker that stages edits until confirmed.
//
//mila:example DatePicker-04
func DatePicker04(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Confirmed Date Picker"),
		Mode:         calendar.Day,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Confirm:      true,
	})
}

// DatePicker05 demonstrates a week-granularity date picker.
//
//mila:example DatePicker-05
func DatePicker05(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Week Picker"),
		Mode:         calendar.Week,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
	})
}

// DatePicker06 demonstrates a month-granularity date picker.
//
//mila:example DatePicker-06
func DatePicker06(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Month Picker"),
		Mode:         calendar.Month,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
	})
}

// DatePicker07 demonstrates a quarter-granularity date picker.
//
//mila:example DatePicker-07
func DatePicker07(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Quarter Picker"),
		Mode:         calendar.Quarter,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
	})
}

// DatePicker08 demonstrates a year-granularity date picker.
//
//mila:example DatePicker-08
func DatePicker08(model *DatePickerModel) {
	// Initialize model.Day with ui.NewSignal(time.Time{})
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DatePicker(&model.Field, model.Day, calendar.DatePickerOptions{
		Label:        prop.Str("Year Picker"),
		Mode:         calendar.Year,
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
	})
}
