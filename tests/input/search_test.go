package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSearchInputInlineClearAndEscape(t *testing.T) {
	query := ""
	clears := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Width(260).Padding(12).Children(func() {
			c.Key("search")
			input.SearchInput(c, &query, input.SearchOptions{
				Placeholder:  "搜索项目",
				Size:         button.Small,
				Appearance:   input.InputFilled,
				Pill:         true,
				ReduceMotion: true,
				OnClear:      func() { clears++ },
			})
		})
	}, 320, 100)

	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button must stay hidden when query is empty")
	}

	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	tt.Type("mila")
	tt.Frame()
	if query != "mila" {
		t.Fatalf("query = %q, want mila", query)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); !ok {
		t.Fatal("clear button missing when query is non-empty")
	}

	// Clicking clear button clears query and returns focus to editor.
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatalf("click clear button: %v", err)
	}
	tt.Frame()
	if query != "" || clears != 1 {
		t.Fatalf("after clear click: query=%q clears=%d", query, clears)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除搜索"); ok {
		t.Fatal("clear button should disappear after clearing")
	}

	// Escape while focused clears non-empty query.
	tt.Type("core")
	tt.Frame()
	if query != "core" {
		t.Fatalf("query = %q, want core", query)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if query != "" || clears != 2 {
		t.Fatalf("after Escape: query=%q clears=%d", query, clears)
	}
}
