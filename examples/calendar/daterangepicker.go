package calendarexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// DateRangeModel holds host-owned state for date range picker examples.
type DateRangeModel struct {
	Field calendar.DateFieldState
	Range *ui.Signal[calendar.DateRange]
	Today time.Time
}

// DateRangePicker01 demonstrates a two-month inclusive date range picker.
//
//mila:example DateRangePicker-01
func DateRangePicker01(model *DateRangeModel) {
	// Initialize model.Range with ui.NewSignal(calendar.DateRange{}) (inclusive endpoints)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DateRangePicker(&model.Field, model.Range, calendar.DateRangePickerOptions{
		Label:        prop.Str("Two Month Range Picker"),
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Clearable:    true,
		Months:       2,
	})
}

// DateRangePicker02 demonstrates a two-month range picker with shortcut presets.
//
//mila:example DateRangePicker-02
func DateRangePicker02(model *DateRangeModel) {
	// Initialize model.Range with ui.NewSignal(calendar.DateRange{}) (inclusive endpoints)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	month := time.Date(model.Today.Year(), model.Today.Month(), 1, 0, 0, 0, 0, model.Today.Location())
	calendar.DateRangePicker(&model.Field, model.Range, calendar.DateRangePickerOptions{
		Label:        prop.Str("Preset Range Picker"),
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Clearable:    true,
		Months:       2,
		Presets: func() []calendar.DateRangePreset {
			return []calendar.DateRangePreset{
				{ID: "today", Label: "Today", Range: calendar.DateRange{Start: model.Today, End: model.Today}},
				{ID: "last7", Label: "Last 7 days", Range: calendar.DateRange{Start: model.Today.AddDate(0, 0, -6), End: model.Today}},
				{ID: "month", Label: "This month", Range: calendar.DateRange{Start: month, End: month.AddDate(0, 1, -1)}},
			}
		},
	})
}

// DateRangePicker03 demonstrates a two-month range picker constrained to a seven-day maximum span.
//
//mila:example DateRangePicker-03
func DateRangePicker03(model *DateRangeModel) {
	// Initialize model.Range with ui.NewSignal(calendar.DateRange{}) (inclusive endpoints)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	calendar.DateRangePicker(&model.Field, model.Range, calendar.DateRangePickerOptions{
		Label:        prop.Str("Date Ranges up to Seven Days"),
		Today:        func() time.Time { return model.Today },
		WeekStartsOn: &first,
		ShowToday:    true,
		Clearable:    true,
		Months:       2,
		Constraints: func() calendar.DateConstraints {
			return calendar.DateConstraints{
				Min:     model.Today.AddDate(0, 0, -14),
				Max:     model.Today.AddDate(0, 1, 0),
				MaxDays: 7,
			}
		},
	})
}
