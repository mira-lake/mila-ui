package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestSaveEchoAfterExternalLoad(t *testing.T) {
	w := openSession(t, "doc.go", false)
	w.replies[0]("2", nil)
	w.publish("3", "C")
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.go")
	w.replace("CD")
	w.publish("2", "B")
	w.Frame()
	if got := w.panel.Code.Buffer.String(); got != "CD" || w.draft == nil || w.draft() != "CD" {
		t.Fatalf("late echo left %q, draft retained %v", got, w.draft != nil)
	}
	w.save()
	w.expectWrites(t, 2, "3", "CD")
}

func TestPanelDraftRemount(t *testing.T) {
	for _, path := range []string{"doc.go", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			var w saveWindow
			visible := ui.NewSignal(true)
			doc := &filepanel.Document{Path: path, Revision: "1", Content: "base"}
			w.data = ui.NewSignal(&filepanel.Data{Document: doc})
			w.Tester = panelTester(t, func() {
				ui.Show(visible.Get, func() { filepanel.Panel(&w.panel, w.data, filepanel.Options{}) })
			}, 760, 560)
			w.Frame()
			clickEditorBody(t, w.Tester, path)
			w.replace("draft")
			w.leaveDocument()
			if !w.panel.HasUnsavedChanges(path) {
				t.Fatal("draft not parked")
			}
			visible.Set(false)
			w.Frame()
			if !w.panel.HasUnsavedChanges(path) {
				t.Error("detaching discarded the parked draft")
			}
			visible.Set(true)
			w.Frame()
			w.selectDocument(doc)
			if got := w.panelText(path); got != "draft" {
				t.Fatalf("restored %q", got)
			}
		})
	}
}

func TestAutoSaveLoadedDraft(t *testing.T) {
	w := openDraftWindow(t, false, true, "doc.go", "base")
	draft := "edited"
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "2", Content: "updated", Draft: &draft})
	w.Advance(time.Second)
	w.expectWrites(t, 1, "2", draft)
}

func TestPanelAutoSaveRemount(t *testing.T) {
	var state filepanel.State
	visible := ui.NewSignal(true)
	doc := &filepanel.Document{Path: "doc.go", Content: "base"}
	var writes []string
	tt := panelTester(t, func() {
		ui.Show(visible.Get, func() {
			filepanel.Panel(&state, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{
				Prefs:  &filepanel.Prefs{AutoSave: true, TreeClosed: true},
				OnSave: func(r filepanel.SaveRequest, _ func(string, error)) { writes = append(writes, r.Content) },
			})
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("draft")
	visible.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if len(writes) != 0 {
		t.Fatalf("detached writes %q", writes)
	}
	visible.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if len(writes) != 1 || writes[0] != "draft" {
		t.Fatalf("remounted writes %q", writes)
	}
}
