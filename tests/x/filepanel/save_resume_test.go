package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestResumePendingRelease(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, draft := range []string{"B", "C"} {
			t.Run(path+"/"+draft, func(t *testing.T) {
				w := openSession(t, path, true)
				w.visible.Set(false)
				w.Frame()
				w.replies[0]("2", nil)
				d := &filepanel.Document{Path: path, Content: "R", Revision: "3", Draft: &draft}
				if draft == "C" {
					d.Content, d.Revision = "B", "2"
				}
				w.data.Set(&filepanel.Data{Document: d})
				w.onDraft = func() {
					if w.draft == nil {
						w.publish("3", "R")
					}
				}
				w.visible.Set(true)
				w.Frame()
				if draft == "C" {
					if w.draft == nil || w.panelText(path) != "C" {
						t.Fatal("cleared replacement draft")
					}
					return
				}
				w.Advance(time.Second)
				if w.draft != nil || w.panelText(path) != "R" || len(w.requests) != 1 {
					t.Fatalf("text %q, writes %+v", w.panelText(path), w.requests)
				}
			})
		}
	}
}

func TestResumeUnsentWrite(t *testing.T) {
	w := openSession(t, "doc.go", true)
	w.leaveDocument()
	other := w.data.Peek()
	clickEditorBody(t, w.Tester, "other.go")
	w.replace("XY")
	w.onDraft = func() {
		w.data.Set(&filepanel.Data{Document: w.doc.Peek()})
		ui.Flush()
		w.visible.Set(false)
		ui.Flush()
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.data.Set(other)
	w.visible.Set(true)
	w.Frame()
	clickEditorBody(t, w.Tester, "other.go")
	w.replace("XYZ")
	w.save()
	w.expectWrites(t, 2, "other", "XYZ")
}

func TestResumeWithdrawnDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountPanelDocument(t, &filepanel.Document{Path: path, Content: "A", Revision: "1"}, true, 760)
			draft := "B"
			w.selectDocument(&filepanel.Document{Path: path, Content: "A", Revision: "2", Draft: &draft})
			if got := w.panelText(path); got != draft {
				t.Fatalf("restored draft %q", got)
			}
			clickEditorBody(t, w.Tester, path)
			w.replace("A")
			if w.panel.HasUnsavedChanges(path) {
				t.Fatal("not restored")
			}
			w.visible.Set(false)
			w.Frame()
			w.visible.Set(true)
			w.Frame()
			w.Advance(time.Second)
			if w.panelText(path) != "A" || len(w.requests) != 0 {
				t.Fatalf("text %q, writes %+v", w.panelText(path), w.requests)
			}
			clickEditorBody(t, w.Tester, path)
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			if w.panelText(path) != "B" {
				t.Fatal("lost undo")
			}
		})
	}
}

func TestResumeAfterDetachedFailure(t *testing.T) {
	w := mountSession(t, "doc.go", false, 760)
	d := &filepanel.Data{RootPath: "workspace", Document: w.doc.Peek()}
	w.data.Set(d)
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.go")
	w.replace("B")
	w.save()
	w.replace("BC")
	w.visible.Set(false)
	w.Frame()
	w.data.Set(&filepanel.Data{})
	w.replies[0]("", context.Canceled)
	w.data.Set(d)
	w.visible.Set(true)
	w.Frame()
	if w.panelText("doc.go") != "BC" || !w.panel.HasUnsavedChanges("doc.go") {
		t.Fatalf("lost draft: %q", w.panelText("doc.go"))
	}
}
