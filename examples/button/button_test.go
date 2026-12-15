package buttonexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	buttonexamples "github.com/mira-lake/mila-ui/examples/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButton01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	saved := 0
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			buttonexamples.Button01(
				func() { saved++ },
				func() {},
				func() {},
				func() {},
				func() {},
			)
		})
	}, 720, 240)
	defer tt.Close()

	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	if saved != 1 {
		t.Fatalf("saved = %d, want 1", saved)
	}
	disabled, ok := tt.AccessByRole(ui.RoleButton, "Save unavailable")
	if !ok || !disabled.Disabled {
		t.Fatalf("disabled button state: ok=%v disabled=%v", ok, disabled.Disabled)
	}
}
