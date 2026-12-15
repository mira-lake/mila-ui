package motion_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMotionZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	panelOpen := ui.NewSignal(false)
	swapLabel := ui.NewSignal("Queued")
	count := ui.NewSignal(12.0)
	blurText := ui.NewSignal("Summary line")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					motion.TextShimmer("Idle status", motion.TextShimmerOptions{
						Active: prop.False,
					}).Style(s.Width(180), s.Height(24)).Key("shimmer-idle")

					motion.TextSwap(swapLabel, motion.TextSwapOptions{}).Key("swap-idle")

					motion.NumericText(func() string {
						return fmt.Sprintf("%.0f items", count.Get())
					}, count, motion.NumericOptions{}).Key("numeric-idle")

					motion.BlurOutUp(blurText, motion.BlurOutUpOptions{}).Key("blur-idle")

					motion.PanelReveal(panelOpen, motion.PanelRevealOptions{}, func() {
						ui.Text("Revealed details")
					}).Key("panel-reveal-idle")
				})
			})
		})
	}, testkit.WithSize(440, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger transitions across primitives, settle, and re-verify zero idle repaints.
	panelOpen.Set(true)
	swapLabel.Set("Complete")
	count.Set(24.0)
	blurText.Set("Updated summary")
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Revealed details") || !h.HasText("Complete") {
		t.Fatalf("motion primitives did not settle to updated content: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestMotionContinuousShimmerReducedAndActiveCleanUnmount(t *testing.T) {
	t.Run("reduced-motion-zero-idle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(240), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					motion.TextShimmer("Analyzing workspace", motion.TextShimmerOptions{
						Active: prop.True,
					}).Style(s.Width(200), s.Height(28)).Key("shimmer-reduced")
				})
			})
		}, testkit.WithSize(280, 120), testkit.WithReduceMotion(true))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("active-unmount-stops-timers", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(240), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					motion.TextShimmer("Analyzing workspace", motion.TextShimmerOptions{
						Active: prop.True,
					}).Style(s.Width(200), s.Height(28)).Key("shimmer-active")
				})
			})
		}, testkit.WithSize(280, 120))

		// Step several frames so the active shimmer ticks, then verify clean unmount stops all timers/frames.
		h.SettleFrames(10)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
