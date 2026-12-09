package menu_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestContextMenuPointerKeyboardAndDismissal(t *testing.T) {
	open, disabled := false, false
	selected := ""
	left := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("target")
			target := ui.ButtonBase(c).Size(280, 140).Label("Target").OnClick(func() { left++ })
			target.Children(func() { ui.Text(c, "Target") })
			c.Key("context")
			menu.ContextMenu(c, target, &open, menuChoices(), menu.ContextMenuOptions{Label: "Target actions", Disabled: disabled, OnAction: func(id string) { selected = id }})
			ui.Button(c, "Outside")
		})
	}, 600, 420)
	tt.RightClickAt(260, 120)
	if !open || selected != "" || left != 0 {
		t.Fatalf("right click changed host state open=%t action=%q left=%d", open, selected, left)
	}
	p := menuAccess(t, tt, ui.RoleMenu, "Target actions").Bounds
	if p.X < 240 || p.Y < 110 {
		t.Fatalf("did not open by pointer: %+v", p)
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape")
	}
	menuClick(t, tt, "Target")
	if left != 1 {
		t.Fatal("left click suppressed")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !open {
		t.Fatal("Shift+F10 did not open")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if open || selected != "rename" {
		t.Fatalf("keyboard action %q", selected)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Target") {
		t.Fatal("context close lost original focus")
	}
	disabled = true
	tt.Frame()
	tt.RightClickAt(100, 80)
	if open {
		t.Fatal("disabled context opened")
	}
	menuClick(t, tt, "Target")
	if left != 2 {
		t.Fatal("disabling context disabled target")
	}
	disabled = false
	tt.Frame()
	tt.RightClickAt(100, 80)
	tt.ClickAt(570, 390)
	if open {
		t.Fatal("outside did not dismiss")
	}
}
func TestContextMenuWindowEdgesAndCheck(t *testing.T) {
	for _, point := range []ui.Point{{X: 2, Y: 2}, {X: 388, Y: 2}, {X: 2, Y: 258}, {X: 388, Y: 258}} {
		open, checked := false, false
		tt := ui.NewTester(func(c *ui.Context) {
			target := ui.Box(c).Fill().Focusable().Label("Canvas")
			menu.ContextMenu(c, target, &open, []menu.MenuGroup{{ID: "view", Items: []menu.Entry{{ID: "show", Label: "Show", Checked: &checked, KeepOpen: true}}}}, menu.ContextMenuOptions{Label: "Canvas actions", MaxHeight: 140})
		}, 390, 260)
		tt.RightClickAt(point.X, point.Y)
		p := menuAccess(t, tt, ui.RoleMenu, "Canvas actions").Bounds
		if p.X < 0 || p.Y < 0 || p.X+p.W > 390.1 || p.Y+p.H > 260.1 {
			t.Fatalf("edge %+v popup %+v", point, p)
		}
		menuClick(t, tt, "Show")
		if !checked || !open {
			t.Fatal("shared check item")
		}
	}
}
func TestActionMenuContextSwitchAndOriginalTarget(t *testing.T) {
	states := [2]menu.ActionMenuState{}
	current := "a"
	calls := []string{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			for i, id := range []string{"a", "b"} {
				c.Key(id)
				row := ui.Row(c).FillWidth().Height(48).Focusable().Role(ui.RoleListItem).Label("row " + id).OnClick(func() { current = id })
				row.Children(func() {
					ui.Text(c, "Same title").Grow(1)
					menu.ActionMenu(c, &states[i], menu.ActionMenuOptions{ObjectID: id, Title: "Same title", TriggerLabel: "menu " + id, CancelLabel: "Cancel", Actions: []menu.ActionItem{{ID: "delete", Label: "Delete", Danger: true, ConfirmLabel: "Confirm delete", OnInvoke: func(original string) { calls = append(calls, original) }}}}, row)
				})
			}
		})
	}, 600, 420)
	if err := tt.RightClick("row b"); err != nil {
		t.Fatal(err)
	}
	if current != "a" || !states[1].ContextOpen {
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
	tt.RightClickAt(a.X+a.W/2, a.Y+a.H/2)
	if states[1].ArmedID() != "" || states[1].DispatchedID() != "" {
		t.Fatal("entry switch retained old confirmation")
	}
	if states[1].Open && states[1].ContextOpen {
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
	tt.RightClickAt(a.X+a.W/2, a.Y+a.H/2)
	tt.ClickAt(a.X+2, a.Y+2)
	if !states[1].Open || states[1].ContextOpen {
		t.Fatal("button did not replace context entry")
	}
	menuClick(t, tt, "Delete")
	tt.Advance(time.Second)
	menuClick(t, tt, "Confirm delete")
	if len(calls) != 2 || calls[1] != "b" {
		t.Fatalf("new opening did not own a new intent %v", calls)
	}
}
