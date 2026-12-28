package filepanel_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
	"testing"
	"time"
)

func TestViewMoveDuringSave(t *testing.T) {
	for _, mode := range []string{"external", "retry"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, true, true)
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			if mode == "external" {
				w.publish("remote", "R")
				w.Frame()
			}
			w.root.Set("moved")
			w.Frame()
			w.replies[0]("retired", nil)
			w.Advance(time.Second)
			if mode == "external" {
				w.expectWrites(t, 1, "1", "B")
				if _, ok := w.AccessByRole(ui.RoleButton, "Save"); !ok {
					t.Fatal("migration lost pending conflict")
				}
				w.save()
			}
			w.expectWrites(t, 2, "1", "B")
		})
	}
}
func TestViewUndoUsesLiveHost(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, true, true, path, "A")
			w.replace("B")
			w.publish("3", "R")
			w.Frame()
			w.doc.Set(&filepanel.Document{Path: path, Revision: "1", Content: "A"})
			w.Frame()
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.Frame()
			if got := fileViewText(&w.view, path); got != "A" || w.view.HasUnsavedChanges() {
				t.Fatalf("after undo got %q", got)
			}
			clickEditorBody(t, w.Tester, path)
			w.replace("C")
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "C")
		})
	}
}
func TestViewReceiptWhileComposingAfterUndo(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := newDraftWindow(t, true, true, path)
			w.save()
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.Compose("pending", 7)
			w.Frame()
			w.replies[0]("2", nil)
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			w.Compose("", 0)
			w.Frame()
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 2, "2", "")
		})
	}
}
