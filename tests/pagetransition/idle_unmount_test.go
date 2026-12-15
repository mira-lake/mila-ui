package pagetransition_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
)

func TestPageTransitionZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	page := ui.NewSignal("overview")
	dir := ui.NewSignal(pagetransition.Forward)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				pagetransition.Region(page.Get, pagetransition.Options{
					Effect:    pagetransition.Slide,
					Direction: dir.Get,
				}, func(id string) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {
						ui.Text("Section: " + id)
						ui.Button("Action " + id)
					})
				}).Style(s.Grow(1)).Key("pagetransition-idle")
			})
		})
	}, testkit.WithSize(480, 320))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Navigate forward to a new page, settle transition, and verify zero idle repaints.
	page.Set("details")
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Section: details") {
		t.Fatal("PageTransition did not switch to target page")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger a reverse transition and unmount mid-flight to verify clean animation teardown.
	dir.Set(pagetransition.Back)
	page.Set("overview")
	h.SettleFrames(3)
	testkit.AssertCleanUnmount(t, h, mounted)
}
