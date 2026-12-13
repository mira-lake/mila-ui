package slider

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderProbeIgnoresReversedPaint(t *testing.T) {
	ui.TakeTurn(t)
	light := theme.Resolve(theme.AppearanceLight, false).Native
	dark := theme.Resolve(theme.AppearanceDark, false).Native
	native := ui.NewSignal(light)
	disabled := ui.NewSignal(false)
	var probe *paintutil.HostProbe
	var disabledChanges, themeChanges int
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			host := ui.Box().Style(s.Size(32)).Disabled(disabled)
			probe = observeSlider(host, nil)
			ui.Watch(probe.Get, func(bool, bool) { disabledChanges++ })
			ui.Watch(probe.Tokens().Override.Get, func(*ui.Theme, *ui.Theme) { themeChanges++ })
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	disabledChanges, themeChanges = 0, 0

	// Reverse both samples before the next frame drains the paint posts.
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	if !probe.Peek() || disabledChanges != 0 || themeChanges != 0 {
		t.Fatalf("expected a pending disabled paint, got disabled=%v changes=%d/%d", probe.Peek(), disabledChanges, themeChanges)
	}
	disabled.Set(false)
	native.Set(light)
	ui.Flush()
	tt.Frame()
	tt.Frame()
	if probe.Peek() || probe.Tokens().Peek().Native.Dark || disabledChanges != 0 || themeChanges != 0 {
		t.Fatalf("reversed sample was published: disabled=%v changes=%d/%d", probe.Peek(), disabledChanges, themeChanges)
	}
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	tt.Frame()
	if !ui.Untrack(probe.Get) || !probe.Tokens().Peek().Native.Dark || disabledChanges != 1 || themeChanges != 1 {
		t.Fatalf("fresh transition should publish once: disabled=%v changes=%d/%d", probe.Peek(), disabledChanges, themeChanges)
	}
}
