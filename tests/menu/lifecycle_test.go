package menu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func TestDropdownMenuRecoversFocusAfterSubmenuDisabled(t *testing.T) {
	open, disabled := false, false
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		groups := []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
			{ID: "projects", Label: "Projects", Children: []menu.MenuGroup{{ID: "destinations", Items: []menu.Entry{{ID: "one", Label: "Project One"}}}}, Disabled: disabled},
			{ID: "refresh", Label: "Refresh"},
		}}}
		menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Actions", OnAction: func(id string) { selected = id }})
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
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "general", Items: []menu.Entry{
			{ID: "new", Label: "New"},
			{ID: "export", Label: "Export"},
		}}}, menu.Options{Label: "Actions", Hover: true, OnAction: func(id string) { selected = id }})
	}, 500, 320)
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(trigger.X+trigger.W/2, trigger.Y+trigger.H/2)
	tt.Advance(161 * time.Millisecond)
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
			{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) {}},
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
	if !state.ContextOpen || state.ArmedID() != "delete" {
		t.Fatal("context menu did not arm confirmation")
	}
	targetKey = "replacement"
	if change == "remove" {
		targetKey = ""
	}
	tt.Frame()
	if state.ContextOpen || state.ArmedID() != "" {
		t.Fatalf("changed context host retained its confirmation: open=%t armed=%q", state.ContextOpen, state.ArmedID())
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
					{ID: "move", Label: "Move to another project", OnInvoke: func(id string) { selected = id }},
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

func TestDropdownMenuCanStartOpen(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions"})
	}, 500, 320)
	if !open || !tt.HasText("Open") {
		t.Fatal("dropdown closed before the trigger's first layout")
	}
}

func TestDropdownMenuRetiresOpenOnUnavailableAnchor(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled", "unmount", "owner"} {
		t.Run(interrupt, func(t *testing.T) {
			open, replacement := false, false
			owner := &open
			hidden, disabled, mounted := false, false, true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Hidden(hidden).Disabled(disabled).Children(func() {
					if mounted {
						menu.DropdownMenu(c, owner, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
							{ID: "copy", Label: "Copy"},
						}}}, menu.Options{Label: "Actions", OnAction: func(string) {}})
					}
				})
			}, 500, 320)
			menuClick(t, tt, "Actions")
			if !open || !tt.HasText("Copy") {
				t.Fatal("dropdown did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden = true
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled = true
				tt.Frame()
			case "unmount":
				mounted = false
				tt.Frame()
			case "owner":
				owner = &replacement
				tt.Frame()
			}
			if open || tt.HasText("Copy") {
				t.Fatalf("interrupted opening retained: open=%t panel=%t", open, tt.HasText("Copy"))
			}
			hidden, disabled, mounted = false, false, true
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.HasText("Copy") {
				t.Fatal("dismissed dropdown reappeared")
			}
			menuClick(t, tt, "Actions")
			if !*owner || !tt.HasText("Copy") {
				t.Fatal("fresh opening did not recover")
			}
		})
	}
}

func TestDropdownMenuDisableCancelsHoverUntilFreshEntry(t *testing.T) {
	open, disabled := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
			{ID: "copy", Label: "Copy"},
		}}}, menu.Options{Label: "Actions", Hover: true, Trigger: button.Options{Style: button.Style{Disabled: disabled}}, OnAction: func(string) {}})
	}, 500, 320)
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	x, y := trigger.X+trigger.W/2, trigger.Y+trigger.H/2
	tt.Move(x, y)
	tt.Advance(80 * time.Millisecond)
	disabled = true
	tt.Frame()
	disabled = false
	tt.Frame()
	tt.Advance(time.Second)
	if open || tt.FramePending() {
		t.Fatal("stationary pointer restarted a canceled hover entry")
	}
	tt.Move(490, 310)
	tt.Move(x, y)
	tt.Advance(161 * time.Millisecond)
	if !open {
		t.Fatal("fresh pointer entry did not open")
	}
}

func TestContextMenuRetiresOpenWhenBindingEnds(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled", "unmount", "target"} {
		t.Run(interrupt, func(t *testing.T) {
			open, hidden, disabled, mounted := false, false, false, true
			key := "first"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Hidden(hidden).Disabled(disabled).Children(func() {
					c.Key(key)
					target := ui.Button(c, "Target")
					if mounted {
						c.Key("menu")
						menu.ContextMenu(c, target, &open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
							{ID: "copy", Label: "Copy"},
						}}}, menu.ContextMenuOptions{Label: "Context", OnAction: func(string) {}})
					}
				})
			}, 500, 320)
			if err := tt.RightClick("Target"); err != nil {
				t.Fatal(err)
			}
			if !open || !tt.HasText("Copy") {
				t.Fatal("context menu did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden = true
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled = true
				tt.Frame()
			case "unmount":
				mounted = false
				tt.Frame()
			case "target":
				key = "second"
				tt.Frame()
			}
			if open || tt.HasText("Copy") {
				t.Fatalf("interrupted context kept opening: open=%t panel=%t", open, tt.HasText("Copy"))
			}
			hidden, disabled, mounted = false, false, true
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "Target")
			tt.Key(ui.Shift, ui.KeyF10)
			if !open || !tt.HasText("Copy") {
				t.Fatal("fresh keyboard opening did not recover")
			}
		})
	}
}

