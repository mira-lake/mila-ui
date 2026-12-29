package markdowneditor_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionAfterSourceEditsAtBothEnds(t *testing.T) {
	for _, tc := range []struct {
		prefix, word    string
		reverse, unique bool
	}{
		{"intro", "KEEP", false, true},
		{"介绍", "片段", true, true},
		{"KEEP", "KEEP", false, false},
		{"aa", "aa", false, false},
	} {
		t.Run(tc.prefix, func(t *testing.T) {
			var st markdowneditor.State
			raw := "old\n\n" + tc.word + "\n\nend"
			st.SetMarkdown(raw)
			tt := mountEditor(t, theme.AppearanceLight, &st, markdowneditor.Options{}, 920, 500)
			a, b := 4, 4+len([]rune(tc.word))
			if tc.reverse {
				a, b = b, a
			}
			st.Document().SetSelection(a, b)
			st.SetMode(markdowneditor.ModeSource)
			tt.Frame()
			src := st.SourceState()
			src.Select(len(raw), len(raw))
			src.Insert("2")
			src.Select(0, 0)
			src.Insert(tc.prefix + "\n\n")
			st.SetMode(markdowneditor.ModeRich)
			tt.Frame()
			focus(t, tt, "Markdown editor")
			d := st.Document()
			x, y := d.Selection()
			shift := len([]rune(tc.prefix)) + 1
			if tc.unique && (x != a+shift || y != b+shift) || !tc.unique && x != y {
				t.Fatalf("selection %d..%d in %q", x, y, d.Text().String())
			}
			if tc.unique {
				tt.Type("X")
				if got, want := st.Markdown(), tc.prefix+"\n\nold\n\nX\n\nend2"; got != want {
					t.Fatalf("replaced text %q, want %q", got, want)
				}
			}
		})
	}
}
