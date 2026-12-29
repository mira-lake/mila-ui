package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRemountConflictAfterEdit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.selectDocument(&filepanel.Document{Path: path, Revision: "2", Content: "R", Draft: new("B")})
			changes := 0
			w.onDraft = func() { changes++ }
			clickEditorBody(t, w.Tester, path)
			w.replace("C")
			w.visible.Set(false)
			w.Frame()
			w.visible.Set(true)
			w.Frame()
			w.Advance(time.Second)
			w.expectDraft(t, path, "C", true)
			if changes != 1 || len(w.requests) != 0 {
				t.Fatalf("changes=%d writes=%v", changes, w.requests)
			}
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 1, "1", "C")
		})
	}
}

func TestReplacementDraftAfterConfirmation(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"history", "delayed"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				w := openSession(t, path, false)
				w.replies[0]("2", nil)
				w.Frame()
				var open []string
				doc := &filepanel.Document{Path: path, Revision: "2", Content: "B", Draft: new("C")}
				if mode == "history" {
					open = []string{path, "other.go"}
				} else {
					doc.Revision, doc.Content = "1", "A"
				}
				w.data.Set(&filepanel.Data{OpenFiles: open, Document: &filepanel.Document{Path: "other.go"}})
				w.Frame()
				changes := 0
				w.onDraft = func() { changes++ }
				w.draft = func() string { return *doc.Draft }
				w.selectDocument(doc)
				w.expectDraft(t, path, "C", true)
				clickEditorBody(t, w.Tester, path)
				w.Key(ui.Cmd, ui.KeyEnd)
				w.Type("X")
				w.Frame()
				w.expectDraft(t, path, "CX", true)
				w.save()
				w.expectWrites(t, 2, "2", "CX")
				w.replies[1]("3", nil)
				w.Frame()
				w.expectDraft(t, path, "CX", false)
				if changes != 2 {
					t.Fatalf("draft notifications=%d", changes)
				}
			})
		}
	}
}

func TestRemountDuringConflictSave(t *testing.T) {
	w := mountSession(t, "doc.go", true, 760)
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "2", Content: "R", Draft: new("B")})
	clickEditorBody(t, w.Tester, "doc.go")
	w.replace("C")
	w.save()
	w.visible.Set(false)
	w.Frame()
	w.visible.Set(true)
	w.Frame()
	w.expectDraft(t, "doc.go", "C", true)
	w.replies[0]("3", nil)
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "C")
	w.expectDraft(t, "doc.go", "C", false)
}

func TestRemountAfterSavingPastImportedDraft(t *testing.T) {
	w := mountPanelDocument(t, &filepanel.Document{Path: "doc.go", Revision: "1", Content: "A", Draft: new("B")}, true, 760)
	w.replace("C")
	w.save()
	w.replies[0]("2", nil)
	w.Frame()
	w.visible.Set(false)
	w.Frame()
	w.visible.Set(true)
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "C")
	w.expectDraft(t, "doc.go", "C", false)
}
