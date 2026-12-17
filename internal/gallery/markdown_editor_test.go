package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		if !tt.HasText(tc.code) {
			t.Fatalf("%s page did not render expected code label; texts=%v", tc.code, tt.Texts())
		}
		detail := entry.sections(s)
		if detail.BuildCode != nil || detail.resolveCode() != compiledExample(tc.code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", tc.code, detail.BuildCode != nil)
		}
		tt.Close()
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

func TestMarkdownEditorSampleReleasesSourceFocus(t *testing.T) {
	d := newMarkdownEditorDemo(0)
	d.Editor.SetMode(markdowneditor.ModeSource)
	tt := newGalleryTester(t, func() {
		markdowneditor.MarkdownEditor(&d.Editor, markdowneditor.Options{Label: prop.Str("Source"), Height: 420, ReadOnly: d.ReadOnly.Get})
		renderMarkdownEditorSettings(d)
	}, 850, 570)
	focusGalleryEditor(t, tt, "Source")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("draft")
	if !d.Editor.Dirty() {
		t.Fatal("source editor did not change the draft")
	}
	d.loadSample("zh-Hans", "doc")
	tt.Frame()
	if tt.Focused("Source") || d.Editor.Dirty() || d.Editor.CanUndo() {
		t.Fatal("new sample inherited the old editor's focus or history")
	}
	tt.Type("unclaimed")
	if d.Editor.Markdown() != markdownEditorSample("zh-Hans", 0, "doc") {
		t.Fatal("input reached the replacement sample without focus")
	}
	mustClick(t, tt, mdEditorCopy("zh-Hans", "ReadOnly"))
	if !d.ReadOnly.Peek() {
		t.Fatal("setting did not toggle live read-only state")
	}
	s := New()
	defer s.Close()
	if detail := s.markdownEditorSections(0); detail.BuildCode != nil || detail.resolveCode() != compiledExample("MarkdownEditor-01") {
		t.Fatalf("MarkdownEditor-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestMarkdownEditor02PanelHeaderUsesConcreteObjectTitle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownEditor-02")
	tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	d := s.MarkdownEditors.Forms[1]
	if !tt.HasText(galleryText("en", "callPlanTitle")) || !tt.HasText("review-notes.md") {
		t.Fatalf("MarkdownEditor-02 missing concrete English header title or filename; texts=%v", tt.Texts())
	}
	if tt.HasText(mdEditorCopy("en", "InspectorTitle")) {
		t.Fatal("MarkdownEditor-02 panel header still repeats generic Inspector notes title")
	}
	if !strings.Contains(d.Editor.Markdown(), "## Inspector Notes") {
		t.Fatalf("MarkdownEditor-02 body heading missing in English sample: %q", d.Editor.Markdown())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !tt.HasText(galleryText("zh-Hans", "callPlanTitle")) {
		t.Fatalf("MarkdownEditor-02 missing localized Chinese header; texts=%v", tt.Texts())
	}
	if !strings.Contains(d.Editor.Markdown(), "## 侧栏说明") {
		t.Fatalf("MarkdownEditor-02 body heading missing in Chinese sample: %q", d.Editor.Markdown())
	}
	if tt.HasText(mdEditorCopy("zh-Hans", "InspectorTitle")) {
		t.Fatal("MarkdownEditor-02 panel header still shows generic Chinese inspector title")
	}
}
