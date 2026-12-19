package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestObserveReleaseHonorsAncestorDisableAndSharesLeaf(t *testing.T) {
	ui.TakeTurn(t)
	ancestorDis := ui.NewSignal(false)
	var btn ui.Element
	obs1Up, obs2Up := 0, 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Row().Disabled(ancestorDis).Children(func() {
				btn = ui.ButtonBase().Label("Target").Style(s.Size(80, 28))
				if !ObserveRelease(btn, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
						obs1Up++
					}
				}) {
					t.Error("first ObserveRelease did not mount")
				}
				if !ObserveRelease(btn, func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
						obs2Up++
					}
				}) {
					t.Error("second ObserveRelease did not mount")
				}
			})
		})
	}, 200, 100)
	defer tt.Close()

	pt := btn.Bounds().Center()
	tt.Press(pt, 0)
	tt.Release(pt)
	if obs1Up != 1 || obs2Up != 1 {
		t.Fatalf("enabled release counts = (%d, %d), want (1, 1)", obs1Up, obs2Up)
	}

	tt.Press(pt, 0)
	ancestorDis.Set(true)
	ui.Flush()
	tt.Release(pt)
	if obs1Up != 1 || obs2Up != 1 {
		t.Fatalf("disabled release unexpectedly observed: (%d, %d)", obs1Up, obs2Up)
	}
}

func TestObserveReleaseRemovesRetiredHosts(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := newTester(t, func() {
		ui.Show(shown, func() {
			button := ui.ButtonBase().Label("Action")
			for range 2 {
				if !ObserveRelease(button, func(ui.InputEvent) {}) {
					t.Error("failed to bind the release observer")
				}
			}
		})
	})
	for range 3 {
		shown.Set(false)
		tt.Frame()
		if got := windowRegistryCount(); got != 0 {
			t.Fatalf("detached host kept %d windows", got)
		}
		shown.Set(true)
		tt.Frame()
	}
	tt.Close()
	if got := windowRegistryCount(); got != 0 {
		t.Fatalf("closed host kept %d windows", got)
	}
}
