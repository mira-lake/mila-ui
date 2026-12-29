package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDiscardedCodePreeditCannotRedo(t *testing.T) {
	w := openDraftWindow(t, false, true, "doc.go", "keep")
	w.Key(ui.Cmd, ui.KeyA)
	w.Compose("pin", 3)
	w.Frame()

	w.data.Set(&filepanel.Data{
		OpenFiles: []string{"doc.go", "other.go"},
		Document:  &filepanel.Document{Path: "other.go"},
	})
	w.Frame()
	w.selectDocument(w.doc.Peek())

	clickEditorBody(t, w.Tester, "doc.go")
	w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	w.Advance(time.Second)

	if got := w.panelText("doc.go"); got != "keep" ||
		len(w.requests) != 0 {
		t.Fatalf("text=%q writes=%v", got, w.requests)
	}
}

func TestRevealModeEndsWithRestoredTab(t *testing.T) {
	w := openDraftWindow(t, false, false, "rich.md", "A")
	show := func(d *filepanel.Document) {
		w.data.Set(&filepanel.Data{
			OpenFiles: []string{"rich.md", "other.md", "third.md"},
			Document:  d,
		})
		w.Frame()
	}

	show(&filepanel.Document{
		Path: "rich.md", Revision: "1", Content: "A",
		Reveal: &filepanel.Location{Line: 1},
	})
	clickEditorBody(t, w.Tester, "rich.md")
	w.replace("B")

	show(&filepanel.Document{Path: "other.md", Content: "other"})
	show(w.doc.Peek())
	show(&filepanel.Document{Path: "third.md", Content: "third"})

	if got := w.panel.Markdown.Mode(); got != markdowneditor.ModeRich {
		t.Fatalf("third.md mode=%v", got)
	}
}

func TestDiscardedCodePreeditPreservesPendingWrite(t *testing.T) {
	w := openSession(t, "doc.go", true)
	w.replace("C")
	changes := 0
	w.onDraft = func() { changes++ }
	w.Key(ui.Cmd, ui.KeyA)
	w.Compose("pin", 3)
	w.Frame()
	w.visible.Set(false)
	w.Frame()
	w.replies[0]("2", nil)
	w.Frame()
	w.visible.Set(true)
	w.Frame()
	clickEditorBody(t, w.Tester, "doc.go")
	w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	w.Advance(time.Second)
	w.expectDraft(t, "doc.go", "C", true)
	w.expectWrites(t, 2, "2", "C")
	if changes != 1 {
		t.Fatalf("expected one rebased draft, got %d changes", changes)
	}
	w.replies[1]("3", nil)
	w.Frame()
	w.expectDraft(t, "doc.go", "C", false)
	if changes != 2 {
		t.Fatalf("expected one release, got %d changes", changes)
	}
}

func TestPreeditMatchingBaselineKeepsAutoSave(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountSession(t, path, true, 760)
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("A", 1)
			w.Frame()
			w.panel.Refresh()
			w.Frame()
			if !w.panel.Code.Composing() && !w.panel.Markdown.Composing() || len(w.requests) != 0 {
				t.Fatal("expected active preedit before first save")
			}
			w.leaveDocument()
			w.expectWrites(t, 1, "1", "B")
		})
	}
}

func TestAutoSaveAfterUndoingBaselinePreedit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, surface := range []string{"view", "panel"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := openFileInput(t, surface == "view", path, "A", true)
				w.Key(ui.Cmd, ui.KeyA)
				w.Type("B")
				w.Frame()
				w.Key(ui.Cmd, ui.KeyA)
				w.Compose("A", 1)
				w.Frame()
				if surface == "view" {
					w.view.Refresh()
				} else {
					w.panel.Refresh()
				}
				w.Advance(time.Second)
				if !w.source.Composing() || w.source.Buffer.String() != "A" {
					t.Fatal("missing baseline preedit")
				}
				w.expect(t, []string{"B"}, nil)
				w.Key(ui.Cmd, ui.KeyZ)
				w.Frame()
				if w.source.Composing() || w.source.Buffer.String() != "B" {
					t.Fatal("undo did not restore the committed text")
				}
				w.Advance(700 * time.Millisecond)
				w.expect(t, []string{"B"}, nil)
				w.Advance(100 * time.Millisecond)
				w.expect(t, []string{"B"}, []string{"B"})
			})
		}
	}
}
