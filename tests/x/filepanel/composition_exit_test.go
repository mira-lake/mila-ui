package filepanel_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRedoAfterCompositionExit(t *testing.T) {
	for _, mode := range []string{"tree", "view", "preview", "view-preview"} {
		for _, path := range []string{"doc.go", "doc.md"} {
			preview := mode == "preview" || mode == "view-preview"
			if preview {
				if path == "doc.md" {
					continue
				}
				path = "a.html"
			}
			t.Run(mode+"/"+path, func(t *testing.T) {
				view := mode == "view" || mode == "view-preview"
				d := &filepanel.Document{Path: path, Revision: "1", Content: "keep"}
				var w *saveWindow
				if mode == "view-preview" {
					w = &saveWindow{prefs: &filepanel.Prefs{AutoSave: true, DisablePreview: true}}
					w.Tester = panelTester(t, func() {
						filepanel.View(&w.view, ui.NewSignal(d), filepanel.ViewOptions{
							Prefs: w.prefs, RenderHTML: func(filepanel.Document) { ui.Text("preview") },
							OnSave: func(req filepanel.SaveRequest, _ func(string, error)) { w.requests = append(w.requests, req) },
						})
					}, 760, 560)
					w.Frame()
					clickEditorBody(t, w.Tester, path)
				} else if view {
					w = openFileWindow(t, true, true, d)
				} else {
					w = mountPanelDocument(t, d, true, 390).saveWindow
				}
				toggle := func(disable bool) {
					w.prefs.DisablePreview = disable
					if view {
						w.view.Refresh()
					} else {
						w.panel.Refresh()
					}
					w.Frame()
				}
				w.Key(ui.Cmd, ui.KeyA)
				w.Compose("pin", 3)
				w.Frame()
				switch mode {
				case "tree":
					w.Key(ui.Cmd|ui.Shift, ui.KeyY)
					w.Frame()
					w.Key(0, ui.KeyEscape)
					w.Frame()
				case "view":
					w.visible.Set(false)
					w.Frame()
					w.visible.Set(true)
					w.Frame()
				default:
					toggle(false)
					toggle(true)
				}
				clickEditorBody(t, w.Tester, path)
				w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				w.Frame()
				w.Advance(time.Second)
				var text string
				if view {
					if preview {
						text = w.view.Code.Buffer.String()
					} else {
						text = fileViewText(&w.view, path)
					}
				} else if preview {
					text = w.panel.Code.Buffer.String()
				} else {
					text = w.panelText(path)
				}
				if text != "keep" || len(w.requests) != 0 {
					t.Fatalf("text=%q writes=%v", text, w.requests)
				}
			})
		}
	}
}

func TestCompositionExitPreservesSharedHistory(t *testing.T) {
	w := mountPanelDocument(t, &filepanel.Document{Path: "doc.go", Revision: "1", Content: "keep"}, false, 760)
	buf := w.panel.Code.Buffer
	w.Key(ui.Cmd, ui.KeyEnd)
	for _, s := range []string{"1", "2"} {
		w.Type(s)
		w.Frame()
		buf.EndGroup()
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Compose("pin", 3)
	w.Frame()
	w.leaveDocument()
	buf.Undo()
	if got := buf.String(); got != "keep1" {
		t.Fatalf("shared undo returned %q", got)
	}
}

func TestCommittedHistoryAfterCompositionExit(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md"} {
		for _, surface := range []string{"panel", "view"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				view := surface == "view"
				w := openDraftWindow(t, view, false, path, "A")
				w.Key(ui.Cmd, ui.KeyEnd)
				w.Type("B")
				w.Frame()
				w.Key(ui.Cmd, ui.KeyHome)
				w.Type("C")
				w.Frame()
				w.Key(ui.Cmd, ui.KeyA)
				w.Compose("pin", 3)
				w.Frame()
				if view {
					w.visible.Set(false)
					w.Frame()
					w.visible.Set(true)
					w.Frame()
				} else {
					w.data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "other.go"}, OpenFiles: []string{path, "other.go"}})
					w.Frame()
					w.data.Set(&filepanel.Data{Document: w.doc.Peek(), OpenFiles: []string{path, "other.go"}})
					w.Frame()
				}
				clickEditorBody(t, w.Tester, path)
				for _, step := range []struct {
					mods ui.Modifiers
					want string
				}{{ui.Cmd | ui.Shift, "CAB"}, {ui.Cmd, "AB"}, {ui.Cmd, "A"}, {ui.Cmd | ui.Shift, "AB"}, {ui.Cmd | ui.Shift, "CAB"}, {ui.Cmd | ui.Shift, "CAB"}} {
					w.Key(step.mods, ui.KeyZ)
					w.Frame()
					var text string
					if view {
						text = fileViewText(&w.view, path)
					} else {
						text = w.panelText(path)
					}
					if text != step.want {
						t.Fatalf("history got %q, want %q", text, step.want)
					}
				}
			})
		}
	}
}
