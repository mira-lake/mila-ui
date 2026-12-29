package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

type sessionWindow struct {
	*saveWindow
	draft   func() string
	onDraft func()
}

func openSession(t *testing.T, path string, auto bool) *sessionWindow {
	t.Helper()
	w := mountSession(t, path, auto, 760)
	w.save()
	w.expectWrites(t, 1, "1", "B")
	return w
}

func mountSession(t *testing.T, path string, auto bool, width float32) *sessionWindow {
	t.Helper()
	doc := &filepanel.Document{Path: path, Revision: "1", Content: "A"}
	w := mountPanelDocument(t, doc, auto, width)
	w.replace("B")
	return w
}

func mountPanelDocument(t *testing.T, doc *filepanel.Document, auto bool, width float32) *sessionWindow {
	t.Helper()
	path := doc.Path
	w := &sessionWindow{saveWindow: &saveWindow{
		visible: ui.NewSignal(true), doc: ui.NewSignal(doc),
		data:  ui.NewSignal(&filepanel.Data{Document: doc}),
		prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: auto, DisablePreview: true},
		ro:    ui.NewSignal(false),
	}}
	if path == "doc.md" {
		w.panel.Markdown.SetMode(markdowneditor.ModeSource)
	}
	w.Tester = panelTester(t, func() {
		w.ctx = ui.Current()
		ui.Show(w.visible.Get, func() {
			filepanel.Panel(&w.panel, w.data, filepanel.Options{Width: width, Prefs: w.prefs, ReadOnly: w.ro.Get,
				OnDraftChange: func(p string, read func() string) {
					if p == path {
						w.draft = read
						if w.onDraft != nil {
							w.onDraft()
						}
					}
				},
				OnSave: func(req filepanel.SaveRequest, done func(string, error)) {
					w.requests = append(w.requests, req)
					w.replies = append(w.replies, done)
				},
			})
		})
	}, width, 560)
	w.SetLocale("en")
	w.Frame()
	clickEditorBody(t, w.Tester, path)
	return w
}

func TestDepartedSessionKeepsDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"manual", "hidden", "read-only"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				w := openSession(t, path, mode != "manual")
				w.replace("BC")
				if mode == "hidden" {
					w.SetWindowHidden(true)
				}
				if mode == "read-only" {
					w.ro.Set(true)
				}
				w.leaveDocument()
				w.replies[0]("2", nil)
				w.Advance(time.Second)
				if w.draft == nil || w.draft() != "BC" {
					t.Fatal("receipt cleared newer committed text")
				}
				w.expectWrites(t, 1, "1", "B")
				w.SetWindowHidden(false)
				w.ro.Set(false)
				w.selectDocument(w.doc.Peek())
				if w.panelText(path) != "BC" || !w.panel.HasUnsavedChanges(path) {
					t.Fatal("lost draft while away")
				}
			})
		}
	}
}

func TestSessionPreviewReleasesSavedDraft(t *testing.T) {
	w := openSession(t, "a.html", true)
	w.leaveDocument()
	w.prefs.DisablePreview = false
	w.selectDocument(w.doc.Peek())
	w.replies[0]("2", nil)
	w.Frame()
	if w.draft != nil {
		t.Fatal("preview kept saved reader")
	}
	w.prefs.DisablePreview = true
	w.panel.Refresh()
	w.Frame()
	if w.panel.Code.Buffer.String() != "B" || w.panel.Code.Buffer.Modified() {
		t.Fatal("preview lost saved source")
	}
}

func TestSessionRetiresInvalidSource(t *testing.T) {
	for _, mode := range []string{"orphan", "preview"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "a.html", true)
			if mode == "preview" {
				w.replace("BC")
				w.leaveDocument()
				w.prefs.DisablePreview = false
				w.selectDocument(w.doc.Peek())
			}
			d := w.data.Peek()
			w.ctx.Post(func() {
				w.data.Set(nil)
				w.replies[0]("ignored", nil)
				w.prefs.DisablePreview = true
				w.data.Set(d)
			})
			w.Frame()
			w.panel.Refresh()
			w.Frame()
			clickEditorBody(t, w.Tester, "a.html")
			w.replace("D")
			w.save()
			w.expectWrites(t, 2, "1", "D")
			w.leaveDocument()
			w.replies[1]("3", nil)
			w.Frame()
			if w.draft != nil {
				t.Fatal("next receipt was orphaned")
			}
		})
	}
}

