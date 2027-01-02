package composerface_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWithInputPauseNilAndTypedNilSafe(t *testing.T) {
	t.Run("nil-pause-with-popup-flag", func(t *testing.T) {
		ui.TakeTurn(t)
		var openField bool
		var openSig *ui.Signal[bool]
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			composerface.WithInputPause(nil, func() {
				openSig = composerface.PopupFlag(&openField)
				ui.Box().Style(s.Size(40, 40))
			})
		}, 120, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		openSig.Set(true)
		tt.Frame()
		if !openField {
			t.Fatal("PopupFlag under WithInputPause(nil) did not sync open state")
		}
	})

	t.Run("typed-nil-pause-with-host-gate-and-popup-flag", func(t *testing.T) {
		ui.TakeTurn(t)
		var typedNil *ui.Signal[bool]
		var gate *composerface.HostGate
		var openField bool
		var openSig *ui.Signal[bool]
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			composerface.WithInputPause(typedNil, func() {
				host := ui.Box().Style(s.Size(80, 40))
				gate = composerface.ObserveHostGate(host)
				openSig = composerface.PopupFlag(&openField)
			})
		}, 160, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if gate.Blocked() || gate.InputBlocked() {
			t.Fatal("visible enabled host under typed-nil input pause reported blocked")
		}
		openSig.Set(true)
		tt.Frame()
		if !openField {
			t.Fatal("PopupFlag under typed-nil input pause did not sync open state")
		}
	})

	t.Run("direct-typed-nil-paused-field-in-blocked", func(t *testing.T) {
		ui.TakeTurn(t)
		var gate *composerface.HostGate
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			host := ui.Box().Style(s.Size(80, 40))
			gate = composerface.ObserveHostGate(host)
		}, 160, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		var typedNil *ui.Signal[bool]
		gate.Paused = typedNil
		if gate.Blocked() {
			t.Fatal("expected non-blocked host with typed-nil Paused field")
		}
	})
}

func TestHostGateDisabledSyncUnderSingularTransform(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	var gate *composerface.HostGate
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill), s.Skew(45, 45)).Disabled(disabled).Children(func() {
			host := ui.Box().Style(s.Size(100, 40))
			gate = composerface.ObserveHostGate(host)
		})
	}, 200, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if gate.DisabledSync() || gate.InputBlocked() {
		t.Fatalf("enabled host under singular transform reported disabled/blocked: DisabledSync=%v InputBlocked=%v", gate.DisabledSync(), gate.InputBlocked())
	}

	// Synchronous disablement must be observed before the next layout/frame.
	disabled.Set(true)
	if !gate.DisabledSync() || !gate.InputBlocked() {
		t.Fatalf("synchronous Disabled(true) under singular transform not observed: DisabledSync=%v InputBlocked=%v", gate.DisabledSync(), gate.InputBlocked())
	}

	disabled.Set(false)
	if gate.DisabledSync() || gate.InputBlocked() {
		t.Fatalf("synchronous Disabled(false) under singular transform remained blocked: DisabledSync=%v InputBlocked=%v", gate.DisabledSync(), gate.InputBlocked())
	}
}

func TestHostGateZeroHeightCollapseBlocksWithoutUnavailableSubscription(t *testing.T) {
	ui.TakeTurn(t)
	height := ui.NewSignal(float32(40))
	var gate *composerface.HostGate
	var blockedAtMount bool
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		host := ui.Box().Style(s.Width(100), s.Height(height))
		gate = composerface.ObserveHostGate(host)
		blockedAtMount = gate.Blocked()
	}, 200, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Freshly mounted host before initial layout stays unblocked so initial focus succeeds.
	if blockedAtMount {
		t.Fatal("newly mounted host reported blocked before first layout")
	}

	if gate.InputBlocked() || gate.Blocked() {
		t.Fatal("visible host with positive height reported blocked")
	}

	// Collapse to height 0 without ever reading gate.Unavailable.
	height.Set(0)
	tt.Frame()
	if !gate.InputBlocked() || !gate.Blocked() {
		t.Fatalf("collapsed zero-height host reported unblocked without Unavailable subscription (Visible=%v Bounds=%+v)",
			gate.Visible.Peek(), gate.Host.LayoutBounds())
	}

	// Restoring positive height unblocks the host again.
	height.Set(40)
	tt.Frame()
	if gate.InputBlocked() || gate.Blocked() {
		t.Fatal("restored host remained blocked after returning to positive height")
	}
}
