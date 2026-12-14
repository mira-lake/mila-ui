package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestGuardSelfReleaseOffElementDoesNotBlockImmediateKey(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	var blocked func() bool
	var clicks int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Act")
			probe := paintutil.ObserveHost(btn)
			blocked = GuardSelfRelease(btn, probe)
			btn.OnClick(func() {
				if blocked() {
					return
				}
				clicks++
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.Press(center, 0)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Release(ui.Point{X: 2, Y: 2})
	if clicks != 0 {
		t.Fatalf("off-element release should not click: %d", clicks)
	}
	if blocked() {
		t.Fatal("off-element release on an enabled button must not arm blocked state")
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("Enter after off-element release = %d, want 1", clicks)
	}
}

func TestGuardPressChainedObserversAllowBothGuards(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	var g1, g2 *PressGuard
	var clicks int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Dual")
			probe := paintutil.ObserveHost(btn)
			g1 = GuardPress(btn, probe, nil, nil)
			g2 = GuardPress(btn, probe, nil, nil)
			btn.OnClick(func() {
				if g1.AllowClick() && g2.AllowClick() {
					clicks++
				}
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.Press(center, 0)
	tt.Release(center)
	if clicks != 1 {
		t.Fatalf("chained GuardPress clicks = %d, want 1", clicks)
	}
}

func TestBindGuardedClickPreservesCallerObserveInputAndSharesReleaseLeaf(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	callerSeen := 0
	extraObsSeen := 0
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			btn = ui.ButtonBase().Style(s.Width(100), s.Height(32)).Label("Open")
			ObserveRelease(btn, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					extraObsSeen++
				}
			})
			BindRootGuardedClick(btn, nil, func() { clicks++ })
			btn.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					callerSeen++
				}
			})
		})
	}, 240, 120)
	defer tt.Close()

	center := btn.Bounds().Center()
	tt.ClickAt(center)
	if clicks != 1 || callerSeen != 1 || extraObsSeen != 1 {
		t.Fatalf("clicks=%d callerSeen=%d extraObsSeen=%d, want 1, 1, 1", clicks, callerSeen, extraObsSeen)
	}
}
