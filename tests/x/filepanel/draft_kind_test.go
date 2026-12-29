package filepanel_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestKindChangeReplacesDraft(t *testing.T) {
	for _, action := range []string{"idle", "receipt"} {
		t.Run(action, func(t *testing.T) {
			w := mountSession(t, "doc.go", false, 760)
			w.expectDraft(t, "doc.go", "B", true)
			releases := 0
			w.onDraft = func() {
				if w.draft == nil {
					releases++
				}
			}
			before := 0
			if action == "receipt" {
				w.save()
				w.expectWrites(t, 1, "1", "B")
				before = 1
			}
			w.draft = func() string { return "C" }
			doc := &filepanel.Document{Path: "doc.go", Revision: "2", Kind: filepanel.KindMarkdown, Content: "R", Draft: new(w.draft())}
			if action == "receipt" {
				w.ctx.Post(func() {
					w.data.Set(&filepanel.Data{Document: doc})
					w.replies[0]("saved", nil)
				})
				w.Frame()
			} else {
				w.selectDocument(doc)
			}
			if w.draft == nil || w.draft() != "C" || releases != 0 || w.panel.Markdown.Markdown() != "C" || len(w.requests) != before {
				t.Errorf("reader %v releases %d text %q writes %+v", w.draft != nil, releases, w.panel.Markdown.Markdown(), w.requests)
			}
			clickEditorBody(t, w.Tester, "doc.go")
			w.save()
			w.expectWrites(t, before+1, "2", "C")
		})
	}
}
