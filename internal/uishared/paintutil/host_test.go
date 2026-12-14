package paintutil_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestObserveThemeFollowsNativeOverridesAndCleansUp(t *testing.T) {
	ui.TakeTurn(t)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	native := ui.NewSignal(light)
	visible := ui.NewSignal(true)
	var tokens ui.Reader[*theme.Tokens]
	var leafTokens ui.Reader[*theme.Tokens]
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			ui.Show(visible, func() {
				box := ui.Box().Style(s.Size(40))
				tokens = paintutil.ObserveTheme(box)
				txt := ui.Text("leaf")
				leafTokens = paintutil.ObserveTheme(txt)
			})
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	if tokens.Peek().Native.Accent != light.Accent {
		t.Fatal("ObserveTheme did not resolve initial light theme")
	}
	if leafTokens.Peek() == nil {
		t.Fatal("ObserveTheme on leaf Text returned nil tokens")
	}

	native.Set(dark)
	tt.Frame()
	tt.Frame()
	if tokens.Peek().Native.Accent != dark.Accent {
		t.Fatal("ObserveTheme did not publish dark native override")
	}

	native.Set(light)
	tt.Frame()
	tt.Frame()
	if tokens.Peek().Native.Accent != light.Accent {
		t.Fatal("ObserveTheme did not return to light theme")
	}

	// Unmounting cancels further theme publications.
	beforeUnmount := tokens.Peek()
	native.Set(dark)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if tokens.Peek() != beforeUnmount {
		t.Fatal("ObserveTheme published after unmount")
	}
}

func TestObserveThemeDropsQueuedPublishWhenHostRemovedDirectly(t *testing.T) {
	ui.TakeTurn(t)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	native := ui.NewSignal(light)
	var (
		host   ui.Element
		tokens ui.Reader[*theme.Tokens]
	)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Themed(native).Children(func() {
			host = ui.Box().Style(s.Size(40))
			tokens = paintutil.ObserveTheme(host)
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	before := tokens.Peek()
	native.Set(dark)
	tt.Frame()
	// Remove host directly while the outer owner scope stays alive.
	host.Remove()
	tt.Frame()
	if tokens.Peek() != before {
		t.Fatal("ObserveTheme published queued theme after direct host.Remove()")
	}
}

func TestEffectiveDisabledAndSyncProbeTrackAncestorState(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	var (
		box      ui.Element
		sentinel ui.Element
		eff      ui.Reader[bool]
		changes  []bool
	)
	tt := ui.NewTester(func() {
		parent := ui.Column().Disabled(disabled)
		parent.Children(func() {
			box = ui.Box().Style(s.Size(40))
			sentinel = paintutil.DisabledProbe(box)
			eff = paintutil.EffectiveDisabled(box)
			ui.Watch(eff.Get, func(next, prev bool) {
				if next != prev {
					changes = append(changes, next)
				}
			})
		})
	}, 80, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	changes = nil

	for _, d := range []bool{true, false} {
		disabled.Set(d)
		ui.Flush()
		if paintutil.DisabledNow(box, sentinel) != d {
			t.Errorf("DisabledNow before paint should be %t", d)
		}
		tt.Frame()
		tt.Frame()
		if eff.Peek() != d || ui.Untrack(eff.Get) != d {
			t.Errorf("EffectiveDisabled after paint should be %t", d)
		}
	}
	if !slices.Equal(changes, []bool{true, false}) {
		t.Fatalf("EffectiveDisabled changes = %v, want [true false]", changes)
	}
}
