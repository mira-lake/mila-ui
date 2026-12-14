package motion_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
				tt := ui.NewTester(func() {
					motion.Adopt(motion.Policy{MaxFPS: 120})
					motion.TextShimmer("Processing request", motion.TextShimmerOptions{
						Active:     prop.True,
						SingleLine: lines == "SingleLine",
						Spread:     spread,
						Period:     tick,
						Started:    ui.Current().Now().Add(-offset),
					}).Style(s.Width(160))
				}, 180, 28)
				defer tt.Close()

				tt.Advance(tick)
				before := tt.Stats()
				b.ReportAllocs()
				for b.Loop() {
					tt.Advance(tick)
				}
				after := tt.Stats()
				if after.Made != before.Made || (!tt.FrameRequested() && tt.Timers() == 0) {
					b.Fatalf("shimmer made %d nodes, requested=%v timers=%d",
						after.Made-before.Made, tt.FrameRequested(), tt.Timers())
				}
			})
		}
	}
}

func BenchmarkMotionColdMount(b *testing.B) {
	for _, component := range []string{"BlurOutUp", "TextSwap"} {
		b.Run(component, func(b *testing.B) {
			generation := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ui.DynamicOn(generation.Get, func(_ int) {
					ui.Box().Hidden(true).Children(func() {
						for range 64 {
							if component == "BlurOutUp" {
								motion.BlurOutUp("Ready", motion.BlurOutUpOptions{Mode: motion.BlurOutUpWhole})
							} else {
								owner := ui.Box()
								_ = motion.NewTextSwap(owner, "Ready", motion.TextSwapStepOptions{})
							}
						}
					})
				})
			}, 40, 40)
			defer tt.Close()

			b.ReportAllocs()
			gen := 0
			for b.Loop() {
				gen++
				generation.Set(gen)
				tt.Frame()
			}
		})
	}
}
