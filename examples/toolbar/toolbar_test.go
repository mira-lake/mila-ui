package toolbarexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	toolbarexamples "github.com/mira-lake/mila-ui/examples/toolbar"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolbarExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Toolbar-01", func(t *testing.T) {
		got := ""
		host := &toolbarexamples.Host{Dispatch: func(id string) { got = id }}
		defer host.Bar.Dismiss()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				toolbarexamples.Toolbar01(host)
			})
		}, 680, 160)
		defer tt.Close()

		if err := tt.Click("Run checks"); err != nil {
			t.Fatalf("click Run checks: %v", err)
		}
		if got != "run-checks" {
			t.Fatalf("dispatched = %q, want run-checks", got)
		}
	})

	t.Run("Toolbar-02", func(t *testing.T) {
		got := ""
		host := &toolbarexamples.Host{
			Overview:     ui.NewSignal(false),
			TerminalOpen: ui.NewSignal(true),
			KeepAwake:    ui.NewSignal(false),
			Dispatch:     func(id string) { got = id },
		}
		defer host.Bar.Dismiss()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				toolbarexamples.Toolbar02(host)
			})
		}, 560, 160)
		defer tt.Close()

		if err := tt.Click("Side chat"); err != nil {
			t.Fatalf("click Side chat: %v", err)
		}
		if got != "side-chat" {
			t.Fatalf("dispatched = %q, want side-chat", got)
		}
	})

	t.Run("Toolbar-03", func(t *testing.T) {
		host := &toolbarexamples.Host{
			RunnerPresence: badge.PresenceDegraded,
			AlertUnread:    true,
			Dispatch:       func(string) {},
		}
		defer host.Bar.Dismiss()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				toolbarexamples.Toolbar03(host)
			})
		}, 600, 160)
		defer tt.Close()

		if _, ok := tt.AccessByRole(ui.RoleToolbar, "Operations badged toolbar"); !ok {
			t.Fatal("missing Operations badged toolbar")
		}
	})

	t.Run("Toolbar-04", func(t *testing.T) {
		got := ""
		labels := map[string]string{
			"env:staging": "Target: Staging",
			"env:prod":    "Target: Production",
		}
		host := &toolbarexamples.Host{Target: ui.NewSignal("Target: Staging")}
		host.Dispatch = func(id string) {
			got = id
			if lbl, ok := labels[id]; ok {
				host.Target.Set(lbl)
			}
		}
		defer host.Bar.Dismiss()
		targets := []menu.MenuGroup{{
			ID: "env",
			Items: []menu.Entry{
				{ID: "env:staging", Label: "Staging"},
				{ID: "env:blocked", Label: "Blocked"},
				{ID: "regions", Label: "Regions", Children: []menu.MenuGroup{{
					ID:    "prod",
					Items: []menu.Entry{{ID: "env:prod", Label: "Production"}},
				}}},
			},
		}}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				toolbarexamples.Toolbar04(host, targets)
			})
		}, 600, 260)

		// Rejected target switch keeps the previous label.
		if err := tt.Click("Target: Staging"); err != nil {
			t.Fatalf("open target menu: %v", err)
		}
		if err := tt.Click("Blocked"); err != nil {
			t.Fatalf("choose Blocked: %v", err)
		}
		if got != "env:blocked" || !tt.HasText("Target: Staging") {
			t.Fatalf("rejected target changed label: got=%q texts=%v", got, tt.Texts())
		}

		// Nested submenu leaf updates host.Target and the toolbar label.
		if err := tt.Click("Target: Staging"); err != nil {
			t.Fatalf("reopen target menu: %v", err)
		}
		if err := tt.Hover("Regions"); err != nil {
			t.Fatalf("open Regions submenu: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Production"); err != nil {
			t.Fatalf("choose nested Production: %v", err)
		}
		if got != "env:prod" || !tt.HasText("Target: Production") || tt.HasText("Target: Staging") {
			t.Fatalf("nested submenu did not update target: got=%q texts=%v", got, tt.Texts())
		}
		if err := tt.Click("Run pipeline"); err != nil {
			t.Fatalf("click Run pipeline: %v", err)
		}
		if got != "run-pipeline" {
			t.Fatalf("dispatched = %q, want run-pipeline", got)
		}
		tt.Close()

		// Remounting with the retained host preserves the accepted target.
		remount := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				toolbarexamples.Toolbar04(host, targets)
			})
		}, 600, 260)
		defer remount.Close()
		if !remount.HasText("Target: Production") || remount.HasText("Target: Staging") {
			t.Fatalf("remount reset selected target: texts=%v", remount.Texts())
		}
	})
}
