package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// Reject a selection replacement, then start a real mark at a collapsed
// caret. Both parking the tab and dispatching a queued write must take
// the new text, even before the second composition ends.
func TestRejectedRichComposition(t *testing.T) {
	for _, tc := range []struct{ surface, blocked string }{
		{"panel", "readOnly"}, {"panel", "inactive"},
		{"view", "readOnly"}, {"view", "inactive"}, {"view", "toolbar"},
	} {
		t.Run(tc.surface+"/"+tc.blocked, func(t *testing.T) {
			var panel filepanel.State
			var view filepanel.ViewState
			md := &panel.Markdown
			if tc.surface == "view" {
				md = &view.Markdown
			}
			doc := &filepanel.Document{Path: "doc.md", Content: "hello", Revision: "1"}
			data := ui.NewSignal(&filepanel.Data{Document: doc})
			ro := ui.NewSignal(tc.blocked == "readOnly")
			var draft string
			var writes []string
			var complete func(string, error)
			save := func(req filepanel.SaveRequest, done func(string, error)) {
				writes = append(writes, req.Content)
				complete = done
			}
			tt := panelTester(t, func() {
				if tc.surface == "view" {
					filepanel.View(&view, ui.NewSignal(doc), filepanel.ViewOptions{
						ReadOnly: ro.Get, OnSave: save, OnChange: func(_ string, text string) { draft = text },
					})
					return
				}
				filepanel.Panel(&panel, data, filepanel.Options{
					Prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true}, ReadOnly: ro.Get, OnSave: save,
					OnDraftChange: func(path string, read func() string) {
						if path == doc.Path {
							draft = ""
							if read != nil {
								draft = read()
							}
						}
					},
				})
			}, 840, 560)
			tt.SetLocale("en")
			tt.Frame()
			clickEditorBody(t, tt, doc.Path)
			if tc.blocked == "toolbar" {
				if err := tt.Focus("File view options"); err != nil {
					t.Fatal(err)
				}
			}
			if tc.blocked == "inactive" {
				tt.SetWindowActive(false)
			}
			md.Document().SetSelection(0, 5)
			tt.Compose("x", 1)
			tt.Frame()
			if md.Composing() || md.Markdown() != "hello" {
				t.Fatal("unexpected preedit")
			}
			ro.Set(false)
			tt.SetWindowActive(true)
			tt.Frame()
			clickEditorBody(t, tt, doc.Path)
			md.Document().SetSelection(5, 5)
			tt.Type(" world")
			tt.Frame()
			want, writeCount := "hello world", 1
			if tc.surface == "view" {
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				tt.Type("s")
				tt.Frame()
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				if len(writes) != 1 || writes[0] != want {
					t.Fatalf("first write %q", writes)
				}
				want += "s"
				writeCount = 2
			}
			tt.Compose("pin", 3)
			tt.Frame()
			if !md.Composing() || md.Markdown() != want || draft != want {
				t.Fatalf("missing live draft %q %q", draft, md.Markdown())
			}
			if tc.surface == "panel" {
				data.Set(&filepanel.Data{Document: &filepanel.Document{Path: "b.go"}})
				tt.Frame()
				data.Set(&filepanel.Data{Document: doc})
			} else {
				complete("2", nil)
			}
			tt.Frame()
			if len(writes) != writeCount || writes[len(writes)-1] != want || draft != want || md.Markdown() != want {
				t.Errorf("writes=%q draft=%q markdown=%q want %q", writes, draft, md.Markdown(), want)
			}
		})
	}
}

func TestResetReleasesCleanMarkdownOnDeparture(t *testing.T) {
	for _, path := range []string{"", "doc.go"} {
		for _, source := range []bool{false, true} {
			var panel filepanel.State
			if source {
				panel.Markdown.SetMode(markdowneditor.ModeSource)
			}
			doc := &filepanel.Document{Path: "doc.md", Content: "old text", Revision: "1"}
			data := ui.NewSignal(&filepanel.Data{Document: doc})
			tt := panelTester(t, func() { filepanel.Panel(&panel, data, filepanel.Options{}) }, 760, 560)
			tt.Frame()
			panel.Reset()
			if got := panel.Markdown.Markdown(); got != doc.Content {
				t.Fatalf("reset lost confirmed text %q", got)
			}
			next := &filepanel.Data{}
			if path != "" {
				next.Document = &filepanel.Document{Path: path, Content: "next"}
			}
			data.Set(next)
			tt.Frame()
			if got := panel.Markdown.Markdown(); got != "" {
				t.Errorf("path=%q source=%t retained %q", path, source, got)
			}
		}
	}
}
