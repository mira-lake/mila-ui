package timer_test

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func BenchmarkTimerRebuild(b *testing.B) {
	for _, controls := range []bool{false, true} {
		name := "Countdown"
		if controls {
			name = "Controls"
		}
		b.Run(name, func(b *testing.B) {
			o := timer.Options{Label: "Remaining", Duration: 12850 * time.Millisecond, Countdown: true, Status: timer.Running}
			actions := timer.ControlOptions{OnStart: func() {}, OnPause: func() {}, OnReset: func() {}, ReduceMotion: true}
			tt := testkit.New(b, func() {
				if controls {
					timer.Controls(o, actions)
				} else {
					timer.Timer(o)
				}
			}, testkit.WithSize(390, 100))
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
