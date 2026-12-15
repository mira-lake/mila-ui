package markdowneditorexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	markdowneditorexamples "github.com/mira-lake/mila-ui/examples/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownEditorExamplesSmoke(t *testing.T) {
	t.Run("MarkdownEditor-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model markdowneditorexamples.Model
		defer model.Close()
		const initial = "# Weekly Notes\n\nReview API contract.\n"
		model.Editor.SetMarkdown(initial)

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				markdowneditorexamples.MarkdownEditor01(&model, func(string) {})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("5 words · 33 chars") {
			t.Fatalf("MarkdownEditor-01 missing status readout; texts=%v", tt.Texts())
		}
		if err := tt.Click("Source"); err != nil {
			t.Fatalf("click Source: %v", err)
		}
		if model.Editor.Mode() != markdowneditor.ModeSource || model.Editor.Markdown() != initial {
			t.Fatalf("mode=%v md=%q", model.Editor.Mode(), model.Editor.Markdown())
		}
	})

	t.Run("MarkdownEditor-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model markdowneditorexamples.Model
		defer model.Close()
		model.Editor.SetMarkdown("## Inspector Notes\n\nKeep feedback concise.\n")

		opened := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				markdowneditorexamples.MarkdownEditor02(&model, func() { opened++ })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Open in window"); err != nil {
			t.Fatalf("click Open in window: %v", err)
		}
		if opened != 1 {
			t.Fatalf("opened = %d, want 1", opened)
		}
	})
}
