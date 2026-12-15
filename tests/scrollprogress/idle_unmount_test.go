package scrollprogress_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
)

func TestScrollProgressZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	scroll := ui.NewScrollState()
	progress := ui.NewSignal(float32(0.25))

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Align(s.Center), s.Gap(12)).Children(func() {
						scrollprogress.Bar(scrollprogress.BarOptions{
							Progress: progress.Get,
							Scrub:    true,
						}).Key("scrollprogress-bar-idle")
						scrollprogress.Ring(scrollprogress.RingOptions{
							Progress: progress.Get,
							Label:    prop.Str("Reading progress"),
							OnClick:  func() {},
						}).Key("scrollprogress-ring-idle")
					})

					scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
						HideScrollbar: true,
						ShowRing:      true,
						Bar:           scrollprogress.BarOptions{Scrub: true},
						Ring:          scrollprogress.RingOptions{OnClick: func() { scroll.ScrollTo(0, 0) }},
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(1200), s.NoShrink(true)).Children(func() {
							ui.Text("Scrollable body")
						})
					}).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Key("scrollprogress-scroll-idle")
				})
			})
		})
	}, testkit.WithSize(420, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Scroll the container and update explicit progress; verify springs settle back to zero idle repaints.
	scroll.ScrollTo(0, 420)
	progress.Set(0.75)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger another retarget and unmount mid-spring to verify clean teardown.
	scroll.ScrollTo(0, 120)
	progress.Set(0.15)
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
}
