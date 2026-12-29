package filepanel_test

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestReloadDropsQueuedSaveBeforeNotification(t *testing.T) {
	for _, action := range []string{"refresh", "republish", "return"} {
		t.Run(action, func(t *testing.T) {
			w := openSession(t, "doc.go", true)
			w.replace("BC")
			w.save()
			w.publish("3", "R")
			w.Frame()
			if action == "return" {
				w.leaveDocument()
			}
			w.onDraft = func() {
				w.onDraft = nil
				if w.draft != nil {
					t.Fatal("discarded text offered as a draft")
				}
				if action == "refresh" {
					w.panel.Refresh()
				} else {
					w.data.Set(&filepanel.Data{Document: w.doc.Peek()})
				}
			}
			w.replies[0]("2", nil)
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			if w.onDraft != nil || w.panelText("doc.go") != "R" || w.panel.HasUnsavedChanges("doc.go") {
				t.Fatal("reloading from the notification restored discarded text")
			}
		})
	}
}

func TestLeaveFromReloadNotification(t *testing.T) {
	for _, mode := range []string{"auto", "manual"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "doc.go", mode == "auto")
			w.replace("BC")
			w.publish("3", "R")
			w.Frame()
			w.onDraft = func() {
				w.onDraft = nil
				w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go", Revision: "1"}})
				if w.panel.HasUnsavedChanges("doc.go") {
					t.Error("host observed discarded text after switching away")
				}
			}
			w.replies[0]("2", nil)
			w.Frame()
			w.expectWrites(t, 1, "1", "B")
			if w.onDraft != nil || w.panel.HasUnsavedChanges("doc.go") {
				t.Fatal("leaving during reload retained superseded text")
			}
			w.selectDocument(w.doc.Peek())
			if w.panelText("doc.go") != "R" {
				t.Fatal("reopened a stale draft")
			}
		})
	}
}

func TestSaveNotificationFlushesAnotherPath(t *testing.T) {
	for _, mode := range []string{"queued", "clean"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "doc.go", true)
			buf := w.panel.Code.Buffer
			if mode == "queued" {
				w.replace("BC")
			}
			w.leaveDocument()
			clickEditorBody(t, w.Tester, "other.go")
			w.replace("XY")
			w.onDraft = func() {
				w.onDraft = nil
				w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "third.go", Revision: "1"}})
			}
			w.replies[0]("2", nil)
			w.Frame()
			if w.onDraft != nil {
				t.Fatal("missing draft notification")
			}
			if mode == "queued" {
				w.expectWrites(t, 3, "other", "XY")
				if req := w.requests[1]; req.Path != "doc.go" || req.Revision != "2" || req.Content != "BC" {
					t.Fatalf("missing follow-up before the host switched tabs: %+v", req)
				}
			} else {
				w.expectWrites(t, 2, "other", "XY")
				w.selectDocument(w.doc.Peek())
				if w.panel.Code.Buffer == buf || w.panelText("doc.go") != "B" || w.panel.Code.Buffer.CanUndo() {
					t.Fatal("expected a fresh editor at the confirmed version")
				}
			}
		})
	}
}
