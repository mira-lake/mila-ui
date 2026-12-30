package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSubmenuSearchEnter(t *testing.T) {
	open := ui.NewSignal(false)
	actions := ""
	submitted := 0
	results := []menu.MenuGroup{{Items: []menu.Entry{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Blue", Disabled: true},
		{ID: "c", Label: "Blueberry"},
	}}}
	groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find", Children: results}}}}
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submitted++ })
		menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Menu"), OnAction: func(id string) { actions += id }})
	})
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !h.Focused("Find") || submitted != 0 || actions != "" {
		t.Errorf("held opener: actions=%q submitted=%d", actions, submitted)
	}
	h.Type("zz")
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Find") || submitted != 0 || actions != "" {
		t.Errorf("no matches: actions=%q submitted=%d", actions, submitted)
	}
	h.Key(0, ui.KeyEscape)
	h.Type("alpha")
	h.Compose("ni", 2)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !h.Focused("Find") || submitted != 0 || actions != "" {
		t.Errorf("composition: actions=%q submitted=%d", actions, submitted)
	}
	h.Compose("", 0)
	h.Key(ui.Ctrl, ui.KeyA)
	h.TextInputState().Client.ReplaceText(nil, "blue")
	h.Key(0, ui.KeyEnter)
	if open.Peek() || actions != "c" || submitted != 0 {
		t.Fatalf("search: open=%v actions=%q submitted=%d", open.Peek(), actions, submitted)
	}
}
