package segmented_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

func TestSegmentedZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("overview")
	options := []segmented.SegmentOption{
		{ID: "overview", Label: "Overview"},
		{ID: "metrics", Label: "Metrics"},
		{ID: "logs", Label: "Logs"},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label: prop.Str("View mode"),
				}).Key("segmented-idle")
			})
		})
	}, testkit.WithSize(420, 120))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Click another segment to animate thumb glide, settle, and re-verify zero idle repaints.
	h.MustClick("Logs")
	testkit.Settle(t, h, 120)
	if selected.Peek() != "logs" {
		t.Fatalf("selected = %q, want logs", selected.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Start another glide and unmount mid-animation to verify clean teardown.
	h.MustClick("Overview")
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)

	// Open an integrated segment menu, verify zero idle repaints while open, and unmount while open.
	menuMounted := ui.NewSignal(true)
	menuSelected := ui.NewSignal("sort")
	menuOpen := ui.NewSignal(false)
	menuOpts := []segmented.SegmentOption{
		{ID: "all", Label: "All"},
		{
			ID:        "sort",
			Label:     "Sort",
			MenuOpen:  menuOpen,
			MenuLabel: "Sort order",
			RenderMenu: func(parts *ui.MenuParts) {
				parts.Popup(func(panel ui.Element) {
					panel.Label("Sort order")
					parts.Item().Label("Newest").Children(func() { ui.Text("Newest") })
					parts.Item().Label("Oldest").Children(func() { ui.Text("Oldest") })
				}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
			},
		},
	}

	hMenu := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			ui.Show(menuMounted, func() {
				segmented.Segmented(menuSelected, menuOpts, segmented.Options{
					Label: prop.Str("List controls"),
				}).Key("segmented-menu-idle")
			})
		})
	}, testkit.WithSize(420, 260))

	testkit.Settle(t, hMenu, 120)
	testkit.AssertZeroIdleRepaints(t, hMenu, 100)

	menuOpen.Set(true)
	hMenu.Frame()
	testkit.Settle(t, hMenu, 120)
	if !hMenu.HasText("Newest") {
		t.Fatal("Segmented menu did not open before idle/unmount check")
	}
	testkit.AssertZeroIdleRepaints(t, hMenu, 100)
	testkit.AssertCleanUnmount(t, hMenu, menuMounted)
}
