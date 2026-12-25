package dividerexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	dividerexamples "github.com/mira-lake/mila-ui/examples/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDividerExamplesSmokeAndInteraction(t *testing.T) {
	t.Run("Variants", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				dividerexamples.Divider01()
				dividerexamples.Divider02()
				dividerexamples.Divider03()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Today") {
			t.Fatal("expected Today divider label")
		}
	})

	t.Run("Divider-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &dividerexamples.Model{Expanded: ui.NewSignal(false)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				dividerexamples.Divider04(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		beforeBtn, ok := tt.AccessByRole(ui.RoleButton, "Show earlier activity")
		if !ok {
			t.Fatal("missing Show earlier activity button")
		}
		if err := tt.Click("Show earlier activity"); err != nil {
			t.Fatalf("click disclosure: %v", err)
		}
		afterBtn, ok := tt.AccessByRole(ui.RoleButton, "Hide earlier activity")
		if !ok || afterBtn.Bounds.Y != beforeBtn.Bounds.Y {
			t.Fatalf("Divider-04 disclosure shifted vertically on expand: before=%+v after=%+v", beforeBtn.Bounds, afterBtn.Bounds)
		}
		if !model.Expanded.Peek() || !tt.HasText("3 unread") {
			t.Fatal("Divider-04 did not expand or lost unread tag")
		}
	})

	t.Run("Divider-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &dividerexamples.Model{Expanded: ui.NewSignal(false)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				dividerexamples.Divider05(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("View summary"); err != nil {
			t.Fatalf("click summary: %v", err)
		}
		if !model.Expanded.Peek() || !tt.HasText("Hide summary") {
			t.Fatal("Divider-05 did not toggle inline summary")
		}
	})

	t.Run("Divider-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				dividerexamples.Divider06()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("View summary"); err != nil {
			t.Fatalf("open summary popover: %v", err)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); !ok {
			t.Fatal("Divider-06 popover did not open")
		}
		if err := tt.Click("Close summary"); err != nil {
			t.Fatalf("close summary popover: %v", err)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Review summary"); ok {
			t.Fatal("Divider-06 popover did not close")
		}
	})
}
