package calendarcore

import (
	"math"
	"slices"
	"strconv"
	"testing"
	"time"
)

func utcDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestCivilDateArithmeticAndDST(t *testing.T) {
	if !Civil(time.Time{}).IsZero() {
		t.Fatal("Civil(zero) must stay zero")
	}
	if DateNumber(time.Time{}) != 0 {
		t.Fatal("DateNumber(zero) must be 0")
	}
	if got := CivilDate(2026, time.May, 10, nil); got.Location() != time.UTC || DateNumber(got) != 20260510 {
		t.Fatalf("CivilDate(nil loc) = %v, want 2026-05-10 UTC", got)
	}
	if got := CivilIn(time.Date(2026, time.May, 10, 23, 59, 0, 0, time.FixedZone("E", 9*3600)), nil); got.Location() != time.UTC || DateNumber(got) != 20260510 {
		t.Fatalf("CivilIn(nil loc) = %v, want 2026-05-10 UTC", got)
	}

	// Leap year and non-leap year month shifts.
	if got := ShiftMonth(utcDay(2024, time.January, 31), 1); DateNumber(got) != 20240229 {
		t.Fatalf("ShiftMonth(2024-01-31, +1) = %v, want 2024-02-29", got)
	}
	if got := ShiftMonth(utcDay(2025, time.January, 31), 1); DateNumber(got) != 20250228 {
		t.Fatalf("ShiftMonth(2025-01-31, +1) = %v, want 2025-02-28", got)
	}
	if got := ShiftMonth(utcDay(2024, time.February, 29), 12); DateNumber(got) != 20250228 {
		t.Fatalf("ShiftMonth(2024-02-29, +12) = %v, want 2025-02-28", got)
	}
	if got := ShiftMonth(utcDay(2000, time.March, 31), -1); DateNumber(got) != 20000229 {
		t.Fatalf("ShiftMonth(2000-03-31, -1) = %v, want 2000-02-29", got)
	}
	if got := ShiftMonth(utcDay(1900, time.March, 31), -1); DateNumber(got) != 19000228 {
		t.Fatalf("ShiftMonth(1900-03-31, -1) = %v, want 1900-02-28", got)
	}

	// Multi-century DateDays (exceeding time.Duration's ~292-year limit).
	if days := DateDays(utcDay(1600, time.January, 1), utcDay(2000, time.January, 1)); days != 146098 {
		t.Fatalf("DateDays(1600..2000) = %d, want 146098", days)
	}
	if d := DiffAbsDays(utcDay(2026, time.May, 10), utcDay(2026, time.May, 1)); d != 9 {
		t.Fatalf("DiffAbsDays reverse = %d, want 9", d)
	}
	if d := DiffAbsDays(utcDay(2026, time.May, 1), utcDay(2026, time.May, 10)); d != 9 {
		t.Fatalf("DiffAbsDays forward = %d, want 9", d)
	}

	// Negative years and year grid start.
	for _, tc := range []struct{ year, want int }{
		{-13, -24}, {-12, -12}, {-1, -12}, {0, 0}, {1, 0}, {11, 0}, {12, 12}, {2026, 2016},
	} {
		if got := YearGridStart(tc.year); got != tc.want {
			t.Fatalf("YearGridStart(%d) = %d, want %d", tc.year, got, tc.want)
		}
	}

	// DST missing midnight (America/Sao_Paulo 2018-11-04 begins at 01:00).
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	nov4 := CivilDate(2018, time.November, 4, saoPaulo)
	if nov4.Year() != 2018 || nov4.Month() != time.November || nov4.Day() != 4 || nov4.Hour() != 1 {
		t.Fatalf("Sao Paulo Nov 4 = %v, want 2018-11-04 01:00", nov4)
	}

	// Missing calendar day (Pacific/Apia skipped 2011-12-30).
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	dec30 := CivilDate(2011, time.December, 30, apia)
	if dec30.Day() == 30 {
		t.Fatalf("Apia Dec 30 unexpectedly existed: %v", dec30)
	}
}

