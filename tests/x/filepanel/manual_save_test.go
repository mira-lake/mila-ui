package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestMoveDuringPreeditShowsManualSave(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, true, true, path, "saved")
			w.replace("draft")
			w.Compose("wen", 3)
			w.Frame()
			w.root.Set("second")
			w.Frame()
			if path == "doc.go" && !w.view.Code.Composing() || path != "doc.go" && !w.view.Markdown.Composing() {
				t.Fatal("move interrupted composition")
			}
			w.Compose("", 0)
			w.Advance(2 * time.Second)
			if len(w.requests) != 0 {
				t.Fatalf("writes=%v", w.requests)
			}
			w.expectSaveControls(t, true, true)
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 1, "1", "draft")
		})
	}
}

func TestResetPanelSaveControls(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := mountPanelDocument(t, &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}, true, 760)
			w.replace("C")
			w.save()
			w.panel.Reset()
			w.Frame()
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "C")
			w.expectPanelControls(t, path, true)
			clickEditorBody(t, w.Tester, path)
			w.Key(ui.Cmd, ui.KeyEnd)
			w.Compose("pin", 3)
			w.Frame()
			w.Compose("", 0)
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "C")
			w.expectPanelControls(t, path, true)
			w.save()
			w.expectWrites(t, 2, "1", "B")
		})
	}
}

func (w *sessionWindow) expectPanelControls(t *testing.T, path string, manual bool) {
	t.Helper()
	_, dot := w.Find("Unsaved changes")
	_, save := w.AccessByRole(ui.RoleButton, "Save")
	if dot != manual || save != manual {
		t.Fatalf("panel dirty=%t dot=%t save=%t want manual=%t", w.panel.HasUnsavedChanges(path), dot, save, manual)
	}
}
