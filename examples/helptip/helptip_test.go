package helptipexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	helptipexamples "github.com/mira-lake/mila-ui/examples/helptip"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHelpTipExamplesSmoke(t *testing.T) {
	t.Run("HelpTip-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		openedRules := 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				helptipexamples.HelpTip01(func() { openedRules++ })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		btn, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("missing HelpTip-01 trigger")
		}
		tt.ClickAt(btn.Bounds.Center())
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Workspace Quota"); !ok {
			t.Fatal("HelpTip-01 popover did not open")
		}
		if err := tt.Click("View quota policy"); err != nil {
			t.Fatalf("click footer action: %v", err)
		}
		if openedRules != 1 {
			t.Fatalf("openedRules = %d, want 1", openedRules)
		}
	})

	t.Run("HelpTip-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
				helptipexamples.HelpTip02()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if !tt.HasText("Move selection") || !tt.HasText("Confirm target") {
			t.Fatal("HelpTip-02 did not render inline shortcut content")
		}
		btn, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("missing HelpTip-02 trigger")
		}
		tt.ClickAt(btn.Bounds.Center())
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Navigation & Shortcuts"); !ok {
			t.Fatal("HelpTip-02 popover did not open")
		}
	})

	t.Run("HelpTip-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				helptipexamples.HelpTip03(func() {
					ui.Text("Synced · Up to date")
				})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		btn, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("missing HelpTip-03 trigger")
		}
		tt.ClickAt(btn.Bounds.Center())
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Directory Sync Status"); !ok {
			t.Fatal("HelpTip-03 popover did not open")
		}
		if !tt.HasText("Synced · Up to date") {
			t.Fatal("HelpTip-03 did not render custom status legend")
		}
	})
}
