package markdowneditor_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPausedMarkdownLoad(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		for _, saved := range []string{"A", "B"} {
			t.Run(string(mode)+"/"+saved, func(t *testing.T) {
				var s markdowneditor.State
				s.SetMode(mode)
				s.RestoreDraft("A", "draft")
				tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{HideSaveWhenClean: true, OnSave: func(string) {}}, 900, 500)
				if !tt.HasText("Unsaved") {
					t.Fatal("missing initial draft indicator")
				}
				if saved == "A" {
					tt.SetWindowHidden(true)
				} else {
					tt.SetWindowActive(false)
				}
				tt.Frame()
				s.SetMarkdown(saved)
				tt.Frame()
				checkBaseline(t, &s, saved, false)
				if _, shown := tt.AccessNamed("Save"); shown || tt.HasText("Unsaved") {
					t.Fatal("clean replacement still displayed as a draft while paused")
				}
			})
		}
	}
}
