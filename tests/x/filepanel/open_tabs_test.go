package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestOpenTabHistory(t *testing.T) {
	for _, path := range []string{"rich.md", "doc.md", "doc.go"} {
		for _, save := range []bool{false, true} {
			name := path + "/draft"
			if save {
				name = path + "/saved"
			}
			t.Run(name, openTabHistoryCase(path, save))
		}
	}
}

func openTabHistoryCase(path string, save bool) func(*testing.T) {
	return func(t *testing.T) {
		w := mountSession(t, path, false, 920)
		paths := []string{path, "other.go"}
		show := func(d *filepanel.Document) {
			w.data.Set(&filepanel.Data{OpenFiles: paths, Document: d})
			w.Frame()
			w.Frame()
		}
		d := w.doc.Peek()
		show(d)
		if save {
			w.save()
			w.replies[0]("2", nil)
			w.Frame()
			d = &filepanel.Document{Path: path, Revision: "2", Content: "B"}
		}
		show(&filepanel.Document{Path: "other.go", Revision: "1"})
		show(d)
		if path == "doc.go" {
			w.panel.Code.Buffer.Undo()
		} else {
			w.panel.Markdown.Undo()
		}
		if got := w.panelText(path); got != "A" {
			t.Fatalf("saved %v: undo got %q", save, got)
		}
		show(&filepanel.Document{Path: "other.go", Revision: "1"})
		show(&filepanel.Document{Path: path, Revision: "3", Content: "C"})
		if got := w.panelText(path); got != "C" {
			t.Fatalf("external replacement got %q", got)
		}
	}
}

func TestParkedTabMarker(t *testing.T) {
	const path = "notes.md"
	w := mountSession(t, path, false, 920)
	show := func(d *filepanel.Document) {
		w.data.Set(&filepanel.Data{OpenFiles: []string{path, "other.go"}, Document: d})
		w.Frame()
		w.Frame()
	}
	show(w.doc.Peek())
	w.save()
	show(&filepanel.Document{Path: "other.go", Revision: "1"})
	width := func() float32 {
		tab, ok := w.AccessByRole(ui.RoleTab, path)
		if !ok {
			t.Fatal("missing parked tab")
		}
		return tab.Bounds.W
	}
	before := width()
	if !w.panel.HasUnsavedChanges(path) {
		t.Fatal("expected unsaved draft")
	}
	w.replies[0]("2", nil)
	w.Frame()
	w.Frame()
	if after := width(); after >= before || w.panel.HasUnsavedChanges(path) {
		t.Fatalf("dirty tab width %v, after saving %v", before, after)
	}

	saved := &filepanel.Document{Path: path, Revision: "2", Content: "B"}
	show(saved)
	if !w.panel.Markdown.CanUndo() || w.panel.Markdown.Dirty() {
		t.Fatal("background save lost history or baseline")
	}
	w.leaveDocument()
	show(saved)
	if w.panel.Markdown.CanUndo() {
		t.Fatal("closed tab retained history")
	}
}
