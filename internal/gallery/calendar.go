package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

var calendarIDs = []string{"calendar-single", "calendar-multiple", "calendar-range", "date-picker-basic", "date-picker-clear", "date-picker-disabled", "date-picker-confirm", "date-picker-week", "date-picker-month", "date-picker-quarter", "date-picker-year", "date-range-basic", "date-range-presets", "date-range-limits"}
var calendarCodes = []string{"Calendar-01", "Calendar-02", "Calendar-03", "DatePicker-01", "DatePicker-02", "DatePicker-03", "DatePicker-04", "DatePicker-05", "DatePicker-06", "DatePicker-07", "DatePicker-08", "DateRangePicker-01", "DateRangePicker-02", "DateRangePicker-03"}
var calendarEnglish = []string{"Single Day Calendar", "Multiple Dates Calendar", "Date Range Calendar", "Basic Date Picker", "Clearable Date Picker", "Constrained Date Picker", "Confirmed Date Picker", "Week Picker", "Month Picker", "Quarter Picker", "Year Picker", "Two Month Range Picker", "Preset Range Picker", "Limited Range Picker"}

func calendarIndex(id string) int         { return slices.Index(calendarIDs, id) }
func calCopy(language, key string) string { return galleryText(language, "cal"+key) }

type calendarCodeKey struct {
	Index              int
	Language           string
	Disabled, ReadOnly bool
}

type calendarDemo struct {
	initialized        bool
	Inline             mila.CalendarState
	Field              mila.DateFieldState
	Value              mila.CalendarValue
	Day                time.Time
	Range              mila.DateRange
	Disabled, ReadOnly bool
	code               exampleCodeCache[calendarCodeKey]
}
type calendarFamily struct{ Forms, Previews, Modules [14]calendarDemo }

