package filepanel_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestReadOnlyEndsComposition(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, via := range []string{"option", "document"} {
			t.Run(path+"/"+via+"/panel", func(t *testing.T) {
				w := openSession(t, path, true)
				w.Key(ui.Cmd, ui.KeyZ)
				w.Key(0, ui.KeyEnd)
				w.Compose("wen", 3)
				w.Frame()
				releases := 0
				w.onDraft = func() { releases++ }
				w.replies[0]("", context.Canceled)
				w.Frame()
				if w.draft == nil || w.draft() != "A" || releases != 0 {
					t.Fatal("lost the committed draft during preedit")
				}
				if via == "option" {
					w.ro.Set(true)
				} else {
					w.selectDocument(&filepanel.Document{Path: path, Content: "A", Revision: "1", ReadOnly: true})
				}
				w.Advance(time.Second)
				w.expectDraft(t, path, "A", false)
				w.expectWrites(t, 1, "1", "B")
				if releases != 1 {
					t.Fatalf("draft notifications = %d, want one release", releases)
				}
			})
			t.Run(path+"/"+via+"/view", func(t *testing.T) {
				w := openDraftWindow(t, true, true, path, "A")
				w.Compose("wen", 3)
				w.Frame()
				w.doc.Set(&filepanel.Document{Path: path, Content: "R", Revision: "2", ReadOnly: via == "document"})
				w.ro.Set(via == "option")
				w.Advance(time.Second)
				if got := fileViewText(&w.view, path); got != "R" || w.view.HasUnsavedChanges() || len(w.requests) != 0 {
					t.Fatalf("editor %q dirty=%v writes=%v", got, w.view.HasUnsavedChanges(), w.requests)
				}
			})
		}
	}
}

func TestDeferredConflictDraft(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, text := range []string{"A", "C", ""} {
			if text == "" && path != "rich.md" {
				continue
			}
			t.Run(path+"/"+text, func(t *testing.T) {
				w := openSession(t, path, true)
				switch text {
				case "A":
					w.Key(ui.Cmd, ui.KeyZ)
				case "C":
					w.replace("C")
				}
				w.Frame()
				w.selectDocument(&filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new(w.draft())})
				if text == "" {
					w.Key(ui.Cmd, ui.KeyA)
					w.Compose("wen", 3)
					w.Frame()
				}
				reports := 0
				w.onDraft = func() { reports++ }
				w.replies[0]("2", nil)
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				w.expectDraft(t, path, text, true)
				if reports != 1 {
					t.Errorf("reports on success = %d, want 1", reports)
				}
				if text == "" {
					return
				}
				reports = 0
				w.save()
				w.expectWrites(t, 2, "2", text)
				w.replies[1]("", context.Canceled)
				w.Advance(time.Second)
				w.expectDraft(t, path, text, true)
				w.expectWrites(t, 2, "2", text)
				if reports != 0 {
					t.Errorf("reports on rejection = %d, want 0", reports)
				}
			})
		}
	}
}

func TestEmptySnapshotDuringWrite(t *testing.T) {
	w := openSession(t, "doc.go", false)
	w.data.Set(nil)
	w.Frame()
	w.replies[0]("2", nil)
	w.Frame()
	if w.draft != nil || w.panel.HasUnsavedChanges("doc.go") {
		t.Fatal("empty snapshot kept the saved draft")
	}
}

func TestToolbarHistoryNotifications(t *testing.T) {
	for _, path := range []string{"doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			var panel filepanel.State
			if path == "doc.md" {
				panel.Markdown.SetMode(markdowneditor.ModeSource)
			}
			data := ui.NewSignal(&filepanel.Data{Document: &filepanel.Document{Path: path, Revision: "1", Content: "A"}})
			var changes, drafts []string
			w := panelTester(t, func() {
				filepanel.Panel(&panel, data, filepanel.Options{Width: 760, Prefs: &filepanel.Prefs{TreeClosed: true},
					OnChange: func(_, text string) { changes = append(changes, text) },
					OnDraftChange: func(_ string, read func() string) {
						if read == nil {
							drafts = append(drafts, "released")
						} else {
							drafts = append(drafts, read())
						}
					},
				})
			}, 760, 560)
			w.SetLocale("en")
			w.Frame()
			clickEditorBody(t, w, path)
			w.Key(ui.Cmd, ui.KeyA)
			w.Type("B")
			w.Frame()
			clickNamed(t, w, "Undo")
			clickNamed(t, w, "Redo")
			if !slices.Equal(changes, []string{"B", "A", "B"}) || !slices.Equal(drafts, []string{"B", "released", "B"}) {
				t.Fatalf("changes %q drafts %q", changes, drafts)
			}
		})
	}
}