func TestUnitsAndHelpers(t *testing.T) {
	d := utcDay(2026, time.May, 13) // Wednesday
	mon := time.Monday
	if got := FirstWeekday(&mon, time.Sunday); got != time.Monday {
		t.Fatalf("FirstWeekday override = %v, want Monday", got)
	}
	bad := time.Weekday(9)
	if got := FirstWeekday(&bad, time.Thursday); got != time.Thursday {
		t.Fatalf("FirstWeekday invalid override = %v, want Thursday", got)
	}
	if got := FirstWeekday(nil, time.Weekday(-1)); got != time.Sunday {
		t.Fatalf("FirstWeekday invalid region = %v, want Sunday", got)
	}

	if NormalizePickerMode(ModeMultiple) != ModeDay || NormalizePickerMode(ModeRange) != ModeDay || NormalizePickerMode(ModeQuarter) != ModeQuarter {
		t.Fatal("NormalizePickerMode mismatch")
	}
	if QuarterNumber(utcDay(2026, time.January, 1)) != 1 || QuarterNumber(utcDay(2026, time.May, 13)) != 2 ||
		QuarterNumber(utcDay(2026, time.September, 30)) != 3 || QuarterNumber(utcDay(2026, time.December, 31)) != 4 {
		t.Fatal("QuarterNumber mismatch")
	}

	week := DateUnit(d, ModeWeek, time.Monday)
	if DateNumber(week.Start) != 20260511 || DateNumber(week.End) != 20260517 {
		t.Fatalf("DateUnit(Week, Mon) = %v..%v", week.Start, week.End)
	}
	month := DateUnit(d, ModeMonth, time.Sunday)
	if DateNumber(month.Start) != 20260501 || DateNumber(month.End) != 20260531 {
		t.Fatalf("DateUnit(Month) = %v..%v", month.Start, month.End)
	}
	quarter := DateUnit(d, ModeQuarter, time.Sunday)
	if DateNumber(quarter.Start) != 20260401 || DateNumber(quarter.End) != 20260630 {
		t.Fatalf("DateUnit(Quarter) = %v..%v", quarter.Start, quarter.End)
	}
	year := DateUnit(d, ModeYear, time.Sunday)
	if DateNumber(year.Start) != 20260101 || DateNumber(year.End) != 20261231 {
		t.Fatalf("DateUnit(Year) = %v..%v", year.Start, year.End)
	}

	if UnitIndex(d, ModeMonth) != 4 || UnitIndex(d, ModeQuarter) != 1 || UnitIndex(d, ModeYear) != 10 {
		t.Fatalf("UnitIndex mismatch: month=%d quarter=%d year=%d", UnitIndex(d, ModeMonth), UnitIndex(d, ModeQuarter), UnitIndex(d, ModeYear))
	}
	if DateNumber(UnitDate(d, 0, ModeMonth)) != 20260101 ||
		DateNumber(UnitDate(d, 2, ModeQuarter)) != 20260701 ||
		DateNumber(UnitDate(d, 10, ModeYear)) != 20260101 {
		t.Fatal("UnitDate mismatch")
	}
	if MonthIndex(utcDay(2026, time.December, 1))+1 != MonthIndex(utcDay(2027, time.January, 1)) {
		t.Fatal("MonthIndex not contiguous across year boundary")
	}
}

