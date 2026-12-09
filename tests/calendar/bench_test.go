package calendar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkCalendarMonthRangeFrame(b *testing.B) {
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
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}
