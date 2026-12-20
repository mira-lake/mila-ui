package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestFilesSourceAvailability(t *testing.T) {
	var panel threadpanel.FilesState
	doc := threadpanel.FileDocument{Path: "diagram.svg", Revision: "1"}
	data := threadpanel.FilesData{Document: &doc}
	opts := threadpanel.FilesOptions{Width: 760, Prefs: &threadpanel.FilesPrefs{TreeClosed: true, DisablePreview: true}}
	tt := newFilesTester(t, &panel, &data, &opts, theme.AppearanceLight, 760, 560, "en")
	if panel.Code.Buffer != nil {
		t.Fatal("a preview-only image acquired a code editor")
	}
	next := doc
	draft := "<svg/>"
	next.Draft = &draft
	data.Document = &next
	panel.Refresh()
	tt.Frame()
	if panel.Code.Buffer == nil || panel.Code.Buffer.String() != draft || !panel.Code.Buffer.Modified() {
		t.Fatal("explicit draft did not open an editor against the empty saved source")
	}
}

func TestEmptyPreviewSourceKeepsUndo(t *testing.T) {
	for _, path := range []string{"diagram.svg", "page.html"} {
		for _, standalone := range []bool{false, true} {
			name := "panel"
			if standalone {
				name = "tab"
			}
			t.Run(path+"/"+name, func(t *testing.T) {
				var panel threadpanel.FilesState
				var tab threadpanel.FileViewState
				prefs := &threadpanel.FilesPrefs{TreeClosed: true, DisablePreview: true}
				doc := &threadpanel.FileDocument{Path: path, Revision: "1", Content: "source", HasSource: true}
				if path == "diagram.svg" {
					doc.Content = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`
					doc.Image = ui.MustParseSVG([]byte(doc.Content))
				}
				source := ui.NewSignal(doc)
				data := ui.NewSignal(&threadpanel.FilesData{Document: doc})
				saves := 0
				save := func(p, text string) {
					if p != path || text != "" {
						t.Fatalf("unexpected save to %q: %q", p, text)
					}
					saves++
					next := *doc
					next.Content = text
					next.Image = nil
					if standalone {
						source.Set(&next)
					} else {
						next.Revision = "2"
						data.Set(&threadpanel.FilesData{Document: &next})
					}
				}
				tt := panelTester(t, func() {
					if standalone {
						threadpanel.FileView(&tab, source, threadpanel.FileViewOptions{Prefs: prefs, OnSave: save})
					} else {
						threadpanel.FilesPanel(&panel, data, threadpanel.FilesOptions{Width: 760, Prefs: prefs, OnSave: save})
					}
				}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				tt.Frame()
				clickEditorBody(t, tt, path)
				code := &panel.Code
				if standalone {
					code = &tab.Code
				}
				buf := code.Buffer
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Key(0, ui.KeyBackspace)
				tt.Key(ui.Cmd, ui.KeyS)
				tt.Frame()
				if saves != 1 || code.Buffer != buf || !code.Focused() || !buf.CanUndo() || buf.Modified() {
					t.Fatalf("empty save lost editing state: saves=%d focused=%t undo=%t dirty=%t", saves, code.Focused(), buf.CanUndo(), buf.Modified())
				}
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Frame()
				if buf.String() != doc.Content || !buf.Modified() {
					t.Fatal("undo did not restore the source")
				}
			})
		}
	}
}
