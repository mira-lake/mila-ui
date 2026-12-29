package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

type saveWindow struct {
	*ui.Tester
	ctx      *ui.Context
	panel    filepanel.State
	view     filepanel.ViewState
	root     *ui.Signal[string]
	visible  *ui.Signal[bool]
	disabled *ui.Signal[bool]
	doc      *ui.Signal[*filepanel.Document]
	data     *ui.Signal[*filepanel.Data]
	requests []filepanel.SaveRequest
	replies  []func(string, error)
	dirty    bool
	prefs    *filepanel.Prefs
	ro       *ui.Signal[bool]
}

func newSaveWindow(t *testing.T, standalone, auto bool) *saveWindow {
	return newDraftWindow(t, standalone, auto, "doc.go")
}

func newDraftWindow(t *testing.T, standalone, auto bool, path string) *saveWindow {
	t.Helper()
	return openDraftWindow(t, standalone, auto, path, "")
}
func openDraftWindow(t *testing.T, standalone, auto bool, path, initial string) *saveWindow {
	t.Helper()
	return openFileWindow(t, standalone, auto, &filepanel.Document{Path: path, Revision: "1", Content: initial})
}

func openFileWindow(t *testing.T, standalone, auto bool, doc *filepanel.Document) *saveWindow {
	t.Helper()
	path := doc.Path
	w := &saveWindow{disabled: ui.NewSignal(false), root: ui.NewSignal("first"), visible: ui.NewSignal(true), doc: ui.NewSignal(doc)}
	if path == "doc.md" {
		w.view.Markdown.SetMode(markdowneditor.ModeSource)
		w.panel.Markdown.SetMode(markdowneditor.ModeSource)
	}
	w.data = ui.NewSignal(&filepanel.Data{Document: w.doc.Peek()})
	prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: auto}
	w.prefs, w.ro = prefs, ui.NewSignal(false)
	save := func(req filepanel.SaveRequest, done func(string, error)) {
		w.requests = append(w.requests, req)
		w.replies = append(w.replies, done)
	}
	w.Tester = panelTester(t, func() {
		w.ctx = ui.Current()
		if !standalone {
			filepanel.Panel(&w.panel, w.data, filepanel.Options{Width: 760, Prefs: prefs, OnSave: save})
			return
		}
		ui.Watch(w.view.HasUnsavedChanges, func(dirty, _ bool) { w.dirty = dirty })
		ui.Show(w.visible.Get, func() {
			filepanel.View(&w.view, w.doc, filepanel.ViewOptions{RootPath: w.root.Get, ScopeKey: "workspace", RetainOnUnmount: true, ReadOnly: w.ro.Get, Prefs: prefs, OnSave: save}).Disabled(w.disabled)
		})
	}, 760, 560)
	w.SetLocale("en")
	w.Frame()
	clickEditorBody(t, w.Tester, path)
	if doc.Content == "" && doc.Draft == nil {
		w.Type("B")
		w.Frame()
	}
	return w
}

func (w *saveWindow) save() {
	w.Key(ui.Cmd, ui.KeyS)
	w.Frame()
}

func TestRetainedSaveNotifiesDraftWatcher(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.save()
	w.visible.Set(false)
	w.Frame()
	if !w.dirty {
		t.Fatal("watcher missed edit")
	}
	w.replies[0]("2", nil)
	w.Frame()
	if w.dirty || w.view.HasUnsavedChanges() {
		t.Fatal("detached save did not notify draft watcher")
	}
}

func TestRetainedSaveChecksLiveSource(t *testing.T) {
	for _, change := range []string{"root", "path"} {
		t.Run(change, func(t *testing.T) {
			w := newSaveWindow(t, true, false)
			w.save()
			w.save()
			w.visible.Set(false)
			w.Frame()
			path := "other.go"
			if change == "root" {
				path = "doc.go"
				w.root.Set("second")
			}
			w.doc.Set(&filepanel.Document{Path: path, Revision: "1", Content: "remote"})
			w.replies[0]("2", nil)
			if !w.view.HasUnsavedChanges() {
				t.Fatal("detached save accepted a reply for a retired source")
			}
			w.root.Set("first")
			w.doc.Set(&filepanel.Document{Path: "doc.go", Revision: "1"})
			w.replies[0]("3", nil)
			if len(w.requests) != 1 || !w.view.HasUnsavedChanges() {
				t.Fatal("retired source sent a queued write or accepted duplicate")
			}
		})
	}
}

