package menu_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDropdownMenuRecoversFocusAfterSubmenuDisabled(t *testing.T) {
	open := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	selected := ""
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, func() []menu.MenuGroup {
			return []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
				{ID: "projects", Label: "Projects", Children: []menu.MenuGroup{{ID: "destinations", Items: []menu.Entry{{ID: "one", Label: "Project One"}}}}, Disabled: disabled.Get()},
				{ID: "refresh", Label: "Refresh"},
			}}}
		}, menu.Options{Label: prop.Str("Actions"), OnAction: func(id string) { selected = id }})
	}, testkit.WithSize(660, 400))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Project One") || selected != "" {
		t.Fatal("opening the submenu should focus its first item without choosing an action")
	}
	disabled.Set(true)
	tt.Frame()
	if !open.Peek() || tt.HasText("Project One") || !tt.Focused("Actions") {
		t.Fatalf("lost root panel focus after disabling submenu: open=%t child=%t", open.Peek(), tt.HasText("Project One"))
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || selected != "refresh" || !menuAccess(t, tt, ui.RoleMenuButton, "Actions").Focused {
		t.Fatalf("remaining action did not dispatch and return focus: open=%t action=%q", open.Peek(), selected)
	}
}

func TestHoverMenuRetainsKeyboardSession(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
		want string
	}{
		{"typeahead", ui.KeyE, "export"}, {"page down", ui.KeyPageDown, "export"}, {"page up", ui.KeyPageUp, "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			selected := ""
			h := testkit.New(t, func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "general", Items: []menu.Entry{
					{ID: "new", Label: "New"},
					{ID: "export", Label: "Export"},
				}}}, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(id string) { selected = id }})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
			tt.MoveTo(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
			tt.Advance(161 * time.Millisecond)
			if !open.Peek() {
				t.Fatal("hover did not open the menu")
			}
			tt.Key(0, tc.key)
			tt.MoveTo(ui.Point{X: 490, Y: 310})
			tt.Advance(300 * time.Millisecond)
			if !open.Peek() {
				t.Fatal("pointer leave dismissed an active keyboard session")
			}
			tt.Key(0, ui.KeyEnter)
			if selected != tc.want || open.Peek() {
				t.Fatalf("keyboard selection failed: open=%t action=%q", open.Peek(), selected)
			}
		})
	}
}

func TestActionMenuContextHostChangeResetsConfirmation(t *testing.T) {
	for _, change := range []string{"remove", "replace"} {
		t.Run(change, func(t *testing.T) { testContextHostChange(t, change) })
	}
}

func testContextHostChange(t *testing.T, change string) {
	state := menu.NewActionMenuState()
	targetKey := ui.NewSignal("first")

	h := testkit.New(t, func() {
		options := menu.ActionMenuOptions{
			ObjectID:     prop.Str("original"),
			TriggerLabel: prop.Str("Actions"),
			CancelLabel:  prop.Str("Cancel"),
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{
					{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) {}},
				}
			},
		}
		ui.DynamicOn(targetKey.Get, func(k string) {
			var el ui.Element
			if k != "" {
				el = ui.Button("Original")
			}
			menu.ActionMenu(state, options, el)
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	if err := tt.RightClick("Original"); err != nil {
		t.Fatal(err)
	}
	menuClick(t, tt, "Delete")
	if !state.IsContextOpen() || state.ArmedID() != "delete" {
		t.Fatal("context menu did not arm confirmation")
	}
	if change == "remove" {
		targetKey.Set("")
	} else {
		targetKey.Set("replacement")
	}
	tt.Frame()
	if state.IsContextOpen() || state.ArmedID() != "" {
		t.Fatalf("changed context host retained its confirmation: open=%t armed=%q", state.IsContextOpen(), state.ArmedID())
	}
	targetKey.Set("replacement")
	tt.Frame()
	if tt.HasText("Confirm delete") || state.IsContextOpen() {
		t.Fatal("reinstating target resurrected the previous confirmation")
	}
	menuClick(t, tt, "Original")
	tt.Key(ui.Shift, ui.KeyF10)
	if !state.IsContextOpen() || tt.HasText("Confirm delete") {
		t.Fatal("a fresh context opening should start unarmed")
	}
	tt.Key(0, ui.KeyEscape)
	if state.IsContextOpen() || !tt.Focused("Original") {
		t.Fatal("dismissal did not restore focus to the new opener")
	}
}

func TestActionMenuSubmenuFitsOverlappingWindow(t *testing.T) {
	state := menu.NewActionMenuState()
	selected := ""
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20, 115)).Children(func() {
			menu.ActionMenu(state, menu.ActionMenuOptions{ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
				return []menu.ActionItem{
					{ID: "projects", Label: "Projects", Children: []menu.ActionItem{
						{ID: "move", Label: "Move to another project", OnInvoke: func(id string) { selected = id }},
					}},
				}
			}}, ui.Element{})
		})
	}, testkit.WithSize(390, 400))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Projects")
	root := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	submenu := menuAccess(t, tt, ui.RoleMenu, "Projects").Bounds
	if submenu.X < 11.9 || submenu.X+submenu.W > 378.1 || submenu.W < root.W-.1 {
		t.Fatalf("submenu clipped at the edge: root=%+v child=%+v", root, submenu)
	}
	menuClick(t, tt, "Move to another project")
	if state.IsOpen() || selected != "original" || !menuAccess(t, tt, ui.RoleMenuButton, "Actions").Focused {
		t.Fatalf("submenu leaf did not dispatch and restore focus: open=%t action=%q", state.IsOpen(), selected)
	}
}

