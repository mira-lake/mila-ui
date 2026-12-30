package menubar_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
)

func TestCommandReturnsToAvailableMenu(t *testing.T) {
	for _, remove := range []bool{false, true} {
		open := ui.NewSignal("")
		disabled := ui.NewSignal(false)
		submitted := 0
		ran := 0

		fileGroups := []menu.MenuGroup{
			{ID: "fg", Items: []menu.Entry{{ID: "run", Label: "Run"}}},
		}
		editGroups := []menu.MenuGroup{
			{ID: "eg", Items: []menu.Entry{{ID: "undo", Label: "Undo"}}},
		}
		menus := func() []menubar.MenuBarMenu {
			items := []menubar.MenuBarMenu{
				{ID: "f", Label: "File", Groups: fileGroups, Disabled: disabled.Get()},
				{ID: "e", Label: "Edit", Groups: editGroups},
			}
			if remove && disabled.Get() {
				return items[1:]
			}
			return items
		}

		h := testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyEnter, func() { submitted++ })
			ui.Column().Children(func() {
				ui.Button("Before")
				menubar.MenuBar(open, menus, menubar.Options{
					OnAction: func(string) {
						ran++
						disabled.Set(true)
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		if !h.Focused("Before") {
			t.Fatal("expected focus on Before")
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("File") {
			t.Fatal("expected focus on File")
		}

		h.Key(0, ui.KeyDown)
		h.KeyPress(0, ui.KeyEnter)
		h.Advance(650 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if ran != 1 || !h.Focused("Edit") || open.Peek() != "" || submitted != 0 {
			t.Fatalf("disabling top-level menu dropped focus and leaked Enter: ran=%d submitted=%d open=%q", ran, submitted, open.Peek())
		}
		h.Key(0, ui.KeyEnter)
		if open.Peek() != "e" {
			t.Fatal("fresh Enter did not open Edit")
		}
	}
}
