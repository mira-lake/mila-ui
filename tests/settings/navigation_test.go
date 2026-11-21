package settings_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
)

func TestSubNavDynamicTabs(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"},
	}
	active := "a"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			OnChange: func(id string) { changes = append(changes, id) },
		}, func(id string) {
			ui.Button(c, "Inside "+id)
		})
		ui.Button(c, "Done")
	}, 480, 320)
	check := func(name string) {
		t.Helper()
		tab, ok := tt.AccessByRole(ui.RoleTab, name)
		if !ok || !tab.Focused || !tab.Selected || !slices.Equal(tab.Controls, []string{name}) {
			t.Fatalf("expected selected, focused tab %q linked to its panel; got %+v", name, tab)
		}
	}
	clickNode(t, tt, ui.RoleTab, "B")
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	check("B")
	items[0].Disabled = true
	tt.Frame()
	check("A")
	tt.Key(0, ui.KeyEnd)
	check("C")
	items = items[:2]
	tt.Frame()
	check("A")
	items[1].Disabled = true
	tt.Frame()
	for _, item := range items {
		tab, ok := tt.AccessByRole(ui.RoleTab, item.Label)
		if !ok || tab.Focused || tab.Selected || !tab.Disabled {
			t.Fatalf("all-disabled list retained an active tab: %+v", tab)
		}
	}
	if tt.HasText("Inside a") || tt.HasText("Inside b") {
		t.Fatal("all-disabled tablist still built a panel body")
	}
	tt.Key(0, ui.KeyTab)
	if done, _ := tt.AccessByRole(ui.RoleButton, "Done"); !done.Focused {
		t.Fatal("Tab did not leave the disabled list")
	}
	items = nil
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("empty tablist kept requesting frames")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, ""); ok || !slices.Equal(changes, []string{"b", "c"}) {
		t.Fatalf("empty tablist or callbacks after host updates: tab=%v changes=%v", ok, changes)
	}
}

func TestBoundedSubNavResizeAndIndependentScroll(t *testing.T) {
	var scroll ui.ScrollState
	items := make([]settings.SubNavItem, 16)
	for i := range items {
		label := fmt.Sprintf("Category %02d", i)
		items[i] = settings.SubNavItem{ID: label, Label: label}
	}
	width := float32(820)
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Width(width).Height(280).Children(func() {
			settings.SubNavLayout(c, nil, items, settings.SubNavOptions{
				Label: "Categories", FillHeight: true, Scroll: &scroll,
			}, func(id string) {
				ui.Box(c).Height(760).Shrink(0).Label("Options")
			})
		})
	}, 860, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	clickNode(t, tt, ui.RoleTab, items[0].Label)
	panel, _ := tt.AccessByRole(ui.RoleRegion, items[0].Label)
	tt.Wheel(panel.Bounds.X+20, panel.Bounds.Y+20, 0, 120)
	offset := scroll.Y
	if offset <= 0 {
		t.Fatal("wheel did not scroll the panel")
	}
	width = 280
	tt.Frame()
	list, _ := tt.AccessByRole(ui.RoleTabList, "Categories")
	tab, _ := tt.AccessByRole(ui.RoleTab, items[0].Label)
	panel, _ = tt.AccessByRole(ui.RoleRegion, items[0].Label)
	if !list.Horizontal || !tab.Focused || panel.Bounds.H < 32 || panel.Bounds.Y+panel.Bounds.H > 281 {
		t.Fatalf("resized list horizontal=%v focused=%v panel=%+v", list.Horizontal, tab.Focused, panel.Bounds)
	}
	tt.Wheel(tab.Bounds.X+10, tab.Bounds.Y+10, 0, 128)
	after, _ := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if (after.Bounds.Y >= tab.Bounds.Y && !after.Offscreen) || scroll.Y != offset {
		t.Fatalf("nav wheel did not independently scroll: tab %v -> %v, panel %.1f -> %.1f", tab.Bounds, after.Bounds, offset, scroll.Y)
	}
	tt.Key(0, ui.KeyEnd)
	last, ok := tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !ok || !last.Focused || last.Offscreen || last.Bounds.H < 1 || last.Bounds.Y < 0 || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("last tab inaccessible from the keyboard: %+v", last)
	}
	width = 160
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	if !last.Focused || last.Offscreen || last.Bounds.Y >= panel.Bounds.Y {
		t.Fatalf("narrower wrapping hid the focused tab: %+v", last)
	}
	width = 820
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTab, items[len(items)-1].Label)
	list, _ = tt.AccessByRole(ui.RoleTabList, "Categories")
	if !list.Vertical || !last.Focused || last.Offscreen || last.Bounds.Y >= 280 {
		t.Fatalf("restored rail vertical=%v, last tab %+v", list.Vertical, last)
	}
	// The focused ID is now at the opposite end of the scrollable rail.
	items[0], items[len(items)-1] = items[len(items)-1], items[0]
	tt.Frame()
	moved, ok := tt.AccessByRole(ui.RoleTab, items[0].Label)
	if tt.FramePending() {
		t.Fatal("bounded navigation did not settle after layout")
	}
	if !ok || !moved.Focused || !moved.Selected || moved.Bounds.H < 1 || moved.Bounds.Y < 0 || moved.Bounds.Y >= 280 {
		t.Fatalf("reordered tab is outside the rail: %+v", moved)
	}
}

