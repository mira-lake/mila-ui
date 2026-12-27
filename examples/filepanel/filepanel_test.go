package filepanelexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	filepanelexamples "github.com/mira-lake/mila-ui/examples/filepanel"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilePanelExamplesSmoke(t *testing.T) {
	t.Run("ThreadInfo-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state filepanelexamples.PanelState
		var prefs filepanelexamples.PanelPrefs
		snapshot := filepanel.Data{
			RootPath:  "/workspace/app",
			OpenFiles: []string{"README.md"},
			Tree: []*filetree.FileNode{
				{ID: "readme", Name: "README.md", Path: "README.md"},
			},
			Document: &filepanel.Document{
				Path:     "README.md",
				Revision: "r1",
				Language: "markdown",
				Content:  "# Workspace\n\nFiles panel example.\n",
			},
		}
		data := ui.NewSignal(&snapshot)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				filepanelexamples.ThreadInfo05(
					&state, &prefs, data,
					func(filepanel.Prefs) {},
					func(string) {}, func(string) {}, func([]string) {},
					func(string) {}, func(string) {},
					func(string, string) {}, func(filepanel.SaveRequest, func(string, error)) {}, func(string) {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("README.md") {
			t.Fatalf("missing open file tab in filepanel.Panel: %v", tt.Texts())
		}
	})

	t.Run("StandaloneFileView", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state filepanel.ViewState
		var prefs filepanel.Prefs
		doc := ui.NewSignal(&filepanel.Document{
			Path:     "main.go",
			Revision: "r1",
			Content:  "package main\n",
		})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill)).Children(func() {
				filepanelexamples.StandaloneFileView(&state, &prefs, doc, func(filepanel.Prefs) {}, func(filepanel.SaveRequest, func(string, error)) {})
			})
		}, 760, 520)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("main.go") {
			t.Fatalf("missing file header in filepanel.View: %v", tt.Texts())
		}
	})
}
