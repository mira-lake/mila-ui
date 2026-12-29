package filepanel_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestWithdrawnDraftAfterDeparture(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, mode := range []string{"single", "tab", "remount"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				d := &filepanel.Document{Path: path, Revision: "1", Content: "A", Draft: new("B")}
				w := mountPanelDocument(t, d, true, 760)
				events := w.recordDrafts()
				w.replace("A")
				if mode != "single" {
					w.Key(ui.Cmd, ui.KeyA)
					w.Compose("pin", 3)
					w.Frame()
				}
				switch mode {
				case "remount":
					w.visible.Set(false)
					w.Frame()
					w.visible.Set(true)
					w.Frame()
				case "tab":
					w.data.Set(&filepanel.Data{OpenFiles: []string{path, "other.go"}, Document: &filepanel.Document{Path: "other.go"}})
					w.Frame()
					w.selectDocument(d)
				case "single":
					w.leaveDocument()
					w.selectDocument(d)
				}
				w.Advance(time.Second)
				w.expectDraft(t, path, "A", false)
				if !slices.Equal(*events, []string{"release"}) || len(w.requests) != 0 {
					t.Fatalf("events=%v writes=%v", *events, w.requests)
				}
			})
		}
	}
}

func TestDraftPointerOnReopen(t *testing.T) {
	d := &filepanel.Document{Path: "doc.go", Revision: "1", Content: "A", Draft: new("")}
	w := mountPanelDocument(t, d, true, 760)
	w.replace("A")
	w.leaveDocument()
	copy := *d
	w.selectDocument(&copy)
	w.expectDraft(t, d.Path, "A", false)
	w.leaveDocument()
	next := copy
	next.Draft = new("")
	w.draft = func() string { return "" }
	w.selectDocument(&next)
	w.expectDraft(t, d.Path, "", true)
	w.Advance(time.Second)
	w.expectWrites(t, 1, "1", "")
}
