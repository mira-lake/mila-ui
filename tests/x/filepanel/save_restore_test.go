package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestHostDraftRelease(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"external", "reported", "detached", "loading", "early", "history"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				d := &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}
				var w *sessionWindow
				if mode == "reported" {
					w = mountSession(t, path, true, 760)
				} else {
					w = mountPanelDocument(t, d, true, 760)
				}
				released := 0
				w.onDraft = func() {
					if w.draft == nil {
						released++
					}
				}
				next := &filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new("B")}
				if mode != "external" && mode != "reported" {
					if mode == "history" {
						w.replace("X")
						w.replace("B")
					}
					w.Advance(time.Second)
					w.expectWrites(t, 1, "1", "B")
					w.visible.Set(false)
					w.Frame()
					w.replies[0]("2", nil)
					if mode == "loading" {
						w.selectDocument(&filepanel.Document{Path: path, Loading: true})
						w.visible.Set(true)
						w.Frame()
					}
				}
				if mode == "loading" || mode == "early" || mode == "history" {
					next = &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("C")}
				}
				w.selectDocument(next)
				w.visible.Set(true)
				w.Frame()
				if next.Revision == "1" {
					if released != 0 || w.panelText(path) != "C" {
						t.Fatalf("replacement draft %q, releases %d", w.panelText(path), released)
					}
					w.Advance(time.Second)
					w.expectWrites(t, 2, "2", "C")
					w.visible.Set(false)
					w.Frame()
					w.replies[1]("3", nil)
					w.selectDocument(&filepanel.Document{Path: path, Revision: "4", Content: "R", Draft: new("C")})
					w.visible.Set(true)
					w.Frame()
				}
				w.Advance(time.Second)
				if mode == "external" || mode == "reported" {
					if len(w.requests) != 0 || released != 0 || w.panelText(path) != "B" || !w.panel.HasUnsavedChanges(path) {
						t.Fatalf("retained text %q releases %d writes %+v", w.panelText(path), released, w.requests)
					}
					w.selectDocument(&filepanel.Document{Path: path, Revision: "4", Content: "R"})
					w.Advance(time.Second)
				}
				wantWrites := 0
				if mode == "detached" {
					wantWrites = 1
				} else if next.Revision == "1" {
					wantWrites = 2
				}
				if len(w.requests) != wantWrites || released != 1 || w.panelText(path) != "R" || w.panel.HasUnsavedChanges(path) {
					t.Fatalf("text %q releases %d writes %+v", w.panelText(path), released, w.requests)
				}
			})
		}
	}
}

func TestPendingReleaseWaitsForLoad(t *testing.T) {
	w := openSession(t, "doc.go", true)
	w.visible.Set(false)
	w.Frame()
	w.replies[0]("2", nil)
	w.selectDocument(&filepanel.Document{Path: "doc.go", Loading: true})
	w.visible.Set(true)
	w.Frame()
	if w.draft == nil {
		t.Fatal("released before loading the replacement")
	}
	w.selectDocument(&filepanel.Document{Path: "doc.go", Revision: "2", Content: "B", Draft: new("C")})
	if w.draft == nil || w.panelText("doc.go") != "C" {
		t.Fatal("lost replacement")
	}
}

func TestQueuedSaveOnReattach(t *testing.T) {
	for _, action := range []string{"tab", "remount", "cleared", "move", "late", "after-return"} {
		t.Run(action, func(t *testing.T) {
			const path = "doc.go"
			if action == "move" {
				w := newSaveWindow(t, true, false)
				w.save()
				w.root.Set("next")
				w.Frame()
				w.replace("BC")
				w.save()
				w.doc.Set(&filepanel.Document{Path: path, Loading: true})
				w.Frame()
				w.replies[0]("ignored", nil)
				w.publish("1", "B")
				w.Frame()
				w.expectWrites(t, 2, "1", "BC")
				return
			}
			w := mountSession(t, path, false, 760)
			d := &filepanel.Data{RootPath: "ws", Document: w.doc.Peek()}
			w.data.Set(d)
			w.Frame()
			clickEditorBody(t, w.Tester, path)
			w.replace("B")
			w.save()
			w.replace("BC")
			w.save()
			if action == "cleared" {
				w.visible.Set(false)
				w.Frame()
				w.data.Set(&filepanel.Data{})
				w.replies[0]("2", nil)
			} else {
				w.data.Set(&filepanel.Data{RootPath: "ws", Document: &filepanel.Document{Path: path, Loading: true}})
				w.Frame()
				if action != "late" && action != "after-return" {
					w.replies[0]("2", nil)
				}
				if action == "tab" {
					w.data.Set(&filepanel.Data{RootPath: "ws", Document: &filepanel.Document{Path: "other.go", Content: "other"}})
				} else {
					w.visible.Set(false)
				}
				w.Frame()
				if action == "late" {
					w.replies[0]("2", nil)
				}
			}
			if action == "after-return" {
				w.data.Set(d)
				w.visible.Set(true)
				w.Frame()
				w.expectWrites(t, 1, "1", "B")
				w.replies[0]("2", nil)
			}
			w.data.Set(&filepanel.Data{RootPath: "ws", Document: &filepanel.Document{Path: path, Revision: "2", Content: "B"}})
			w.visible.Set(true)
			w.Frame()
			w.expectWrites(t, 2, "2", "BC")
			w.replies[1]("3", nil)
			w.panel.Refresh()
			w.Frame()
			w.expectWrites(t, 2, "2", "BC")
		})
	}
}

func TestLoadingRemountKeepsUndo(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountPanelDocument(t, &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}, false, 760)
			w.replace("A")
			w.visible.Set(false)
			w.Frame()
			w.selectDocument(&filepanel.Document{Path: path, Loading: true})
			w.visible.Set(true)
			w.Frame()
			w.selectDocument(w.doc.Peek())
			if got := w.panelText(path); got != "A" {
				t.Fatalf("before undo %q", got)
			}
			clickEditorBody(t, w.Tester, path)
			w.Key(ui.Cmd, ui.KeyZ)
			if w.panelText(path) != "B" {
				t.Fatalf("after undo %q", w.panelText(path))
			}
		})
	}
}
