package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownEditorFormsRenderAndSwitchSamples(t *testing.T) {
	s := New()
	defer s.Close()
	s.locale = "en"

	for _, tc := range []struct {
		code  string
		id    string
		index int
	}{
		{"MarkdownEditor-01", "markdown-editor-rich", 826},
		{"MarkdownEditor-02", "markdown-editor-frameless", 827},
	} {
		entry, ok := LookupCatalogCode(tc.code)
		if !ok {
			t.Fatalf("missing catalog entry %s", tc.code)
		}
		if entry.ID != tc.id || entry.Index != tc.index || entry.Guide != "markdown-editor" {
			t.Fatalf("%s metadata mismatch: id=%q index=%d guide=%q", tc.code, entry.ID, entry.Index, entry.Guide)
		}
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + tc.code)
		tt := ui.NewTesterWith(s.View, 1280, 900, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.HasText(tc.code) {
			t.Fatalf("%s page did not render expected code label; texts=%v", tc.code, tt.Texts())
		}
	}

	// Switch MarkdownEditor-01 samples and verify frontmatter / lossy guardrails.
	d := s.MarkdownEditors.form(0, false)
	d.loadSample("en", "doc")
	info := d.Editor.Info()
	if !info.HasFrontmatter || info.CodeFenceCount != 2 {
		t.Fatalf("engineering doc sample info = %+v, want frontmatter + 2 code fences", info)
	}
	d.loadSample("en", "table")
	if !d.Editor.Info().HasTables || !d.Editor.Info().HasHTMLBlocks {
		t.Fatalf("table guardrail sample info = %+v, want tables + html blocks", d.Editor.Info())
	}
}
