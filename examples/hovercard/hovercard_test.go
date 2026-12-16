package hovercardexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	hovercardexamples "github.com/mira-lake/mila-ui/examples/hovercard"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverCardExamplesSmoke(t *testing.T) {
	t.Run("HoverCard-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var scope hovercard.Scope
		defer scope.Dismiss()
		opened := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				hovercardexamples.HoverCard01(&scope, func(path string) { opened = path })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		chip, ok := tt.AccessByRole(ui.RoleButton, "internal/http/router.go")
		if !ok {
			t.Fatal("missing HoverCard-01 chip")
		}
		tt.MoveTo(chip.Bounds.Center())
		tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		if !scope.IsOpen() || scope.ActiveID() != "ref-file" {
			t.Fatalf("HoverCard-01 did not open: open=%v active=%q", scope.IsOpen(), scope.ActiveID())
		}
		tt.ClickAt(chip.Bounds.Center())
		if opened != "internal/http/router.go" {
			t.Fatalf("opened = %q, want internal/http/router.go", opened)
		}
	})

	t.Run("HoverCard-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var scope hovercard.Scope
		defer scope.Dismiss()
		selected := ui.NewSignal("")
		items := []hovercardexamples.Item{
			{ID: "first", Title: "router.go", Subtitle: "internal/http/router.go", Summary: "Route handlers", Updated: "2m ago", Icon: icons.FileCode()},
			{ID: "second", Title: "server.go", Subtitle: "internal/http/server.go", Summary: "HTTP server", Updated: "5m ago", Icon: icons.FileCode()},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(280), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl)).Children(func() {
				hovercardexamples.HoverCard02(&scope, items, selected)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		b0, ok0 := tt.AccessByRole(ui.RoleButton, "router.go")
		b1, ok1 := tt.AccessByRole(ui.RoleButton, "server.go")
		if !ok0 || !ok1 {
			t.Fatalf("missing rows: ok0=%v ok1=%v", ok0, ok1)
		}
		tt.MoveTo(b0.Bounds.Center())
		tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		if scope.ActiveID() != "first" {
			t.Fatalf("active = %q, want first", scope.ActiveID())
		}
		tt.MoveTo(b1.Bounds.Center())
		tt.Advance(hovercard.DefaultWarmDelay + 20*time.Millisecond)
		if scope.ActiveID() != "second" {
			t.Fatalf("handoff active = %q, want second", scope.ActiveID())
		}
		tt.ClickAt(b1.Bounds.Center())
		if selected.Peek() != "second" {
			t.Fatalf("selected = %q, want second", selected.Peek())
		}
	})

	t.Run("HoverCard-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		lines := []string{
			"ok  ui/surface  0.21s",
			"ok  ui/hovercard  0.18s",
			"ok  ui/helptip  0.15s",
			"PASS all verification checks",
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				hovercardexamples.HoverCard03(lines)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		btn, ok := tt.AccessByRole(ui.RoleButton, "verification.log (scrollable card)")
		if !ok {
			t.Fatal("missing HoverCard-03 trigger")
		}
		tt.MoveTo(btn.Bounds.Center())
		tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("HoverCard-03 tooltip did not open")
		}
	})
}
