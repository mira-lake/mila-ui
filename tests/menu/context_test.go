package menu_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextMenuPointerKeyboardAndDismissal(t *testing.T) {
	open := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	selected := ""
	left := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			target := ui.ButtonBase().Style(s.Width(280), s.Height(140)).Label("Target").OnClick(func() { left++ })
			target.Children(func() { ui.Text("Target") })
			menu.ContextMenu(target, open, menuChoices(), menu.ContextMenuOptions{
				Label:    prop.Str("Target actions"),
				Disabled: disabled.Get,
				OnAction: func(id string) { selected = id },
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(600, 420), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	tt.RightClickAt(ui.Point{X: 260, Y: 120})
	if !open.Peek() || selected != "" || left != 0 {
		t.Fatalf("right click changed host state open=%t action=%q left=%d", open.Peek(), selected, left)
	}
	p := menuAccess(t, tt, ui.RoleMenu, "Target actions").Bounds
	if p.X < 240 || p.Y < 110 {
		t.Fatalf("did not open by pointer: %+v", p)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape")
	}
	menuClick(t, tt, "Target")
	if left != 1 {
		t.Fatal("left click suppressed")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !open.Peek() {
		t.Fatal("Shift+F10 did not open")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || selected != "rename" {
		t.Fatalf("keyboard action %q", selected)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Target") {
		t.Fatal("context close lost original focus")
	}
	disabled.Set(true)
	tt.Frame()
	tt.RightClickAt(ui.Point{X: 100, Y: 80})
	if open.Peek() {
		t.Fatal("disabled context opened")
	}
	menuClick(t, tt, "Target")
	if left != 2 {
		t.Fatal("disabling context disabled target")
	}
	disabled.Set(false)
	tt.Frame()
	tt.RightClickAt(ui.Point{X: 100, Y: 80})
	panel := h.MustAccessByRole(ui.RoleMenu, "Target actions")
	h.ClickOutside(panel.Bounds)
	if open.Peek() {
		t.Fatal("outside did not dismiss")
	}
}

func TestContextMenuWindowEdgesAndCheck(t *testing.T) {
	for _, point := range []ui.Point{{X: 2, Y: 2}, {X: 388, Y: 2}, {X: 2, Y: 258}, {X: 388, Y: 258}} {
		open := ui.NewSignal(false)
		checked := ui.NewSignal(false)
		h := testkit.New(t, func() {
			target := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).TabStop(true).Label("Canvas")
			menu.ContextMenu(target, open, []menu.MenuGroup{{ID: "view", Items: []menu.Entry{{ID: "show", Label: "Show", Checked: checked, KeepOpen: true}}}}, menu.ContextMenuOptions{Label: prop.Str("Canvas actions"), MaxHeight: 140})
		}, testkit.WithSize(390, 260))
		tt := h.Tester
		tt.RightClickAt(point)
		p := menuAccess(t, tt, ui.RoleMenu, "Canvas actions").Bounds
		if p.X < 0 || p.Y < 0 || p.X+p.W > 390.1 || p.Y+p.H > 260.1 {
			t.Fatalf("edge %+v popup %+v", point, p)
		}
		menuClick(t, tt, "Show")
		if !checked.Peek() || !open.Peek() {
			t.Fatal("shared check item")
		}
	}
}

func TestActionMenuContextSwitchAndOriginalTarget(t *testing.T) {
	states := [2]*menu.ActionMenuState{menu.NewActionMenuState(), menu.NewActionMenuState()}
	current := "a"
	calls := []string{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			for i, id := range []string{"a", "b"} {
				id := id
				st := states[i]
				row := ui.Row().Style(s.Width(s.Fill), s.Height(48)).TabStop(true).Role(ui.RoleListItem).Label("row " + id).OnClick(func() { current = id })
				row.Children(func() {
					ui.Text("Same title").Style(s.Grow(1))
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID:     prop.Str(id),
						Title:        prop.Str("Same title"),
						TriggerLabel: prop.Str("menu " + id),
						CancelLabel:  prop.Str("Cancel"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{
								ID:           "delete",
								Label:        "Delete",
								Danger:       true,
								ConfirmLabel: "Confirm delete",
								OnInvoke:     func(original string) { calls = append(calls, original) },
							}}
						},
					}, row)
				})
			}
		})
	}, testkit.WithSize(600, 420))
	tt := h.Tester

	if err := tt.RightClick("row b"); err != nil {
		t.Fatal(err)
	}
	if current != "a" || !states[1].IsContextOpen() {
		t.Fatal("right click selected row")
	}
	menuClick(t, tt, "Delete")
	tt.Advance(time.Second)
	menuClick(t, tt, "Confirm delete")
	if len(calls) != 1 || calls[0] != "b" {
		t.Fatalf("wrong original target %v", calls)
	}
	tt.Key(0, ui.KeyEscape)
	menuClick(t, tt, "menu b")
	menuClick(t, tt, "Delete")
	if states[1].ArmedID() != "delete" {
		t.Fatal("confirmation did not arm")
	}
	a := menuAccess(t, tt, ui.RoleMenuButton, "menu b").Bounds
	tt.RightClickAt(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	if states[1].ArmedID() != "" || states[1].DispatchedID() != "" {
		t.Fatal("entry switch retained old confirmation")
	}
	if states[1].IsOpen() && states[1].IsContextOpen() {
		t.Fatal("both button and context panels remained open")
	}
	if current != "a" {
		t.Fatal("entry switch selected row")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("menu b") && !tt.Focused("row b") {
		t.Fatal("entry switch close lost original object focus")
	}
	menuClick(t, tt, "menu b")
	tt.RightClickAt(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.ClickAt(ui.Point{X: a.X + 2, Y: a.Y + 2})
	if !states[1].IsOpen() || states[1].IsContextOpen() {
		t.Fatal("button did not replace context entry")
	}
	menuClick(t, tt, "Delete")
	tt.Advance(time.Second)
	menuClick(t, tt, "Confirm delete")
	if len(calls) != 2 || calls[1] != "b" {
		t.Fatalf("new opening did not own a new intent %v", calls)
	}
}

func TestDisabledMenuItemKeepsExternalFocusInPopupAndInlineMenus(t *testing.T) {
	t.Run("popup-dropdown-and-footer", func(t *testing.T) {
		open := ui.NewSignal(false)
		text := ui.NewSignal("draft")
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				ui.TextInput(text).Label("Editor").Style(s.Width(200))
				menu.DropdownMenu(open, []menu.MenuGroup{{
					ID: "g",
					Items: []menu.Entry{
						{ID: "open", Label: "Open"},
						{ID: "locked", Label: "Locked", Disabled: true},
					},
				}}, menu.Options{
					Label: prop.Str("Menu"),
					Footer: func() []menu.MenuFooterAction {
						return []menu.MenuFooterAction{{ID: "foot", Label: "LockedFooter", Disabled: true}}
					},
					OnAction: func(string) { clicks++ },
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
		tt := h.Tester

		open.Set(true)
		tt.Frame()
		locked := menuAccess(t, tt, ui.RoleMenuItem, "Locked")
		footer := menuAccess(t, tt, ui.RoleMenuItem, "LockedFooter")
		if !locked.Disabled || !footer.Disabled {
			t.Fatalf("expected disabled items: locked=%t footer=%t", locked.Disabled, footer.Disabled)
		}

		// Focus stays on the enabled sibling item when clicking disabled items.
		tt.Key(0, ui.KeyHome)
		if !tt.Focused("Open") {
			t.Fatal("expected enabled item Open to hold focus before disabled click")
		}
		tt.ClickAt(locked.Bounds.Center())
		if !tt.Focused("Open") || !open.Peek() {
			t.Fatalf("clicking disabled popup item stole sibling focus or closed menu: focused=%t open=%t", tt.Focused("Open"), open.Peek())
		}
		tt.ClickAt(footer.Bounds.Center())
		if !tt.Focused("Open") || !open.Peek() {
			t.Fatalf("clicking disabled footer item stole sibling focus or closed menu: focused=%t open=%t", tt.Focused("Open"), open.Peek())
		}

		// Focus stays on an external focused input when clicking disabled popup items.
		h.MustFocus("Editor")
		if !tt.Focused("Editor") {
			t.Fatal("Editor did not take focus")
		}
		tt.ClickAt(locked.Bounds.Center())
		if !tt.Focused("Editor") {
			t.Fatal("clicking disabled popup item stole focus from external input")
		}
		tt.ClickAt(footer.Bounds.Center())
		if !tt.Focused("Editor") {
			t.Fatal("clicking disabled footer item stole focus from external input")
		}
		if clicks != 0 {
			t.Fatalf("disabled items fired %d action(s)", clicks)
		}
	})

	t.Run("popup-context", func(t *testing.T) {
		open := ui.NewSignal(false)
		text := ui.NewSignal("notes")
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				ui.TextInput(text).Label("Editor").Style(s.Width(200))
				target := ui.Box().Style(s.Size(180, 60)).Label("Canvas")
				menu.ContextMenu(target, open, []menu.MenuGroup{{
					ID: "ctx",
					Items: []menu.Entry{
						{ID: "copy", Label: "Copy"},
						{ID: "paste", Label: "Paste", Disabled: true},
					},
				}}, menu.ContextMenuOptions{
					Label:    prop.Str("CanvasMenu"),
					OnAction: func(string) { clicks++ },
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
		tt := h.Tester

		open.Set(true)
		tt.Frame()
		paste := menuAccess(t, tt, ui.RoleMenuItem, "Paste")
		h.MustFocus("Editor")
		tt.ClickAt(paste.Bounds.Center())
		if !tt.Focused("Editor") || !open.Peek() || clicks != 0 {
			t.Fatalf("disabled context menu item stole focus or mutated state: focused=%t open=%t clicks=%d",
				tt.Focused("Editor"), open.Peek(), clicks)
		}
	})

	t.Run("inline-menu-panel", func(t *testing.T) {
		text := ui.NewSignal("inline")
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				ui.TextInput(text).Label("InlineEditor").Style(s.Width(200))
				ui.Button("ExternalBtn")
				panel := menu.StyleMenuPanel(ui.Column().Role(ui.RoleMenu).Label("InlineMenu"))
				panel.Children(func() {
					disabledRow := menu.StyleMenuItem(
						ui.ButtonBase().Role(ui.RoleMenuItem).Label("InlineDisabled").Disabled(true).OnClick(func() { clicks++ }),
					)
					disabledRow.Children(func() { ui.Text("InlineDisabled") })
					enabledRow := menu.StyleMenuItem(
						ui.ButtonBase().Role(ui.RoleMenuItem).Label("InlineEnabled").OnClick(func() { clicks++ }),
					)
					enabledRow.Children(func() { ui.Text("InlineEnabled") })
				})
			})
		}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
		tt := h.Tester

		dis := menuAccess(t, tt, ui.RoleMenuItem, "InlineDisabled")
		if !dis.Disabled {
			t.Fatal("expected InlineDisabled to be disabled")
		}

		// Clicking the disabled inline menu item must keep focus on the external input.
		h.MustFocus("InlineEditor")
		tt.ClickAt(dis.Bounds.Center())
		if !tt.Focused("InlineEditor") {
			t.Fatal("clicking disabled inline menu item stole focus from external input")
		}

		// Clicking the disabled inline menu item must also keep focus on an external button.
		h.MustFocus("ExternalBtn")
		tt.ClickAt(dis.Bounds.Center())
		if !tt.Focused("ExternalBtn") {
			t.Fatal("clicking disabled inline menu item stole focus from external button")
		}
		if clicks != 0 {
			t.Fatalf("disabled inline menu item fired %d click(s)", clicks)
		}
	})
}
