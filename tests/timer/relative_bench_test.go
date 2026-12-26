package timer_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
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

// BenchmarkRelativeTimeWarmFrame measures steady-state warm frames for
// RelativeTime across its static visual modes.
func BenchmarkRelativeTimeWarmFrame(b *testing.B) {
	for _, mode := range []string{"Closed", "Open", "Unknown", "Disabled"} {
		b.Run(mode, func(b *testing.B) {
			now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
			evFn := constTime(now.Add(-5 * time.Minute))
			if mode == "Unknown" {
				evFn = nil
			}
			o := timer.RelativeTimeOptions{Label: prop.Str("Updated")}
			tt := testkit.New(b, func() {
				el := timer.RelativeTime(evFn, constTime(now), o)
				if mode == "Disabled" {
					el.Disabled(true)
				}
			}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if mode == "Open" {
				if err := tt.Click("Updated"); err != nil {
					b.Fatal(err)
				}
			}
			tt.Advance(time.Second)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// BenchmarkRelativeTimeClockTick measures shared observation-clock ticks when
// the displayed relative bucket does not change.
func BenchmarkRelativeTimeClockTick(b *testing.B) {
	for _, count := range []int{1, 64} {
		b.Run(fmt.Sprintf("Count=%d", count), func(b *testing.B) {
			event := time.Date(2032, 6, 18, 9, 0, 0, 0, time.UTC)
			nowSig := ui.NewSignalFunc(event.Add(3*time.Hour), nil)
			tt := testkit.New(b, func() {
				ui.Column().Children(func() {
					for range count {
						timer.RelativeTime(constTime(event), nowSig.Get, timer.RelativeTimeOptions{
							Label: prop.Str("Updated"),
						})
					}
				})
			}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			step := time.Millisecond
			b.ReportAllocs()
			for b.Loop() {
				nowSig.Set(nowSig.Peek().Add(step))
				tt.Frame()
			}
		})
	}
}
