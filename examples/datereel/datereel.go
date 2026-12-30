// Package datereelexamples contains canonical, compilable Mila UI date and time reel usage examples.
package datereelexamples

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// InlineModel holds host-owned state for inline DateReel examples.
type InlineModel struct {
	Reel  calendar.DateReelState
	Value *ui.Signal[time.Time]
	Today time.Time
}

// PickerModel holds host-owned state for DateReelPicker field examples.
type PickerModel struct {
	Field calendar.DateReelFieldState
	Value *ui.Signal[time.Time]
	Today time.Time
}

// DateReel01 demonstrates an inline relative-date schedule reel with shortcut presets.
//
//mila:example DateReel-01
func DateReel01(model *InlineModel) {
	// Initialize model.Today in the intended location and model.Value with ui.NewSignal on the owning model.
	loc := model.Today.Location()
	calendar.DateReel(&model.Reel, model.Value, calendar.DateReelOptions{
		Label:      prop.Str("Schedule date reel"),
		Title:      prop.Str("Event time"),
		Today:      func() time.Time { return model.Today },
		Layout:     calendar.DateReelRelative,
		Clock:      calendar.DateReelClock12,
		MinuteStep: 5,
		Presets: func() []calendar.DateReelPreset {
			at := func(days, hour, minute int) time.Time {
				d := model.Today.AddDate(0, 0, days)
				return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, loc)
			}
			daysToMon := (int(time.Monday) - int(model.Today.Weekday()) + 7) % 7
			if daysToMon == 0 {
				daysToMon = 7
			}
			return []calendar.DateReelPreset{
				{ID: "evening", Label: "This evening", Time: at(0, 18, 0)},
				{ID: "tomorrow", Label: "Tomorrow", Time: at(1, 9, 0)},
				{ID: "monday", Label: "Monday", Time: at(daysToMon, 9, 30)},
			}
		},
		ConfirmLabel: prop.Str("Apply"),
		ShowCancel:   true,
	})
}

// DateReel02 demonstrates an inline calendar date-time reel using a 24-hour clock and min/max bounds.
//
//mila:example DateReel-02
func DateReel02(model *InlineModel) {
	// Initialize model.Today in the intended location and model.Value with ui.NewSignal on the owning model.
	loc := model.Today.Location()
	calendar.DateReel(&model.Reel, model.Value, calendar.DateReelOptions{
		Label:      prop.Str("Calendar date-time reel"),
		Title:      prop.Str("Review deadline"),
		Today:      func() time.Time { return model.Today },
		Layout:     calendar.DateReelCalendar,
		Clock:      calendar.DateReelClock24,
		MinuteStep: 5,
		Constraints: func() calendar.DateConstraints {
			return calendar.DateConstraints{
				Min: time.Date(2024, time.January, 1, 0, 0, 0, 0, loc),
				Max: time.Date(2030, time.December, 31, 0, 0, 0, 0, loc),
			}
		},
		ConfirmLabel: prop.Str("Apply time"),
		ShowCancel:   true,
	})
}

// DateReel03 demonstrates a clearable date-time wheel picker field with schedule presets.
//
//mila:example DateReel-03
func DateReel03(model *PickerModel) {
	// Initialize model.Today in the intended location and model.Value with ui.NewSignal on the owning model.
	loc := model.Today.Location()
	calendar.DateReelPicker(&model.Field, model.Value, calendar.DateReelPickerOptions{
		DateReelOptions: calendar.DateReelOptions{
			Label:      prop.Str("Date reel picker"),
			Title:      prop.Str("Event time"),
			Today:      func() time.Time { return model.Today },
			Layout:     calendar.DateReelRelative,
			Clock:      calendar.DateReelClock12,
			MinuteStep: 5,
			Presets: func() []calendar.DateReelPreset {
				at := func(days, hour, minute int) time.Time {
					d := model.Today.AddDate(0, 0, days)
					return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, loc)
				}
				daysToMon := (int(time.Monday) - int(model.Today.Weekday()) + 7) % 7
				if daysToMon == 0 {
					daysToMon = 7
				}
				return []calendar.DateReelPreset{
					{ID: "evening", Label: "This evening", Time: at(0, 18, 0)},
					{ID: "tomorrow", Label: "Tomorrow", Time: at(1, 9, 0)},
					{ID: "monday", Label: "Monday", Time: at(daysToMon, 9, 30)},
				}
			},
			ConfirmLabel: prop.Str("Apply"),
		},
		Placeholder: prop.Str("Choose schedule date and time"),
		Clearable:   true,
	})
}

// DateReel04 demonstrates a clearable time-only reel picker field with time-of-day presets.
//
//mila:example DateReel-04
func DateReel04(model *PickerModel) {
	// Initialize model.Today in the intended location and model.Value with ui.NewSignal on the owning model.
	calendar.DateReelPicker(&model.Field, model.Value, calendar.DateReelPickerOptions{
		DateReelOptions: calendar.DateReelOptions{
			Label:      prop.Str("Reminder time"),
			Title:      prop.Str("Daily reminder"),
			Today:      func() time.Time { return model.Today },
			Layout:     calendar.DateReelTime,
			Clock:      calendar.DateReelClock12,
			MinuteStep: 5,
			Presets: func() []calendar.DateReelPreset {
				at := func(hour, minute int) time.Time {
					return time.Date(model.Today.Year(), model.Today.Month(), model.Today.Day(), hour, minute, 0, 0, model.Today.Location())
				}
				return []calendar.DateReelPreset{
					{ID: "morning", Label: "Morning", Time: at(9, 0)},
					{ID: "noon", Label: "Noon", Time: at(12, 0)},
					{ID: "evening", Label: "Evening", Time: at(18, 0)},
				}
			},
			ConfirmLabel: prop.Str("Set time"),
		},
		Placeholder: prop.Str("Select time"),
		Clearable:   true,
	})
}
