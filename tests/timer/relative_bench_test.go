package timer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func BenchmarkRelativeTimeFormat(b *testing.B) {
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		age  time.Duration
	}{
		{"Recent", time.Second},
		{"Minutes", 5 * time.Minute},
		{"Future", -time.Hour},
		{"Date", 40 * 24 * time.Hour},
	} {
		b.Run(tc.name, func(b *testing.B) {
			event := now.Add(-tc.age)
			timer.FormatRelativeTime(event, now, "en")
			b.ReportAllocs()
			for b.Loop() {
				timer.FormatRelativeTime(event, now, "en")
			}
		})
	}
}

func BenchmarkRelativeTimeRebuild(b *testing.B) {
	for _, mode := range []string{"Closed", "Open", "Unknown", "Disabled"} {
		b.Run(mode, func(b *testing.B) {
			now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
			o := timer.RelativeTimeOptions{Time: now.Add(-5 * time.Minute), Now: now, Label: "Updated"}
			if mode == "Unknown" {
				o.Time = time.Time{}
			}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				timer.RelativeTime(c.Key("event"), o).Disabled(mode == "Disabled")
			}, 340, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			if mode == "Open" {
				if err := tt.Click("Updated"); err != nil {
					b.Fatal(err)
				}
			}
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
