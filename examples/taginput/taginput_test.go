package taginputexamples_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	taginputexamples "github.com/mira-lake/mila-ui/examples/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTagInputExamplesSmoke(t *testing.T) {
	t.Run("TagInput01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &taginputexamples.Model{
			Tags: ui.NewSignalFunc([]string{"release", "web"}, slices.Equal),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				taginputexamples.TagInput01(model)
			})
		}, 560, 260)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Project tags"); err != nil {
			t.Fatalf("click Project tags: %v", err)
		}
		tt.Type("desktop")
		tt.Key(0, ui.KeyEnter)
		if !slices.Equal(model.Tags.Peek(), []string{"release", "web", "desktop"}) {
			t.Fatalf("tags = %v, want [release web desktop]", model.Tags.Peek())
		}
	})

	t.Run("TagInput02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &taginputexamples.Model{
			Tags: ui.NewSignalFunc([]string{"release", "web"}, slices.Equal),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				taginputexamples.TagInput02(model)
			})
		}, 560, 320)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Project tags"); err != nil {
			t.Fatalf("click Project tags: %v", err)
		}
		tt.Type("design-system")
		tt.Key(0, ui.KeyEnter)
		if !slices.Equal(model.Tags.Peek(), []string{"release", "web", "design-system"}) {
			t.Fatalf("tags = %v, want [release web design-system]", model.Tags.Peek())
		}
	})
}
