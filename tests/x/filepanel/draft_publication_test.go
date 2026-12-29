package filepanel_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDeferredHostDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, rev := range []string{"1", "2", "3", "park"} {
			t.Run(path+"/"+rev, func(t *testing.T) {
				w := mountPanelDocument(t, &filepanel.Document{Path: path, Revision: "1", Content: "A"}, true, 760)
				events := w.recordDrafts()
				w.replace("B")
				w.save()
				w.expectWrites(t, 1, "1", "B")
				parked := rev == "park"
				if parked {
					rev = "3"
				} else {
					w.visible.Set(false)
					w.Frame()
				}
				d := &filepanel.Document{Path: path, Revision: rev, Content: map[string]string{"1": "A", "2": "B", "3": "external"}[rev], Draft: new("NEW")}
				show := func(doc *filepanel.Document) {
					w.data.Set(&filepanel.Data{Document: doc, OpenFiles: []string{path, "other.go"}})
					w.Frame()
				}
				w.draft = func() string { return *d.Draft }
				show(d)
				if parked {
					show(&filepanel.Document{Path: "other.go"})
				}
				w.replies[0]("2", nil)
				w.Frame()
				if parked {
					show(d)
				} else {
					w.visible.Set(true)
					w.Frame()
				}
				w.expectDraft(t, path, "NEW", true)
				if !slices.Equal(*events, []string{"B"}) {
					t.Errorf("draft notices %v", *events)
				}
				w.Advance(time.Second)
				if rev == "1" {
					rev = "2"
				}
				w.expectWrites(t, 2, rev, "NEW")
				w.replies[1]("4", nil)
				w.Frame()
				w.expectDraft(t, path, "NEW", false)
				if !slices.Equal(*events, []string{"B", "release"}) {
					t.Fatalf("draft notices %v", *events)
				}
			})
		}
	}
}

func TestPeerAfterReopeningConfirmedFile(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			events := w.recordDrafts()
			w.save()
			w.expectWrites(t, 1, "1", "B")
			w.replies[0]("2", nil)
			w.Frame()
			w.leaveDocument()
			w.selectDocument(w.doc.Peek())
			w.expectDraft(t, path, "B", false)
			if path == "doc.go" {
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				return
			}
			w.panel.Markdown.MarkSavedAs("PEER")
			w.Frame()
			w.expectDraft(t, path, "B", true)
			w.expectPanelControls(t, path, false)
			w.Advance(time.Second)
			w.expectWrites(t, 2, "2", "B")
			w.replies[1]("3", nil)
			w.Frame()
			if !slices.Equal(*events, []string{"release", "B", "release"}) {
				t.Fatalf("draft notices %v", *events)
			}
		})
	}
}

func TestLateDraftOnTabReturn(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			d := filepanel.Document{Path: path, Revision: "1", Content: "A"}
			w := mountPanelDocument(t, &d, false, 760)
			show := func(doc *filepanel.Document) {
				w.data.Set(&filepanel.Data{Document: doc, OpenFiles: []string{path, "other.go"}})
				w.Frame()
			}
			restored := d
			restored.Draft = new("A recovered")
			w.draft = func() string { return *restored.Draft }
			show(&restored)
			show(&filepanel.Document{Path: "other.go"})
			show(&restored)
			w.expectDraft(t, path, "A recovered", true)
			clickEditorBody(t, w.Tester, path)
			w.Key(ui.Cmd, ui.KeyEnd)
			w.Type("X")
			w.Frame()
			w.expectDraft(t, path, "A recoveredX", true)
			w.save()
			w.expectWrites(t, 1, "1", "A recoveredX")
			w.replies[0]("", nil)
			w.Frame()
			show(&filepanel.Document{Path: "other.go"})
			show(&restored)
			w.expectDraft(t, path, "A recoveredX", false)
		})
	}
}

func TestLateDraftWhileTabHasLocalEdits(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, false, 760)
			show := func(doc *filepanel.Document) {
				w.data.Set(&filepanel.Data{Document: doc, OpenFiles: []string{path, "other.go"}})
				w.Frame()
			}
			other := &filepanel.Document{Path: "other.go"}
			show(other)
			restored := *w.doc.Peek()
			restored.Draft = new("A recovered")
			show(&restored)
			if got := w.panelText(path); got != "B" {
				t.Fatalf("lost local edit: %q", got)
			}
			clickEditorBody(t, w.Tester, path)
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			if got := w.panelText(path); got != "A" {
				t.Fatalf("undo got %q", got)
			}
			show(other)
			show(&restored)
			if got := w.panelText(path); got != *restored.Draft || !w.panel.HasUnsavedChanges(path) {
				t.Fatalf("reopened %q, want restored draft", got)
			}
		})
	}
}

func TestDraftEchoAfterUnversionedSaves(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, false, false, path, "A")
			w.replace("B")
			echo := *w.doc.Peek()
			echo.Draft = new(w.panelText(path))
			w.selectDocument(&echo)
			for i, text := range []string{"B", "C"} {
				if i > 0 {
					w.replace(text)
				}
				w.save()
				w.expectWrites(t, i+1, "1", text)
				w.replies[i]("", nil)
				w.Frame()
			}
			w.leaveDocument()
			w.selectDocument(&echo)
			if got := w.panelText(path); got != "C" || w.panel.HasUnsavedChanges(path) {
				t.Fatalf("reopened %q, want saved C", got)
			}
		})
	}
}