func TestDropdownMenuCanStartOpen(t *testing.T) {
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions")})
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	if !open.Peek() || !tt.HasText("Open") {
		t.Fatal("dropdown closed before the trigger's first layout")
	}
}

func TestDropdownMenuRetiresOpenOnUnavailableAnchor(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled", "unmount", "owner"} {
		t.Run(interrupt, func(t *testing.T) {
			open := ui.NewSignal(false)
			replacement := ui.NewSignal(false)
			owner := ui.NewSignal(open)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.Show(mounted, func() {
						ui.DynamicOn(owner.Get, func(op *ui.Signal[bool]) {
							menu.DropdownMenu(op, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
								{ID: "copy", Label: "Copy"},
							}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
						})
					})
				})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			if !open.Peek() || !tt.HasText("Copy") {
				t.Fatal("dropdown did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden.Set(true)
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled.Set(true)
				h.SettleFrames(2)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			case "owner":
				owner.Set(replacement)
				tt.Frame()
			}
			if open.Peek() || tt.HasText("Copy") {
				t.Fatalf("interrupted opening retained: open=%t panel=%t", open.Peek(), tt.HasText("Copy"))
			}
			hidden.Set(false)
			disabled.Set(false)
			mounted.Set(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			if tt.HasText("Copy") {
				t.Fatal("dismissed dropdown reappeared")
			}
			menuClick(t, tt, "Actions")
			if !owner.Peek().Peek() || !tt.HasText("Copy") {
				t.Fatal("fresh opening did not recover")
			}
		})
	}
}

func TestDropdownMenuDisableCancelsHoverUntilFreshEntry(t *testing.T) {
	open := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
			{ID: "copy", Label: "Copy"},
		}}}, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}}).Disabled(disabled.Get)
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	pt := ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2}
	tt.MoveTo(pt)
	tt.Advance(80 * time.Millisecond)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if open.Peek() || tt.FrameRequested() || tt.Animating() {
		t.Fatal("stationary pointer restarted a canceled hover entry")
	}
	tt.MoveTo(ui.Point{X: 490, Y: 310})
	tt.MoveTo(pt)
	tt.Advance(161 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("fresh pointer entry did not open")
	}
}

func TestContextMenuRetiresOpenWhenBindingEnds(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "disabled", "unmount", "target"} {
		t.Run(interrupt, func(t *testing.T) {
			open := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			key := ui.NewSignal("first")

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.DynamicOn(key.Get, func(_ string) {
						target := ui.Button("Target")
						ui.Show(mounted, func() {
							menu.ContextMenu(target, open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
								{ID: "copy", Label: "Copy"},
							}}}, menu.ContextMenuOptions{Label: prop.Str("Context"), OnAction: func(string) {}})
						})
					})
				})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			if err := tt.RightClick("Target"); err != nil {
				t.Fatal(err)
			}
			if !open.Peek() || !tt.HasText("Copy") {
				t.Fatal("context menu did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden.Set(true)
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled.Set(true)
				h.SettleFrames(2)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			case "target":
				key.Set("second")
				tt.Frame()
			}
			if open.Peek() || tt.HasText("Copy") {
				t.Fatalf("interrupted context kept opening: open=%t panel=%t", open.Peek(), tt.HasText("Copy"))
			}
			hidden.Set(false)
			disabled.Set(false)
			mounted.Set(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "Target")
			tt.Key(ui.Shift, ui.KeyF10)
			if !open.Peek() || !tt.HasText("Copy") {
				t.Fatal("fresh keyboard opening did not recover")
			}
		})
	}
}

