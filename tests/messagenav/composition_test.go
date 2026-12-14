package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDirectoryPreeditKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{"enter", ui.KeyEnter}, {"down", ui.KeyDown}, {"escape", ui.KeyEscape}} {
		t.Run(tc.name, func(t *testing.T) {
			var state messagenav.State
			entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "中文文档"}}
			var h *testkit.Harness
			var mark bool
			var chosen []string
			dismissed := 0
			opts := messagenav.DirectoryOptions{
				Search:    true,
				OnDismiss: func() { dismissed++ },
				Options:   messagenav.Options{Label: prop.Str("Contents"), OnNavigate: func(id string) { chosen = append(chosen, id) }},
			}
			h = testkit.New(t, func() {
				messagenav.Directory(&state, entries, opts).ObserveInput(func(ev ui.InputEvent) {
					if mark && ev.Kind == ui.InputKeyDown {
						mark = false
						h.Compose("文", 1)
					}
				})
			}, testkit.WithSize(380, 400))
			h.SetLocale("en")
			if err := h.Click("Search conversation"); err != nil {
				t.Fatal(err)
			}
			mark = true
			h.Key(0, tc.key)
			h.Type("文")
			h.Frame()
			if mark || len(chosen) != 0 || dismissed != 0 || state.Query() != "文" || !h.Focused("Search conversation") {
				t.Fatalf("candidate key: chosen=%v dismissed=%d query=%q", chosen, dismissed, state.Query())
			}
			h.Key(0, tc.key)
			if tc.key == ui.KeyEscape {
				if dismissed != 1 || len(chosen) != 0 {
					t.Fatalf("ordinary Escape: chosen=%v dismissed=%d", chosen, dismissed)
				}
			} else if dismissed != 0 || len(chosen) != 1 || chosen[0] != "b" || !h.Focused("Contents") {
				t.Fatalf("ordinary navigation: chosen=%v dismissed=%d", chosen, dismissed)
			}
		})
	}
}
