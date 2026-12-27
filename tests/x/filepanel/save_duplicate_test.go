package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestRepeatedSavePublication(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md"} {
			for _, scenario := range []string{"first-published-last-canceled", "last-published-earlier-replies", "cancel-before-replies"} {
				t.Run(surface+"/"+path+"/"+scenario, func(t *testing.T) {
					view := surface == "view"
					w := newDraftWindow(t, view, true, path)
					source, md := &w.panel.Code, &w.panel.Markdown
					if view {
						source, md = &w.view.Code, &w.view.Markdown
					}
					if path == "doc.md" {
						source = md.SourceState()
					}
					buf := source.Buffer
					check := func(text string, dirty, paused bool) {
						t.Helper()
						w.Frame()
						modified := w.panel.HasUnsavedChanges(path)
						if view {
							modified = w.view.HasUnsavedChanges()
						}
						_, manual := w.AccessByRole(ui.RoleButton, "Save")
						if buf != source.Buffer || !buf.CanUndo() || buf.String() != text || buf.Modified() != dirty || modified != dirty || manual != paused {
							t.Fatalf("text %q dirty %v, buffer modified %v, undo %v, manual %v, want %q dirty %v manual %v", buf.String(), modified, buf.Modified(), buf.CanUndo(), manual, text, dirty, paused)
						}
					}
					publish := func(rev, text string) {
						doc := &filepanel.Document{Path: path, Revision: rev, Content: text}
						if view {
							w.doc.Set(doc)
						} else {
							w.data.Set(&filepanel.Data{Document: doc})
						}
					}
					write := func(text, base string) {
						t.Helper()
						n := len(w.requests)
						w.save()
						if len(w.requests) != n+1 || w.requests[n].Content != text || w.requests[n].Revision != base {
							t.Fatalf("write %d = %+v, want %q on %s", n+1, w.requests[n:], text, base)
						}
					}
					for i, text := range []string{"B", "C", "B"} {
						if i > 0 {
							w.Key(ui.Cmd, ui.KeyA)
							w.Type(text)
						}
						buf.EndGroup()
						write(text, "1")
						check(text, true, false)
					}
					merged := scenario == "last-published-earlier-replies"
					earlyCancel := scenario == "cancel-before-replies"
					version := "2"
					if merged {
						version = "4"
					}
					publish(version, "B")
					check("B", true, false)
					if earlyCancel {
						w.replies[2]("", context.Canceled)
						check("B", true, true)
					}
					w.replies[0]("2", nil)
					check("B", false, false)
					w.replies[1]("3", nil)
					check("B", true, earlyCancel)
					if merged {
						write("B", "4")
						check("B", true, false)
						w.replies[2]("4", nil)
						check("B", false, false)
					} else {
						if !earlyCancel {
							w.replies[2]("", context.Canceled)
							check("B", true, true)
						}
						w.Advance(time.Second)
						if len(w.requests) != 3 {
							t.Fatalf("canceled draft retried automatically: %+v", w.requests)
						}
						w.Type("D")
						write("BD", "3")
						check("BD", true, false)
						publish("3", "C")
						check("BD", true, false)
					}
					buf.EndGroup()
					w.Type("E")
					w.Advance(time.Second)
					base, text := "3", "BDE"
					if merged {
						base, text = "4", "BE"
					}
					if len(w.requests) != 5 || w.requests[4].Revision != base || w.requests[4].Content != text {
						t.Fatalf("auto-save = %+v", w.requests)
					}
					check(text, true, false)
					w.Key(ui.Cmd, ui.KeyZ)
					check(text[:len(text)-1], !merged, false)
				})
			}
		}
	}
}
