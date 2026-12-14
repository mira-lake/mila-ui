package calendar_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCalendarMultiplePayloadDoesNotAliasCallerDays(t *testing.T) {
	today := calDay(2026, 11, 12)
	backing := make([]time.Time, 2, 4)
	backing[0], backing[1] = today.AddDate(0, 0, 2), today
	original := slices.Clone(backing)
	value := newCalValue(calendar.CalendarValue{Days: backing})
	var state calendar.State
	var got calendar.CalendarValue
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{
			Today:    constTime(today),
			Mode:     calendar.CalendarMultiple,
			OnChange: func(v calendar.CalendarValue) { got = v },
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "November 12, 2026")
	if !slices.Equal(backing, original) || len(got.Days) != 1 || got.Days[0] != backing[0] {
		t.Fatal("multiple removal mutated the caller's backing array", backing, got)
	}
	got.Days[0] = time.Time{}
	if !slices.Equal(backing, original) || value.Peek().Days[0] != backing[0] {
		t.Fatal("emitted multiple payload aliases caller or signal days")
	}
	// Restore caller's capacity-4 backing slice to verify insertion also detaches.
	value.Set(calendar.CalendarValue{Days: backing})
	tt.Frame()
	calClick(t, tt.Tester, "November 13, 2026")
	if len(got.Days) != 3 || got.Days[0].Day() != 12 || got.Days[1].Day() != 13 || got.Days[2].Day() != 14 || !slices.Equal(backing, original) {
		t.Fatal("multiple insertion failed detached sorting", backing, got)
	}
}

func TestCalendarRangeDraftSequence(t *testing.T) {
	today := calDay(2026, 11, 12)
	var state calendar.State
	value := newCalValue(calendar.CalendarValue{})
	events := 0
	tt := testkit.New(t, func() {
		calendar.Calendar(&state, value, calendar.Options{
			Today: constTime(today),
			Mode:  calendar.CalendarRange,
			OnChange: func(v calendar.CalendarValue) {
				if v.DateRange != value.Peek().DateRange {
					t.Fatal("OnChange preceded value binding")
				}
				events++
			},
		})
	}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	calClick(t, tt.Tester, "November 16, 2026")
	if value.Peek().Start.Day() != 16 || !value.Peek().End.IsZero() {
		t.Fatal("first range pick was not start-only", value.Peek())
	}
	calClick(t, tt.Tester, "November 12, 2026")
	if value.Peek().Start.Day() != 12 || value.Peek().End.Day() != 16 {
		t.Fatal("second range pick was not ordered", value.Peek())
	}
	calClick(t, tt.Tester, "November 19, 2026")
	if value.Peek().Start.Day() != 19 || !value.Peek().End.IsZero() || events != 3 {
		t.Fatal("third range pick did not start a new draft", value.Peek(), events)
	}
}

func TestCalendarPickerRetainsCandidateAndReopensLatestHost(t *testing.T) {
	for _, dismissal := range []string{"Cancel", "Escape", "outside", "Apply"} {
		t.Run(dismissal, func(t *testing.T) {
			today := calDay(2026, 11, 12)
			day := ui.NewSignal(today)
			var state calendar.DateFieldState
			events := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.DatePicker(&state, day, calendar.DatePickerOptions{
						Label:   prop.Str("Due"),
						Today:   constTime(today),
						Confirm: true,
						OnChange: func(d time.Time) {
							events++
							if d != day.Peek() {
								t.Fatal("callback preceded binding")
							}
						},
					})
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Due")
			calClick(t, tt.Tester, "November 16, 2026")
			day.Set(today.AddDate(0, 0, 7)) // A host update must not replace an open draft.
			tt.Frame()
			switch dismissal {
			case "Cancel":
				calClick(t, tt.Tester, "Cancel")
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "outside":
				tt.ClickAt(ui.Point{X: 388, Y: 4})
			case "Apply":
				calClick(t, tt.Tester, "Apply")
			}
			tt.Frame()
			tt.Frame()
			wantDay, wantEvents := 19, 0
			if dismissal == "Apply" {
				wantDay, wantEvents = 16, 1
			}
			if state.Open() || day.Peek().Day() != wantDay || events != wantEvents {
				t.Fatal("open draft/host ownership failed", day.Peek(), state.Open(), events)
			}
			calClick(t, tt.Tester, "Due")
			calClick(t, tt.Tester, "Apply")
			if day.Peek().Day() != wantDay || events != wantEvents+1 {
				t.Fatal("reopening did not adopt latest host exactly once", day.Peek(), events)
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
			initial := calendar.DateRange{Start: today.AddDate(0, 0, -2), End: today}
			value := ui.NewSignal(initial)
			current := ui.NewSignalFunc(calendar.DateConstraints{}, nil)
			var state calendar.DateFieldState
			events := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.DateRangePicker(&state, value, calendar.DateRangePickerOptions{
						Label:       prop.Str("Period"),
						Today:       constTime(today),
						Constraints: current.Get,
						OnChange:    func(calendar.DateRange) { events++ },
					})
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Period")
			calClick(t, tt.Tester, "November 12, 2026")
			calClick(t, tt.Tester, "November 14, 2026")
			current.Set(tc.constraints)
			tt.Frame()
			_ = tt.Click("Apply")
			if value.Peek() != initial || events != 0 || !state.Open() {
				t.Fatal("current constraints failed to reject draft without erasing host", value.Peek(), events)
			}
			current.Set(calendar.DateConstraints{})
			tt.Frame()
			calClick(t, tt.Tester, "Apply")
			if value.Peek().Start.Day() != 12 || value.Peek().End.Day() != 14 || events != 1 {
				t.Fatal("constraint change erased retained draft", value.Peek(), events)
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
			day := ui.NewSignal(today)
			var state calendar.DateFieldState
			events := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					calendar.DatePicker(&state, day, calendar.DatePickerOptions{
						Label:    prop.Str("Due"),
						Today:    constTime(today),
						Mode:     tc.mode,
						OnChange: func(time.Time) { events++ },
					})
				})
			}, testkit.WithSize(390, 650), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			calClick(t, tt.Tester, "Due")
			calClick(t, tt.Tester, "November 16, 2026")
			if state.Open() || day.Peek().Day() != 16 || events != 1 {
				t.Fatal("collection mode did not fall back to single day", day.Peek(), events)
			}
		})
	}
}
