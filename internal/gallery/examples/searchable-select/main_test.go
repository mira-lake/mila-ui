package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFilterAndConfirmCity(t *testing.T) {
	m := &model{selectedID: "ams"}
	tt := ui.NewTester(m.view, 420, 300)
	input, ok := tt.AccessByRole(ui.RoleComboBox, "City")
	if !ok {
		t.Fatal("searchable city field is missing")
	}
	tt.ClickAt(input.Bounds.X+input.Bounds.W/2, input.Bounds.Y+input.Bounds.H/2)
	tt.Type("tor")
	if m.query != "tor" || m.selectedID != "ams" || !tt.HasText("Selected city: Amsterdam") {
		t.Fatal("filtering changed the committed selection")
	}
	if !tt.HasText("Toronto") || tt.HasText("Kyoto") {
		t.Fatal("the draft did not filter the visible options")
	}
	tt.Key(0, ui.KeyEnter)
	if m.selectedID != "tor" || !tt.HasText("Selected city: Toronto") {
		t.Fatal("Enter did not confirm or display the selected city")
	}
}
