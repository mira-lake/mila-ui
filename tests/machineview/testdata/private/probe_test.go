package machineview

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestHostProbeCoalescesReversalsAndCancelsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	disabled, visible := ui.NewSignal(false), ui.NewSignal(true)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	native := ui.NewSignal(light)
	var host *paintutil.HostProbe
	var changes int
	tt := ui.NewTester(func() {
		ui.Themed(native).Disabled(disabled).Children(func() {
			ui.Show(visible, func() {
				root := ui.Column().Style(s.Size(40))
				host = paintutil.ObserveHost(root)
				ui.Watch(host.Get, func(bool, bool) { changes++ })
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	native.Set(dark)
	tt.Frame()
	tt.Frame()
	if host.Tokens().Peek().Native.Accent != dark.Accent {
		t.Fatal("host did not resolve the active theme")
	}
	native.Set(light)
	tt.Frame()
	tt.Frame()
	changes = 0
	initial := host.Tokens().Peek()

	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	disabled.Set(false)
	native.Set(light)
	tt.Frame()
	tt.Frame()
	if host.DisabledEdges() != 1 || changes != 0 || ui.Untrack(host.Get) || host.Tokens().Peek() != initial {
		t.Fatalf("reversal published stale host state: edges=%d changes=%d", host.DisabledEdges(), changes)
	}
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if host.DisabledEdges() != 2 || changes != 0 || ui.Untrack(host.Get) || host.Tokens().Peek() != initial {
		t.Fatal("host state changed after unmount")
	}
}
