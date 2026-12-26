package motion_test

import (
	"strconv"
	"strings"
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

func BenchmarkBlurOutUpLongLine(b *testing.B) {
	for _, n := range []int{1000, 4000, 32000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			label := strings.Repeat("界", n)
			key := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				motion.BlurOutUp(label, motion.BlurOutUpOptions{Key: func() any { return key.Get() }, SingleLine: true, RevealOnMount: true, Duration: time.Second}).Style(s.Width(220))
			}, 240, 48)
			defer tt.Close()
			tt.Advance(16 * time.Millisecond)
			b.ReportAllocs()
			for b.Loop() {
				if !tt.Animating() {
					b.StopTimer()
					key.Set(key.Peek() + 1)
					tt.Frame()
					b.StartTimer()
				}
				tt.Advance(time.Microsecond * 10)
			}
		})
	}
}

func BenchmarkMotionUpdates(b *testing.B) {
	for _, name := range []string{"Numeric", "Shimmer", "Panel"} {
		b.Run(name, func(b *testing.B) {
			v := ui.NewSignal(0)
			label := func() string { return strconv.Itoa(1000 + v.Get()) }
			tt := ui.NewTester(func() {
				ui.Row().Style(s.Size(s.Fill)).Children(func() {
					switch name {
					case "Numeric":
						motion.NumericText(label, func() float64 { return float64(v.Get()) }, motion.NumericOptions{})
					case "Shimmer":
						motion.TextShimmer(label, motion.TextShimmerOptions{Active: prop.True})
					case "Panel":
						motion.PanelReveal(func() bool { return v.Get()%2 == 0 }, motion.PanelRevealOptions{Size: 100}, func() { ui.Text("test") })
					}
				})
			}, 240, 48)
			defer tt.Close()
			b.ReportAllocs()
			for b.Loop() {
				v.Set(v.Peek() + 1)
				tt.Advance(time.Millisecond * 16)
			}
		})
	}
}
