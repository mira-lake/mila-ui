package terrain_test

import (
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainRejectsWholeSnapshotWithoutChangingRevisionOrHours(t *testing.T) {
	s := terrainFixture(t)
	s.Selected, s.TopView = "hour-37", true
	days, hours, summary, revision := s.Days, s.Hours, s.Summary(), s.Revision
	for _, invalid := range []struct {
		name  string
		days  [7]string
		hours []terrain.TerrainHour
	}{
		{"late-invalid-coordinate", days, []terrain.TerrainHour{{ID: "valid", Value: 3}, {ID: "bad", Day: 7}}},
		{"late-invalid-value", days, []terrain.TerrainHour{{ID: "valid", Value: 3}, {ID: "bad", Hour: 1, Value: math.NaN()}}},
		{"total-overflow-across-days", days, []terrain.TerrainHour{{ID: "first", Value: math.MaxFloat64}, {ID: "last", Day: 6, Hour: 23, Value: math.MaxFloat64}}},
		{"missing-day", [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}, nil},
		{"too-many-hours", days, make([]terrain.TerrainHour, 169)},
	} {
		t.Run(invalid.name, func(t *testing.T) {
			if err := s.Replace(invalid.days, invalid.hours); err == nil {
				t.Fatal("Replace accepted an invalid snapshot")
			}
			if s.Days != days || s.Hours != hours || s.Summary() != summary || s.Revision != revision || s.Selected != "hour-37" || !s.TopView {
				t.Fatal("rejected replacement changed the adopted snapshot or viewing state")
			}
			for i, want := range hours {
				if got, known := s.Hour(i/24, i%24); !known || got != want {
					t.Fatalf("Hour(%d, %d) = %+v, %t; want %+v, true", i/24, i%24, got, known, want)
				}
			}
		})
	}
}

func TestActivityTerrainReorderedWeekKeepsAdoptedTotals(t *testing.T) {
	var s terrain.ActivityTerrainState
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	hours := []terrain.TerrainHour{{ID: "large", Value: 1 << 53}, {ID: "one", Hour: 1, Value: 1}, {ID: "another", Hour: 2, Value: 1}}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	before := s.Summary()
	slices.Reverse(hours)
	replaceWeek(t, &s, hours)
	if s.Summary() != before {
		t.Fatal("reordering an adopted week changed its rounded totals")
	}
	hours[0].Value = math.Copysign(0, -1)
	replaceWeek(t, &s, hours)
	hours[0].Value = 0
	replaceWeek(t, &s, hours)
	if got, ok := s.Hour(0, 2); !ok || math.Signbit(got.Value) {
		t.Fatal("known zero did not adopt its current sign")
	}
}

func TestActivityTerrainChronologicalPeaksAndFiniteExtremeValues(t *testing.T) {
	var s terrain.ActivityTerrainState
	days := [7]string{"One", "Two", "Three", "Four", "Five", "Six", "Seven"}
	hours := []terrain.TerrainHour{
		{ID: "last", Day: 6, Hour: 23, Value: math.MaxFloat64 / 4},
		{ID: "middle", Day: 3, Hour: 12, Value: math.MaxFloat64 / 4},
		{ID: "first", Value: math.MaxFloat64 / 4},
		{ID: "zero", Hour: 1},
		{ID: "smallest", Hour: 2, Value: math.SmallestNonzeroFloat64},
	}
	if err := s.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	summary := s.Summary()
	if summary.Peak != hours[2] || summary.KnownHours != 5 || summary.ActiveHours != 4 || math.IsInf(summary.Total, 0) || math.IsNaN(summary.Total) {
		t.Fatalf("unexpected finite/chronological summary: %+v", summary)
	}
	for _, hour := range hours {
		if got, known := s.Hour(hour.Day, hour.Hour); !known || got != hour {
			t.Fatalf("adopted hour lost its exact value: got %+v, %t; want %+v", got, known, hour)
		}
	}
	if _, known := s.Hour(0, 3); known {
		t.Fatal("an omitted coordinate became explicit zero")
	}
}
