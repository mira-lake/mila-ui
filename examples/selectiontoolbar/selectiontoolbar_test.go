package selectiontoolbarexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	selectiontoolbarexamples "github.com/mira-lake/mila-ui/examples/selectiontoolbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionToolbar01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &selectiontoolbarexamples.Model{
		Total:     ui.NewSignal(5),
		Selection: ui.NewSet("aurora", "billing"),
	}
	archived := 0
	var tableFocus ui.Element
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
			selectiontoolbarexamples.SelectionToolbar01(
				model,
				&tableFocus,
				func() bool { return false },
				func() { archived++; model.Selection.Clear() },
				func() {},
				func() {},
				func() { ui.Text("Projects").Ref(&tableFocus) },
			)
		})
	}, 840, 620)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Archive"); err != nil {
		t.Fatalf("click Archive: %v", err)
	}
	if archived != 1 || model.Selection.Len() != 0 {
		t.Fatalf("archived=%d remaining=%d, want 1 and 0", archived, model.Selection.Len())
	}
}
