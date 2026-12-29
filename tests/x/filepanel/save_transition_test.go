package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFailedDuplicateDuringLoading(t *testing.T) {
	w := openSession(t, "doc.go", false)
	w.save()
	w.selectDocument(&filepanel.Document{
		Path: "doc.go", Loading: true,
	})
	w.replies[0]("", context.Canceled)
	w.Frame()
	w.selectDocument(w.doc.Peek())
	w.expectWrites(t, 1, "1", "B")
}

func TestResetDoesNotSubmitRestoredDraft(t *testing.T) {
	for _, view := range []bool{false, true} {
		w := openFileWindow(t, view, true, &filepanel.Document{
			Path: "doc.go", Revision: "1",
			Content: "A", Draft: new("B"),
		})
		w.replace("C")
		w.save()

		if view {
			w.view.Reset()
		} else {
			w.panel.Reset()
		}
		w.Frame()
		w.Advance(time.Second)

		if len(w.requests) != 1 {
			t.Errorf("view=%t writes=%v", view, w.requests)
		}
	}
}

func TestMoveSaveAfterPublication(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.save()

	w.root.Set("second")
	w.Frame()
	w.publish("remote", "R")
	w.Frame()

	w.replace("BC")
	w.save()

	w.replies[0]("2", nil)
	w.Frame()

	w.expectWrites(t, 2, "1", "BC")
}

func TestMoveReceiptAfterDetach(t *testing.T) {
	w := newSaveWindow(t, true, true)
	w.save()
	w.replace("BC")

	w.root.Set("second")
	w.Frame()

	w.visible.Set(false)
	w.Frame()
	w.visible.Set(true)
	w.Frame()

	w.replies[0]("2", nil)
	w.Frame()
	w.Advance(time.Second)

	w.expectWrites(t, 1, "1", "B")
}

func TestMoveCancelsLoadingSave(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.save()
	w.replace("BC")
	w.save()

	w.doc.Set(&filepanel.Document{
		Path: "doc.go", Loading: true,
	})
	w.Frame()

	w.replies[0]("", context.Canceled)
	w.Frame()

	w.root.Set("second")
	w.Frame()
	w.publish("1", "")
	w.Frame()

	w.expectWrites(t, 1, "1", "B")
}

func TestMoveUndoBeforeReceipt(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.save()
	w.root.Set("second")
	w.Frame()
	w.publish("remote", "R")
	w.Frame()
	w.Key(ui.Cmd, ui.KeyZ)
	w.Frame()
	w.Frame()
	if got := fileViewText(&w.view, "doc.go"); got != "R" {
		t.Fatalf("undo restored %q", got)
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.expectWrites(t, 1, "1", "B")
}

func TestReopenAfterReset(t *testing.T) {
	for _, mode := range []string{"panel", "view"} {
		t.Run(mode, func(t *testing.T) {
			w := openDraftWindow(t, mode == "view", true, "doc.go", "A")
			d := &filepanel.Document{Path: "doc.go", Revision: "1", Content: "A", Draft: new("B")}
			if mode == "view" {
				w.view.Reset()
				w.doc.Set(nil)
				w.Frame()
				w.doc.Set(d)
			} else {
				w.panel.Reset()
				w.selectDocument(nil)
				w.selectDocument(d)
			}
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
		})
	}
}

func TestResetViewSaveControls(t *testing.T) {
	w := openFileWindow(t, true, true, &filepanel.Document{Path: "doc.go", Revision: "1", Content: "A", Draft: new("B")})
	w.replace("C")
	w.save()
	w.view.Reset()
	w.Frame()
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "C")
	w.expectSaveControls(t, true, true)
}

func (w *saveWindow) expectSaveControls(t *testing.T, dirty, manual bool) {
	t.Helper()
	_, dot := w.Find("Unsaved changes")
	_, save := w.AccessByRole(ui.RoleButton, "Save")
	if w.view.HasUnsavedChanges() != dirty || dot != (dirty && manual) || save != manual {
		t.Fatalf("dirty=%t dot=%t save=%t, want dirty=%t manual=%t", w.view.HasUnsavedChanges(), dot, save, dirty, manual)
	}
}

func TestMoveWithReceipt(t *testing.T) {
	for _, mode := range []string{"success", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, true, true)
			w.save()
			w.replace("BC")
			w.ctx.Post(func() {
				w.root.Set("second")
				if mode == "cancel" {
					w.replies[0]("", context.Canceled)
				} else {
					w.replies[0]("2", nil)
				}
			})
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 2, "1", "BC")
		})
	}
}

func TestMoveBeforeTimerShowsManualSave(t *testing.T) {
	w := newSaveWindow(t, true, true)
	w.root.Set("second")
	w.Frame()
	w.Advance(time.Second)
	if len(w.requests) != 0 {
		t.Fatalf("old timer crossed the move: %v", w.requests)
	}
	w.expectSaveControls(t, true, true)
	w.save()
	w.expectWrites(t, 1, "1", "B")
}
