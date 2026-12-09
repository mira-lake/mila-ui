package menu_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"testing"
	"time"
)

func TestActionMenuConfirmationAndIdentity(t *testing.T) {
	var states = [2]menu.ActionMenuState{}
	ids := []string{"a", "b"}
	current := "a"
	calls := []string{}
	outcome := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &current).Label("outside input")
			for _, id := range ids {
				idx := 0
				if id == "b" {
					idx = 1
				}
				c.Key(id)
				row := ui.Row(c).Focusable().Label("row " + id)
				row.Children(func() {
					ui.Text(c, "Same title")
					menu.ActionMenu(c, &states[idx], menu.ActionMenuOptions{ObjectID: id, Title: "Same title", TriggerLabel: "menu " + id, CancelLabel: "Cancel", Outcome: outcome, Actions: []menu.ActionItem{
						{ID: "pin", Label: "Pin", OnInvoke: func(target string) { calls = append(calls, "pin:"+target) }},
						{ID: "nested", Label: "Tools", Section: 1, Children: []menu.ActionItem{{ID: "copy", Label: "Copy", OnInvoke: func(target string) { calls = append(calls, "copy:"+target) }}}},
						{ID: "disabled", Label: "Unavailable", Disabled: true, Reason: "No executor", Section: 1},
						{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm archive", Section: 2, OnInvoke: func(target string) { calls = append(calls, "archive:"+target); outcome = "Failed; original retained" }},
					}}, row)
				})
			}
		})
	}, 390, 844)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
	}
	click("menu b")
	click("Archive")
	if len(calls) != 0 || states[1].ArmedID() != "archive" {
		t.Fatalf("first activation dispatched: %v %+v", calls, states[1])
	}
	click("Cancel")
	if len(calls) != 0 || states[1].ArmedID() != "" {
		t.Fatal("cancel sent intent")
	}
	click("Archive")
	slices.Reverse(ids)
	tt.Frame()
	click("Confirm archive")
	if !slices.Equal(calls, []string{"archive:b"}) || current != "a" || !tt.HasText(outcome) {
		t.Fatalf("wrong target/receipt: %v current=%s", calls, current)
	}
	_ = tt.Click("Archive")
	tt.Frame()
	if len(calls) != 1 {
		t.Fatalf("confirmation repeated: %v", calls)
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("menu b") {
		t.Fatal("keyboard close lost trigger")
	}
	click("menu b")
	click("Tools")
	if !tt.HasText("Copy") {
		t.Fatal("submenu missing")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Copy") || !states[1].Open {
		t.Fatal("Esc closed wrong level")
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.RightClick("row b"); err != nil {
		t.Fatal(err)
	}
	click("Pin")
	if calls[len(calls)-1] != "pin:b" {
		t.Fatal(calls)
	}
	click("menu b")
	click("outside input")
	if states[1].Open || !tt.Focused("outside input") {
		t.Fatal("outside close stole focus")
	}
	click("menu b")
	click("menu b")
	if states[1].Open {
		t.Fatal("repress did not close")
	}
}

func TestActionMenuConfirmationIgnoresRepeatedActivation(t *testing.T) {
	for _, device := range []string{"pointer", "keyboard"} {
		t.Run(device, func(t *testing.T) {
			var state menu.ActionMenuState
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{
					ObjectID: "original", TriggerLabel: "Actions", CancelLabel: "Cancel",
					Actions: []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm delete", OnInvoke: func(string) { calls++ }}},
				}, ui.Element{})
			}, 500, 320)
			menuClick(t, tt, "Actions")
			r := menuAccess(t, tt, ui.RoleMenuItem, "Delete").Bounds
			x, y := r.X+r.W/2, r.Y+r.H/2
			if device == "pointer" {
				tt.ClickAt(x, y)
				tt.Advance(50 * time.Millisecond)
				tt.ClickAt(x, y)
				tt.Advance(50 * time.Millisecond)
				tt.ClickAt(x, y)
			} else {
				tt.Key(0, ui.KeyHome)
				tt.KeyDown(ui.KeyEnter)
				tt.KeyRepeat(0, ui.KeyEnter)
				tt.KeyUp(ui.KeyEnter)
			}
			if calls != 0 || state.ArmedID() != "delete" {
				t.Fatalf("a repeated activation confirmed the action: calls=%d armed=%q", calls, state.ArmedID())
			}
			if device == "pointer" {
				tt.Advance(time.Second)
				tt.ClickAt(x, y)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			if calls != 1 {
				t.Fatalf("a fresh activation invoked %d times", calls)
			}
		})
	}
}

func TestActionMenuOutOfRangeSectionsDoNotInflateCommandLayout(t *testing.T) {
	measure := func(actions []menu.ActionItem) (panelW, itemX float32) {
		t.Helper()
		var state menu.ActionMenuState
		tt := ui.NewTester(func(c *ui.Context) {
			menu.ActionMenu(c, &state, menu.ActionMenuOptions{
				ObjectID:     "obj",
				TriggerLabel: "Actions",
				Actions:      actions,
			}, ui.Element{})
		}, 900, 320)
		menuClick(t, tt, "Actions")
		item := menuAccess(t, tt, ui.RoleMenuItem, "Run")
		panel := menuAccess(t, tt, ui.RoleMenu, "Actions")
		return panel.Bounds.W, item.Bounds.X
	}

	base := []menu.ActionItem{
		{ID: "run", Label: "Run", Command: "/go", Section: 0, OnInvoke: func(string) {}},
	}
	withOutOfRange := []menu.ActionItem{
		{ID: "neg", Label: "Hidden negative section item", Command: "/very-long-negative-section-command-prefix", Section: -1, OnInvoke: func(string) {}},
		{ID: "run", Label: "Run", Command: "/go", Section: 0, OnInvoke: func(string) {}},
		{ID: "high", Label: "Hidden overflow section item", Command: "/very-long-overflow-section-command-prefix", Section: 4, OnInvoke: func(string) {}},
	}

	baseW, baseX := measure(base)
	gotW, gotX := measure(withOutOfRange)
	if gotW != baseW || gotX != baseX {
		t.Fatalf("out-of-range section items affected command layout: got (panelW=%.1f, itemX=%.1f), want (%.1f, %.1f)",
			gotW, gotX, baseW, baseX)
	}
}
