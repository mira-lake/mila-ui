package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDisabledViewConflictControls(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openDraftWindow(t, true, true, path, "A")
			w.replace("B")
			w.disabled.Set(true)
			w.Frame()
			w.doc.Set(&filepanel.Document{Path: path, Revision: "2", Content: "remote"})
			w.Frame()
			w.disabled.Set(false)
			w.Frame()
			w.Advance(time.Second)
			if len(w.requests) > 0 {
				t.Fatal(w.requests)
			}
			w.expectSaveControls(t, true, true)
			clickEditorBody(t, w.Tester, path)
			w.save()
			w.expectWrites(t, 1, "1", "B")
		})
	}
}

func TestManualDraftAcrossNavigation(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, start := range []string{"reset", "root"} {
			for _, exit := range []string{"tab", "loading", "edit"} {
				t.Run(path+"/"+start+"/"+exit, func(t *testing.T) {
					d := &filepanel.Document{Path: path, Content: "A", Revision: "1", Draft: new("B")}
					w := mountPanelDocument(t, d, true, 760)
					w.replace("C")
					w.save()
					w.expectWrites(t, 1, "1", "C")
					root := ""
					show := func(doc *filepanel.Document) {
						w.data.Set(&filepanel.Data{RootPath: root, Document: doc, OpenFiles: []string{path, "other.go"}})
					}
					if start == "reset" {
						w.panel.Reset()
					} else {
						root = "new"
						show(d)
					}
					w.Frame()
					w.expectPanelControls(t, path, true)
					other := &filepanel.Document{Path: "other.go"}
					switch exit {
					case "edit":
						clickEditorBody(t, w.Tester, path)
						w.Key(ui.Cmd, ui.KeyEnd)
						client := w.TextInputState().Client
						w.ctx.Post(func() { client.ReplaceText(nil, "X"); show(other) })
						w.Frame()
						w.expectWrites(t, 2, "1", "BX")
						return
					case "tab":
						show(other)
					case "loading":
						show(&filepanel.Document{Path: path, Loading: true})
					}
					w.Frame()
					show(d)
					w.Frame()
					w.Advance(time.Second)
					w.expectWrites(t, 1, "1", "C")
					w.expectPanelControls(t, path, true)
					clickEditorBody(t, w.Tester, path)
					w.save()
					w.expectWrites(t, 2, "1", "B")
				})
			}
		}
	}
}
