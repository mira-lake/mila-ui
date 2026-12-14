package calendar_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newCalendarMonthRangeBenchTester(tb testing.TB) *testkit.Harness {
	tb.Helper()
	today := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	val := newCalValue(calendar.CalendarValue{
		DateRange: calendar.DateRange{
			Start: today.AddDate(0, 0, -4),
			End:   today.AddDate(0, 0, 10),
		},
	})
	var state calendar.State
	tt := testkit.New(tb, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:   calendar.CalendarRange,
			Today:  constTime(today),
			Months: 2,
		}).Label("Reporting period")
	}, testkit.WithSize(680, 420), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()
	return tt
}

func BenchmarkCalendarMonthRangeFrame(b *testing.B) {
	tt := newCalendarMonthRangeBenchTester(b)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestCalendarMonthRangeFrameAllocBudget(t *testing.T) {
	tt := newCalendarMonthRangeBenchTester(t)
	const runs = 30
	allocs := testing.AllocsPerRun(runs, tt.Frame)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		tt.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerOp := (after.TotalAlloc - before.TotalAlloc) / runs

	const (
		maxAllocsPerOp = 600
		maxBytesPerOp  = 38 * 1024
	)
	if allocs > maxAllocsPerOp {
		t.Fatalf("steady frame allocs/op = %.1f, want <= %d", allocs, maxAllocsPerOp)
	}
	if bytesPerOp > maxBytesPerOp {
		t.Fatalf("steady frame bytes/op = %d, want <= %d", bytesPerOp, maxBytesPerOp)
	}
}
