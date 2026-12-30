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
		nfBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
		if !ok || nfBtn.Disabled {
			t.Fatalf("expected enabled New Folder button in PathPicker-01, got ok=%v node=%+v", ok, nfBtn)
		}
		tt.ClickAt(nfBtn.Bounds.Center())
		tt.Frame()
		tt.Type("fresh-service")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tt.HasText("fresh-service") || len(model.Created["~"]) != 1 {
			t.Fatalf("New Folder did not create directory: created=%+v texts=%v", model.Created, tt.Texts())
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

		cb, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace directory")
		if !ok {
			t.Fatal("missing Workspace directory combobox")
		}
		if err := tt.Click("Browse"); err != nil {
			t.Fatalf("click Browse button: %v", err)
		}
		tt.Frame()
		if !tt.HasText("mila-ui") {
			t.Fatalf("PathPicker-02 browse dialog missing directory entry: texts=%v", tt.Texts())
		}
		nfBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
		if !ok || nfBtn.Disabled {
			t.Fatalf("expected enabled New Folder button in PathPicker-02 dialog, got ok=%v node=%+v", ok, nfBtn)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()

		tt.ClickAt(cb.Bounds.Center())
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("~/workspaces/newdir")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if model.Adopted != "~/workspaces/newdir" || len(model.Created["~/workspaces"]) != 1 {
			t.Fatalf("PathPicker-02 did not create and adopt directory: adopted=%q created=%+v", model.Adopted, model.Created)
		}
		// Reopening Browse now sees newdir as an existing directory rather than prompting creation again.
		if err := tt.Click("Browse"); err != nil {
			t.Fatalf("reopen Browse button: %v", err)
		}
		tt.Frame()
		if !tt.HasText("newdir") || tt.HasText("Path does not exist") {
			t.Fatalf("reopening ~/workspaces/newdir did not see created directory: texts=%v", tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()

		// Creating same-named directories in two parents keeps each entry scoped to its own parent.
		for _, target := range []string{"~/a/fresh", "~/b/fresh"} {
			cb, _ = tt.AccessByRole(ui.RoleComboBox, "Workspace directory")
			tt.ClickAt(cb.Bounds.Center())
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(target)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if model.Adopted != target {
				t.Fatalf("adopted = %q, want %q", model.Adopted, target)
			}
		}
		for _, tc := range []struct{ parent, want string }{
			{"~/a/", "~/a/fresh"},
			{"~/b/", "~/b/fresh"},
		} {
			cb, _ = tt.AccessByRole(ui.RoleComboBox, "Workspace directory")
			tt.ClickAt(cb.Bounds.Center())
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(tc.parent)
			tt.Frame()
			if err := tt.Click("fresh"); err != nil {
				t.Fatalf("select fresh in %s: %v", tc.parent, err)
			}
			tt.Frame()
			if model.Adopted != tc.want {
				t.Fatalf("in %s selected %q, want %q", tc.parent, model.Adopted, tc.want)
			}
		}
	})
}
