package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestMissingDocumentDuringReveal(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			d := &filepanel.Document{Path: path, Revision: "1", Content: "keep", Reveal: &filepanel.Location{Line: 1}}
			w := openFileWindow(t, true, true, d)
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("pin", 3)
			w.Frame()
			w.doc.Set(nil)
			w.Frame()
			w.doc.Set(&filepanel.Document{Path: path, Revision: "1", Content: "keep"})
			w.Frame()
			w.Advance(time.Second)
			if got := fileViewText(&w.view, path); got != "keep" || w.view.HasUnsavedChanges() || len(w.requests) != 0 {
				t.Fatalf("text=%q writes=%v", got, w.requests)
			}
		})
	}
}

func TestEmptyRevisionDuringPreedit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, false, true, path, "keep")
			w.Key(ui.Cmd, ui.KeyEnd)
			w.Type("1")
			w.Frame()
			buf := w.panel.Code.Buffer
			if path == "doc.md" {
				buf = w.panel.Markdown.SourceState().Buffer
			}
			if buf != nil {
				buf.EndGroup()
			}
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("pin", 3)
			w.Frame()
			w.selectDocument(&filepanel.Document{Path: path, Content: "external"})
			w.Advance(time.Second)
			if got := w.panelText(path); got != "external" || len(w.requests) != 0 {
				t.Fatalf("text=%q writes=%v", got, w.requests)
			}
			if path == "rich.md" {
				return
			}
			if got := buf.String(); got != "keep1" {
				t.Errorf("shared text %q", got)
			}
			buf.Undo()
			if got := buf.String(); got != "keep" {
				t.Errorf("shared undo %q", got)
			}
		})
	}
}
