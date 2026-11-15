package calendar_test

import (
	"github.com/mira-lake/mila-ui/ui/calendar"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestCalendarCivilRangeAcrossDSTAndBlockedInterior(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 3, 7, 0, 0, 0, 0, zone)
	end := start.AddDate(0, 0, 2)
	if end.Sub(start) == 48*time.Hour {
		t.Fatal("fixture does not cross DST")
	}
	if !(calendar.DateConstraints{MaxDays: 3}).AllowsRange(calendar.DateRange{Start: start, End: end}) || (calendar.DateConstraints{MaxDays: 2}).AllowsRange(calendar.DateRange{Start: start, End: end}) {
		t.Fatal("inclusive civil limit uses elapsed hours")
	}
	if (calendar.DateConstraints{DisabledDate: func(d time.Time) bool { return d.Day() == 8 }}).AllowsRange(calendar.DateRange{Start: start, End: end}) {
		t.Fatal("blocked interior accepted")
	}
}
func TestCalendarMonthAndYearClamping(t *testing.T) {
	for _, tc := range []struct {
		from   string
		months int
		want   string
	}{{"2024-01-31", 1, "2024-02-29"}, {"2024-02-29", 12, "2025-02-28"}, {"2026-12-31", 1, "2027-01-31"}} {
		from, err := time.Parse("2006-01-02", tc.from)
		if err != nil {
			t.Fatal(err)
		}
		if got := calendar.ShiftMonth(from, tc.months).Format("2006-01-02"); got != tc.want {
			t.Fatalf("%s %+d: %s", tc.from, tc.months, got)
		}
	}
}

func TestCalendarRangePredicateReceivesCivilDays(t *testing.T) {
	today := calDay(2026, 11, 12)
	start := today.Add(15*time.Hour + 3*time.Minute)
	end := today.AddDate(0, 0, 2).Add(9 * time.Hour)
	var seen []time.Time
	constraints := calendar.DateConstraints{DisabledDate: func(d time.Time) bool {
		seen = append(seen, d)
		return d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0
	}}
	if !constraints.AllowsRange(calendar.DateRange{Start: start, End: end}) {
		t.Fatal("time-of-day affected civil range validation", seen)
	}
	for _, d := range seen {
		if d.Location() != start.Location() {
			t.Errorf("predicate location = %v, want %v", d.Location(), start.Location())
		}
	}
}

func TestCalendarRangeLengthBeyondDurationLimit(t *testing.T) {
	r := calendar.DateRange{
		Start: time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	// One Gregorian 400-year cycle plus the inclusive end day.
	const days = 146098
	if (calendar.DateConstraints{MaxDays: days - 1}).AllowsRange(r) {
		t.Fatal("range exceeding MaxDays accepted after time.Duration saturation")
	}
	if !(calendar.DateConstraints{MaxDays: days}).AllowsRange(r) {
		t.Fatal("exact inclusive MaxDays rejected")
	}
}

func TestCalendarRangeRejectsNonAdvancingLocalDay(t *testing.T) {
	zone, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	r := calendar.DateRange{
		Start: time.Date(2011, 12, 29, 0, 0, 0, 0, zone),
		End:   time.Date(2011, 12, 31, 0, 0, 0, 0, zone),
	}
	calls := 0
	constraints := calendar.DateConstraints{DisabledDate: func(time.Time) bool {
		calls++
		if calls > 8 {
			t.Fatal("constraint scan repeated a local day instead of terminating")
		}
		return false
	}}
	if constraints.AllowsRange(r) {
		t.Fatal("range with a non-advancing local day accepted")
	}
}