func TestConstraintsNextValueAndTryPick(t *testing.T) {
	d1 := utcDay(2026, time.March, 10)
	d2 := utcDay(2026, time.March, 15)
	d3 := utcDay(2026, time.March, 20)

	ord := OrderedRange(d3, d1)
	if !SameDate(ord.Start, d1) || !SameDate(ord.End, d3) {
		t.Fatalf("OrderedRange reversed = %+v", ord)
	}

	cons := Constraints{
		Min:          utcDay(2026, time.March, 5),
		Max:          utcDay(2026, time.March, 25),
		MaxDays:      8,
		DisabledDate: func(d time.Time) bool { return d.Day() == 13 },
	}
	if !cons.Allows(d1) || cons.Allows(utcDay(2026, time.March, 4)) || cons.Allows(utcDay(2026, time.March, 13)) || cons.Allows(time.Time{}) {
		t.Fatal("Constraints.Allows mismatch")
	}
	if cons.AllowsRange(DateRange{Start: d1, End: d2}) {
		t.Fatal("range crossing disabled day 13 must fail")
	}
	if cons.AllowsRange(DateRange{Start: d2, End: d1}) {
		t.Fatal("reversed range must fail")
	}
	if !cons.AllowsRange(DateRange{Start: utcDay(2026, time.March, 14), End: utcDay(2026, time.March, 21)}) {
		t.Fatal("valid 8-day range failed")
	}
	if cons.AllowsRange(DateRange{Start: utcDay(2026, time.March, 14), End: utcDay(2026, time.March, 22)}) {
		t.Fatal("9-day range exceeding MaxDays=8 must fail")
	}

	// 3660-day predicate cap boundary.
	openPred := Constraints{DisabledDate: func(time.Time) bool { return false }}
	if !openPred.AllowsRange(DateRange{Start: utcDay(2020, time.January, 1), End: utcDay(2030, time.January, 7)}) {
		t.Fatal("3660-day range should be allowed")
	}
	if openPred.AllowsRange(DateRange{Start: utcDay(2020, time.January, 1), End: utcDay(2030, time.January, 8)}) {
		t.Fatal("3661-day range with predicate should fail closed")
	}

	// Zero-time crossing year 0 -> year 1 fails closed.
	if openPred.AllowsRange(DateRange{Start: utcDay(0, time.December, 30), End: utcDay(1, time.January, 2)}) {
		t.Fatal("range crossing 0001-01-01 zero time should fail")
	}

	// AllowsDay across modes.
	if !AllowsDay(ModeDay, Value{}, cons, time.Sunday, d1) {
		t.Fatal("AllowsDay ModeDay failed")
	}
	if AllowsDay(ModeWeek, Value{}, cons, time.Sunday, d1) {
		t.Fatal("AllowsDay ModeWeek containing disabled day 13 should fail")
	}
	if AllowsDay(ModeRange, Value{DateRange: DateRange{Start: d1}}, cons, time.Sunday, d2) {
		t.Fatal("AllowsDay ModeRange crossing day 13 should fail")
	}

	// ModeMultiple add, sort, toggle-off without mutating original slice.
	origDays := []time.Time{d3}
	v := nextValue(Value{Days: origDays}, d1, ModeMultiple, time.Sunday)
	if len(origDays) != 1 {
		t.Fatal("nextValue mutated caller slice")
	}
	if len(v.Days) != 2 || !SameDate(v.Days[0], d1) || !SameDate(v.Days[1], d3) {
		t.Fatalf("ModeMultiple add/sort = %v", v.Days)
	}
	if !ChosenDate(v, d1, ModeMultiple) || ChosenDate(v, d2, ModeMultiple) {
		t.Fatal("ChosenDate ModeMultiple mismatch")
	}
	v2 := nextValue(v, d1, ModeMultiple, time.Sunday)
	if len(v2.Days) != 1 || !SameDate(v2.Days[0], d3) {
		t.Fatalf("ModeMultiple toggle-off = %v", v2.Days)
	}

	// ModeRange state transitions: empty -> start -> reversed ordered -> 3rd pick starts fresh.
	r1 := nextValue(Value{}, d2, ModeRange, time.Sunday)
	if !SameDate(r1.Start, d2) || !r1.End.IsZero() {
		t.Fatalf("Range 1st pick = %+v", r1)
	}
	r2 := nextValue(r1, d1, ModeRange, time.Sunday)
	if !SameDate(r2.Start, d1) || !SameDate(r2.End, d2) {
		t.Fatalf("Range 2nd pick reversed = %+v", r2)
	}
	if !ChosenDate(r2, d1, ModeRange) || !ChosenDate(r2, d2, ModeRange) || ChosenDate(r2, d3, ModeRange) {
		t.Fatal("ChosenDate ModeRange mismatch")
	}
	r3 := nextValue(r2, d3, ModeRange, time.Sunday)
	if !SameDate(r3.Start, d3) || !r3.End.IsZero() {
		t.Fatalf("Range 3rd pick = %+v", r3)
	}

	// TryPick rejects blocked day / blocked range and accepts valid pick.
	if _, ok := TryPick(Value{DateRange: DateRange{Start: d1}}, d2, ModeRange, cons, time.Sunday); ok {
		t.Fatal("TryPick should reject range crossing day 13")
	}
	if got, ok := TryPick(Value{DateRange: DateRange{Start: d2}}, d3, ModeRange, cons, time.Sunday); !ok || !SameDate(got.End, d3) {
		t.Fatalf("TryPick valid range = %+v, %v", got, ok)
	}
}

