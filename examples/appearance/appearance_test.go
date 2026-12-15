package appearanceexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	appearanceexamples "github.com/mira-lake/mila-ui/examples/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearanceCards01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	initial := theme.AppearanceOptions{
		Mode:             theme.AppearanceDark,
		HighContrast:     true,
		HighContrastDiff: true,
		PanelMaterial:    theme.PanelTranslucent,
	}
	adopted := theme.NewAppearance(initial)
	options := ui.NewSignal(initial)
	reject := true
	host := &appearanceexamples.Host{
		Options: options,
		AdoptAppearance: func(next *theme.Appearance) {
			if reject {
				return
			}
			adopted = next
			options.Set(next.Options)
		},
	}
	model := &appearanceexamples.Model{}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(adopted)
		ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
			appearanceexamples.AppearanceCards01(model, host)
		})
	}, 720, 480)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Moon bright"); err != nil {
		t.Fatalf("click Moon bright (rejected): %v", err)
	}
	if card, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright"); !ok || card.Checked || adopted.Options != initial {
		t.Fatalf("rejected appearance mutated selection: ok=%v card=%+v opts=%+v", ok, card, adopted.Options)
	}

	reject = false
	if err := tt.Click("Moon bright"); err != nil {
		t.Fatalf("click Moon bright (adopted): %v", err)
	}
	want := initial
	want.Mode = theme.AppearanceLight
	if card, ok := tt.AccessByRole(ui.RoleRadio, "Moon bright"); !ok || !card.Checked || adopted.Options != want {
		t.Fatalf("adopted appearance did not preserve options: ok=%v card=%+v opts=%+v want=%+v", ok, card, adopted.Options, want)
	}
}
