package menuexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	menuexamples "github.com/mira-lake/mila-ui/examples/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenu01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &menuexamples.Model{Open: ui.NewSignal(false)}
	got := ""
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			menuexamples.Menu01(model, func(id string) { got = id })
		})
	}, 480, 320)
	defer tt.Close()

	if err := tt.Click("Open menu"); err != nil {
		t.Fatalf("click Open menu: %v", err)
	}
	if !model.Open.Peek() {
		t.Fatal("menu did not open")
	}
	if err := tt.Click("Rename"); err != nil {
		t.Fatalf("click Rename: %v", err)
	}
	if got != "rename" {
		t.Fatalf("action = %q, want rename", got)
	}
}
