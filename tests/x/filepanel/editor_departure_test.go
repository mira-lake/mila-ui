package filepanel_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestUnavailableDuringPreedit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, view := range []bool{false, true} {
			for _, state := range []string{"loading", "error", "large"} {
				t.Run(fmt.Sprintf("%s/view=%t/%s", path, view, state), func(t *testing.T) {
					w := openDraftWindow(t, view, true, path, "keep")
					w.Key(ui.Cmd, ui.KeyA)
					w.Compose("pin", 3)
					w.Frame()
					show := func(d *filepanel.Document) {
						if view {
							w.doc.Set(d)
						} else {
							w.selectDocument(d)
						}
						w.Frame()
					}
					orig := w.doc.Peek()
					d := &filepanel.Document{Path: path, Loading: state == "loading", TooLarge: state == "large"}
					if state == "error" {
						d.Error = "Unavailable"
					}
					show(d)
					show(orig)
					w.Advance(time.Second)
					var text string
					if view {
						text = fileViewText(&w.view, path)
					} else {
						text = w.panelText(path)
					}
					if text != "keep" || len(w.requests) > 0 {
						t.Fatalf("text=%q writes=%v", text, w.requests)
					}
				})
			}
		}
	}
}

func TestSharedSourceAfterViewExit(t *testing.T) {
	for _, exit := range []string{"unmount", "reset", "file", "root"} {
		t.Run(exit, func(t *testing.T) {
			var state filepanel.ViewState
			visible, root := ui.NewSignal(true), ui.NewSignal("one")
			doc := ui.NewSignal(&filepanel.Document{Path: "doc.go", Content: "keep"})
			w := panelTester(t, func() {
				ui.Show(visible.Get, func() { filepanel.View(&state, doc, filepanel.ViewOptions{RootPath: root.Get}) })
			}, 760, 560)
			w.Frame()
			clickEditorBody(t, w, "doc.go")
			buf := state.Code.Buffer
			w.Key(ui.Cmd, ui.KeyEnd)
			for _, s := range []string{"1", "2"} {
				w.Type(s)
				w.Frame()
				buf.EndGroup()
			}
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("pin", 3)
			w.Frame()
			switch exit {
			case "unmount":
				visible.Set(false)
			case "reset":
				state.Reset()
			case "file":
				doc.Set(&filepanel.Document{Path: "other.go"})
			case "root":
				root.Set("two")
			}
			w.Frame()
			if got := buf.String(); got != "keep12" {
				t.Fatalf("shared buffer %q", got)
			}
			buf.Undo()
			if got := buf.String(); got != "keep1" {
				t.Fatalf("shared undo %q", got)
			}
		})
	}
}
