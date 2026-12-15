package iconpickerexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	iconpickerexamples "github.com/mira-lake/mila-ui/examples/iconpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIconPicker01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	cat := iconpickerexamples.LocalizedCatalog(map[string]string{"files": "Files"})
	model := &iconpickerexamples.Model{
		Catalog: cat,
		Icon:    ui.NewSignal("folder"),
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(320), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
			iconpickerexamples.IconPicker01(model)
		})
	}, 520, 600)
	defer tt.Close()
	tt.SetLocale("en")

	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Project icon")
	if !ok {
		t.Fatal("missing Project icon picker trigger")
	}
	tt.ClickAt(trigger.Bounds.Center())
	if !model.Picker.Open.Peek() {
		t.Fatal("icon picker popup did not open")
	}
	tt.Type("heart")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if model.Icon.Peek() == "folder" || model.Picker.Open.Peek() {
		t.Fatalf("keyboard selection failed: icon=%q open=%v", model.Icon.Peek(), model.Picker.Open.Peek())
	}
}
