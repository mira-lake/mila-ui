package skeleton_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/skeleton"
)

func TestSkeletonZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("StaticAndReducedMotionZeroIdle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		staticStyle := skeleton.Style{Animation: skeleton.Static}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					skeleton.Group("Loading summary", func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							skeleton.Circle(36, staticStyle)
							skeleton.Block(skeleton.BlockOptions{Style: staticStyle, Height: 48, Radius: 8})
							skeleton.Paragraph(skeleton.ParagraphOptions{Style: staticStyle, Lines: 3})
						})
					}).Key("skeleton-static-idle")
				})
			})
		}, testkit.WithSize(360, 260))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)

		// Animated Pulse and Shimmer under reduced motion must also settle with zero idle repaints.
		rmMounted := ui.NewSignal(true)
		hRM := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
				ui.Show(rmMounted, func() {
					skeleton.Group("Loading cards", func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							skeleton.Block(skeleton.BlockOptions{Style: skeleton.Style{Animation: skeleton.Pulse}, Height: 36})
							skeleton.Block(skeleton.BlockOptions{Style: skeleton.Style{Animation: skeleton.Shimmer}, Height: 36})
						})
					}).Key("skeleton-reduced-idle")
				})
			})
		}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))

		testkit.Settle(t, hRM, 120)
		testkit.AssertZeroIdleRepaints(t, hRM, 100)
		testkit.AssertCleanUnmount(t, hRM, rmMounted)
	})

	t.Run("ActivePulseAndShimmerCleanUnmount", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			anim skeleton.Animation
		}{
			{"Pulse", skeleton.Pulse},
			{"Shimmer", skeleton.Shimmer},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mounted := ui.NewSignal(true)
				st := skeleton.Style{Animation: tc.anim}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
						ui.Show(mounted, func() {
							skeleton.Group("Loading "+tc.name, func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
									skeleton.Circle(32, st)
									skeleton.Block(skeleton.BlockOptions{Style: st, Height: 40})
									skeleton.Paragraph(skeleton.ParagraphOptions{Style: st, Lines: 2})
								})
							}).Key("skeleton-active-" + tc.name)
						})
					})
				}, testkit.WithSize(360, 220))

				h.SettleFrames(10)
				testkit.AssertCleanUnmount(t, h, mounted)
			})
		}
	})
}