func TestRangeReachableBoundsAndStepEdgeCases(t *testing.T) {
	start := utcDay(2026, time.June, 10)
	cons := Constraints{
		Min:     utcDay(2026, time.June, 2),
		Max:     utcDay(2026, time.June, 20),
		MaxDays: 7,
		DisabledDate: func(d time.Time) bool {
			return d.Day() == 7 || d.Day() == 14
		},
	}

	// Missing predicate or mismatched location returns ok=false.
	if _, _, _, ok := RangeReachableBounds(Constraints{}, start, 0, 10, time.UTC); ok {
		t.Fatal("expected ok=false without DisabledDate")
	}
	if _, _, _, ok := RangeReachableBounds(cons, start, 0, 10, time.FixedZone("E", 3600)); ok {
		t.Fatal("expected ok=false on location mismatch")
	}

	// Window completely beyond MaxDays returns empty=true, ok=true.
	sSer := CivilSerial(start)
	if _, _, empty, ok := RangeReachableBounds(cons, start, sSer+20, sSer+50, time.UTC); !ok || !empty {
		t.Fatalf("far forward window = empty:%v ok:%v", empty, ok)
	}
	if _, _, empty, ok := RangeReachableBounds(cons, start, sSer-50, sSer-20, time.UTC); !ok || !empty {
		t.Fatalf("far backward window = empty:%v ok:%v", empty, ok)
	}
	// Window outside Min/Max returns empty=true, ok=true.
	tight := Constraints{
		Min:          utcDay(2026, time.June, 9),
		Max:          utcDay(2026, time.June, 11),
		DisabledDate: func(time.Time) bool { return false },
	}
	if _, _, empty, ok := RangeReachableBounds(tight, start, sSer+5, sSer+10, time.UTC); !ok || !empty {
		t.Fatalf("outside Min/Max window = empty:%v ok:%v", empty, ok)
	}

	// Barriers at day 7 and 14 limit reachable range to [June 8, June 13].
	minR, maxR, empty, ok := RangeReachableBounds(cons, start, sSer-10, sSer+10, time.UTC)
	if !ok || empty || minR != CivilSerial(utcDay(2026, time.June, 8)) || maxR != CivilSerial(utcDay(2026, time.June, 13)) {
		t.Fatalf("reachable = [%d,%d] empty=%v ok=%v", minR, maxR, empty, ok)
	}

	// FindRangeStep edge cases.
	val := Value{DateRange: DateRange{Start: start}}
	if _, _, handled := FindRangeStep(ModeDay, val, cons, start, 1, 10); handled {
		t.Fatal("non-range mode should not be handled")
	}
	if _, _, handled := FindRangeStep(ModeRange, val, cons, start, 2, 10); handled {
		t.Fatal("invalid direction should not be handled")
	}
	if _, _, handled := FindRangeStep(ModeRange, val, cons, time.Date(2026, time.June, 10, 5, 0, 0, 0, time.UTC), 1, 10); handled {
		t.Fatal("non-civil d should fall back")
	}
	// Forward from June 5 lands on June 8 (minReachable).
	if target, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 5), 1, 10); !handled || !found || DateNumber(target) != 20260608 {
		t.Fatalf("FindRangeStep forward = %v found=%v handled=%v", target, found, handled)
	}
	// Backward from June 18 lands on June 13 (maxReachable).
	if target, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 18), -1, 10); !handled || !found || DateNumber(target) != 20260613 {
		t.Fatalf("FindRangeStep backward = %v found=%v handled=%v", target, found, handled)
	}
	// Forward from June 15 (past maxReachable) finds nothing.
	if _, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 15), 1, 10); !handled || found {
		t.Fatalf("FindRangeStep past max = found:%v handled:%v", found, handled)
	}
	// Backward from June 5 (below minReachable) finds nothing.
	if _, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 5), -1, 10); !handled || found {
		t.Fatalf("FindRangeStep below min = found:%v handled:%v", found, handled)
	}
	// Too few maxTries to reach minReachable / maxReachable.
	if _, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 4), 1, 2); !handled || found {
		t.Fatalf("FindRangeStep forward short window = found:%v handled:%v", found, handled)
	}
	if _, found, handled := FindRangeStep(ModeRange, val, cons, utcDay(2026, time.June, 18), -1, 2); !handled || found {
		t.Fatalf("FindRangeStep backward short window = found:%v handled:%v", found, handled)
	}
	// Disabled start falls back (handled=false) so navigation can recover with a fresh start.
	disStart := Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 10 }}
	if _, found, handled := FindRangeStep(ModeRange, val, disStart, start, 1, 10); handled || found {
		t.Fatalf("disabled start = found:%v handled:%v", found, handled)
	}
	// MaxDays = math.MaxInt does not overflow.
	bigCons := Constraints{MaxDays: math.MaxInt, DisabledDate: func(time.Time) bool { return false }}
	if target, found, handled := FindRangeStep(ModeRange, val, bigCons, utcDay(2026, time.June, 12), 1, 10); !handled || !found || DateNumber(target) != 20260612 {
		t.Fatalf("MaxDays=MaxInt step = %v found=%v handled=%v", target, found, handled)
	}

	// FillRangeAllowed with negative months, all hidden, location mismatch, and Apia discontinuity.
	var days [MaxDaySlots]time.Time
	var hidden, allowed [MaxDaySlots]bool
	FillRangeAllowed(ModeRange, val, cons, time.Sunday, -1, &days, &hidden, &allowed)
	for i := range SlotsPerMonth {
		hidden[i] = true
	}
	FillRangeAllowed(ModeRange, val, cons, time.Sunday, 1, &days, &hidden, &allowed)
	// Mismatched location triggers fallback.
	east := time.FixedZone("UTC+09", 9*3600)
	hidden[0] = false
	days[0] = time.Date(2026, time.June, 11, 0, 0, 0, 0, east)
	FillRangeAllowed(ModeRange, val, cons, time.Sunday, 1, &days, &hidden, &allowed)
	if !allowed[0] {
		t.Fatal("FillRangeAllowed fallback should allow valid June 11 east")
	}
	// Zero-time crossing falls back cleanly.
	var g DayGrid
	zVal := Value{DateRange: DateRange{Start: utcDay(1, time.January, 2)}}
	zCons := Constraints{DisabledDate: func(time.Time) bool { return false }}
	BuildDayGrid(utcDay(0, time.November, 1), 1, ModeRange, zVal, zCons, time.Sunday, &g)
	if slices.Contains(g.Allowed[:SlotsPerMonth], true) {
		t.Fatal("crossing 0001-01-01 zero time should disallow all Nov year-0 slots")
	}
}

