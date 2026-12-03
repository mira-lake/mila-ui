package codeeditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestCodeEditorFindReplaceAnchorsTopRight(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.Options{
			Title:    "editor.ts",
			Controls: true,
			Height:   360,
		})
	}, 720, 520)
	tt.SetLocale("en")
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	if panel.Bounds.X < 300 {
		t.Fatalf("expected Find/Replace panel anchored top-right, got bounds %+v", panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > 712 {
		t.Fatalf("expected Find/Replace panel clear of right scrollbar edge, got bounds %+v", panel.Bounds)
	}
}
