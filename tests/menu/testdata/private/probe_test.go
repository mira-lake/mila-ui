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
	var host menuHost
	var themeWrites, disabledWrites int
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(scope).Children(func() {
			ui.Column().Disabled(disabled).Children(func() {
				ui.Show(visible, func() {
					host = observeMenuTarget(ui.Box().Style(s.Size(32)), true)
					if st, ok := host.tokens.(paintutil.ScopedTokens); ok {
						ui.Watch(st.Override.Get, func(_, _ *ui.Theme) { themeWrites++ })
					}
					ui.Watch(host.effDis.Get, func(_, _ bool) { disabledWrites++ })
				})
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	themeWrites, disabledWrites = 0, 0

	// Reverse a painted scope change before the next frame drains the pending writes.
	scope.Set(dark)
	disabled.Set(true)
	tt.Frame()
	if !host.disabledSync() {
		t.Fatal("disabled state was not sampled synchronously")
	}
	scope.Set(light)
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if host.disabledSync() || host.effDis.Peek() || themeWrites != 0 {
		t.Fatalf("stale theme updates or disabled state after reversal: theme=%d disabled=%v", themeWrites, host.effDis.Peek())
	}

	disabledWrites = 0
	scope.Set(dark)
	disabled.Set(true)
	tt.Frame()
	scope.Set(black)
	tt.Frame()
	tt.Frame()
	override := host.tokens.(paintutil.ScopedTokens).Override
	if !paintutil.SameTheme(override.Peek(), black) || !host.effDis.Peek() || themeWrites != 1 || disabledWrites != 1 {
		t.Fatalf("final scope not published once: theme=%d disabled=%d", themeWrites, disabledWrites)
	}

	scope.Set(light)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	disabled.Set(false)
	tt.Frame()
	if !paintutil.SameTheme(override.Peek(), black) || !ui.Untrack(host.effDis.Get) || themeWrites != 1 || disabledWrites != 1 {
		t.Fatalf("a pending menu update committed after unmount: themeWrites=%d disabledWrites=%d disabled=%v",
			themeWrites, disabledWrites, ui.Untrack(host.effDis.Get))
	}
}

func TestMenuHostRemovesDisabledProbeOnScopedUnmount(t *testing.T) {
	ui.TakeTurn(t)
	attached := ui.NewSignal(true)
	var target ui.Element
	var host menuHost
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		target = ui.Box().Style(s.Size(32))
		ui.Show(attached, func() {
			host = observeMenuTarget(target, true)
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	if !host.syncProbe.Valid() {
		t.Fatal("expected mounted disabled probe")
	}
	attached.Set(false)
	ui.Flush()
	tt.Frame()
	if host.syncProbe.Valid() {
		t.Fatal("disabled probe leaked on persistent target after scoped unmount")
	}
}
