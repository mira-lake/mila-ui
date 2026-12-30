package changespanelexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	changespanelexamples "github.com/mira-lake/mila-ui/examples/changespanel"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestChangesPanelExamplesSmoke(t *testing.T) {
	t.Run("ChangesPanel-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state changespanelexamples.PanelState
		var prefs changespanelexamples.PanelPrefs
		snapshot := changespanel.Data{
			Scope:        changespanel.ScopeUncommitted,
			BaseLabel:    "main",
			HeadLabel:    "Worktree",
			RootPath:     "/workspace/app",
			AllowStaging: true,
			Files: []changespanel.File{
				{Path: "view.go", Revision: "rev-1", Added: 4, Deleted: 1, Language: "go", OldText: "package p\n", NewText: "package p\n// updated\n"},
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Height(600), style.Padding(theme.SpaceGroup)).Children(func() {
				changespanelexamples.ThreadInfo03(
					&state, &prefs, data,
					func(changespanel.Prefs) {}, func(changespanel.Scope) {},
					func(string) {}, func(string) {}, func(string) {}, func(string) {},
					func(string, string, bool) {}, func(changespanel.SelectionRef) {},
					func(changespanel.ReviewNote) {}, func(changespanel.ReviewNote) {},
					func(string, string) {}, func(string) {}, func([]changespanel.ReviewNote) {},
					func(string) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("view.go") {
			t.Fatalf("missing changed file in Panel: %v", tt.Texts())
		}
	})

	t.Run("StandaloneDiffView", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		var state changespanel.DiffViewState
		file := ui.NewSignal(&changespanel.File{
			Path:     "view.go",
			Revision: "rev-1",
			Added:    1,
			Language: "go",
			OldText:  "package p\n",
			NewText:  "package p\n// diff\n",
		})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill)).Children(func() {
				changespanelexamples.StandaloneDiffView(&state, file)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("view.go") {
			t.Fatalf("missing file header in DiffView: %v", tt.Texts())
		}
	})
}
