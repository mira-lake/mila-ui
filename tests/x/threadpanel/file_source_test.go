package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func TestFilesPreviewNoticeTracksSource(t *testing.T) {
	for _, path := range []string{"diagram.svg", "page.html"} {
		t.Run(path, func(t *testing.T) {
			var panel threadpanel.FilesState
			doc := threadpanel.FileDocument{Path: path, Revision: "1"}
			data := threadpanel.FilesData{Document: &doc}
			opts := threadpanel.FilesOptions{Width: 900, Prefs: &threadpanel.FilesPrefs{TreeClosed: true}}
			tt := newFilesTester(t, &panel, &data, &opts, theme.AppearanceLight, 900, 560, "en")
			check := func(next threadpanel.FileDocument, want bool) {
				t.Helper()
				data.Document = &next
				panel.Refresh()
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleButton, "View source"); ok != want {
					t.Fatalf("notice source button present=%v, want %v", ok, want)
				}
			}
			check(doc, false)
			next := doc
			next.HasSource = true
			check(next, true)
			check(doc, false)
			next = doc
			next.Draft = new(string)
			check(next, true)
			check(doc, false)
		})
	}
}

func TestFileViewPreviewWithoutSourceIgnoresEditorPreference(t *testing.T) {
	var state threadpanel.FileViewState
	source := ui.NewSignal(&threadpanel.FileDocument{Path: "photo.png", Image: icons.Image()})
	prefs := &threadpanel.FilesPrefs{DisablePreview: true}
	tt := panelTester(t, func() {
		threadpanel.FileView(&state, source, threadpanel.FileViewOptions{
			Prefs:      prefs,
			RenderHTML: func(threadpanel.FileDocument) { ui.Text("Rendered page") },
		})
	}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Inspect image: photo.png"); !ok {
		t.Error("source preference hid an image with no source")
	}
	source.Set(&threadpanel.FileDocument{Path: "index.html"})
	tt.Frame()
	if !tt.HasText("Rendered page") || !prefs.DisablePreview {
		t.Error("preview-only page was hidden or overwrote shared preferences")
	}
}

func TestFileViewSourceKeepsFindWhenPreviewChanges(t *testing.T) {
	var state threadpanel.FileViewState
	doc := threadpanel.FileDocument{Path: "diagram.svg", HasSource: true, Image: icons.Image()}
	source := ui.NewSignal(&doc)
	prefs := &threadpanel.FilesPrefs{DisablePreview: true}
	tt := panelTester(t, func() {
		threadpanel.FileView(&state, source, threadpanel.FileViewOptions{Prefs: prefs})
	}, 760, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("shape")
	tt.Frame()
	check := func(wantPreview bool) {
		t.Helper()
		if field, ok := tt.AccessByRole(ui.RoleTextField, "Find text"); !ok || !field.Focused || field.Value != "shape" {
			t.Fatalf("find field present=%v focused=%v value=%q", ok, field.Focused, field.Value)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Preview"); ok != wantPreview {
			t.Fatalf("preview toggle present=%v, want %v", ok, wantPreview)
		}
	}
	check(true)
	broken := doc
	broken.Image = nil
	source.Set(&broken)
	tt.Frame()
	check(false)
	source.Set(&doc)
	tt.Frame()
	check(true)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	clickEditorBody(t, tt, doc.Path)
	tt.Type("draft")
	tt.Compose("文", 1)
	tt.Frame()
	if !state.Code.Composing() {
		t.Fatal("composition did not start")
	}
	source.Set(&broken)
	tt.Frame()
	if !state.Code.Composing() {
		t.Fatal("a change in preview availability interrupted source composition")
	}
	tt.Type("文")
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