func TestViewSaveConflictBase(t *testing.T) {
	w := newSaveWindow(t, true, false)
	w.doc.Set(&filepanel.Document{Path: "doc.go", Revision: "2", Content: "remote"})
	w.Frame()
	w.save()
	if w.requests[0].Revision != "1" {
		t.Fatal("pending draft lost its original base")
	}
	w.replies[0]("", nil)
	w.Frame()
	w.Type("C")
	w.save()
	if got := w.requests[1].Revision; got != "2" {
		t.Fatalf("next base = %q, want 2", got)
	}
}

func TestSaveBaseAfterEarlySnapshot(t *testing.T) {
	for _, scenario := range []string{"failed", "unchanged"} {
		t.Run(scenario, func(t *testing.T) {
			w := newSaveWindow(t, false, false)
			w.save()
			w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "doc.go", Revision: "2", Content: "B"}})
			w.Frame()
			if scenario == "failed" {
				w.replies[0]("", context.Canceled)
			} else {
				w.replies[0]("", nil)
			}
			w.Frame()
			clickEditorBody(t, w.Tester, "doc.go")
			w.Type("C")
			w.save()
			if got := w.requests[1].Revision; got != "2" {
				t.Fatalf("next base = %q, want 2", got)
			}
		})
	}
}

func TestPanelFlushUsesConfirmedRevision(t *testing.T) {
	w := newSaveWindow(t, false, true)
	w.save()
	w.replies[0]("2", nil)
	w.Frame()
	w.Type("C")
	w.Frame()
	w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go"}})
	w.Frame()
	if len(w.requests) != 2 || w.requests[1].Revision != "2" || w.requests[1].Content != "BC" {
		t.Fatalf("outgoing requests = %+v", w.requests)
	}
}

func TestPanelFlushSkipsPendingUndo(t *testing.T) {
	w := newSaveWindow(t, false, true)
	w.Advance(time.Second)
	w.panel.Code.Buffer.EndGroup()
	w.Type("C")
	w.Key(ui.Cmd, ui.KeyZ)
	w.Frame()
	if w.panel.Code.Buffer.String() != "B" || len(w.requests) != 1 {
		t.Fatal("missing pending draft")
	}
	w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go"}})
	w.Frame()
	w.Advance(time.Second)
	if len(w.requests) != 1 {
		t.Fatalf("duplicate write on switch: %+v", w.requests)
	}
}

func TestViewSaveSurvivesExternalRevision(t *testing.T) {
	for _, mode := range []string{"clean", "edited"} {
		t.Run(mode, func(t *testing.T) {
			w := newSaveWindow(t, true, true)
			w.save()
			buf := w.view.Code.Buffer
			w.publish("2", "remote")
			w.Frame()
			if mode == "edited" {
				w.Type("C")
				w.save()
			}
			w.expectWrites(t, 1, "1", "B")
			w.replies[0]("3", nil)
			w.Frame()
			if mode == "clean" {
				if w.view.Code.Buffer == buf || w.view.Code.Buffer.String() != "remote" || w.view.HasUnsavedChanges() {
					t.Fatal("clean completion did not adopt external version")
				}
				return
			}
			if !buf.Modified() || w.view.Code.Buffer != buf || buf.String() != "BC" {
				t.Fatal("lost newer draft")
			}
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			w.save()
			w.expectWrites(t, 2, "3", "BC")
			w.replies[1]("", nil)
			w.Frame()
			w.Type("D")
			w.Advance(time.Second)
			w.expectWrites(t, 3, "2", "BCD")
		})
	}
}

