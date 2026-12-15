package menubar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuBarZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	openID := ui.NewSignal("")
	checked := ui.NewSignal(false)
	menus := ui.NewSignalFunc(barMenus(checked), nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				menubar.MenuBar(openID, menus, menubar.Options{
					Label:    prop.Str("Application menu"),
					OnAction: func(string) {},
				}).Key("menubar-idle")
			})
		})
	}, testkit.WithSize(600, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the File menu, switch to Edit menu, verify visible and settled with zero idle repaints, then unmount while open.
	h.MustClick("File")
	testkit.Settle(t, h, 120)
	if openID.Peek() != "file" || !h.HasText("New file") {
		t.Fatalf("MenuBar File menu did not open: openID=%q", openID.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	openID.Set("edit")
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Show toolbar") {
		t.Fatal("MenuBar did not switch to Edit menu")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
