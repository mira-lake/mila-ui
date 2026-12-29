package markdowneditor_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClearRestoredRichDraft(t *testing.T) {
	for _, raw := range []string{"abc\n", "abc\r\n", "abc\n\n"} {
		var st markdowneditor.State
		st.RestoreDraft("", raw)
		var changes, saves []string
		tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{
			OnChange: func(s string) { changes = append(changes, s) },
			OnSave:   func(s string) { saves = append(saves, s) },
		}, 920, 500)
		focus(t, tt, "Markdown editor")
		if st.Markdown() != raw {
			t.Fatalf("restored %q, want %q", st.Markdown(), raw)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Key(ui.Cmd, ui.KeyS)
		tt.Frame()
		if st.Markdown() != "" || st.Dirty() || !slices.Equal(changes, []string{""}) || len(saves) != 0 {
			t.Fatalf("clearing %q: text=%q dirty=%t changes=%q saves=%q", raw, st.Markdown(), st.Dirty(), changes, saves)
		}
		st.Undo()
		if st.Markdown() != raw {
			t.Fatalf("undo: %q want %q", st.Markdown(), raw)
		}
		st.Redo()
		if st.Markdown() != "" || !slices.Equal(changes, []string{"", raw, ""}) {
			t.Fatalf("redo: %q changes=%q", st.Markdown(), changes)
		}
	}
}