func TestExtremeYearDateSpanDoesNotOverflowConstraints(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("extreme years require a 64-bit int")
	}
	year := int64(200000000000)
	a := time.Date(-int(year), time.January, 1, 0, 0, 0, 0, time.UTC)
	b := time.Date(int(year), time.January, 1, 0, 0, 0, 0, time.UTC)
	if d := DateDays(a, b); d <= 0 {
		t.Fatalf("DateDays extreme span overflowed to %d", d)
	}
	if (Constraints{MaxDays: 1}).AllowsRange(DateRange{Start: a, End: b}) {
		t.Fatal("MaxDays=1 allowed extreme year span due to DateDays overflow")
	}
	calls := 0
	if (Constraints{DisabledDate: func(time.Time) bool {
		calls++
		return calls > MaxPredicateRangeDays
	}}).AllowsRange(DateRange{Start: a, End: b}) {
		t.Fatal("DisabledDate allowed extreme year span")
	}
	if calls > MaxPredicateRangeDays {
		t.Fatalf("DisabledDate exceeded MaxPredicateRangeDays budget: calls=%d", calls)
	}
}

func TestCivilDateFallBackMidnightPreservesEarliestInstant(t *testing.T) {
	amman, err := time.LoadLocation("Asia/Amman")
	if err != nil {
		t.Skipf("Asia/Amman tzdata unavailable: %v", err)
	}
	// Asia/Amman 2021-10-29 had two 00:00 instants (+0300 then +0200).
	got := CivilDate(2021, time.October, 29, amman)
	earlier := got.Add(-time.Hour)
	if SameDate(earlier, got) {
		t.Fatalf("CivilDate(2021-10-29 Asia/Amman) = %v, missed earlier same-day instant %v", got, earlier)
	}
}

func TestFindRangeStepAdjacentStepAvoidsFullYearScan(t *testing.T) {
	start := utcDay(2026, time.June, 10)
	val := Value{DateRange: DateRange{Start: start}}
	calls := 0
	cons := Constraints{
		DisabledDate: func(time.Time) bool {
			calls++
			return false
		},
	}
	target, ok := MoveDay(start, utcDay(2026, time.June, 11), ModeRange, val, cons, time.Sunday)
	if !ok || DateNumber(target) != 20260611 {
		t.Fatalf("MoveDay adjacent = %v ok=%v", target, ok)
	}
	if calls > 4 {
		t.Fatalf("adjacent MoveDay called DisabledDate %d times, want <= 4", calls)
	}
}