func TestMarkdownSourceSaveAfterUndo(t *testing.T) {
	for _, name := range []string{"panel", "view"} {
		t.Run(name, func(t *testing.T) {
			w := openFileInput(t, name == "view", "doc.md", "A", false)
			md := &w.panel.Markdown
			if name == "view" {
				md = &w.view.Markdown
			}
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Key(ui.Cmd, ui.KeyS)
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.complete[0]("2", nil)
			w.Frame()
			if !md.Dirty() || !w.source.Buffer.Modified() {
				t.Error("late save left the reverted source clean")
			}
			w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			w.Frame()
			if md.Dirty() || w.source.Buffer.Modified() {
				t.Error("redo to saved source stayed dirty")
			}
		})
	}
}

func TestSaveRetryRestoresAutoSaveDisplay(t *testing.T) {
	for _, name := range []string{"panel", "view"} {
		t.Run(name, func(t *testing.T) {
			w := newSaveWindow(t, name == "view", true)
			w.Advance(time.Second)
			w.replies[0]("", context.Canceled)
			w.Frame()
			if _, ok := w.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Fatal("failure did not offer retry")
			}
			w.save()
			if len(w.requests) != 2 {
				t.Fatal("retry missing")
			}
			if _, ok := w.AccessByRole(ui.RoleButton, "Save"); ok {
				t.Fatal("pending retry still displays manual Save")
			}
		})
	}
}

func TestRetainedAutoSaveControls(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, action := range []string{"save", "edit", "late", "retry"} {
			t.Run(path+"/"+action, func(t *testing.T) {
				w := newDraftWindow(t, true, true, path)
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				w.replace("BC")
				w.visible.Set(false)
				w.Frame()
				if action != "late" {
					w.replies[0]("2", nil)
				}
				w.visible.Set(true)
				w.Frame()
				if action == "late" {
					w.replies[0]("2", nil)
					w.Frame()
				}
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				check := func(want bool) {
					t.Helper()
					_, dot := w.Find("Unsaved changes")
					_, save := w.AccessByRole(ui.RoleButton, "Save")
					if !w.view.HasUnsavedChanges() || dot != want || save != want {
						t.Fatalf("retained draft: dirty=%v dot=%v save=%v, want controls=%v", w.view.HasUnsavedChanges(), dot, save, want)
					}
				}
				check(true)
				want := "BC"
				if action != "edit" {
					if err := w.Click("Save"); err != nil {
						t.Fatal(err)
					}
					w.Frame()
				} else {
					clickEditorBody(t, w.Tester, path)
					want = "BCD"
					w.replace(want)
				}
				check(false)
				w.Advance(time.Second)
				w.expectWrites(t, 2, "2", want)
				if action == "retry" {
					w.replies[1]("", context.Canceled)
					w.Frame()
					check(true)
					if err := w.Click("Save"); err != nil {
						t.Fatal(err)
					}
					w.Frame()
					check(false)
					w.expectWrites(t, 3, "2", want)
				}
			})
		}
	}
}

func TestAutoSavePreeditControls(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, true, true, path, "A")
			for i, text := range []string{"B", "C", "D"} {
				if text == "D" {
					w.visible.Set(false)
					w.Frame()
					w.visible.Set(true)
					w.Frame()
					clickEditorBody(t, w.Tester, path)
				}
				w.Key(ui.Cmd, ui.KeyA)
				w.Compose("ni", 2)
				w.Frame()
				if text == "D" {
					w.replies[i-1]("C", nil)
					w.Frame()
				}
				_, dot := w.Find("Unsaved changes")
				_, button := w.AccessByRole(ui.RoleButton, "Save")
				if dot || button {
					t.Errorf("preedit before %s: dot=%v save=%v", text, dot, button)
				}
				w.Type(text)
				w.Frame()
				w.Advance(time.Second)
				if len(w.replies) != i+1 {
					t.Fatalf("expected save of %q, got %v", text, w.requests)
				}
				if text != "C" {
					w.replies[i](text, nil)
				}
				w.Frame()
			}
		})
	}
}
