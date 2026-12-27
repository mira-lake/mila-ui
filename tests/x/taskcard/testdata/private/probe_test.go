package taskcard

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHostObserverTracksDisabledAndCoalescesTheme(t *testing.T) {
	disabled := ui.NewSignal(false)
	light, dark := theme.Theme(false), theme.Theme(true)
	native := ui.NewSignal(light)
	var hostDis ui.Reader[bool]
	var syncDis func() bool
	var tokens ui.Reader[*theme.Tokens]
	var staleTheme bool
	var staleDisabled bool
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			host := ui.Box().Style(s.Size(80)).Disabled(disabled)
			tokens = paintutil.ObserveTheme(host)
			observer := observeCardHost(host)
			hostDis, syncDis = observer.disabled, observer.disabledNow
			ui.Watch(func() bool {
				return tokens.Get().Native.Dark
			}, func(darkNow, _ bool) { staleTheme = staleTheme || darkNow })
			ui.Watch(func() bool {
				return hostDis.Get()
			}, func(disNow, _ bool) { staleDisabled = staleDisabled || disNow })
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()

	// Reversing disabled before a frame produces no stale notification.
	disabled.Set(true)
	disabled.Set(false)
	tt.Frame()
	if staleDisabled || hostDis.Get() || syncDis() {
		t.Fatal("reversed disabled toggle before frame reached a binding")
	}

	// Layout-settled disabled observation and coalesced native theme reversal.
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	if !hostDis.Get() || !syncDis() {
		t.Fatal("did not observe disabled host on the same frame")
	}
	disabled.Set(false)
	native.Set(light)
	tt.Frame()
	if staleTheme || hostDis.Get() || syncDis() || tokens.Get().Native.Dark {
		t.Fatal("reversed theme sample or stale disabled state leaked")
	}
}
