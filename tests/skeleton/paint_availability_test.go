package skeleton_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/skeleton"
)

func TestPlaceholderPaintAvailability(t *testing.T) {
	for _, kind := range []string{"block-pulse", "circle-shimmer", "paragraph-shimmer"} {
		t.Run(kind, func(t *testing.T) {
			paused := ui.NewSignal("")
			left := ui.NewSignal(float32(0))
			top := ui.NewSignal(float32(0))
			const clipW, clipH = 160, 64

			build := func() ui.Element {
				st := skeleton.Style{Animation: skeleton.Shimmer}
				switch kind {
				case "block-pulse":
					return skeleton.Block(skeleton.BlockOptions{
						Style:  skeleton.Style{Animation: skeleton.Pulse},
						Width:  80,
						Height: 16,
					})
				case "circle-shimmer":
					return skeleton.Circle(28, st)
				default:
					return skeleton.Paragraph(skeleton.ParagraphOptions{Style: st}).Style(s.Width(90))
				}
			}

			h := testkit.New(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: 5})
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					scroll := ui.ScrollView().Style(s.Width(clipW), s.Height(clipH)).Scrollbars(false).Children(func() {
						el := build().Style(s.Position(s.Absolute), s.Left(left), s.Top(top))
						el.Disabled(func() bool { return paused.Get() == "chained" })
					})
					scroll.Disabled(func() bool {
						r := paused.Get()
						return r == "ancestor" || r == "late ancestor"
					})
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "ancestor", "chained", "late ancestor"} {
				paused.Set(reason)
				switch reason {
				case "inactive":
					h.SetWindowActive(false)
				case "hidden":
					h.SetWindowHidden(true)
				default:
					if reason == "past right" {
						left.Set(clipW + 2)
					} else if reason == "past bottom" {
						top.Set(clipH + 2)
					}
					h.Frame()
				}
				if skeletonScheduled(h) {
					t.Fatalf("%s: timers=%d animating=%t requested=%t", reason, h.Timers(), h.Animating(), h.FrameRequested())
				}
				before := h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted != before || h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: %d further paints, animating=%t requested=%t", reason, h.Stats().Painted-before, h.Animating(), h.FrameRequested())
				}
				paused.Set("")
				left.Set(0)
				top.Set(0)
				switch reason {
				case "inactive":
					h.SetWindowActive(true)
				case "hidden":
					h.SetWindowHidden(false)
				default:
					h.Frame()
				}
				if got, ok := h.NextTimer(); !ok || got != time.Second/5 || h.Timers() != 1 {
					t.Fatalf("%s: resumed timer count=%d delay=%v", reason, h.Timers(), got)
				}
				before = h.Stats().Painted
				h.Advance(250 * time.Millisecond)
				if h.Stats().Painted == before {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}
