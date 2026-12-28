package calendar_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			Mode:   calendar.Range,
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

func BenchmarkCalendarMultipleNavigate(b *testing.B) {
	today := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	for _, count := range []int{0, 1000, 10000} {
		b.Run(fmt.Sprintf("selected=%d", count), func(b *testing.B) {
			days := make([]time.Time, count)
			base := today.AddDate(-50, 0, 0)
			for i := range count {
				days[i] = base.AddDate(0, 0, i)
			}
			val := newCalValue(calendar.CalendarValue{Days: days})
			var state calendar.State
			tt := testkit.New(b, func() {
				calendar.Calendar(&state, val, calendar.Options{
					Mode:   calendar.Multiple,
					Months: 2,
					Today:  constTime(today),
				})
			}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("November 12, 2026"); err != nil {
				b.Fatal(err)
			}
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			right := true
			for b.Loop() {
				if right {
					tt.Key(0, ui.KeyRight)
				} else {
					tt.Key(0, ui.KeyLeft)
				}
				right = !right
			}
		})
	}
}

func BenchmarkCalendarRangeHoverPreview(b *testing.B) {
	today := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	val := newCalValue(calendar.CalendarValue{DateRange: calendar.DateRange{Start: time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC)}})
	var state calendar.State
	tt := testkit.New(b, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:   calendar.Range,
			Months: 2,
			Today:  constTime(today),
		})
	}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	nov14, ok14 := tt.AccessByRole(ui.RoleButton, "November 14, 2026")
	nov15, ok15 := tt.AccessByRole(ui.RoleButton, "November 15, 2026")
	if !ok14 || !ok15 {
		b.Fatal("missing target days")
	}
	pt14 := nov14.Bounds.Center()
	pt15 := nov15.Bounds.Center()
	tt.MoveTo(pt14)

	b.ReportAllocs()
	b.ResetTimer()
	toggle := false
	for b.Loop() {
		if toggle {
			tt.MoveTo(pt14)
		} else {
			tt.MoveTo(pt15)
		}
		toggle = !toggle
	}
}

func BenchmarkDateReelDragSubSlot(b *testing.B) {
	b.Run("time-12-moves", func(b *testing.B) {
		initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		var state calendar.DateReelState
		tt := testkit.New(b, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Time"),
				Layout: calendar.DateReelTime,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
				Presets: constReelPresets([]calendar.DateReelPreset{
					{ID: "noon", Label: "Noon", Time: initial.Add(2 * time.Hour)},
					{ID: "eve", Label: "Evening", Time: initial.Add(8 * time.Hour)},
				}),
			})
		}, testkit.WithSize(460, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()
		hour := tt.MustAccessByRole(ui.RoleStepper, "Hour")
		pt := hour.Bounds.Center()

		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Press(pt, 0)
			for i := 1; i <= 12; i++ {
				tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - float32(i)})
			}
			tt.Release(ui.Point{X: pt.X, Y: pt.Y - 12})
		}
	})

	b.Run("calendar-all-blocked-12-moves", func(b *testing.B) {
		initial := time.Date(2026, time.June, 15, 10, 0, 0, 0, time.UTC)
		val := ui.NewSignal(initial)
		var state calendar.DateReelState
		tt := testkit.New(b, func() {
			calendar.DateReel(&state, val, calendar.DateReelOptions{
				Label:  prop.Str("Date"),
				Layout: calendar.DateReelCalendar,
				Clock:  calendar.DateReelClock24,
				Today:  constTime(initial),
				Constraints: constConstraints(calendar.DateConstraints{
					Min:          initial.AddDate(-2, 0, 0),
					Max:          initial.AddDate(2, 0, 0),
					DisabledDate: func(time.Time) bool { return true },
				}),
			})
		}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()
		day := tt.MustAccessByRole(ui.RoleStepper, "Day")
		pt := day.Bounds.Center()

		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Press(pt, 0)
			for i := 1; i <= 12; i++ {
				tt.MoveTo(ui.Point{X: pt.X, Y: pt.Y - float32(i)})
			}
			tt.Release(ui.Point{X: pt.X, Y: pt.Y - 12})
		}
	})
}

func BenchmarkCalendarThemeSwitch(b *testing.B) {
	today := time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)
	val := newCalValue(calendar.CalendarValue{
		DateRange: calendar.DateRange{
			Start: today.AddDate(0, 0, -4),
			End:   today.AddDate(0, 0, 10),
		},
	})
	var state calendar.State
	tt := testkit.New(b, func() {
		calendar.Calendar(&state, val, calendar.Options{
			Mode:   calendar.Range,
			Months: 2,
			Today:  constTime(today),
		})
	}, testkit.WithSize(900, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	dark := false
	for b.Loop() {
		dark = !dark
		if dark {
			tt.SetMode(theme.AppearanceDark)
		} else {
			tt.SetMode(theme.AppearanceLight)
		}
		tt.Frame()
	}
}
