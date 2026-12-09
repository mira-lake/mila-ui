package list_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestFocusedRowControlDoesNotSubmitAnotherSelectedItem(t *testing.T) {
	var state list.State
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		items := []list.Item{{ID: "a", Title: "Alpha"}, {
			ID: "b", Title: "Beta", Actions: func() {
				ui.Button(c, "Other action").OnClick(func() {})
			},
		}}
		list.List(c, &state, items, list.Options{
			SelectedID: "a", ActionsWidth: 100,
			OnActivate: func(id string) { activated = append(activated, id) },
		})
	}, 320, 180)
	if err := tt.Click("Other action"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("child action submitted the selected native row: %v", activated)
	}
	title, ok := tt.AccessByRole(ui.RoleButton, "Beta")
	if !ok {
		t.Fatal("missing title control")
	}
	tt.ClickAt(title.Bounds.X+title.Bounds.W/2, title.Bounds.Y+title.Bounds.H/2)
	activated = nil
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "b" {
		t.Fatalf("focused title did not own Enter: %v", activated)
	}
}

func TestDeferredFocusAppliesWhenListBecomesVisible(t *testing.T) {
	var state list.State
	hidden := false
	requestFocus := false
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Hidden(hidden).Children(func() {
			list.List(c.Key("deferred"), &state, items, list.Options{Label: "Deferred", SelectedID: "a"})
		})
		if requestFocus {
			requestFocus = false
			state.Focus(c)
		}
	}, 320, 180)
	hidden = true
	requestFocus = true
	tt.Frame()
	if tt.Focused("Deferred") {
		t.Fatal("hidden list took focus before becoming visible")
	}
	hidden = false
	tt.Frame()
	if !tt.Focused("Deferred") {
		node, _ := tt.AccessByRole(ui.RoleList, "Deferred")
		t.Fatalf("deferred focus did not land on revealed list: %+v", node)
	}
}
