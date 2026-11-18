package menu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestDropdownMenuRecoversFocusAfterSubmenuDisabled(t *testing.T) {
	open, disabled := false, false
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		groups := []menu.MenuGroup{{ID: "root", Items: []menu.MenuEntry{
			{ID: "projects", Label: "Projects", Children: []menu.MenuGroup{{ID: "destinations", Items: []menu.MenuEntry{{ID: "one", Label: "Project One"}}}}, Disabled: disabled},
			{ID: "refresh", Label: "Refresh"},
		}}}
		menu.DropdownMenu(c, &open, groups, menu.MenuOptions{Label: "Actions", OnAction: func(id string) { selected = id }})
	}, 660, 400)
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Projects") || selected != "" {
		t.Fatal("opening the submenu should focus it without choosing an action")
	}
	disabled = true
	tt.Frame()
	if !open || tt.HasText("Project One") || !tt.Focused("Actions") {
		t.Fatalf("lost root panel focus after disabling submenu: open=%t child=%t", open, tt.HasText("Project One"))
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if open || selected != "refresh" || !menuAccess(t, tt, ui.RoleMenuButton, "Actions").Focused {
		t.Fatalf("remaining action did not dispatch and return focus: open=%t action=%q", open, selected)
	}
}

func TestHoverMenuTypeaheadRetainsKeyboardSession(t *testing.T) {
	open := false
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "general", Items: []menu.MenuEntry{
			{ID: "new", Label: "New"},
			{ID: "export", Label: "Export"},
		}}}, menu.MenuOptions{Label: "Actions", Hover: true, OnAction: func(id string) { selected = id }})
	}, 500, 320)
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(trigger.X+trigger.W/2, trigger.Y+trigger.H/2)
	tt.Advance(121 * time.Millisecond)
	if !open {
		t.Fatal("hover did not open the menu")
	}
	tt.Key(0, ui.KeyE)
	tt.Move(490, 310)
	tt.Advance(300 * time.Millisecond)
	if !open {
		t.Fatal("pointer leave dismissed an active keyboard typeahead session")
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "export" || open {
		t.Fatalf("typeahead selection failed: open=%t action=%q", open, selected)
	}
}

func TestActionMenuContextHostChangeResetsConfirmation(t *testing.T) {
	for _, change := range []string{"remove", "replace"} {
		t.Run(change, func(t *testing.T) { testContextHostChange(t, change) })
	}
}

func testContextHostChange(t *testing.T, change string) {
	state := menu.ActionMenuState{}
	targetKey := "first"
	tt := ui.NewTester(func(c *ui.Context) {
		options := menu.ActionMenuOptions{ObjectID: "original", TriggerLabel: "Actions", CancelLabel: "Cancel", Actions: []menu.ActionItem{
			{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", Invoke: func(string) {}},
		}}
		var target ui.Element
		if targetKey != "" {
			c.Key(targetKey)
			target = ui.Button(c, "Original")
		}
		c.Key("actions")
		menu.ActionMenu(c, &state, options, target)
	}, 500, 320)
	if err := tt.RightClick("Original"); err != nil {
		t.Fatal(err)
	}
	menuClick(t, tt, "Delete")
	if !state.ContextOpen || state.Armed != "delete" {
		t.Fatal("context menu did not arm confirmation")
	}
	targetKey = "replacement"
	if change == "remove" {
		targetKey = ""
	}
	tt.Frame()
	if state.ContextOpen || state.Armed != "" {
		t.Fatalf("changed context host retained its confirmation: open=%t armed=%q", state.ContextOpen, state.Armed)
	}
	targetKey = "replacement"
	tt.Frame()
	if tt.HasText("Confirm delete") || state.ContextOpen {
		t.Fatal("reinstating target resurrected the previous confirmation")
	}
	menuClick(t, tt, "Original")
	tt.Key(ui.Shift, ui.KeyF10)
	if !state.ContextOpen || tt.HasText("Confirm delete") {
		t.Fatal("a fresh context opening should start unarmed")
	}
	tt.Key(0, ui.KeyEscape)
	if state.ContextOpen || !tt.Focused("Original") {
		t.Fatal("dismissal did not restore focus to the new opener")
	}
}

func TestActionMenuSubmenuFitsOverlappingWindow(t *testing.T) {
	state := menu.ActionMenuState{}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20, 115).Children(func() {
			menu.ActionMenu(c, &state, menu.ActionMenuOptions{ObjectID: "original", TriggerLabel: "Actions", Actions: []menu.ActionItem{
				{ID: "projects", Label: "Projects", Children: []menu.ActionItem{
					{ID: "move", Label: "Move to another project", Invoke: func(id string) { selected = id }},
				}},
			}}, ui.Element{})
		})
	}, 390, 400)
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Projects")
	root := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	submenu := menuAccess(t, tt, ui.RoleMenu, "Projects").Bounds
	if submenu.X < 11.9 || submenu.X+submenu.W > 378.1 || submenu.W < root.W-.1 {
		t.Fatalf("submenu clipped at the edge: root=%+v child=%+v", root, submenu)
	}
	menuClick(t, tt, "Move to another project")
	if state.Open || selected != "original" || !menuAccess(t, tt, ui.RoleMenuButton, "Actions").Focused {
		t.Fatalf("submenu leaf did not dispatch and restore focus: open=%t action=%q", state.Open, selected)
	}
}
