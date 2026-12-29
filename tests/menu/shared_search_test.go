package menu_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSharedMenuSearch(t *testing.T) {
	for _, bar := range []bool{false, true} {
		for _, depth := range []int{0, 14, 22} {
			t.Run(fmt.Sprintf("bar=%t/depth=%d", bar, depth), func(t *testing.T) {
				bottom := []menu.MenuGroup{{Items: []menu.Entry{{ID: "leaf", Label: "Needle"}}}}
				groups := bottom
				if depth == 0 {
					var parents []menu.Entry
					for i := range 100 {
						parents = append(parents, menu.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Group %d", i), Children: groups, Disabled: i < 64})
					}
					groups = []menu.MenuGroup{{Items: parents}}
				}
				for range depth {
					groups = []menu.MenuGroup{{Items: []menu.Entry{{ID: "a", Label: "Alpha", Children: groups}, {ID: "b", Label: "Beta", Children: groups}}}}
				}
				if depth == 22 {
					bottom[0].Items = append(bottom[0].Items, menu.Entry{ID: "loop", Label: "Back", Children: groups})
				}
				root := []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", SearchPlaceholder: "Find", Children: groups}}}}
				run := func(string) {}
				h := testkit.New(t, func() {
					if bar {
						menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{{ID: "edit", Label: "Edit", Groups: root}}, menubar.Options{OnAction: run})
					} else {
						menu.DropdownMenu(ui.NewSignal(false), root, menu.Options{Label: prop.Str("Edit"), OnAction: run})
					}
				}, testkit.WithSize(1200, 800))
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
				h.Key(0, ui.KeyRight)
				if !h.Focused("Find") {
					t.Fatal(h.Texts())
				}
				if depth == 22 {
					h.Type("z")
				} else {
					h.Type("n")
				}
				hits := 0
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleMenuItem && a.Name == "Needle" {
						hits++
					}
				}
				if depth == 0 && hits != 100 || depth == 14 && (hits == 0 || hits > 2000) || depth == 22 && hits != 0 {
					t.Errorf("unexpected hit count %d", hits)
				}
			})
		}
	}
}
