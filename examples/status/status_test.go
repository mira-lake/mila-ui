package statusexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	statusexamples "github.com/mira-lake/mila-ui/examples/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusIndicator01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Wrap(true), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
			statusexamples.StatusIndicator01()
		})
	}, 560, 200)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleStatus, "Update task, Status unknown"); !ok {
		t.Fatalf("missing labeled Update task status indicator; nodes=%+v", tt.AccessAll())
	}
}
