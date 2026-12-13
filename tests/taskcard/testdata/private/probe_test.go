package taskcard

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHostProbeCoalescesReverseSampleInFlight(t *testing.T) {
	disabled := ui.NewSignal(false)
	light, dark := theme.Theme(false), theme.Theme(true)
	native := ui.NewSignal(light)
	var probe *paintutil.HostProbe
	var stale bool
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			host := ui.Box().Style(s.Size(80)).Disabled(disabled)
			probe = paintutil.ObserveHost(host)
			ui.Watch(func() bool {
				return probe.Get() || probe.Tokens().Get().Native.Dark
			}, func(diverged, _ bool) { stale = stale || diverged })
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	if !probe.Peek() {
		t.Fatal("did not sample the disabled host")
	}
	disabled.Set(false)
	native.Set(light)
	tt.Frame()
	if stale || probe.Get() || probe.Tokens().Get().Native.Dark {
		t.Fatal("a reversed disabled or theme sample reached a binding")
	}
}
