package calendar_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarMultiplePayloadDoesNotAliasCallerDays(t *testing.T) {
	today := calDay(2026, 11, 12)
	backing := make([]time.Time, 2, 4)
	backing[0], backing[1] = today.AddDate(0, 0, 2), today
	original := slices.Clone(backing)
	value := calendar.CalendarValue{Days: backing}
	var state calendar.CalendarState
	var got calendar.CalendarValue
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("multiple")
		calendar.Calendar(c, &state, calendar.CalendarOptions{
			Today: today, Mode: calendar.CalendarMultiple, Value: value,
			OnChange: func(v calendar.CalendarValue) { got = v },
		})
	}, 390, 650)
	calClick(t, tt, "November 12, 2026")
	if !slices.Equal(backing, original) || len(got.Days) != 1 || got.Days[0] != backing[0] {
		t.Fatal("multiple removal mutated the caller's backing array", backing, got)
	}
	got.Days[0] = time.Time{}
	if !slices.Equal(backing, original) {
		t.Fatal("emitted multiple payload aliases caller days")
	}
	calClick(t, tt, "November 13, 2026")
	if len(got.Days) != 3 || got.Days[0].Day() != 12 || got.Days[1].Day() != 13 || got.Days[2].Day() != 14 || !slices.Equal(backing, original) {
		t.Fatal("multiple insertion failed detached sorting", backing, got)
	}
}

func TestCalendarRangeDraftSequence(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.CalendarState
	var value calendar.CalendarValue
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("range")
		calendar.Calendar(c, &state, calendar.CalendarOptions{
			Today: today, Value: value, Mode: calendar.CalendarRange,
			OnChange: func(v calendar.CalendarValue) { value = v; events++ },
		})
	}, 390, 650)
	calClick(t, tt, "November 16, 2026")
	if value.Start.Day() != 16 || !value.End.IsZero() {
		t.Fatal("first range pick was not start-only", value)
	}
	calClick(t, tt, "November 12, 2026")
	if value.Start.Day() != 12 || value.End.Day() != 16 {
		t.Fatal("second range pick was not ordered", value)
	}
	calClick(t, tt, "November 19, 2026")
	if value.Start.Day() != 19 || !value.End.IsZero() || events != 3 {
		t.Fatal("third range pick did not start a new draft", value, events)
	}
}

func TestCalendarPickerRetainsCandidateAndReopensLatestHost(t *testing.T) {
	for _, dismissal := range []string{"Cancel", "Escape", "outside", "Apply"} {
		t.Run(dismissal, func(t *testing.T) {
			today := calDay(2026, 11, 12)
			day := today
			var state calendar.DateFieldState
			events := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(16).Children(func() {
					c.Key("date")
					calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
						Label: "Due", Today: today, Confirm: true,
						OnChange: func(d time.Time) {
							events++
							if d != day {
								t.Fatal("callback preceded binding")
							}
						},
					})
				})
			}, 390, 650)
			calClick(t, tt, "Due")
			calClick(t, tt, "November 16, 2026")
			day = today.AddDate(0, 0, 7) // A host update must not replace an open draft.
			tt.Frame()
			switch dismissal {
			case "Cancel":
				calClick(t, tt, "取消")
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "outside":
				tt.ClickAt(388, 4)
			case "Apply":
				calClick(t, tt, "确定")
			}
			tt.Frame()
			tt.Frame()
			wantDay, wantEvents := 19, 0
			if dismissal == "Apply" {
				wantDay, wantEvents = 16, 1
			}
			if state.Open || day.Day() != wantDay || events != wantEvents {
				t.Fatal("open draft/host ownership failed", day, state.Open, events)
			}
			calClick(t, tt, "Due")
			calClick(t, tt, "确定")
			if day.Day() != wantDay || events != wantEvents+1 {
				t.Fatal("reopening did not adopt latest host exactly once", day, events)
			}
		})
	}
}

func TestCalendarRangeApplyUsesCurrentConstraints(t *testing.T) {
	today := calDay(2026, 11, 12)
	for _, tc := range []struct {
		name        string
		constraints calendar.DateConstraints
	}{
		{"Min", calendar.DateConstraints{Min: today.AddDate(0, 0, 1)}},
		{"Max", calendar.DateConstraints{Max: today.AddDate(0, 0, 1)}},
		{"DisabledDate", calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 13 }}},
		{"MaxDays", calendar.DateConstraints{MaxDays: 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := calendar.DateRange{Start: today.AddDate(0, 0, -2), End: today}
			host := value
			current := calendar.DateConstraints{}
			var state calendar.DateFieldState
			events := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(16).Children(func() {
					c.Key("range")
					calendar.DateRangePicker(c, &state, &value, calendar.DateRangePickerOptions{
						DatePickerOptions: calendar.DatePickerOptions{Label: "Period", Today: today, Constraints: current},
						OnChange:          func(calendar.DateRange) { events++ },
					})
				})
			}, 390, 650)
			calClick(t, tt, "Period")
			calClick(t, tt, "November 12, 2026")
			calClick(t, tt, "November 14, 2026")
			current = tc.constraints
			tt.Frame()
			_ = tt.Click("确定")
			if value != host || events != 0 || !state.Open {
				t.Fatal("current constraints failed to reject draft without erasing host", value, events)
			}
			current = calendar.DateConstraints{}
			tt.Frame()
			calClick(t, tt, "确定")
			if value.Start.Day() != 12 || value.End.Day() != 14 || events != 1 {
				t.Fatal("constraint change erased retained draft", value, events)
			}
		})
	}
}

func TestCalendarDatePickerCollectionModeFallback(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode calendar.CalendarMode
	}{{"Multiple", calendar.CalendarMultiple}, {"Range", calendar.CalendarRange}} {
		t.Run(tc.name, func(t *testing.T) {
			today := calDay(2026, 11, 12)
			day := today
			var state calendar.DateFieldState
			events := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Padding(16).Children(func() {
					c.Key("date")
					calendar.DatePicker(c, &state, &day, calendar.DatePickerOptions{
						Label: "Due", Today: today, Mode: tc.mode, OnChange: func(time.Time) { events++ },
					})
				})
			}, 390, 650)
			calClick(t, tt, "Due")
			calClick(t, tt, "November 16, 2026")
			if state.Open || day.Day() != 16 || events != 1 {
				t.Fatal("collection mode did not fall back to single day", day, events)
			}
		})
	}
}
