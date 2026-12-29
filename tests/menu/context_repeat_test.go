package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestContextMenuEnterReturnsToHost(t *testing.T) {
	for _, name := range []string{"ContextMenu", "ActionMenu"} {
		t.Run(name, func(t *testing.T) {
			ran, sent := 0, 0
			run := func(string) { ran++ }
			h := testkit.New(t, func() {
				row := ui.Row()
				row.Children(func() { ui.Button("Send").OnClick(func() { sent++ }) })
				if name == "ActionMenu" {
					menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{ContextOnly: true, ObjectID: prop.Str("message"), Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: run}}
					}}, row)
				} else {
					menu.ContextMenu(row, ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}, menu.ContextMenuOptions{OnAction: run})
				}
			}, testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(ui.Shift, ui.KeyF10)
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if !h.Focused("Send") || ran != 1 || sent != 0 {
				t.Fatalf("after held Enter: menu=%d host=%d focused=%v", ran, sent, h.Focused("Send"))
			}
			h.KeyPress(0, ui.KeyEnter)
			if sent != 1 {
				t.Fatalf("fresh press: host=%d", sent)
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if sent != 2 {
				t.Fatalf("host's own repeat: host=%d", sent)
			}
		})
	}
}
