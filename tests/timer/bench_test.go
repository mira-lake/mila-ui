package timer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func BenchmarkTimerRebuild(b *testing.B) {
	for _, controls := range []bool{false, true} {
		name := "Countdown"
		if controls {
			name = "Controls"
		}
		b.Run(name, func(b *testing.B) {
			o := timer.TimerOptions{Label: "Remaining", Duration: 12850 * time.Millisecond, Countdown: true, Status: timer.Running}
			actions := timer.ControlOptions{OnStart: func() {}, OnPause: func() {}, OnReset: func() {}, ReduceMotion: true}
			tt := ui.NewTester(func(c *ui.Context) {
				if controls {
					timer.Controls(c, o, actions)
				} else {
					timer.Timer(c, o)
				}
			}, 390, 100)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
