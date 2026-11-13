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
