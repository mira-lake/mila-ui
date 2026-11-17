package card_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestFlatHeaderRevealedActionKeepsLayoutAndIndependentKeyboardIntent(t *testing.T) {
	open, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		card.ExpandableCard(c, &open, card.ExpandableCardOptions{
			Title: "Changes", Flat: true, LeadingDisclosure: true, RevealActions: true,
			Actions: func() { button.Button(c, "Search", button.ButtonOptions{}).OnClick(func() { calls++ }) },
		}, func() { ui.Text(c, "Files") }).Width(300)
	}, 360, 160)
	action, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("hidden action lost keyboard/accessibility identity")
	}
	before := action.Bounds
	tt.Move(before.X+before.W/2, before.Y+before.H/2)
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	action, _ = tt.AccessByRole(ui.RoleButton, "Search")
	if calls != 1 || open || before != action.Bounds {
		t.Fatal("revealing an action moved its slot or toggled disclosure")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Move(350, 150)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || open {
		t.Fatal("keyboard could not activate the revealed action independently")
	}
}
