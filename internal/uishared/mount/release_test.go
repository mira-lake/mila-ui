package mount

import (
	"testing"
	"weak"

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

func TestCleanupDuringDispatch(t *testing.T) {
	visible := ui.NewSignal(true)
	var host, leaf ui.Element
	var ch *inputObserverChain
	var press *pressObserverChain
	var c *ui.Context
	hide := func() { visible.Set(false); ui.Flush() }
	tt := newTester(t, func() {
		c = ui.Current()
		host = ui.ButtonBase().Style(s.Size(50, 30))
		ObserveRelease(host, func(ui.InputEvent) { hide() })
		ObservePress(host, func(bool) { hide() })
		ui.Show(visible, func() {
			leaf, _ = observeReleaseWithLeaf(host, func(ui.InputEvent) { t.Error("retired input observer ran") })
			ObservePress(host, func(bool) { t.Error("retired press observer ran") })
		})
	})
	windowsMu.Lock()
	wo := lookupWindowOwnersLocked(weak.Make(c))
	ch = wo.inputObservers[leaf]
	press = wo.pressObservers[host]
	windowsMu.Unlock()
	ch.dispatch(ui.InputEvent{})
	if len(ch.entries) != 1 || ch.entries[:2][1] != nil {
		t.Fatal("input observer retained")
	}
	if !leaf.Valid() {
		t.Fatal("shared leaf retired too early")
	}
	visible.Set(true)
	tt.Frame()
	press.dispatch(true)
	if len(press.entries) != 1 || press.entries[:2][1] != nil {
		t.Fatal("press observer retained")
	}
}

func TestReleaseLeafRemovedFromSurvivingHost(t *testing.T) {
	visible := ui.NewSignal(true)
	var host, leaf ui.Element
	tt := newTester(t, func() {
		host = ui.ButtonBase()
		ui.Show(visible, func() { leaf, _ = observeReleaseWithLeaf(host, func(ui.InputEvent) {}) })
	})
	if !leaf.Valid() {
		t.Fatal("missing observer leaf")
	}
	visible.Set(false)
	tt.Frame()
	if !host.Valid() || leaf.Valid() {
		t.Fatal("observer cleanup must remove only the leaf")
	}
}

func TestBlockedPostsAreIsolated(t *testing.T) {
	var c *ui.Context
	tt := newTester(t, func() { c = ui.Current(); ui.Box() })
	g := &pressGuard{alive: true}
	g.finish(c, false, nil)
	checked := false
	c.Post(func() {
		checked = true
		if !g.blocked {
			t.Error("old post cleared newer rejection")
		}
	})
	g.finish(c, false, nil)
	tt.Frame()
	if !checked || g.blocked {
		t.Fatal("newest post did not expire rejection")
	}
}

// ReleaseHosts returns the controls owning passive leaves in a test window.
func ReleaseHosts(c *ui.Context) []ui.Element {
	windowsMu.Lock()
	defer windowsMu.Unlock()
	var hosts []ui.Element
	if wo := lookupWindowOwnersLocked(weak.Make(c)); wo != nil {
		for host := range wo.releaseLeaves {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func TestReleaseObserverSurvivesFirstOwner(t *testing.T) {
	show := ui.NewSignal(true)
	var button ui.Element
	var first, second, clicks int
	tt := newTester(t, func() {
		button = ui.ButtonBase().Style(s.Size(60, 28))
		ui.Show(show, func() {
			ObserveRelease(button, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp {
					first++
				}
			})
		})
		ObserveRelease(button, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				second++
			}
		})
		BindRootGuardedClick(button, nil, func() { clicks++ })
	})
	tt.ClickAt(button.Bounds().Center())
	show.Set(false)
	tt.Frame()
	tt.ClickAt(button.Bounds().Center())
	if first != 1 || second != 2 || clicks != 2 {
		t.Fatalf("release counts = (%d, %d), clicks = %d", first, second, clicks)
	}
}

func TestObserveInputFollowsEachScope(t *testing.T) {
	show := ui.NewSignal(true)
	var button ui.Element
	var calls string
	var releases, clicks int
	tt := newTester(t, func() {
		button = ui.ButtonBase().Style(s.Size(60, 28))
		listen := func(name string) {
			ObserveInput(button, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					calls += name
				}
			})
		}
		ui.Show(show, func() { listen("a") })
		listen("b")
		ObserveRelease(button, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				releases++
			}
		})
		BindGuardedClick(button, nil, func() { clicks++ })
	})
	for i, want := range []string{"ab", "b", "ba", "b"} {
		show.Set(i%2 == 0)
		tt.Frame()
		calls = ""
		tt.ClickAt(button.Bounds().Center())
		if calls != want || releases != i+1 || clicks != i+1 {
			t.Fatalf("click %d: listeners %q, releases %d, clicks %d, want %q, %d, %d", i+1, calls, releases, clicks, want, i+1, i+1)
		}
	}
}
