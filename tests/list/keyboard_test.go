package list_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestFocusedRowControlDoesNotSubmitAnotherSelectedItem(t *testing.T) {
	var state list.State
	var activated []string
	items := []list.Item{{ID: "a", Title: "Alpha"}, {
		ID: "b", Title: "Beta", Actions: func(c *ui.Context) {
			ui.Button(c, "Other action").OnClick(func() {})
		},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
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
