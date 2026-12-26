package sidebar_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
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

func TestSidebarAccordionHeightAndChevronSyncWithReducedMotion(t *testing.T) {
	makeNodes := func() []sidebar.SidebarNode {
		return []sidebar.SidebarNode{
			{
				ID:       "release",
				Label:    "Release",
				Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: "prod", Label: "Production"},
					{ID: "stage", Label: "Staging"},
					{ID: "canary", Label: "Canary"},
				},
			},
			{
				ID:       "integration",
				Label:    "Integration",
				Expanded: false,
				Children: []sidebar.SidebarNode{
					{ID: "webhooks", Label: "Webhooks"},
				},
			},
			{
				ID:       "alerts",
				Label:    "Alerts",
				Expanded: false,
				Children: []sidebar.SidebarNode{
					{ID: "rules", Label: "Rules"},
				},
			},
		}
	}

	t.Run("animated-motion-sync", func(t *testing.T) {
		nodes := makeNodes()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:      prop.Str("Navigation"),
				SelectedID: prop.Str("prod"),
				Accordion:  true,
			}).Style(style.Width(280), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 400), testkit.WithReduceMotion(false)).Tester

		integStart, ok := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !ok {
			t.Fatal("missing Integration row")
		}
		if err := tt.Click("Integration"); err != nil {
			t.Fatalf("click Integration: %v", err)
		}

		// Halfway through DisclosureReveal (200ms), height collapse must still be in
		// progress so Integration has moved smoothly partway up rather than snapping.
		half := motion.DisclosureReveal().Duration / 2
		tt.Advance(half)
		integMid, ok := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !ok {
			t.Fatal("missing mid-flight Integration row")
		}
		midAnimating := tt.Animating()

		// After settling past DisclosureReveal, Integration reaches its final Y and stops animating.
		tt.Advance(motion.DisclosureReveal().Duration + 100*time.Millisecond)
		integEnd, ok := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !ok {
			t.Fatal("missing settled Integration row")
		}
		if integEnd.Bounds.Y >= integStart.Bounds.Y-40 {
			t.Fatalf("Integration did not shift up after Release collapsed: start=%g end=%g", integStart.Bounds.Y, integEnd.Bounds.Y)
		}
		if !midAnimating || math.Abs(float64(integMid.Bounds.Y-integEnd.Bounds.Y)) < 4 || math.Abs(float64(integMid.Bounds.Y-integStart.Bounds.Y)) < 4 {
			t.Fatalf("accordion height did not animate in step with DisclosureReveal: startY=%g midY=%g endY=%g midAnimating=%v",
				integStart.Bounds.Y, integMid.Bounds.Y, integEnd.Bounds.Y, midAnimating)
		}
		if tt.Animating() {
			t.Fatal("accordion kept animating after DisclosureReveal completed")
		}
	})

	t.Run("reduced-motion-snaps", func(t *testing.T) {
		nodes := makeNodes()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:      prop.Str("Navigation"),
				SelectedID: prop.Str("prod"),
				Accordion:  true,
			}).Style(style.Width(280), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 400), testkit.WithReduceMotion(true)).Tester

		integStart, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if err := tt.Click("Integration"); err != nil {
			t.Fatalf("click Integration: %v", err)
		}
		integNow, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if integNow.Bounds.Y >= integStart.Bounds.Y-40 {
			t.Fatalf("reduced-motion accordion did not snap immediately: startY=%g nowY=%g", integStart.Bounds.Y, integNow.Bounds.Y)
		}
		if tt.Animating() {
			t.Fatal("reduced-motion accordion started an animation")
		}
	})
}