func TestActionMenuDropsConfirmationWhenActionChanges(t *testing.T) {
	for _, change := range []string{"removed", "disabled", "callback removed", "hold", "submenu"} {
		t.Run(change, func(t *testing.T) {
			state := menu.ActionMenuState{}
			calls := 0
			item := menu.ActionItem{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}
			actions := []menu.ActionItem{item}
			tt := ui.NewTester(func(c *ui.Context) {
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{
					ObjectID: "original", TriggerLabel: "Actions", CancelLabel: "Cancel", Actions: actions,
				}, ui.Element{})
			}, 500, 320)
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Delete")
			if state.ArmedID() != "delete" {
				t.Fatal("confirmation did not arm")
			}
			switch change {
			case "removed":
				actions = nil
			case "disabled":
				actions[0].Disabled = true
			case "callback removed":
				actions[0].OnInvoke = nil
			case "hold":
				actions[0].HoldDuration = time.Second
			case "submenu":
				actions[0].Children = []menu.ActionItem{{ID: "child", Label: "Child"}}
			}
			tt.Frame()
			if !state.Open || state.ArmedID() != "" || tt.HasText("Cancel") {
				t.Fatalf("obsolete confirmation remained armed: open=%t armed=%q", state.Open, state.ArmedID())
			}
			actions = []menu.ActionItem{item}
			tt.Frame()
			menuClick(t, tt, "Delete")
			if state.ArmedID() != "delete" || calls != 0 {
				t.Fatalf("restored action did not require fresh confirmation: armed=%q calls=%d", state.ArmedID(), calls)
			}
			tt.Advance(time.Second)
			menuClick(t, tt, "Confirm delete")
			if calls != 1 {
				t.Fatalf("fresh confirmation invoked %d times", calls)
			}
		})
	}
}

func TestActionMenuRetiresOriginalOpening(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled", "unmount", "owner", "object"} {
		t.Run(interrupt, func(t *testing.T) {
			var first, second menu.ActionMenuState
			state := &first
			object := "first"
			hidden, disabled, mounted := false, false, true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Hidden(hidden).Disabled(disabled).Children(func() {
					if mounted {
						menu.ActionMenu(c, state, menu.ActionMenuOptions{
							ObjectID: object, TriggerLabel: "Actions", CancelLabel: "Cancel",
							Actions: []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) {}}},
						}, ui.Element{})
					}
				})
			}, 500, 320)
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Delete")
			if !first.Open || first.ArmedID() != "delete" {
				t.Fatal("opening did not arm")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden = true
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled = true
				tt.Frame()
			case "unmount":
				mounted = false
				tt.Frame()
			case "owner":
				state = &second
				tt.Frame()
			case "object":
				object = "second"
				tt.Frame()
			}
			if first.Open || first.ArmedID() != "" {
				t.Fatalf("original opening retained: open=%t armed=%q", first.Open, first.ArmedID())
			}
			hidden, disabled, mounted = false, false, true
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "Actions")
			if !state.Open || state.ArmedID() != "" || !tt.HasText("Delete") {
				t.Fatal("fresh opening did not recover")
			}
		})
	}
}

func TestDropdownMenuSameBuildRouteHideAtDwellDeadlineNeverOpens(t *testing.T) {
	open, hidden := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Hidden(hidden).Children(func() {
			menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
				{ID: "copy", Label: "Copy"},
			}}}, menu.Options{Label: "Actions", Hover: true, OnAction: func(string) {}})
		})
	}, 500, 320)

	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(trigger.X+trigger.W/2, trigger.Y+trigger.H/2)
	tt.Advance(150 * time.Millisecond)
	if open {
		t.Fatal("menu opened early before dwell deadline")
	}

	// Hide route right before the 160ms deadline matures.
	hidden = true
	tt.Advance(30 * time.Millisecond)
	if open || tt.HasText("Copy") || tt.FramePending() {
		t.Fatalf("same-build route hide at deadline opened menu: open=%v panel=%v pending=%v",
			open, tt.HasText("Copy"), tt.FramePending())
	}
}

func TestHoverMenuDwellSuppressedWhenKeyboardFocusMovesOutside(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Gap(16).Children(func() {
			ui.Button(c, "Before")
			ui.Button(c, "Middle")
			menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
				{ID: "copy", Label: "Copy"},
			}}}, menu.Options{Label: "Actions", Hover: true, OnAction: func(string) {}})
		})
	}, 520, 320)

	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tx, ty := trigger.X+trigger.W/2, trigger.Y+trigger.H/2

	// Case 1: Nothing focused initially -> hover trigger -> Tab to "Before" at 100ms.
	tt.Move(tx, ty)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatal("Tab did not focus preceding button")
	}
	tt.Advance(150 * time.Millisecond)
	if open || !tt.Focused("Before") {
		t.Fatalf("pending hover menu stole focus from outside keyboard navigation: open=%v beforeFocused=%v",
			open, tt.Focused("Before"))
	}

	// Case 2: Outside button already focused -> fresh hover -> Tab to "Middle" at 100ms.
	tt.Move(500, 300)
	tt.Move(tx, ty)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Middle") {
		t.Fatal("Tab did not move focus to Middle button")
	}
	tt.Advance(150 * time.Millisecond)
	if open || !tt.Focused("Middle") {
		t.Fatalf("pending hover menu stole focus after outside Tab switch: open=%v middleFocused=%v",
			open, tt.Focused("Middle"))
	}

	// Fresh pointer entry without keyboard interruption still opens normally.
	tt.Move(500, 300)
	tt.Move(tx, ty)
	tt.Advance(161 * time.Millisecond)
	if !open {
		t.Fatal("fresh pointer entry after suppression did not open hover menu")
	}
}
