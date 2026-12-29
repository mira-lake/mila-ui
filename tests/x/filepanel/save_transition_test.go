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
