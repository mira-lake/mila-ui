package filepanel_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestKindChangeReplacesDraft(t *testing.T) {
	w := mountSession(t, "doc.go", false, 760)
	w.expectDraft(t, "doc.go", "B", true)
	releases := 0
	w.onDraft = func() {
		if w.draft == nil {
			releases++
		}
	}
	w.draft = func() string { return "C" }
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "2", Kind: filepanel.KindMarkdown, Content: "R", Draft: new(w.draft())})
	if w.draft == nil || w.draft() != "C" || releases != 0 || w.panel.Markdown.Markdown() != "C" || len(w.requests) != 0 {
		t.Errorf("reader %v releases %d text %q writes %+v", w.draft != nil, releases, w.panel.Markdown.Markdown(), w.requests)
	}
	clickEditorBody(t, w.Tester, "doc.go")
	w.save()
	w.expectWrites(t, 1, "2", "C")
}
