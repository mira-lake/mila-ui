package gallery

import (
	"fmt"
	"slices"
	"time"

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
	initialized                   bool
	Inline                        calendar.State
	Field                         calendar.DateFieldState
	Value                         calendar.CalendarValue
	Day                           time.Time
	Range                         calendar.DateRange
	Disabled, ReadOnly, ShowToday bool
	code                          exampleCodeCache[calendarCodeKey]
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
	d.ShowToday = index < 8 || index >= 11
	d.Day = demoToday()
	d.Range = calendar.DateRange{Start: d.Day.AddDate(0, 0, -6), End: d.Day}
	d.Value = calendar.CalendarValue{DateRange: calendar.DateRange{Start: d.Day, End: d.Day}}
	if index == 1 {
		d.Value = calendar.CalendarValue{Days: []time.Time{d.Day, d.Day.AddDate(0, 0, 3)}}
	}
	if index == 2 {
		d.Value = calendar.CalendarValue{DateRange: d.Range}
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
func renderCalendarForm(c *ui.Context, index int, d *calendarDemo) {
	d.init(index)
	mode := calMode(index)
	first := time.Monday
	o := calendar.DatePickerOptions{Label: calCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Mode: mode, Today: demoToday(), WeekStartsOn: &first, ShowToday: d.ShowToday, Disabled: d.Disabled, ReadOnly: d.ReadOnly, Constraints: calConstraints(index), Clearable: index == 4, Confirm: index == 6}
	if index < 3 {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			c.Key("calendar")
			calendar.Calendar(c, &d.Inline, calendar.Options{Label: o.Label, Value: d.Value, Mode: mode, Today: o.Today, WeekStartsOn: &first, ShowToday: o.ShowToday, Disabled: d.Disabled, ReadOnly: d.ReadOnly, OnChange: func(v calendar.CalendarValue) { d.Value = v }}).Width(280)
		})
	} else if index < 11 {
		calendar.DatePicker(c, &d.Field, &d.Day, o)
	} else {
		rangeOptions := calendar.DateRangePickerOptions{
			Label: o.Label, Today: o.Today, WeekStartsOn: &first, Constraints: o.Constraints,
			Disabled: d.Disabled, ReadOnly: d.ReadOnly, ShowToday: d.ShowToday, Clearable: true, Months: 2,
		}
		if index == 12 {
			rangeOptions.Presets = calPresets(c.Locale())
		}
		calendar.DateRangePicker(c, &d.Field, &d.Range, rangeOptions)
	}
}
func (d *calendarDemo) source(index int, language string) string {
	d.init(index)
	key := calendarCodeKey{index, language, d.Disabled, d.ReadOnly, d.ShowToday}
	return d.code.get(key, func() string {
		first := "first := time.Monday\n"
		common := fmt.Sprintf("Label: %q, Today: today, WeekStartsOn: &first,\n    ShowToday: %t, Disabled: %t, ReadOnly: %t,", calCopy(language, fmt.Sprintf("Title%d", index)), d.ShowToday, d.Disabled, d.ReadOnly)
		modes := map[calendar.CalendarMode]string{calendar.CalendarDay: "CalendarDay", calendar.CalendarMultiple: "CalendarMultiple", calendar.CalendarRange: "CalendarRange", calendar.CalendarWeek: "CalendarWeek", calendar.CalendarMonth: "CalendarMonth", calendar.CalendarQuarter: "CalendarQuarter", calendar.CalendarYear: "CalendarYear"}
		if index < 3 {
			return "// Window model: state calendar.State, value calendar.CalendarValue.\n// Initialize today in the intended location, outside View.\n" + first + "ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {\n    c.Key(\"calendar\")\n    calendar.Calendar(c, &state, calendar.Options{\n        " + common + "\n        Value: value, Mode: calendar." + modes[calMode(index)] + ",\n        OnChange: func(next calendar.CalendarValue) { value = next },\n    }).Width(280)\n})"
		}
		constraints := ""
		if index == 5 {
			constraints = "\n    Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, -3), Max: today.AddDate(0, 1, 0),\n        DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }},"
		}
		if index == 13 {
			constraints = "\n    Constraints: calendar.DateConstraints{Min: today.AddDate(0, 0, -14), Max: today.AddDate(0, 1, 0), MaxDays: 7},"
		}
		if index < 11 {
			return "// Window model: field calendar.DateFieldState, day time.Time. Zero day means empty.\n// Initialize today in the intended location, outside View.\n" + first + "c.Key(\"date\")\ncalendar.DatePicker(c, &field, &day, calendar.DatePickerOptions{\n    " + common + "\n    Mode: calendar." + modes[calMode(index)] + fmt.Sprintf(", Clearable: %t, Confirm: %t,", index == 4, index == 6) + constraints + "\n})"
		}
		presets := ""
		if index == 12 {
			presets = fmt.Sprintf("\n    Presets: []calendar.DateRangePreset{\n        {ID: \"today\", Label: %q, Range: calendar.DateRange{Start: today, End: today}},\n        {ID: \"last7\", Label: %q, Range: calendar.DateRange{Start: today.AddDate(0, 0, -6), End: today}},\n        {ID: \"month\", Label: %q, Range: calendar.DateRange{Start: month, End: month.AddDate(0, 1, -1)}},\n    },", calCopy(language, "Today"), calCopy(language, "Last7"), calCopy(language, "ThisMonth"))
		}
		prefix := "// Window model: field calendar.DateFieldState, value calendar.DateRange. Both endpoints inclusive.\n// Initialize today in the intended location, outside View.\n" + first
		if index == 12 {
			prefix += "month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())\n"
		}
		return prefix + "c.Key(\"date-range\")\ncalendar.DateRangePicker(c, &field, &value, calendar.DateRangePickerOptions{\n    " + common + " Clearable: true," + constraints + "\n    Months: 2," + presets + "\n})"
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
				ui.Text(c, calCopy(c.Locale(), fmt.Sprintf("Description%d", index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(theme.TokensOf(c).Text.Secondary)
			}
			s.documentExample(c, documentExampleOptions{ID: calendarIDs[index], Label: calCopy(c.Locale(), fmt.Sprintf("Title%d", index)), Code: d.source(index, c.Locale()), Preview: func() { renderCalendarForm(c, index, d) }, Settings: func() {
				ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
					c.Key("disabled")
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: calCopy(c.Locale(), "Disabled")})
					c.Key("readonly")
					checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: calCopy(c.Locale(), "ReadOnly")})
					c.Key("current-shortcut")
					checkbox.Checkbox(c, &d.ShowToday, checkbox.Options{Label: calCopy(c.Locale(), "CurrentShortcut")})
				})
			}})
		}},
		{ID: "contract", Title: calCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, calCopy(c.Locale(), calContractKey(index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func calContractKey(index int) string {
	switch calMode(index) {
	case calendar.CalendarQuarter:
		return "ContractQuarter"
	case calendar.CalendarYear:
		return "ContractYear"
	default:
		return "Contract"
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
	return CatalogEntry{ID: calendarIDs[index], Index: 271 + index, Name: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: calCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: calCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "专业组件", NavigationModule: module, Category: "输入与选择", Topic: "calendar", sourceFile: "calendar.go", Measure: MeasureReading, LivePreview: index >= 3, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.calendarSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.calendarSections(index) }}
}
