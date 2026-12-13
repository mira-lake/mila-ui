package menu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuHostPublishesOnlyLatestScopeAndStopsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	light, dark := theme.Theme(false), theme.Theme(true)
	black := theme.Resolve(theme.AppearanceBlack, false).Native
	scope := ui.NewSignal(light)
	disabled, visible := ui.NewSignal(false), ui.NewSignal(true)
	var host *paintutil.HostProbe
	var themeWrites, disabledWrites int
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(scope).Children(func() {
			ui.Column().Disabled(disabled).Children(func() {
				ui.Show(visible, func() {
					host = observeMenuHost(ui.Box().Style(s.Size(32)), true)
					ui.Watch(host.Tokens().Override.Get, func(_, _ *ui.Theme) { themeWrites++ })
					ui.Watch(host.Get, func(_, _ bool) { disabledWrites++ })
				})
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	themeWrites, disabledWrites = 0, 0

	// Reverse a painted change before the next frame drains the pending writes.
	scope.Set(dark)
	disabled.Set(true)
	tt.Frame()
	if !host.Peek() {
		t.Fatal("disabled state was not sampled during paint")
	}
	scope.Set(light)
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if host.Peek() || themeWrites != 0 || disabledWrites != 0 {
		t.Fatalf("stale updates after reversal: theme=%d disabled=%d", themeWrites, disabledWrites)
	}

	scope.Set(dark)
	disabled.Set(true)
	tt.Frame()
	scope.Set(black)
	tt.Frame()
	tt.Frame()
	override := host.Tokens().Override
	if !paintutil.SameTheme(override.Peek(), black) || !host.Peek() || themeWrites != 1 || disabledWrites != 1 {
		t.Fatalf("final scope not published once: theme=%d disabled=%d", themeWrites, disabledWrites)
	}

	scope.Set(light)
	disabled.Set(false)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if !paintutil.SameTheme(override.Peek(), black) || !ui.Untrack(host.Get) {
		t.Fatal("a pending menu update committed after unmount")
	}
}
