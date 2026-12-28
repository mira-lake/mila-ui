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

func BenchmarkMotionFrame(b *testing.B) {
	b.Run("RTLLabel", func(b *testing.B) {
		prefix := strings.Repeat("مرحبا بالعالم ", 6)
		label := ui.NewSignal(prefix)
		tt := ui.NewTester(func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(1100)).Children(func() {
				motion.TextShimmer(label, motion.TextShimmerOptions{Active: prop.True, SingleLine: true})
			})
		}, 1120, 48)
		defer tt.Close()
		b.ReportAllocs()
		n := 0
		for b.Loop() {
			n++
			label.Set(prefix + strconv.Itoa(n))
			tt.Frame()
		}
	})
	b.Run("MovingRows", func(b *testing.B) {
		all := make([]int, 65)
		for i := range all {
			all[i] = i
		}
		items := ui.NewSignalFunc(all, nil)
		tt := ui.NewTester(func() {
			list := ui.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) { ui.Box().Style(s.Size(12)) }).RowHeight(16).Style(s.Size(s.Fill))
			motion.ApplyRowMotion(list, false)
		}, 120, 1080)
		defer tt.Close()
		b.ReportAllocs()
		for b.Loop() {
			if !tt.Animating() {
				b.StopTimer()
				if len(items.Peek()) == len(all) {
					items.Set(all[1:])
				} else {
					items.Set(all)
				}
				tt.Frame()
				b.StartTimer()
			}
			tt.Advance(time.Millisecond)
		}
	})
	b.Run("Panel", func(b *testing.B) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Row().Style(s.Size(s.Fill)).Children(func() {
				motion.PanelReveal(open, motion.PanelRevealOptions{Size: 100, DisableBlur: true}, func() { ui.Text("Panel") })
			})
		}, 220, 80)
		defer tt.Close()
		before := tt.Stats()
		b.ReportAllocs()
		for b.Loop() {
			if !tt.Animating() {
				open.Set(!open.Peek())
			}
			tt.Advance(time.Millisecond)
		}
		b.ReportMetric(float64(tt.Stats().Bindings-before.Bindings)/float64(b.N), "bindings/op")
	})
}

func BenchmarkAsyncBlurSuppressed(b *testing.B) {
	var src *ui.AsyncSource[string]
	generation := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(generation.Get, func(_ int) {
			input, supply := ui.NewAsyncSource[string]()
			src = supply
			motion.BlurOutUp(input, motion.BlurOutUpOptions{RevealOnMount: true})
		})
	}, 180, 60)
	defer tt.Close()
	b.ReportAllocs()
	var bindings int
	for b.Loop() {
		b.StopTimer()
		tt.SetReduceMotion(false)
		generation.Set(generation.Peek() + 1)
		tt.Frame()
		tt.SetReduceMotion(true)
		tt.Frame()
		before := tt.Stats().Bindings
		b.StartTimer()
		src.Resolve("Ready")
		tt.Frame()
		bindings += tt.Stats().Bindings - before
	}
	b.ReportMetric(float64(bindings)/float64(b.N), "bindings/op")
}
