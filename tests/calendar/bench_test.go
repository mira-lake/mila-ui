package calendar_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newCalendarMonthRangeBenchTester() *ui.Tester {
	today := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	val := calendar.CalendarValue{
		DateRange: calendar.DateRange{
			Start: today.AddDate(0, 0, -4),
			End:   today.AddDate(0, 0, 10),
		},
	}
	var state calendar.State
	app := theme.NewAppearance(theme.AppearanceOptions{})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		calendar.Calendar(c.Key("bench-cal"), &state, calendar.Options{
			Label:  "Reporting period",
			Mode:   calendar.CalendarRange,
			Value:  val,
			Today:  today,
			Months: 2,
		})
	}, 680, 420)
	tt.Frame()
	return tt
}

func BenchmarkCalendarMonthRangeFrame(b *testing.B) {
	tt := newCalendarMonthRangeBenchTester()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestCalendarMonthRangeFrameAllocBudget(t *testing.T) {
	tt := newCalendarMonthRangeBenchTester()
	const runs = 30
	allocs := testing.AllocsPerRun(runs, tt.Frame)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range runs {
		tt.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerOp := (after.TotalAlloc - before.TotalAlloc) / runs

	// Guard against per-cell closure capture bloat (steady state is ~18.7 KB/op, ~476 allocs/op).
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
