package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFileViewWaitsForCompletion(t *testing.T) {
	w := openFileInput(t, true, "doc.go", "", false)
	w.Type("draft")
	w.Key(ui.Cmd, ui.KeyS)
	w.Frame()
	if len(w.saves) != 1 || !w.view.HasUnsavedChanges() {
		t.Fatal("returning from OnSave acknowledged an unfinished write")
	}
}

func TestSaveRequestIdentity(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := openFileInput(t, surface == "view", path, "A", false)
				dirty := func() bool {
					if surface == "view" {
						return w.view.HasUnsavedChanges()
					}
					return w.panel.HasUnsavedChanges(path)
				}
				var id uint64
				save := func(text, revision string) {
					t.Helper()
					w.Key(ui.Cmd, ui.KeyA)
					w.Type(text)
					w.source.Buffer.EndGroup()
					n := len(w.requests)
					w.Key(ui.Cmd, ui.KeyS)
					w.Frame()
					if len(w.requests) != n+1 {
						t.Fatalf("save %q missing: %v", text, w.requests)
					}
					req := w.requests[n]
					if req.ID <= id || req.Content != text || req.Path != path || req.Revision != revision || !dirty() {
						t.Fatalf("unexpected request or early acknowledgement: %+v", req)
					}
					id = req.ID
				}
				save("B", "1")
				w.complete[0]("first", nil)
				save("C", "first")
				w.complete[1]("second", nil)
				save("B", "second")
				w.complete[2]("new", nil)
				w.complete[1]("older", nil)
				w.complete[0]("", context.Canceled)
				w.complete[2]("", context.Canceled)
				w.Frame()
				if dirty() || !w.source.Buffer.CanUndo() {
					t.Fatal("late replies replaced the latest confirmation or lost undo")
				}
				save("D", "new")
				w.complete[3]("next", nil)
				save("E", "next")
				w.complete[4]("", context.Canceled)
				w.complete[3]("next", nil)
				w.complete[4]("ignored", nil)
				w.Frame()
				if !dirty() || w.source.Buffer.String() != "E" {
					t.Fatal("failure discarded newer edits")
				}
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				if dirty() || w.source.Buffer.String() != "D" {
					t.Fatalf("after undo: text=%q dirty=%v, want clean D", w.source.Buffer.String(), dirty())
				}
				save("F", "next")
				w.Key(ui.Cmd, ui.KeyA)
				w.Type("G")
				w.Key(ui.Cmd, ui.KeyS)
				if len(w.requests) != 6 {
					t.Fatal("overlapping write")
				}
				w.complete[5]("", context.Canceled)
				if len(w.requests) != 7 || w.requests[6].Revision != "next" || w.requests[6].Content != "G" {
					t.Fatal("missing queued draft after failure")
				}
				w.complete[6]("last", nil)
				w.Frame()
				if dirty() {
					t.Fatal("failure removed a newer pending save")
				}
			})
		}
	}
}

func TestSaveFailurePausesOnlyUnchangedDraft(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := openFileInput(t, surface == "view", path, "", true)
				w.Type("B")
				w.Advance(time.Second)
				if len(w.requests) != 1 {
					t.Fatalf("requests: %v", w.requests)
				}
				w.complete[0]("", context.Canceled)
				for range 3 {
					w.panel.Refresh()
					w.view.Refresh()
					w.Frame()
					w.Advance(time.Second)
				}
				if len(w.saves) != 1 || !w.source.Buffer.Modified() {
					t.Fatalf("failure retried or cleared draft: %v", w.saves)
				}
				w.Type("C")
				w.Advance(time.Second)
				if len(w.saves) != 2 || w.saves[1] != "BC" {
					t.Fatalf("edit did not resume saving: %v", w.saves)
				}
				w.Type("D")
				w.Frame()
				w.complete[1]("", context.Canceled)
				w.Advance(time.Second)
				if len(w.saves) != 3 || w.saves[2] != "BCD" {
					t.Fatalf("late failure canceled a newer timer: %v", w.saves)
				}
				w.complete[2]("2", nil)
				w.Frame()
				if w.source.Buffer.Modified() {
					t.Fatal("success left the saved version dirty")
				}
			})
		}
	}
}

func TestSaveDocumentBeforeCompletion(t *testing.T) {
	var st filepanel.State
	data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "1"}})
	var done func(string, error)
	tt := panelTester(t, func() {
		filepanel.Panel(&st, data, filepanel.Options{Width: 760, Prefs: &filepanel.Prefs{TreeClosed: true}, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) { done = complete }})
	}, 760, 560)
	clickEditorBody(t, tt, "doc.go")
	buf := st.Code.Buffer
	tt.Type("B")
	tt.Key(ui.Cmd, ui.KeyS)
	data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "2", Content: "B"}})
	tt.Frame()
	if st.Code.Buffer != buf || !buf.Modified() {
		t.Fatal("snapshot alone acknowledged save")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	done("2", nil)
	tt.Frame()
	if !buf.Modified() || !st.HasUnsavedChanges("doc.go") {
		t.Fatal("late success failed to move the native saved marker")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if buf.Modified() {
		t.Fatal("redo to saved snapshot stayed dirty")
	}
}

func TestRetainedSaveCompletion(t *testing.T) {
	var s filepanel.ViewState
	visible := ui.NewSignal(true)
	doc := ui.NewSignal(&filepanel.Document{Path: "doc.go", Revision: "1"})
	var requests []filepanel.SaveRequest
	var receipts []func(string, error)
	tt := panelTester(t, func() {
		ui.Show(visible.Get, func() {
			filepanel.View(&s, doc, filepanel.ViewOptions{RetainOnUnmount: true, OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
				requests = append(requests, req)
				receipts = append(receipts, complete)
			}})
		})
	}, 760, 560)
	submit := func() {
		t.Helper()
		visible.Set(true)
		tt.Frame()
		clickEditorBody(t, tt, "doc.go")
		tt.Type("B")
		tt.Key(ui.Cmd, ui.KeyS)
		visible.Set(false)
		tt.Frame()
	}
	submit()
	receipts[0]("2", nil)
	if s.HasUnsavedChanges() {
		t.Fatal("retained document missed completion")
	}
	doc.Set(&filepanel.Document{Path: "doc.go", Content: "B", Revision: "2"})
	submit()
	s.Reset()
	submit()
	receipts[1]("late", nil)
	if !s.HasUnsavedChanges() || requests[2].ID <= requests[1].ID {
		t.Fatal("reset reused a request or accepted a stale reply")
	}
	receipts[2]("3", nil)
	if s.HasUnsavedChanges() {
		t.Fatal("new completion ignored")
	}
}
