package pathpickerexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	pathpickerexamples "github.com/mira-lake/mila-ui/examples/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerExamplesSmoke(t *testing.T) {
	t.Run("PathPicker-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := pathpickerexamples.NewWorkspacePicker()
		defer model.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				pathpickerexamples.PathPicker01(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")

		if err := tt.Click("Browse"); err != nil {
			t.Fatalf("click Browse: %v", err)
		}
		tt.Frame()
		if !model.Open.Peek() || !tt.HasText("mila-ui") {
			t.Fatalf("dialog did not load directory: open=%v texts=%v", model.Open.Peek(), tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if model.Open.Peek() {
			t.Fatal("Escape did not dismiss PathPicker-01 dialog")
		}
	})

	t.Run("PathPicker-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := pathpickerexamples.NewSettingsForm()
		defer model.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				pathpickerexamples.PathPicker02(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace directory"); !ok {
			t.Fatal("missing Workspace directory combobox")
		}
		if err := tt.Click("Browse"); err != nil {
			t.Fatalf("click Browse button: %v", err)
		}
		tt.Frame()
		if !tt.HasText("mila-ui") {
			t.Fatalf("PathPicker-02 browse dialog missing directory entry: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	})
}
