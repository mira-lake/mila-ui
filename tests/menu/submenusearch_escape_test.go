package menu_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSubmenuSearchEscapePress(t *testing.T) {
	open := ui.NewSignal(false)
	groups := []menu.MenuGroup{{Items: []menu.Entry{{
		ID: "sub", Label: "Sub", SearchPlaceholder: "Find",
		Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "alpha", Label: "Alpha"}}}},
	}}}}
	h := testkit.New(t, func() { menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Menu")}) }, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	h.Type("zz")
	if !h.Focused("Find") || h.HasText("Alpha") {
		t.Fatal("typing should filter the submenu")
	}

	h.KeyPress(0, ui.KeyEscape)
	if !h.Focused("Find") || !h.HasText("Alpha") {
		t.Fatal("first Escape did not keep focus in search field after clearing query")
	}

	h.Advance(650 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)

	if !h.Focused("Find") {
		t.Fatal("held Escape cleared query and then exited search field to submenu panel")
	}
	h.Key(0, ui.KeyEscape)
	if h.Focused("Find") || !open.Peek() {
		t.Fatal("fresh Escape should leave the empty search field in the open menu")
	}
}
