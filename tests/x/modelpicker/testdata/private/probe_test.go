package modelpicker

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderProbeIgnoresReversedPaint(t *testing.T) {
	ui.TakeTurn(t)
	light := theme.Resolve(theme.AppearanceLight, false).Native
	dark := theme.Resolve(theme.AppearanceDark, false).Native
	native := ui.NewSignal(light)
	disabled := ui.NewSignal(false)
	var (
		tokens       ui.Reader[*theme.Tokens]
		disReader    ui.Reader[bool]
		isDisabled   func() bool
		themeChanges int
	)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			host := ui.Box().Style(s.Size(32)).Disabled(disabled)
			tokens = paintutil.ObserveTheme(host)
			disReader, isDisabled = sliderface.ObserveControlDisabled(host)
			ui.Watch(func() bool { return tokens.Get().Native.Dark }, func(bool, bool) { themeChanges++ })
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	themeChanges = 0

	// Reverse both samples before the next frame drains the paint posts.
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	if !isDisabled() || !disReader.Peek() || themeChanges != 0 {
		t.Fatalf("expected disabled transition and pending theme post, got sync=%v reader=%v themeChanges=%d",
			isDisabled(), disReader.Peek(), themeChanges)
	}
	disabled.Set(false)
	native.Set(light)
	ui.Flush()
	tt.Frame()
	tt.Frame()
	if isDisabled() || disReader.Peek() || tokens.Peek().Native.Dark || themeChanges != 0 {
		t.Fatalf("reversed sample was published: sync=%v reader=%v dark=%v themeChanges=%d",
			isDisabled(), disReader.Peek(), tokens.Peek().Native.Dark, themeChanges)
	}
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	tt.Frame()
	if !isDisabled() || !disReader.Peek() || !tokens.Peek().Native.Dark || themeChanges != 1 {
		t.Fatalf("fresh transition should publish once: sync=%v reader=%v dark=%v themeChanges=%d",
			isDisabled(), disReader.Peek(), tokens.Peek().Native.Dark, themeChanges)
	}
}
