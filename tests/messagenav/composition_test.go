package messagenav_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestDirectoryPreeditKeys(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{"enter", ui.KeyEnter}, {"down", ui.KeyDown}, {"escape", ui.KeyEscape}} {
		t.Run(tc.name, func(t *testing.T) {
			var state messagenav.State
			entries := []messagenav.Entry{{ID: "a", Label: "First"}, {ID: "b", Label: "中文文档"}}
			var tt *ui.Tester
			var batch func()
			var mark bool
			var chosen []string
			dismissed := 0
			opts := messagenav.DirectoryOptions{Search: true, OnDismiss: func() { dismissed++ }, Options: messagenav.Options{Label: "Contents", OnNavigate: func(id string) { chosen = append(chosen, id) }}}
			tt = ui.NewTester(func(c *ui.Context) {
				if run := batch; run != nil {
					batch = nil
					run()
				}
				messagenav.Directory(c, &state, entries, opts).ObserveInput(func(ev ui.InputEvent) {
					if mark && ev.Kind == ui.InputKeyDown {
						mark = false
						tt.Compose("文", 1)
					}
				})
			}, 380, 400)
			tt.SetLocale("en")
			if err := tt.Click("Search conversation"); err != nil {
				t.Fatal(err)
			}
			batch = func() { mark = true; tt.Key(0, tc.key); tt.Type("文") }
			tt.Frame()
			if mark || len(chosen) != 0 || dismissed != 0 || state.Query != "文" || !tt.Focused("Search conversation") {
				t.Fatalf("candidate key: chosen=%v dismissed=%d query=%q", chosen, dismissed, state.Query)
			}
			tt.Key(0, tc.key)
			if tc.key == ui.KeyEscape {
				if dismissed != 1 || len(chosen) != 0 {
					t.Fatalf("ordinary Escape: chosen=%v dismissed=%d", chosen, dismissed)
				}
			} else if dismissed != 0 || len(chosen) != 1 || chosen[0] != "b" || !tt.Focused("Contents") {
				t.Fatalf("ordinary navigation: chosen=%v dismissed=%d", chosen, dismissed)
			}
		})
	}
}
