package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var calendarIDs = []string{"calendar-single", "calendar-multiple", "calendar-range", "date-picker-basic", "date-picker-clear", "date-picker-disabled", "date-picker-confirm", "date-picker-week", "date-picker-month", "date-picker-quarter", "date-picker-year", "date-range-basic", "date-range-presets", "date-range-limits"}
var calendarCodes = []string{"Calendar-01", "Calendar-02", "Calendar-03", "DatePicker-01", "DatePicker-02", "DatePicker-03", "DatePicker-04", "DatePicker-05", "DatePicker-06", "DatePicker-07", "DatePicker-08", "DateRangePicker-01", "DateRangePicker-02", "DateRangePicker-03"}
var calendarEnglish = []string{"Single Day Calendar", "Multiple Dates Calendar", "Date Range Calendar", "Basic Date Picker", "Clearable Date Picker", "Constrained Date Picker", "Confirmed Date Picker", "Week Picker", "Month Picker", "Quarter Picker", "Year Picker", "Two Month Range Picker", "Preset Range Picker", "Limited Range Picker"}

func calendarIndex(id string) int         { return stringIndex(calendarIDs, id) }
func calCopy(language, key string) string { return galleryText(language, "cal"+key) }

type calendarDemo struct {
	Inline                        calendar.State
	Field                         calendar.DateFieldState
	Value                         *ui.Signal[calendar.CalendarValue]
	Day                           *ui.Signal[time.Time]
	Range                         *ui.Signal[calendar.DateRange]
	Disabled, ReadOnly, ShowToday *ui.Signal[bool]
}
type calendarSlots [14]*calendarDemo
type calendarFamily struct{ Forms, Previews, Modules calendarSlots }

func (slots *calendarSlots) at(index int) *calendarDemo {
	if slots[index] == nil {
		d := new(calendarDemo)
		d.init(index)
		slots[index] = d
	}
	return slots[index]
}

func demoToday() time.Time {
	return time.Date(2026, 11, 12, 0, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}
func (d *calendarDemo) init(index int) {
	if d.Disabled != nil {
		return
	}
	d.Disabled = ui.NewSignal(false)
	d.ReadOnly = ui.NewSignal(false)
	d.ShowToday = ui.NewSignal(index < 8 || index >= 11)
	day := demoToday()
	span := calendar.DateRange{Start: day.AddDate(0, 0, -6), End: day}
	switch {
	case index < 3:
		value := calendar.CalendarValue{DateRange: calendar.DateRange{Start: day, End: day}}
		if index == 1 {
			value = calendar.CalendarValue{Days: []time.Time{day, day.AddDate(0, 0, 3)}}
		} else if index == 2 {
			value = calendar.CalendarValue{DateRange: span}
		}
		d.Value = ui.NewSignalFunc(value, nil)
	case index < 11:
		d.Day = ui.NewSignal(day)
	default:
		d.Range = ui.NewSignal(span)
	}
}
func calMode(index int) calendar.CalendarMode {
	switch index {
	case 1:
		return calendar.Multiple
	case 2:
		return calendar.Range
	case 7:
		return calendar.Week
	case 8:
		return calendar.Month
	case 9:
		return calendar.Quarter
	case 10:
		return calendar.Year
	}
	return calendar.Day
}
func calConstraints(index int) calendar.DateConstraints {
	if index == 5 {
		return calendar.DateConstraints{Min: demoToday().AddDate(0, 0, -3), Max: demoToday().AddDate(0, 1, 0), DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }}
	}
	if index == 13 {
		return calendar.DateConstraints{Min: demoToday().AddDate(0, 0, -14), Max: demoToday().AddDate(0, 1, 0), MaxDays: 7}
	}
	return calendar.DateConstraints{}
}
func calPresets(language string) []calendar.DateRangePreset {
	today := demoToday()
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	return []calendar.DateRangePreset{{ID: "today", Label: calCopy(language, "Today"), Range: calendar.DateRange{Start: today, End: today}}, {ID: "last7", Label: calCopy(language, "Last7"), Range: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}}, {ID: "month", Label: calCopy(language, "ThisMonth"), Range: calendar.DateRange{Start: month, End: month.AddDate(0, 1, -1)}}}
}
func renderCalendarForm(index int, d *calendarDemo) {
	c := ui.Current()
	d.init(index)
	mode := calMode(index)
	first := time.Monday
	label := calCopy(c.Locale(), fmt.Sprintf("Title%d", index))
	today := demoToday()
	todayFn := func() time.Time { return today }
	constraintsFn := func() calendar.DateConstraints { return calConstraints(index) }
	switch {
	case index < 3:
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.DynamicOn(d.ShowToday.Get, func(showToday bool) {
				calendar.Calendar(&d.Inline, d.Value, calendar.Options{
					Mode: mode, Today: todayFn, WeekStartsOn: &first,
					ShowToday: showToday, ReadOnly: d.ReadOnly.Get,
				}).Label(label).Disabled(d.Disabled.Get).Style(style.Width(280))
			})
		})
	case index < 11:
		ui.DynamicOn(d.ShowToday.Get, func(showToday bool) {
			calendar.DatePicker(&d.Field, d.Day, calendar.DatePickerOptions{
				Label: prop.Str(label), Mode: mode, Today: todayFn, WeekStartsOn: &first,
				ShowToday: showToday, ReadOnly: d.ReadOnly.Get,
				Constraints: constraintsFn, Clearable: index == 4, Confirm: index == 6,
			}).Disabled(d.Disabled.Get)
		})
	default:
		loc := c.Locale()
		ui.DynamicOn(d.ShowToday.Get, func(showToday bool) {
			o := calendar.DateRangePickerOptions{
				Label: prop.Str(label), Today: todayFn, WeekStartsOn: &first, Constraints: constraintsFn,
				ReadOnly: d.ReadOnly.Get, ShowToday: showToday, Clearable: true, Months: 2,
			}
			if index == 12 {
				o.Presets = func() []calendar.DateRangePreset { return calPresets(loc) }
			}
			calendar.DateRangePicker(&d.Field, d.Range, o).Disabled(d.Disabled.Get)
		})
	}
}
func (s *State) calendarSections(index int) documentDetail {
	slots := &s.Calendars.Forms
	if s.Browser.ModuleStageOnly {
		slots = &s.Calendars.Modules
	}
	d := slots.at(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   calCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) { renderCalendarForm(index, d) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return calCopy(c.Locale(), "Disabled") }})
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return calCopy(c.Locale(), "ReadOnly") }})
					checkbox.Checkbox(d.ShowToday, checkbox.Options{Label: func() string { return calCopy(c.Locale(), "CurrentShortcut") }})
				})
			},
		}},
		Code: compiledExample(calendarCodes[index]),
	}
}
func calendarCatalogEntry(index int) CatalogEntry {
	module := "日历"
	if index >= 3 {
		module = "日期选择"
	}
	if index >= 11 {
		module = "日期范围"
	}
	return CatalogEntry{ID: calendarIDs[index], Index: 271 + index, Name: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: calCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "专业组件", NavigationModule: module, Category: "输入与选择", Topic: "calendar", Guide: "calendar", sourceFile: "calendar.go", Measure: MeasureReading, LivePreview: index >= 3, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.calendarSections(index) }}
}