func TestSubNavRevealsHostSelectionInBoundedRail(t *testing.T) {
	items := make([]settings.SubNavItem, 12)
	for i := range items {
		label := fmt.Sprintf("Page %02d", i)
		items[i] = settings.SubNavItem{ID: label, Label: label}
	}
	active := items[0].ID
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Button(c, "Change page").OnClick(func() { active = items[len(items)-1].ID })
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			Orientation: settings.SubNavVertical, ViewportHeight: 180,
		}, func(id string) { ui.Text(c, "Options for "+id) })
	}, 620, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := tt.Click("Change page"); err != nil {
		t.Fatal(err)
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, active)
	if !ok || !tab.Selected || tab.Offscreen || tab.Bounds.H == 0 || tab.Bounds.Y >= 210 {
		t.Fatalf("host-selected tab should scroll into view: %+v", tab)
	}
	if !tt.Focused("Change page") {
		t.Fatal("revealing the selected tab stole focus from the host control")
	}
}

func TestSubNavCanSelectDisplayedFallback(t *testing.T) {
	items := []settings.SubNavItem{{ID: "available", Label: "Available"}, {ID: "removed", Label: "Unavailable", Disabled: true}}
	active := "removed"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		settings.SubNavLayout(c, &active, items, settings.SubNavOptions{
			OnChange: func(id string) { changes = append(changes, id) },
		}, func(id string) { ui.Text(c, "Options for "+id) })
	}, 480, 300)
	if active != "removed" || !tt.HasText("Options for available") {
		t.Fatalf("fallback display should leave caller selection alone: active=%q", active)
	}
	clickNode(t, tt, ui.RoleTab, "Available")
	if active != "available" || !slices.Equal(changes, []string{"available"}) {
		t.Fatalf("explicitly selecting the displayed fallback: active=%q, changes=%v", active, changes)
	}
	items[1].Disabled = false
	tt.Frame()
	if !tt.HasText("Options for available") {
		t.Fatal("re-enabling the previous tab unexpectedly changed the displayed selection")
	}
}

func TestForcedSubNavRailLeavesRoomForNarrowPanel(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(112).Children(func() {
			settings.SubNavLayout(c, nil, []settings.SubNavItem{{ID: "a", Label: "Appearance"}},
				settings.SubNavOptions{Orientation: settings.SubNavVertical, ViewportHeight: 180},
				func(string) { ui.Box(c).FillWidth().Height(20).Label("Panel content") })
		})
	}, 300, 250)
	panel, ok := tt.AccessByRole(ui.RoleRegion, "Appearance")
	if !ok || panel.Bounds.W < 30 || panel.Bounds.X+panel.Bounds.W > 112.5 {
		t.Fatalf("forced rail squeezed the panel outside its container: %+v", panel)
	}
}
