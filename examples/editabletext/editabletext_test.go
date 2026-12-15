package editabletextexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	editabletextexamples "github.com/mira-lake/mila-ui/examples/editabletext"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEditableText01And02Smoke(t *testing.T) {
	t.Run("EditableText01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &editabletextexamples.Model{
			Sources: [2]*ui.Signal[editabletext.Source]{
				ui.NewSignal(editabletext.Source{ID: "thread-17/title", Revision: 1, Value: "Review the release plan"}),
				ui.NewSignal(editabletext.Source{ID: "project-8/title", Revision: 1, Value: "Atlas workspace"}),
			},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				editabletextexamples.EditableText01(model)
			})
		}, 640, 320)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Edit text: Thread name"); err != nil {
			t.Fatalf("activate Thread name: %v", err)
		}
		tt.Type("Ship v1.0")
		tt.Key(0, ui.KeyEnter)
		got := model.Sources[0].Peek()
		if got.Value != "Ship v1.0" || got.Revision != 2 {
			t.Fatalf("updated source = %+v, want Value=Ship v1.0 Revision=2", got)
		}
	})

	t.Run("EditableText02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &editabletextexamples.Model{
			Sources: [2]*ui.Signal[editabletext.Source]{
				ui.NewSignal(editabletext.Source{
					ID:       "project-8/description",
					Revision: 1,
					Value:    "A shared workspace for field notes, release plans, and thoughtful collaboration.",
				}),
			},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				editabletextexamples.EditableText02(model)
			})
		}, 640, 320)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Edit text: Description"); err != nil {
			t.Fatalf("activate Description: %v", err)
		}
		tt.Type("Updated summary")
		tt.Key(ui.Ctrl, ui.KeyEnter)
		got := model.Sources[0].Peek()
		if got.Value != "Updated summary" || got.Revision != 2 {
			t.Fatalf("updated description = %+v, want Value=Updated summary Revision=2", got)
		}
	})
}
