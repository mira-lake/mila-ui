// Package calendarexamples contains canonical, compilable Mila UI calendar,
// date picker, and date range picker usage examples.
package calendarexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

// CalendarModel holds host-owned state for inline calendar examples.
type CalendarModel struct {
	State calendar.State
	Value *ui.Signal[calendar.CalendarValue]
	Today time.Time
}

// Calendar01 demonstrates an inline single-day calendar.
//
//mila:example Calendar-01
func Calendar01(model *CalendarModel) {
	// Initialize model.Value with ui.NewSignalFunc(calendar.CalendarValue{}, nil)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		calendar.Calendar(&model.State, model.Value, calendar.Options{
			Mode:         calendar.Day,
			Today:        func() time.Time { return model.Today },
			WeekStartsOn: &first,
			ShowToday:    true,
		}).Label("Single Day Calendar").Style(style.Width(280))
	})
}

// Calendar02 demonstrates an inline calendar supporting multiple selected dates.
//
//mila:example Calendar-02
func Calendar02(model *CalendarModel) {
	// Initialize model.Value with ui.NewSignalFunc(calendar.CalendarValue{}, nil)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		calendar.Calendar(&model.State, model.Value, calendar.Options{
			Mode:         calendar.Multiple,
			Today:        func() time.Time { return model.Today },
			WeekStartsOn: &first,
			ShowToday:    true,
		}).Label("Multiple Dates Calendar").Style(style.Width(280))
	})
}

// Calendar03 demonstrates an inline calendar for selecting an inclusive date range.
//
//mila:example Calendar-03
func Calendar03(model *CalendarModel) {
	// Initialize model.Value with ui.NewSignalFunc(calendar.CalendarValue{}, nil)
	// and model.Today in the intended location on the owning model.
	first := time.Monday
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		calendar.Calendar(&model.State, model.Value, calendar.Options{
			Mode:         calendar.Range,
			Today:        func() time.Time { return model.Today },
			WeekStartsOn: &first,
			ShowToday:    true,
		}).Label("Date Range Calendar").Style(style.Width(280))
	})
}
