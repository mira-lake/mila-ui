package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var calendarIDs = []string{"calendar-single", "calendar-multiple", "calendar-range", "date-picker-basic", "date-picker-clear", "date-picker-disabled", "date-picker-confirm", "date-picker-week", "date-picker-month", "date-picker-quarter", "date-picker-year", "date-range-basic", "date-range-presets", "date-range-limits"}
var calendarCodes = []string{"Calendar-01", "Calendar-02", "Calendar-03", "DatePicker-01", "DatePicker-02", "DatePicker-03", "DatePicker-04", "DatePicker-05", "DatePicker-06", "DatePicker-07", "DatePicker-08", "DateRangePicker-01", "DateRangePicker-02", "DateRangePicker-03"}
var calendarEnglish = []string{"Single Day Calendar", "Multiple Dates Calendar", "Date Range Calendar", "Basic Date Picker", "Clearable Date Picker", "Constrained Date Picker", "Confirmed Date Picker", "Week Picker", "Month Picker", "Quarter Picker", "Year Picker", "Two Month Range Picker", "Preset Range Picker", "Limited Range Picker"}

func calendarIndex(id string) int         { return slices.Index(calendarIDs, id) }
func calCopy(language, key string) string { return galleryText(language, "cal"+key) }

type calendarCodeKey struct {
	Index                         int
	Language                      string
	Disabled, ReadOnly, ShowToday bool
}

type calendarDemo struct {
	Inline                        calendar.State
	Field                         calendar.DateFieldState
	Value                         *ui.Signal[*calendar.CalendarValue]
	Day                           *ui.Signal[time.Time]
	Range                         *ui.Signal[calendar.DateRange]
	Disabled, ReadOnly, ShowToday *ui.Signal[bool]
	code                          exampleCodeCache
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
		d.Value = ui.NewSignal(new(value))
	case index < 11:
		d.Day = ui.NewSignal(day)
	default:
		d.Range = ui.NewSignal(span)
	}
}
func calMode(index int) calendar.CalendarMode {
	switch index {
	case 1:
		return calendar.CalendarMultiple
	case 2:
		return calendar.CalendarRange
	case 7:
		return calendar.CalendarWeek
	case 8:
		return calendar.CalendarMonth
	case 9:
		return calendar.CalendarQuarter
	case 10:
		return calendar.CalendarYear
	}
	return calendar.CalendarDay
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
	switch {
	case index < 3:
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			calendar.Calendar(&d.Inline, calendar.Options{
				Label: label, Mode: mode, Today: today, WeekStartsOn: &first,
				ValueFunc: func() calendar.CalendarValue { return *d.Value.Get() }, OnChange: func(v calendar.CalendarValue) { d.Value.Set(new(v)) },
				ShowTodayFunc: d.ShowToday.Get, DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get,
			}).Style(style.Width(280))
		})
	case index < 11:
		calendar.DatePicker(&d.Field, d.Day, calendar.DatePickerOptions{
			Label: label, Mode: mode, Today: today, WeekStartsOn: &first,
			ShowTodayFunc: d.ShowToday.Get, DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get,
			Constraints: calConstraints(index), Clearable: index == 4, Confirm: index == 6,
		})
	default:
		o := calendar.DateRangePickerOptions{
			Label: label, Today: today, WeekStartsOn: &first, Constraints: calConstraints(index),
			DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get, ShowTodayFunc: d.ShowToday.Get, Clearable: true, Months: 2,
		}
		if index == 12 {
			o.Presets = calPresets(c.Locale())
		}
		calendar.DateRangePicker(&d.Field, d.Range, o)
	}
}
func (d *calendarDemo) source(index int, language string) string {
	d.init(index)
	key := calendarCodeKey{index, language, d.Disabled.Get(), d.ReadOnly.Get(), d.ShowToday.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		first := "\n// In the view, use the retained state and signal.\nfirst := time.Monday\n"
		common := fmt.Sprintf("Label: %q, Today: today, WeekStartsOn: &first,\n    ShowToday: %t, Disabled: %t, ReadOnly: %t,", calCopy(language, fmt.Sprintf("Title%d", index)), key.ShowToday, key.Disabled, key.ReadOnly)
		modes := map[calendar.CalendarMode]string{calendar.CalendarDay: "CalendarDay", calendar.CalendarMultiple: "CalendarMultiple", calendar.CalendarRange: "CalendarRange", calendar.CalendarWeek: "CalendarWeek", calendar.CalendarMonth: "CalendarMonth", calendar.CalendarQuarter: "CalendarQuarter", calendar.CalendarYear: "CalendarYear"}
		if index < 3 {
			return "// Initialize once on the window model, with today in the intended location.\nvar state calendar.State\nvalue := ui.NewSignalFunc(calendar.CalendarValue{}, nil)\n" + first + "ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {\n    calendar.Calendar(&state, calendar.Options{\n        " + common + "\n        ValueFunc: value.Get, Mode: calendar." + modes[calMode(index)] + ",\n        OnChange: value.Set,\n    }).Style(style.Width(280))\n})"
		}
		constraints := ""
		if index == 5 {
			constraints = "\n    Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, -3), Max: today.AddDate(0, 1, 0),\n        DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }},"
		}
		if index == 13 {
			constraints = "\n    Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, -14), Max: today.AddDate(0, 1, 0), MaxDays: 7},"
		}
		if index < 11 {
			return "// Initialize once on the window model, with today in the intended location. Zero day means empty.\nvar field calendar.DateFieldState\nday := ui.NewSignal(time.Time{})\n" + first + "calendar.DatePicker(&field, day, calendar.DatePickerOptions{\n    " + common + "\n    Mode: calendar." + modes[calMode(index)] + fmt.Sprintf(", Clearable: %t, Confirm: %t,", index == 4, index == 6) + constraints + "\n})"
		}
		presets := ""
		if index == 12 {
			presets = fmt.Sprintf("\n    Presets: []calendar.DateRangePreset{\n        {ID: \"today\", Label: %q, Range: calendar.DateRange{Start: today, End: today}},\n        {ID: \"last7\", Label: %q, Range: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}},\n        {ID: \"month\", Label: %q, Range: calendar.DateRange{Start: month, End: month.AddDate(0, 1, -1)}},\n    },", calCopy(language, "Today"), calCopy(language, "Last7"), calCopy(language, "ThisMonth"))
		}
		prefix := "// Initialize once on the window model, with today in the intended location. Both endpoints are inclusive.\nvar field calendar.DateFieldState\nvalue := ui.NewSignal(calendar.DateRange{})\n" + first
		if index == 12 {
			prefix += "month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())\n"
		}
		return prefix + "calendar.DateRangePicker(&field, value, calendar.DateRangePickerOptions{\n    " + common + " Clearable: true," + constraints + "\n    Months: 2," + presets + "\n})"
	})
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
		BuildCode: func() string { return d.source(index, s.locale) },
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.calendarSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.calendarSections(index) }}
}
