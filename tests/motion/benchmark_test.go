package motion_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func BenchmarkTextShimmerPaint(b *testing.B) {
	const tick = time.Second / 60
	for _, lines := range []string{"Wrap", "SingleLine"} {
		for _, phase := range []string{"Edge", "Center"} {
			b.Run(lines+"/"+phase, func(b *testing.B) {
				offset := tick * 99 / 100
				spread := float32(56)
				if phase == "Center" {
					offset = tick / 2
					spread = 27
				}
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					motion.Adopt(c, motion.Policy{MaxFPS: 120})
					motion.TextShimmer(c, "Processing request", motion.TextShimmerOptions{
						Active: true, SingleLine: lines == "SingleLine", Spread: spread,
						Period: tick, Started: c.Now().Add(-offset),
					}).Width(160)
				}, 180, 28)
				tt.Advance(tick)
				before := builds
				b.ReportAllocs()
				for b.Loop() {
					tt.Advance(tick)
				}
				if builds != before || !tt.FramePending() {
					b.Fatalf("shimmer rebuilt %d times, pending=%v", builds-before, tt.FramePending())
				}
			})
		}
	}
}

func BenchmarkMotionColdMount(b *testing.B) {
	for _, component := range []string{"BlurOutUp", "TextSwapStep"} {
		b.Run(component, func(b *testing.B) {
			generation := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c.Key(generation)).Hidden(true).Children(func() {
					for range 64 {
						if component == "BlurOutUp" {
							motion.BlurOutUp(c, "Ready", motion.BlurOutUpOptions{Mode: motion.BlurOutUpWhole})
						} else {
							owner := ui.Box(c)
							st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
							st.Step(c, owner, "label", "Ready", motion.TextSwapStepOptions{Visible: true})
						}
					}
				})
			}, 40, 40)
			b.ReportAllocs()
			for b.Loop() {
				generation++
				tt.Frame()
			}
		})
	}
}