func demoToday() time.Time {
	return time.Date(2026, 11, 12, 0, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}
func (d *calendarDemo) init(index int) {
	if d.initialized {
		return
	}
	d.initialized = true
	d.Day = demoToday()
	d.Range = mila.DateRange{Start: d.Day.AddDate(0, 0, -6), End: d.Day}
	d.Value = mila.CalendarValue{DateRange: mila.DateRange{Start: d.Day, End: d.Day}}
	if index == 1 {
		d.Value = mila.CalendarValue{Days: []time.Time{d.Day, d.Day.AddDate(0, 0, 3)}}
	}
	if index == 2 {
		d.Value = mila.CalendarValue{DateRange: d.Range}
	}
}
func calMode(index int) mila.CalendarMode {
	switch index {
	case 1:
		return mila.CalendarMultiple
	case 2:
		return mila.CalendarRange
	case 7:
		return mila.CalendarWeek
	case 8:
		return mila.CalendarMonth
	case 9:
		return mila.CalendarQuarter
	case 10:
		return mila.CalendarYear
	}
	return mila.CalendarDay
}
func calConstraints(index int) mila.DateConstraints {
	if index == 5 {
		return mila.DateConstraints{Min: demoToday().AddDate(0, 0, -3), Max: demoToday().AddDate(0, 1, 0), DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }}
	}
	if index == 13 {
		return mila.DateConstraints{Min: demoToday().AddDate(0, 0, -14), Max: demoToday().AddDate(0, 1, 0), MaxDays: 7}
	}
	return mila.DateConstraints{}
}
func calPresets(language string) []mila.DateRangePreset {
	today := demoToday()
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	return []mila.DateRangePreset{{ID: "today", Label: calCopy(language, "Today"), Range: mila.DateRange{Start: today, End: today}}, {ID: "last7", Label: calCopy(language, "Last7"), Range: mila.DateRange{Start: today.AddDate(0, 0, -6), End: today}}, {ID: "month", Label: calCopy(language, "ThisMonth"), Range: mila.DateRange{Start: month, End: month.AddDate(0, 1, -1)}}}
}
func renderCalendarForm(c *ui.Context, index int, d *calendarDemo) {
	d.init(index)
	mode := calMode(index)
	first := time.Monday
	o := mila.DatePickerOptions{Label: calCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Mode: mode, Today: demoToday(), WeekStartsOn: &first, ShowToday: true, Disabled: d.Disabled, ReadOnly: d.ReadOnly, Constraints: calConstraints(index), Clearable: index == 4, Confirm: index == 6}
	if index < 3 {
		mila.Calendar(c, &d.Inline, mila.CalendarOptions{Label: o.Label, Value: d.Value, Mode: mode, Today: o.Today, WeekStartsOn: &first, ShowToday: true, Disabled: d.Disabled, ReadOnly: d.ReadOnly, OnChange: func(v mila.CalendarValue) { d.Value = v }})
	} else if index < 11 {
		mila.DatePicker(c, &d.Field, &d.Day, o)
	} else {
		o.Clearable = true
		rangeOptions := mila.DateRangePickerOptions{DatePickerOptions: o, Months: 2}
		if index == 12 {
			rangeOptions.Presets = calPresets(c.Locale())
		}
		mila.DateRangePicker(c, &d.Field, &d.Range, rangeOptions)
	}
}
func (d *calendarDemo) source(index int, language string) string {
	key := calendarCodeKey{index, language, d.Disabled, d.ReadOnly}
	return d.code.get(key, func() string {
		first := "first := time.Monday\n"
		common := fmt.Sprintf("Label: %q, Today: today, WeekStartsOn: &first,\n    ShowToday: true, Disabled: %t, ReadOnly: %t,", calCopy(language, fmt.Sprintf("Title%d", index)), d.Disabled, d.ReadOnly)
		modes := map[mila.CalendarMode]string{mila.CalendarDay: "CalendarDay", mila.CalendarMultiple: "CalendarMultiple", mila.CalendarRange: "CalendarRange", mila.CalendarWeek: "CalendarWeek", mila.CalendarMonth: "CalendarMonth", mila.CalendarQuarter: "CalendarQuarter", mila.CalendarYear: "CalendarYear"}
		if index < 3 {
			return "// Window model: calendar mila.CalendarState, value mila.CalendarValue.\n// Initialize today in the intended location, outside View.\n" + first + "c.Key(\"calendar\")\nmila.Calendar(c, &calendar, mila.CalendarOptions{\n    " + common + "\n    Value: value, Mode: mila." + modes[calMode(index)] + ",\n    OnChange: func(next mila.CalendarValue) { value = next },\n})"
		}
		constraints := ""
		if index == 5 {
			constraints = "\n    Constraints: mila.DateConstraints{Min: today.AddDate(0, 0, -3), Max: today.AddDate(0, 1, 0),\n        DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }},"
		}
		if index == 13 {
			constraints = "\n        Constraints: mila.DateConstraints{Min: today.AddDate(0, 0, -14), Max: today.AddDate(0, 1, 0), MaxDays: 7},"
		}
		if index < 11 {
			return "// Window model: field mila.DateFieldState, day time.Time. Zero day means empty.\n// Initialize today in the intended location, outside View.\n" + first + "c.Key(\"date\")\nmila.DatePicker(c, &field, &day, mila.DatePickerOptions{\n    " + common + "\n    Mode: mila." + modes[calMode(index)] + fmt.Sprintf(", Clearable: %t, Confirm: %t,", index == 4, index == 6) + constraints + "\n})"
		}
		presets := ""
		if index == 12 {
			presets = fmt.Sprintf("\n    Presets: []mila.DateRangePreset{\n        {ID: \"today\", Label: %q, Range: mila.DateRange{Start: today, End: today}},\n        {ID: \"last7\", Label: %q, Range: mila.DateRange{Start: today.AddDate(0, 0, -6), End: today}},\n        {ID: \"month\", Label: %q, Range: mila.DateRange{Start: month, End: month.AddDate(0, 1, -1)}},\n    },", calCopy(language, "Today"), calCopy(language, "Last7"), calCopy(language, "ThisMonth"))
		}
		prefix := "// Window model: field mila.DateFieldState, value mila.DateRange. Both endpoints inclusive.\n// Initialize today in the intended location, outside View.\n" + first
		if index == 12 {
			prefix += "month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())\n"
		}
		return prefix + "c.Key(\"date-range\")\nmila.DateRangePicker(c, &field, &value, mila.DateRangePickerOptions{\n    DatePickerOptions: mila.DatePickerOptions{\n        " + common + " Clearable: true," + constraints + "\n    },\n    Months: 2," + presets + "\n})"
	})
}
func (s *State) calendarSections(index int) []documentSection {
	d := &s.Calendars.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Calendars.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: calCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, calCopy(c.Locale(), fmt.Sprintf("Description%d", index))).FontSize(mila.FontBody).LineHeight(1.6).TextColor(mila.Colors(c.Theme().Dark).Secondary)
			}
			s.documentExample(c, documentExampleOptions{ID: calendarIDs[index], Label: calCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: d.source(index, c.Locale()), Preview: func() { renderCalendarForm(c, index, d) }, Settings: func() {
				ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
					c.Key("disabled")
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: calCopy(c.Locale(), "Disabled")})
					c.Key("readonly")
					mila.Checkbox(c, &d.ReadOnly, mila.CheckboxOptions{Label: calCopy(c.Locale(), "ReadOnly")})
				})
			}})
		}},
		{ID: "contract", Title: calCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, calCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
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
	return CatalogEntry{ID: calendarIDs[index], Index: 271 + index, Name: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: calCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "专业组件", NavigationModule: module, Category: "输入与选择", Doc: "docs/calendar.md", Measure: MeasureReading, LivePreview: index >= 3, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.calendarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.calendarSections(index) }}
}
