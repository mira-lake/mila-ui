package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestUndoDuringWriteProtectsClose(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, kind := range []string{"view", "panel"} {
			t.Run(kind+"/"+path, func(t *testing.T) {
				w := openDraftWindow(t, kind == "view", false, path, "A")
				w.replace("B")
				w.save()
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				dirty := func() bool {
					if kind == "view" {
						return w.view.HasUnsavedChanges()
					}
					return w.panel.HasUnsavedChanges(path)
				}
				if !dirty() {
					t.Fatal("undo unprotected while write pending")
				}
				w.replies[0]("", context.Canceled)
				w.Frame()
				if dirty() {
					t.Fatal("failed write still protects undo")
				}
			})
		}
	}
}

func TestMoveSerializesWrites(t *testing.T) {
	w := newSaveWindow(t, true, true)
	w.Advance(time.Second)
	w.root.Set("second")
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "B")
	w.replies[0]("2", nil)
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 2, "1", "B")
}

func TestResumeUndoAutoSave(t *testing.T) {
	w := openDraftWindow(t, true, true, "doc.go", "A")
	w.replace("B")
	w.save()
	w.visible.Set(false)
	w.Frame()
	w.visible.Set(true)
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.go")
	w.Key(ui.Cmd, ui.KeyZ)
	w.Frame()
	w.replies[0]("2", nil)
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 2, "2", "A")
}

func TestQueuedSaveResumesAfterLoading(t *testing.T) {
	for _, kind := range []string{"panel", "view"} {
		t.Run(kind, func(t *testing.T) {
			w := newSaveWindow(t, kind == "view", false)
			w.save()
			w.replace("BC")
			w.save()
			loading := &filepanel.Document{Path: "doc.go", Loading: true}
			w.doc.Set(loading)
			w.selectDocument(loading)
			w.replies[0]("2", nil)
			w.Frame()
			w.expectWrites(t, 1, "1", "B")
			w.publish("2", "B")
			w.Frame()
			w.expectWrites(t, 2, "2", "BC")
		})
	}
}