func TestSessionDepartureDiscardsPreedit(t *testing.T) {
	for _, mode := range []string{"confirmed", "undo", "reconversion"} {
		t.Run(mode, func(t *testing.T) {
			w := openDraftWindow(t, false, true, "doc.go", "A")
			w.replace("B")
			if mode == "confirmed" {
				w.save()
				w.Compose("pending", 7)
				w.replies[0]("2", nil)
			} else if mode == "undo" {
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				w.Compose("pending", 7)
			} else {
				w.Key(ui.Cmd, ui.KeyA)
				w.TextInputState().Client.SetMarkedText(nil, "A", ui.TextInputRange{Start: 1, End: 1})
			}
			w.Frame()
			w.leaveDocument()
			if mode == "undo" {
				if len(w.requests) != 0 {
					t.Fatal("provisional edit saved clean document")
				}
			} else {
				w.expectWrites(t, 1, "1", "B")
			}
		})
	}
}

func TestSessionUndoWhileSaving(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, true)
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.leaveDocument()
			w.selectDocument(w.doc.Peek())
			w.replies[0]("2", nil)
			w.Frame()
			w.expectWrites(t, 2, "2", "A")
			w.replies[1]("", context.Canceled)
			w.Frame()
			if !w.panel.HasUnsavedChanges(path) || w.panelText(path) != "A" {
				t.Fatal("failed undo write appeared clean")
			}
			if _, ok := w.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Fatal("missing retry")
			}
			if path == "doc.md" && !w.panel.Markdown.SourceState().Buffer.Modified() {
				t.Fatal("source baseline differs")
			}
		})
	}
}

func TestSessionReturnBeforePublication(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, true)
			buf := w.panel.Code.Buffer
			w.leaveDocument()
			w.selectDocument(w.doc.Peek())
			w.replies[0]("2", nil)
			w.publish("2", "B")
			w.Frame()
			if w.panelText(path) != "B" || w.panel.HasUnsavedChanges(path) {
				t.Fatal("confirmed revision left stale text")
			}
			if path == "doc.go" {
				if w.panel.Code.Buffer != buf || !buf.CanUndo() {
					t.Fatal("lost buffer or undo history")
				}
				clickEditorBody(t, w.Tester, path)
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				if buf.String() != "A" || !buf.Modified() {
					t.Fatal("undo did not cross tab change")
				}
			}
		})
	}
}

func TestSessionKindChangeIsLocal(t *testing.T) {
	w := openSession(t, "doc.go", true)
	w.replace("BC")
	w.leaveDocument()
	clickEditorBody(t, w.Tester, "other.go")
	w.Type("other")
	w.save()
	w.selectDocument(&filepanel.Document{Path: "other.go", Revision: "other", Kind: filepanel.KindMarkdown})
	w.replies[0]("2", nil)
	w.Frame()
	w.expectWrites(t, 3, "2", "BC")
}

func TestViewMoveWaitsForReadyDocument(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"missing", "loading"} {
			for _, order := range []string{"document-first", "batch", "root-first"} {
				t.Run(path+"/"+mode+"/"+order, func(t *testing.T) {
					w := newDraftWindow(t, true, true, path)
					w.Advance(time.Second)
					w.expectWrites(t, 1, "1", "B")
					d := w.doc.Peek()
					var interim *filepanel.Document
					if mode == "loading" {
						interim = &filepanel.Document{Path: path, Loading: true}
					}
					switch order {
					case "batch":
						w.ctx.Post(func() { w.doc.Set(interim); w.root.Set("second") })
					case "root-first":
						w.root.Set("second")
						w.doc.Set(interim)
					default:
						w.doc.Set(interim)
						w.root.Set("second")
					}
					w.Frame()
					w.replies[0]("retired", nil)
					w.doc.Set(d)
					w.Frame()
					w.Advance(time.Second)
					w.expectWrites(t, 2, "1", "B")
				})
			}
		}
	}
}

func TestSessionExternalPublishReleasesDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, false)
			w.replace("BC")
			w.publish("3", "R")
			w.Frame()
			w.replies[0]("2", nil)
			w.Frame()
			if w.panelText(path) != "R" || w.draft != nil {
				t.Fatal("external revision kept the discarded draft reader")
			}
		})
	}
}

func TestRetainedDraftResumesAutoSave(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"writable", "return-writable", "enable-away"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				w := openSession(t, path, mode != "enable-away")
				w.replies[0]("2", nil)
				w.Frame()
				w.replace("BC")
				if mode == "enable-away" {
					w.leaveDocument()
					w.prefs.AutoSave = true
					w.panel.Refresh()
					w.Frame()
					w.selectDocument(w.doc.Peek())
				} else {
					w.ro.Set(true)
					w.Frame()
					if mode == "return-writable" {
						w.leaveDocument()
						w.ro.Set(false)
						w.Frame()
						w.selectDocument(w.doc.Peek())
					} else {
						w.ro.Set(false)
						w.Frame()
					}
				}
				w.expectWrites(t, 1, "1", "B")
				w.Advance(time.Second)
				w.expectWrites(t, 2, "2", "BC")
			})
		}
	}
}

func TestSessionChangeInsideSaveNotification(t *testing.T) {
	for _, mode := range []string{"return", "return-published", "leave-manual", "publish"} {
		t.Run(mode, func(t *testing.T) {
			w := openSession(t, "doc.go", false)
			if mode == "return" || mode == "return-published" {
				w.leaveDocument()
			} else {
				w.replace("BC")
				w.save()
			}
			w.onDraft = func() {
				w.onDraft = nil
				switch mode {
				case "return":
					w.data.Set(&filepanel.Data{Document: w.doc.Peek()})
				case "return-published":
					w.publish("2", "B")
				case "leave-manual", "publish":
					// BC was explicitly queued. It must start on the confirmed
					// base before the host can switch tabs or publish a change.
					w.expectWrites(t, 2, "2", "BC")
					if mode == "leave-manual" {
						w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go", Revision: "1"}})
					} else {
						w.publish("3", "R")
					}
				}
			}
			w.replies[0]("2", nil)
			w.Frame()
			if w.onDraft != nil {
				t.Fatal("save did not notify the host")
			}
			if mode == "return" || mode == "return-published" {
				// Both delivery orders reopen the same confirmed version.
				w.expectWrites(t, 1, "1", "B")
				if w.panelText("doc.go") != "B" {
					t.Fatal("lost the confirmed version")
				}
				clickEditorBody(t, w.Tester, "doc.go")
				w.replace("D")
				w.save()
				w.expectWrites(t, 2, "2", "D")
				return
			}
			w.expectWrites(t, 2, "2", "BC")
			if !w.panel.HasUnsavedChanges("doc.go") {
				t.Fatal("lost the in-flight draft")
			}
			if mode == "publish" {
				// R arrived during the second write and waits for its receipt.
				if w.panelText("doc.go") != "BC" {
					t.Fatal("external revision applied before completion")
				}
				w.replies[1]("4", nil)
				w.Frame()
				if w.panelText("doc.go") != "R" {
					t.Fatal("lost newer external revision")
				}
			}
		})
	}
}

func TestPreviewRevealUsesRetainedBuffer(t *testing.T) {
	w := openSession(t, "a.html", false)
	w.replace("first\nsecond")
	w.leaveDocument()
	w.prefs.DisablePreview = false
	w.selectDocument(&filepanel.Document{Path: "a.html", Content: "A", Revision: "1", Reveal: &filepanel.Location{Line: 2}})
	if b := w.panel.Code.Buffer; b == nil || b.String() != "first\nsecond" {
		t.Fatal("line in retained source did not open the editor")
	}
}
