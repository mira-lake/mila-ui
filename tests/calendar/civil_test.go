package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCivilCalendarAcrossMissingMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	date := func(day int) time.Time {
		return time.Date(2018, time.November, day, 12, 0, 0, 0, loc)
	}
	t.Run("constraints visit the first valid time on each date", func(t *testing.T) {
		limits := calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
			if d.Day() == 4 && d.Hour() != 1 {
				t.Errorf("November 4 starts at 01:00, got %v", d)
			}
			return false
		}}
		if !limits.AllowsRange(calendar.DateRange{Start: date(3), End: date(5)}) {
			t.Fatal("range crossing the midnight offset change was rejected")
		}
		limits.DisabledDate = func(d time.Time) bool { return d.Day() == 4 }
		if limits.AllowsRange(calendar.DateRange{Start: date(4), End: date(5)}) {
			t.Fatal("a range starting on the blocked date was accepted")
		}
	})
	t.Run("day navigation advances across the gap", func(t *testing.T) {
		var state calendar.CalendarState
		var picked time.Time
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.Calendar(c, &state, calendar.CalendarOptions{
				Today:    date(3),
				OnChange: func(v calendar.CalendarValue) { picked = v.Start },
			})
		}, 400, 400)
		tt.SetLocale("en")
		if err := tt.Click("November 3, 2018"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		if picked.Day() != 4 || picked.Hour() != 1 || picked.Location() != loc {
			t.Fatalf("Right then Enter selected %v, want November 4 at 01:00", picked)
		}
	})
}

func TestYearGridIncludesSelectedNegativeYear(t *testing.T) {
	date := time.Date(-1, time.January, 1, 0, 0, 0, 0, time.UTC)
	var state calendar.CalendarState
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.CalendarOptions{
			Mode: calendar.CalendarYear, Value: calendar.CalendarValue{DateRange: calendar.DateRange{Start: date}},
		})
	}, 400, 400)
	if year, ok := tt.AccessByRole(ui.RoleButton, "-1"); !ok || !year.Checked {
		t.Fatalf("selected year -1 missing from its twelve-year grid: %+v", year)
	}
}
