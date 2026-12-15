package surface_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestSurfaceZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("BannerDialogAndDrawer", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		dialogOpen := ui.NewSignal(false)
		drawerOpen := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						surface.Banner(surface.BannerOptions{
							Tone:    func() surface.BannerTone { return surface.BannerInfo },
							Title:   prop.Str("System notice"),
							Message: prop.Str("Background checks completed."),
						}).Key("surface-banner-idle")

						surface.Card(surface.CardInfo).Children(func() {
							ui.Text("Card body")
						}).Key("surface-card-idle")

						surface.Dialog(dialogOpen, surface.DialogOptions{
							Title:       prop.Str("Confirm action"),
							Description: prop.Str("Review details before proceeding."),
						}, func() {
							ui.Text("Dialog content")
						}, func() {
							ui.Button("Close dialog").OnClick(func() { dialogOpen.Set(false) })
						}, nil)

						surface.Drawer(drawerOpen, surface.DrawerOptions{
							Title: prop.Str("Inspector"),
							Side:  surface.DrawerRight,
						}, func() {
							ui.Text("Drawer body")
						}, func() {
							ui.Button("Done").OnClick(func() { drawerOpen.Set(false) })
						}, nil)
					})
				})
			})
		}, testkit.WithSize(760, 520))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open Dialog, settle, verify zero idle repaints while open, then close and re-verify.
		dialogOpen.Set(true)
		h.Frame()
		testkit.Settle(t, h, 120)
		if !h.HasText("Dialog content") {
			t.Fatal("Dialog did not open")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)

		dialogOpen.Set(false)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Open Drawer, settle, verify zero idle repaints while open, then unmount while open.
		drawerOpen.Set(true)
		h.Frame()
		testkit.Settle(t, h, 120)
		if !h.HasText("Drawer body") {
			t.Fatal("Drawer did not open")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("PopoverOpenCleanUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
				ui.Show(mounted, func() {
					anchor := ui.Button("Details").OnClick(func() { open.Set(!open.Peek()) }).Key("popover-anchor-idle")
					surface.Popover(anchor, open, func() {
						ui.Column().Style(s.Gap(8)).Children(func() {
							ui.Text("Popover details")
							ui.Button("Popover action")
						})
					})
				})
			})
		}, testkit.WithSize(420, 320))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		h.MustClick("Details")
		testkit.Settle(t, h, 120)
		if !open.Peek() || !h.HasText("Popover details") {
			t.Fatal("Popover did not open")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}
