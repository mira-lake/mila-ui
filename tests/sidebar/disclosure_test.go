package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

// hostChanges publishes edits to caller-owned slices on the window thread.
type hostChanges struct {
	window  *ui.Context
	changed *ui.Signal[struct{}]
}

func (h *hostChanges) track() {
	if h.changed == nil {
		h.window = ui.Current()
		h.changed = ui.NewSignal(struct{}{})
	}
	h.changed.Get()
}
func (h *hostChanges) refresh() { h.changed.Notify() }
func (h *hostChanges) publish() { h.window.Post(h.refresh) }

func TestSidebarBranchDisclosureOptionDoesNotChangeLeafActivation(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "items", Label: "Items", Selectable: true, Children: []sidebar.SidebarNode{{ID: "child", Label: "Child"}}},
	}
	calls := 0
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			SeparateBranchDisclosure: true, SelectedID: prop.Str("items"), OnSelect: func(string) { defer data.refresh(); calls++ },
		}).Style(style.Width(260)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("selectable branch did not notify on repeat activation: %d calls", calls)
	}
	nodes[0].Children = nil
	data.publish()
	tt.Frame()
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("branch-only repeat activation survived the change to a leaf: %d calls", calls)
	}
}

func TestSidebarDisabledRowActionDoesNotTrapTab(t *testing.T) {
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.Options{
			Label: prop.Str("Navigation"), SelectedID: prop.Str("item"),
			Trailing: func(_ string, row ui.Element) {
				sidebar.StyleRowAction(row, ui.Button("Unavailable action").Disabled(true), false)
			},
		}).Style(style.Width(260)).Style(style.Height(240))
		ui.Button("After sidebar")
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After sidebar") {
		t.Fatal("disabled trailing action intercepted Tab from the row")
	}
}

func TestSidebarTabRevealsActionAfterPointerLeavesFocusedRow(t *testing.T) {
	var actionFocused bool
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.Options{
			Label: prop.Str("Navigation"), SelectedID: prop.Str("item"),
			Trailing: func(_ string, row ui.Element) {
				action := sidebar.StyleRowAction(row, ui.Button("Item action"), false)
				action.OnFocus(func(in bool) { actionFocused = in })
			},
		}).Style(style.Width(260)).Style(style.Height(240))
		ui.Button("After sidebar")
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 290, Y: 320})
	tt.Key(0, ui.KeyTab)
	if !actionFocused {
		t.Fatal("Tab could not reveal the action after pointer exit")
	}
}
