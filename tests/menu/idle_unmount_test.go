package menu_test

import (
	"runtime"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	open := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	groups := []menu.MenuGroup{
		{
			ID:    "file",
			Label: "File",
			Items: []menu.Entry{
				{ID: "open", Label: "Open", Icon: icons.FolderOpen()},
				{ID: "pin", Label: "Keep pinned", Checked: checked, KeepOpen: true},
			},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Height(360), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				menu.DropdownMenu(open, groups, menu.Options{
					Label:    prop.Str("File menu"),
					OnAction: func(string) {},
				}).Key("dropdown-idle")
			})
		})
	}, testkit.WithSize(480, 400))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the dropdown menu, toggle a keep-open checkbox item, settle, and verify zero idle repaints.
	h.MustClick("File menu")
	testkit.Settle(t, h, 120)
	if !open.Peek() || !h.HasText("Keep pinned") {
		t.Fatalf("DropdownMenu did not open: open=%t texts=%v", open.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Keep pinned")
	testkit.Settle(t, h, 120)
	if !checked.Peek() || !open.Peek() {
		t.Fatalf("keep-open item toggle failed: checked=%t open=%t", checked.Peek(), open.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount while the menu popup is open.
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestActionMenuZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := menu.NewActionMenuState()
	t.Cleanup(st.Dismiss)

	actions := []menu.ActionItem{
		{ID: "rename", Label: "Rename", Section: 0, Icon: icons.Pencil(), OnInvoke: func(string) {}},
		{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", Section: 2, Danger: true, OnInvoke: func(string) {}},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Height(360), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				menu.ActionMenu(st, menu.ActionMenuOptions{
					ObjectID:     prop.Str("item-1"),
					Title:        prop.Str("Workspace item"),
					TriggerLabel: prop.Str("Item actions"),
					CancelLabel:  prop.Str("Cancel"),
					Actions:      func() []menu.ActionItem { return actions },
				}, ui.Element{}).Key("action-menu-idle")
			})
		})
	}, testkit.WithSize(480, 400))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Item actions")
	testkit.Settle(t, h, 120)
	if !st.IsOpen() || !h.HasText("Rename") {
		t.Fatalf("ActionMenu did not open: open=%t texts=%v", st.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Arm a destructive confirmation, settle, verify zero idle repaints, then unmount while open.
	h.MustClick("Delete")
	testkit.Settle(t, h, 120)
	if st.ArmedID() != "delete" {
		t.Fatalf("ActionMenu armed ID = %q, want delete", st.ArmedID())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}

func TestMenuClosedReleasesGroupSnapshot(t *testing.T) {
	groups := ui.NewSignalFunc([]menu.MenuGroup(nil), nil)
	ref := func() weak.Pointer[[4096]byte] {
		data := new([4096]byte)
		groups.Set([]menu.MenuGroup{{ID: "group", ActionLabel: "Use", OnAction: func() { data[0]++ }, Items: []menu.Entry{{ID: "one", Label: "First"}}}})
		return weak.Make(data)
	}()
	tt := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(false), groups.Get, menu.Options{Label: prop.Str("Options")})
	}).Tester
	menuClick(t, tt, "Options")
	if !tt.HasText("First") {
		t.Fatal("group missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	groups.Set(nil)
	tt.Frame()
	for range 3 {
		runtime.GC()
	}
	if ref.Value() != nil {
		t.Fatal("closed menu retained previous group callback")
	}
	runtime.KeepAlive(tt)
}
