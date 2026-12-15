package spinnerexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	spinnerexamples "github.com/mira-lake/mila-ui/examples/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpinner01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			spinnerexamples.Spinner01()
		})
	}, 200, 120)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleProgress, ""); !ok {
		t.Fatal("missing spinner progress accessibility node")
	}
}
