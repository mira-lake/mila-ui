package commandpaletteexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	commandpaletteexamples "github.com/mira-lake/mila-ui/examples/commandpalette"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCommandPalette01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &commandpaletteexamples.Model{
		Palette: *commandpalette.NewState(),
		Receipt: ui.NewSignal(""),
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			commandpaletteexamples.CommandPalette01(model)
		})
	}, 820, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Search or jump to…"); err != nil {
		t.Fatalf("click trigger: %v", err)
	}
	if !model.Palette.Open.Peek() {
		t.Fatal("command palette did not open")
	}
	tt.Type("DOC-109")
	tt.Key(0, ui.KeyEnter)
	if model.Palette.Open.Peek() || model.Receipt.Peek() != "Selected: Outline the handbook" {
		t.Fatalf("open=%v receipt=%q", model.Palette.Open.Peek(), model.Receipt.Peek())
	}
}
