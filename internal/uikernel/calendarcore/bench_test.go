package calendarcore

import (
	"testing"
	"time"
)

func BenchmarkMonthDimmedFrame(b *testing.B) {
	now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
	dom := NewReelDomain(now, ReelCalendar, Constraints{
		Min: utcDay(2026, time.March, 1),
		Max: utcDay(2026, time.October, 31),
	}, true, false, 5)
	var sink bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for k := range MaxProjectedReelSlots {
			sink = dom.MonthDimmed(now, k%12)
		}
	}
	_ = sink
}

func BenchmarkDayAllowedNoPredicate(b *testing.B) {
	minDay := utcDay(2026, time.January, 1)
	maxDay := utcDay(2026, time.December, 31)
	day := utcDay(2026, time.May, 15)
	cons := Constraints{Min: minDay, Max: maxDay}
	var sink bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for range MaxProjectedReelSlots {
			sink = DayAllowed(day, minDay, maxDay, cons)
		}
	}
	_ = sink
}

func BenchmarkMoveDayBlockedAtMax(b *testing.B) {
	origin := utcDay(2026, time.May, 20)
	target := utcDay(2026, time.May, 21)
	cons := Constraints{Max: origin}
	var sink bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, sink = MoveDay(origin, target, ModeDay, Value{}, cons, time.Sunday)
	}
	_ = sink
}

func BenchmarkMoveDayBlockedAtRangeMaxDays(b *testing.B) {
	start := utcDay(2026, time.May, 10)
	origin := utcDay(2026, time.May, 14)
	target := utcDay(2026, time.May, 15)
	val := Value{DateRange: DateRange{Start: start}}
	cons := Constraints{MaxDays: 5}
	var sink bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, sink = MoveDay(origin, target, ModeRange, val, cons, time.Sunday)
	}
	_ = sink
}

func BenchmarkTryPickRangeEnd(b *testing.B) {
	start := utcDay(2026, time.May, 10)
	end := time.Date(2026, time.May, 12, 14, 0, 0, 0, time.UTC)
	val := Value{DateRange: DateRange{Start: start}}
	cons := Constraints{DisabledDate: func(time.Time) bool { return false }}
	var sink bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, sink = TryPick(val, end, ModeRange, cons, time.Sunday)
	}
	_ = sink
}
