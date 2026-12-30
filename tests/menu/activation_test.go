package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActionMenuPanelActivation(t *testing.T) {
	st := menu.NewActionMenuState()
	ran, submitted := 0, 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submitted++ })
		ui.Shortcut(0, ui.KeySpace, func() { submitted++ })
		menu.ActionMenu(st, menu.ActionMenuOptions{ObjectID: prop.Str("item"), TriggerLabel: prop.Str("Tools"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "run", Label: "Run", ConfirmLabel: "Confirm", OnInvoke: func(string) { ran++ }}}
		}}, ui.Element{})
	})
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	if ran != 1 || submitted != 0 || !st.IsOpen() {
		t.Fatalf("confirmed=%d submitted=%d open=%v", ran, submitted, st.IsOpen())
	}
	h.Key(0, ui.KeyEscape)
	if st.IsOpen() {
		t.Fatal("Escape did not dismiss the panel")
	}
}
