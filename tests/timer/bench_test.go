package timer_test

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

// BenchmarkTimerWarmFrame measures steady-state warm frames for Timer and
// Timer Controls without changing duration or status.
func BenchmarkTimerWarmFrame(b *testing.B) {
	for _, controls := range []bool{false, true} {
		name := "Countdown"
		if controls {
			name = "Controls"
		}
		b.Run(name, func(b *testing.B) {
			dur := constDuration(12850 * time.Millisecond)
			o := timer.Options{Label: prop.Str("Remaining"), Countdown: true, Status: constStatus(timer.Running)}
			actions := timer.ControlOptions{OnStart: func() {}, OnPause: func() {}, OnReset: func() {}}
			tt := testkit.New(b, func() {
				if controls {
					timer.Controls(dur, o, actions)
				} else {
					timer.Timer(dur, o)
				}
			}, testkit.WithSize(390, 100), testkit.WithReduceMotion(true))
			tt.Advance(time.Second)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
