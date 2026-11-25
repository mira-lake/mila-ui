package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
)

func TestCalendarHostDateAndLocation(t *testing.T) {
	start := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	local := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.FixedZone("UTC+09", 9*60*60))
	for _, tc := range []struct {
		name   string
		browse bool
		host   time.Time
		month  time.Month
	}{
		{"same day in new location", false, local, time.November},
		{"new location while browsing", true, local, time.December},
		{"new location with the same offset", true, start.In(time.FixedZone("UTC+00", 0)), time.December},
		{"unchanged host while browsing", true, start, time.December},
		{"time of day while browsing", true, start.Add(12 * time.Hour), time.December},
		{"new day and location while browsing", true, local.AddDate(0, 0, 1), time.November},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state calendar.State
			var picks []time.Time
			host := start
			tt := ui.NewTester(func(c *ui.Context) {
				calendar.Calendar(c, &state, calendar.Options{
					Value:    calendar.CalendarValue{DateRange: calendar.DateRange{Start: host, End: host}},
					OnChange: func(v calendar.CalendarValue) { picks = append(picks, v.Start) },
				})
			}, 400, 400)
			tt.SetLocale("en")
			if tc.browse {
				calClick(t, tt, "Next page")
			}
			host = tc.host
			tt.Frame()
			want := time.Date(2026, tc.month, 14, 0, 0, 0, 0, host.Location())
			calClick(t, tt, want.Format("January 2, 2006"))
			if len(picks) != 1 || picks[0] != want {
				t.Fatalf("day picks = %v, want [%v]", picks, want)
			}
		})
	}
}

func TestCalendarLocationChangeKeepsKeyboardCursor(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	host := time.Date(2018, time.October, 3, 0, 0, 0, 0, time.UTC)
	var state calendar.State
	var picks []time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Value: calendar.CalendarValue{DateRange: calendar.DateRange{Start: host, End: host}},
			Constraints: calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
				return d.Location() != host.Location()
			}},
			OnChange: func(v calendar.CalendarValue) { picks = append(picks, v.Start) },
		})
	}, 400, 400)
	tt.SetLocale("en")
	calClick(t, tt, "Next page")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyTab)
	host = time.Date(2018, time.October, 3, 0, 0, 0, 0, loc)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("November 4, 2018") {
		t.Fatal("expected Tab to return to November 4 after the location change")
	}
	tt.Key(0, ui.KeyEnter)
	want := time.Date(2018, time.November, 4, 1, 0, 0, 0, loc)
	if len(picks) != 1 || picks[0] != want {
		t.Fatalf("keyboard picks = %v, want [%v]", picks, want)
	}
}

func TestCalendarLocationChangeRefreshesDayLabels(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	host := time.Date(2011, time.November, 1, 0, 0, 0, 0, time.UTC)
	var state calendar.State
	var picked time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Months:   2,
			Value:    calendar.CalendarValue{DateRange: calendar.DateRange{Start: host}},
			OnChange: func(v calendar.CalendarValue) { picked = v.Start },
		})
	}, 900, 400)
	tt.SetLocale("en")
	const label = "December 30, 2011"
	calClick(t, tt, label)
	host = time.Date(2011, time.November, 1, 0, 0, 0, 0, loc)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
		t.Fatalf("%s is absent in %v but still has a day button", label, loc)
	}
	tt.Key(0, ui.KeyEnter)
	if picked.Location() != loc || picked.Year() != 2011 || picked.Month() != time.December || (picked.Day() != 29 && picked.Day() != 31) {
		t.Fatalf("activating the skipped day's slot picked %v, want an adjacent local day", picked)
	}
}

func TestCalendarMultipleUsesSeedLocationWhileBrowsing(t *testing.T) {
	start := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	today := start
	value := calendar.CalendarValue{Days: []time.Time{start}}
	var state calendar.State
	var picks []calendar.CalendarValue
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Mode: calendar.CalendarMultiple, Today: today, Value: value,
			OnChange: func(v calendar.CalendarValue) { picks = append(picks, v) },
		})
	}, 400, 400)
	tt.SetLocale("en")
	calClick(t, tt, "Next page")
	loc := time.FixedZone("UTC+09", 9*60*60)
	today = time.Date(2026, time.November, 13, 0, 0, 0, 0, loc)
	tt.Frame()
	calClick(t, tt, "December 14, 2026")
	want := time.Date(2026, time.December, 14, 0, 0, 0, 0, loc)
	if len(picks) != 1 || len(picks[0].Days) != 2 || picks[0].Days[0] != start || picks[0].Days[1] != want {
		t.Fatalf("multi-date picks = %v, want [%v %v]", picks, start, want)
	}
}

func TestCalendarLocationChangeWithZeroMonthStart(t *testing.T) {
	east := time.FixedZone("UTC+09", 9*60*60)
	host := time.Date(1, time.February, 12, 0, 0, 0, 0, east)
	var state calendar.State
	var picked time.Time
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Value:    calendar.CalendarValue{DateRange: calendar.DateRange{Start: host}},
			OnChange: func(v calendar.CalendarValue) { picked = v.Start },
		})
	}, 400, 400)
	tt.SetLocale("en")
	calClick(t, tt, "Previous page")
	for _, loc := range []*time.Location{time.UTC, east} {
		host = time.Date(1, time.February, 12, 0, 0, 0, 0, loc)
		tt.Frame()
		tt.Frame()
		calClick(t, tt, "January 14, 1")
		if want := time.Date(1, time.January, 14, 0, 0, 0, 0, loc); picked != want {
			t.Fatalf("January pick = %v, want %v", picked, want)
		}
	}
}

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
		var state calendar.State
		var picked time.Time
		tt := ui.NewTester(func(c *ui.Context) {
			calendar.Calendar(c, &state, calendar.Options{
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
	var state calendar.State
	tt := ui.NewTester(func(c *ui.Context) {
		calendar.Calendar(c, &state, calendar.Options{
			Mode: calendar.CalendarYear, Value: calendar.CalendarValue{DateRange: calendar.DateRange{Start: date}},
		})
	}, 400, 400)
	if year, ok := tt.AccessByRole(ui.RoleButton, "-1"); !ok || !year.Checked {
		t.Fatalf("selected year -1 missing from its twelve-year grid: %+v", year)
	}
}
