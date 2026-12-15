package machineview

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestObserveThemeCoalescesReversalsAndCancelsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	visible := ui.NewSignal(true)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	native := ui.NewSignal(light)
	var tokens ui.Reader[*theme.Tokens]
	var changes int
	tt := ui.NewTester(func() {
		ui.Themed(native).Children(func() {
			ui.Show(visible, func() {
				root := ui.Column().Style(s.Size(40))
				tokens = paintutil.ObserveTheme(root)
				ui.Watch(tokens.Get, func(*theme.Tokens, *theme.Tokens) { changes++ })
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	native.Set(dark)
	tt.Frame()
	tt.Frame()
	if tokens.Peek().Native.Accent != dark.Accent {
		t.Fatal("host did not resolve the active theme")
	}
	native.Set(light)
	tt.Frame()
	tt.Frame()
	changes = 0
	initial := tokens.Peek()

	native.Set(dark)
	tt.Frame()
	native.Set(light)
	tt.Frame()
	tt.Frame()
	if changes != 0 || tokens.Peek() != initial {
		t.Fatalf("reversal published stale theme state: changes=%d", changes)
	}
	native.Set(dark)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if changes != 0 || tokens.Peek() != initial {
		t.Fatal("theme observer published after unmount")
	}
}
