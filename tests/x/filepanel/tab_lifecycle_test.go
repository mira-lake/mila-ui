package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestTabCommittedMarker(t *testing.T) {
	for _, path := range []string{"source.go", "source.md", "rich.md"} {
		for _, mode := range []string{"autosave", "preedit"} {
			t.Run(path+"/"+mode, func(t *testing.T) {
				var s filepanel.State
				if path == "source.md" {
					s.Markdown.SetMode(markdowneditor.ModeSource)
				}
				data := filepanel.Data{OpenFiles: []string{path, "other.go"}, Document: &filepanel.Document{Path: path, Revision: "1", Content: "abc"}}
				prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: mode == "autosave"}
				opts := filepanel.Options{Width: 920, Prefs: prefs, OnSave: func(filepanel.SaveRequest, func(string, error)) {}}
				tt := newFilesTester(t, &s, &data, &opts, theme.AppearanceLight, 920, 580, "en")
				width := func() float32 {
					tab, ok := tt.AccessByRole(ui.RoleTab, path)
					if !ok {
						t.Fatal("missing tab")
					}
					return tab.Bounds.W
				}
				before := width()
				clickEditorBody(t, tt, path)
				if mode == "preedit" {
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Compose("pin", 3)
				} else {
					tt.Type("x")
				}
				tt.Frame()
				s.Refresh()
				tt.Frame()
				if !s.HasUnsavedChanges(path) {
					t.Fatal("unprotected local input")
				}
				if after := width(); after != before {
					t.Errorf("tab width changed from %v to %v", before, after)
				}
				if mode == "preedit" {
					tt.Type("x")
					tt.Frame()
					if width() <= before {
						t.Fatal("committed input missing marker")
					}
					tt.Compose("pin", 3)
					tt.Frame()
					if width() <= before {
						t.Fatal("preedit hid an existing draft")
					}
				}
			})
		}
	}
}
