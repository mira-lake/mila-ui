package menu_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"testing"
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
						{ID: "pin", Label: "Pin", Invoke: func(target string) { calls = append(calls, "pin:"+target) }},
						{ID: "nested", Label: "Tools", Section: 1, Children: []menu.ActionItem{{ID: "copy", Label: "Copy", Invoke: func(target string) { calls = append(calls, "copy:"+target) }}}},
						{ID: "disabled", Label: "Unavailable", Disabled: true, Reason: "No executor", Section: 1},
						{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm archive", Section: 2, Invoke: func(target string) { calls = append(calls, "archive:"+target); outcome = "Failed; original retained" }},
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
	if len(calls) != 0 || states[1].Armed != "archive" {
		t.Fatalf("first activation dispatched: %v %+v", calls, states[1])
	}
	click("Cancel")
	if len(calls) != 0 || states[1].Armed != "" {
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