func TestNextValueMultipleDeduplicatesRepeatedCivilDay(t *testing.T) {
	d1 := time.Date(2026, time.June, 15, 8, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	d3 := utcDay(2026, time.June, 20)
	v := Value{Days: []time.Time{d1, d2, d3}}
	next := nextValue(v, d1, ModeMultiple, time.Sunday)
	if ChosenDate(next, d1, ModeMultiple) {
		t.Fatalf("toggling duplicated civil day left it selected: %v", next.Days)
	}
	if len(next.Days) != 1 || !SameDate(next.Days[0], d3) {
		t.Fatalf("expected only June 20 remaining, got %v", next.Days)
	}
}

func TestFillRangeAllowedClearsStaleSlotsOnEmptyReachable(t *testing.T) {
	start := utcDay(2026, time.June, 10)
	val := Value{DateRange: DateRange{Start: start}}
	cons := Constraints{
		Min:          utcDay(2026, time.June, 1),
		Max:          utcDay(2026, time.June, 20),
		DisabledDate: func(time.Time) bool { return false },
	}
	var days [MaxDaySlots]time.Time
	var hidden, allowed [MaxDaySlots]bool
	for i := range SlotsPerMonth {
		days[i] = AddCivilDays(utcDay(2026, time.August, 1), i)
		allowed[i] = true // stale true from prior call
	}
	FillRangeAllowed(ModeRange, val, cons, time.Sunday, 1, &days, &hidden, &allowed)
	for i := range SlotsPerMonth {
		if allowed[i] {
			t.Fatalf("FillRangeAllowed kept stale allowed[%d]=true when visible window is unreachable", i)
		}
	}
}

func TestYearOneJanOneZeroValueIsolation(t *testing.T) {
	east := time.FixedZone("UTC+09", 9*3600)

	// Non-UTC 0001-01-01 is a valid non-zero civil date and must remain visible.
	got, ok := civilDateExact(1, time.January, 1, east)
	if !ok || got.IsZero() || got.Year() != 1 || got.Month() != time.January || got.Day() != 1 || got.Location() != east {
		t.Fatalf("civilDateExact(1-01-01, east) = (%v, %v), want valid non-zero 0001-01-01 +0900", got, ok)
	}
	var gEast DayGrid
	BuildDayGrid(got, 1, ModeDay, Value{}, Constraints{}, time.Sunday, &gEast)
	foundEast := false
	for slot := range SlotsPerMonth {
		if !gEast.Hidden[slot] && gEast.Days[slot].Year() == 1 && gEast.Days[slot].Month() == time.January && gEast.Days[slot].Day() == 1 {
			foundEast = true
			break
		}
	}
	if !foundEast {
		t.Fatal("BuildDayGrid hid valid non-UTC 0001-01-01")
	}

	// UTC 0001-01-01 is Go's zero time sentinel and must not leak into visible grid slots.
	if z, ok := civilDateExact(1, time.January, 1, time.UTC); ok || !z.IsZero() {
		t.Fatalf("civilDateExact(1-01-01, UTC) = (%v, %v), want (zero, false)", z, ok)
	}
	for _, month := range []time.Time{utcDay(0, time.December, 1), utcDay(1, time.January, 1)} {
		var gUTC DayGrid
		BuildDayGrid(month, 1, ModeDay, Value{}, Constraints{}, time.Sunday, &gUTC)
		for slot := range SlotsPerMonth {
			if !gUTC.Hidden[slot] && gUTC.Days[slot].IsZero() {
				t.Fatalf("BuildDayGrid(%v) leaked zero time into visible slot %d", month, slot)
			}
		}
	}

	// Zero time must never report as chosen in any mode.
	for _, mode := range []Mode{ModeDay, ModeRange, ModeMultiple, ModeWeek} {
		if ChosenDate(Value{}, time.Time{}, mode) {
			t.Fatalf("ChosenDate(empty, zero, %v) = true, want false", mode)
		}
	}

	// MonthDimmed must compare year 1 January accurately even when MaxDay is in year 0.
	dom := ReelDomain{
		MinDay: utcDay(0, time.January, 1),
		MaxDay: utcDay(0, time.December, 31),
		Layout: ReelCalendar,
	}
	if !dom.MonthDimmed(utcDay(1, time.January, 2), 0) {
		t.Fatal("MonthDimmed failed to dim 0001-01 when MaxDay is 0000-12-31")
	}
}

func TestDateUnitWeekMatchesDayKeyTargetOnSkippedCivilDay(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	// Pacific/Apia skipped Friday 2011-12-30; Saturday 2011-12-31 with week start
	// Friday must span 2011-12-31..2012-01-05, matching DayKeyTarget Home/End.
	sat := CivilDate(2011, time.December, 31, apia)
	unit := DateUnit(sat, ModeWeek, time.Friday)
	home := DayKeyTarget(sat, NavHome, time.Friday, false)
	end := DayKeyTarget(sat, NavEnd, time.Friday, false)
	if !SameDate(unit.Start, home) || !SameDate(unit.End, end) {
		t.Fatalf("DateUnit(2011-12-31 Apia, ModeWeek, Fri) = %v..%v, want %v..%v", unit.Start, unit.End, home, end)
	}
	if DateNumber(unit.Start) != 20111231 || DateNumber(unit.End) != 20120105 {
		t.Fatalf("DateUnit week range = %v..%v, want 2011-12-31..2012-01-05", unit.Start, unit.End)
	}
}

func TestTryPickNormalizesDayAndAvoidsRedundantPredicateCalls(t *testing.T) {
	dayWithClock := time.Date(2026, time.May, 12, 15, 30, 45, 0, time.UTC)

	// ModeMultiple and ModeRange first pick must pass normalized civil days to DisabledDate.
	for _, tc := range []struct {
		name string
		mode Mode
	}{
		{"multiple", ModeMultiple},
		{"range-first", ModeRange},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var seen []time.Time
			cons := Constraints{DisabledDate: func(d time.Time) bool {
				seen = append(seen, d)
				return false
			}}
			if _, ok := TryPick(Value{}, dayWithClock, tc.mode, cons, time.Sunday); !ok {
				t.Fatal("TryPick unexpectedly rejected allowed day")
			}
			if len(seen) != 1 {
				t.Fatalf("DisabledDate called %d times, want 1", len(seen))
			}
			if seen[0].Hour() != 0 || seen[0].Minute() != 0 || seen[0].Second() != 0 || seen[0].Nanosecond() != 0 {
				t.Fatalf("DisabledDate received non-civil time %v", seen[0])
			}
		})
	}

	// Range second pick and ModeWeek must not invoke a redundant cons.Allows(d)
	// before cons.AllowsRange(next.DateRange).
	t.Run("range-second-no-redundant-allows", func(t *testing.T) {
		start := utcDay(2026, time.May, 10)
		end := time.Date(2026, time.May, 12, 14, 0, 0, 0, time.UTC)
		calls := 0
		cons := Constraints{DisabledDate: func(d time.Time) bool {
			calls++
			if d.Hour() != 0 || d.Minute() != 0 {
				t.Errorf("non-civil day passed to predicate: %v", d)
			}
			return false
		}}
		val := Value{DateRange: DateRange{Start: start}}
		// AllowsRange visits start, end, and 1 interior day (3 calls) plus 1 Allows(v.Start) check = 4.
		if _, ok := TryPick(val, end, ModeRange, cons, time.Sunday); !ok {
			t.Fatal("TryPick range second pick failed")
		}
		if calls != 4 {
			t.Fatalf("TryPick range second pick called DisabledDate %d times, want 4", calls)
		}
	})

	t.Run("week-no-redundant-allows", func(t *testing.T) {
		calls := 0
		cons := Constraints{DisabledDate: func(time.Time) bool {
			calls++
			return false
		}}
		// A 7-day week calls AllowsRange: Start, End, and 5 interior days = 7 calls.
		if _, ok := TryPick(Value{}, dayWithClock, ModeWeek, cons, time.Sunday); !ok {
			t.Fatal("TryPick week failed")
		}
		if calls != 7 {
			t.Fatalf("TryPick ModeWeek called DisabledDate %d times, want 7", calls)
		}
	})
}

func TestDaysInMonthMatchesTimeDate(t *testing.T) {
	for _, y := range []int{-401, -400, -100, -4, -1, 0, 1, 4, 100, 400, 1900, 2000, 2024, 2025, 2026, 2100} {
		for m := time.Month(-2); m <= time.Month(15); m++ {
			got := DaysInMonth(y, m)
			want := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
			if got != want {
				t.Fatalf("DaysInMonth(%d, %d) = %d, want %d", y, m, got, want)
			}
		}
	}
}