func TestActionMenuDropsConfirmationWhenActionChanges(t *testing.T) {
	for _, change := range []string{"removed", "disabled", "callback removed", "hold", "submenu"} {
		t.Run(change, func(t *testing.T) {
			state := menu.NewActionMenuState()
			calls := 0
			item := menu.ActionItem{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}
			actions := ui.NewSignalFunc([]menu.ActionItem{item}, nil)
			h := testkit.New(t, func() {
				menu.ActionMenu(state, menu.ActionMenuOptions{
					ObjectID: prop.Str("original"), TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"), Actions: actions.Get,
				}, ui.Element{})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Delete")
			if state.ArmedID() != "delete" {
				t.Fatal("confirmation did not arm")
			}
			switch change {
			case "removed":
				actions.Set(nil)
			case "disabled":
				next := item
				next.Disabled = true
				actions.Set([]menu.ActionItem{next})
			case "callback removed":
				next := item
				next.OnInvoke = nil
				actions.Set([]menu.ActionItem{next})
			case "hold":
				next := item
				next.HoldDuration = time.Second
				actions.Set([]menu.ActionItem{next})
			case "submenu":
				next := item
				next.Children = []menu.ActionItem{{ID: "child", Label: "Child"}}
				actions.Set([]menu.ActionItem{next})
			}
			tt.Frame()
			if !state.IsOpen() || state.ArmedID() != "" || tt.HasText("Cancel") {
				t.Fatalf("obsolete confirmation remained armed: open=%t armed=%q", state.IsOpen(), state.ArmedID())
			}
			actions.Set([]menu.ActionItem{item})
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
			first := menu.NewActionMenuState()
			second := menu.NewActionMenuState()
			state := ui.NewSignal(first)
			object := ui.NewSignal("first")
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.Show(mounted, func() {
						ui.DynamicOn(state.Get, func(st *menu.ActionMenuState) {
							menu.ActionMenu(st, menu.ActionMenuOptions{
								ObjectID: object.Get, TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"),
								Actions: func() []menu.ActionItem {
									return []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) {}}}
								},
							}, ui.Element{})
						})
					})
				})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Delete")
			if !first.IsOpen() || first.ArmedID() != "delete" {
				t.Fatal("opening did not arm")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden.Set(true)
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "disabled":
				disabled.Set(true)
				h.SettleFrames(2)
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			case "owner":
				state.Set(second)
				tt.Frame()
			case "object":
				object.Set("second")
				tt.Frame()
			}
			if first.IsOpen() || first.ArmedID() != "" {
				t.Fatalf("original opening retained: open=%t armed=%q", first.IsOpen(), first.ArmedID())
			}
			hidden.Set(false)
			disabled.Set(false)
			mounted.Set(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "Actions")
			if !state.Peek().IsOpen() || state.Peek().ArmedID() != "" || !tt.HasText("Delete") {
				t.Fatal("fresh opening did not recover")
			}
		})
	}
}

func TestDropdownMenuSameBuildRouteHideAtDwellDeadlineNeverOpens(t *testing.T) {
	open := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Hidden(hidden).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
				{ID: "copy", Label: "Copy"},
			}}}, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester

	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.MoveTo(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	tt.Advance(110 * time.Millisecond)
	if open.Peek() {
		t.Fatal("menu opened early before dwell deadline")
	}

	// Hide route right before the 160ms deadline matures.
	hidden.Set(true)
	tt.Advance(30 * time.Millisecond)
	if open.Peek() || tt.HasText("Copy") || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("same-build route hide at deadline opened menu: open=%v panel=%v frame=%v anim=%v",
			open.Peek(), tt.HasText("Copy"), tt.FrameRequested(), tt.Animating())
	}
}

func TestHoverMenuDwellSuppressedWhenKeyboardFocusMovesOutside(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Button("Before")
			ui.Button("Middle")
			menu.DropdownMenu(open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{
				{ID: "copy", Label: "Copy"},
			}}}, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
		})
	}, testkit.WithSize(520, 320))
	tt := h.Tester

	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	pt := ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2}

	// Case 1: Nothing focused initially -> hover trigger -> Tab to "Before" at 100ms.
	tt.MoveTo(pt)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatal("Tab did not focus preceding button")
	}
	tt.Advance(150 * time.Millisecond)
	if open.Peek() || !tt.Focused("Before") {
		t.Fatalf("pending hover menu stole focus from outside keyboard navigation: open=%v beforeFocused=%v",
			open.Peek(), tt.Focused("Before"))
	}

	// Case 2: Outside button already focused -> fresh hover -> Tab to "Middle" at 100ms.
	tt.MoveTo(ui.Point{X: 500, Y: 300})
	tt.MoveTo(pt)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Middle") {
		t.Fatal("Tab did not move focus to Middle button")
	}
	tt.Advance(150 * time.Millisecond)
	if open.Peek() || !tt.Focused("Middle") {
		t.Fatalf("pending hover menu stole focus after outside Tab switch: open=%v middleFocused=%v",
			open.Peek(), tt.Focused("Middle"))
	}

	// Fresh pointer entry without keyboard interruption still opens normally.
	tt.MoveTo(ui.Point{X: 500, Y: 300})
	tt.MoveTo(pt)
	tt.Advance(161 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("fresh pointer entry after suppression did not open hover menu")
	}
}
