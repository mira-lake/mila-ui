package progressringexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	progressringexamples "github.com/mira-lake/mila-ui/examples/progressring"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProgressRing01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
			progressringexamples.ProgressRing01()
		})
	}, 240, 160)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if meter, ok := tt.AccessByRole(ui.RoleMeter, ""); !ok || meter.Now != 3 || meter.Max != 5 {
		t.Fatalf("unexpected progress ring meter: ok=%v node=%+v", ok, meter)
	}
}
