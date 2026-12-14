package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFocusedRowControlDoesNotSubmitAnotherSelectedItem(t *testing.T) {
	var state list.State
	var activated []string
	items := []list.Item{
		{ID: "a", Title: "Alpha"},
		{
			ID: "b", Title: "Beta", Actions: func() {
				ui.Button("Other action").OnClick(func() {})
			},
		},
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{
			SelectedID:   prop.Str("a"),
			ActionsWidth: 100,
			OnActivate:   func(id string) { activated = append(activated, id) },
		})
	}, testkit.WithSize(320, 180))
	h.MustClick("Other action")
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("child action submitted the selected native row: %v", activated)
	}
	title := h.MustAccessByRole(ui.RoleButton, "Beta")
	h.ClickAt(ui.Point{X: title.Bounds.X + title.Bounds.W/2, Y: title.Bounds.Y + title.Bounds.H/2})
	activated = nil
	h.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "b" {
		t.Fatalf("focused title did not own Enter: %v", activated)
	}
}

func TestDeferredFocusAppliesWhenListBecomesVisible(t *testing.T) {
	var state list.State
	hidden := ui.NewSignal(false)
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			list.List(&state, items, list.Options{Label: prop.Str("Deferred"), SelectedID: prop.Str("a")})
		})
	}, testkit.WithSize(320, 180))
	hidden.Set(true)
	state.Focus()
	h.Frame()
	if h.Focused("Deferred") {
		t.Fatal("hidden list took focus before becoming visible")
	}
	hidden.Set(false)
	h.Frame()
	if !h.Focused("Deferred") {
		node, _ := h.AccessByRole(ui.RoleList, "Deferred")
		t.Fatalf("deferred focus did not land on revealed list: %+v", node)
	}
}
