package overlay

import (
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRemovedEditorPassesShortcut(t *testing.T) {
	ui.TakeTurn(t)
	var field ui.Element
	var host, editor int
	tt := ui.NewTester(func() {
		scope := ui.Column().OnKey(func(ui.KeyEvent) bool {
			host++
			return true
		})
		scope.Children(func() {
			ui.Button("Host").AutoFocus()
			f := ui.TextInputBase(ui.NewSignal(""))
			field = f.Element
			TrackPreedit(f, nil).OnShortcut(scope, 0, ui.KeyF2, func() { editor++ })
		})
	}, 240, 80)
	defer tt.Close()
	field.Remove()
	tt.Frame()
	tt.Key(0, ui.KeyF2)
	if host != 1 || editor != 0 {
		t.Fatalf("host=%d editor=%d", host, editor)
	}
}

func TestEditorDisposalClearsMarkAndEqualReplacement(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(true)
	var src *EditSource
	var marked ui.Reader[bool]
	var changes []bool
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			hub := NewInputHub()
			hub.Wrap(func() {
				f := ui.TextInputBase(ui.NewSignal("x"))
				f.AutoFocus().Style(s.Size(160, 28))
				src = TrackEditSourceOn(f, hub, nil)
				marked = src.Preedit().MarkedReader()
				f.OnChange(func() { changes = append(changes, src.ConsumeDirectChar()) })
			})
		})
	}, 200, 80)
	defer tt.Close()
	tt.Command("selectAll")
	tt.Type("x")
	tt.Key(0, ui.KeyBackspace)
	tt.Type("y")
	if len(changes) != 2 || changes[0] || !changes[1] {
		t.Errorf("delete and type = %v", changes)
	}
	tt.Compose("ni", 2)
	if !marked.Peek() {
		t.Fatal("missing composition")
	}
	show.Set(false)
	tt.Frame()
	if marked.Peek() || src.Preedit().Marked() {
		t.Error("composition survived disposal")
	}
}

func TestDismissKeepsPanelDuringDecision(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	var p *Presence
	builds, cleanups := 0, 0
	hold := false
	tt := ui.NewTester(func() {
		p = NewPresence(open, nil, func() {
			if hold {
				p.Hold(true)
			} else {
				open.Set(true)
			}
		})
		ui.DialogBase(p.Signal(), func(_, panel ui.Element) {
			builds++
			ui.OnCleanup(func() { cleanups++ })
			panel.Modal().Style(s.Size(100))
		})
	}, 300, 200)
	defer tt.Close()
	p.RequestDismiss()
	tt.Frame()
	hold = true
	p.RequestDismiss()
	tt.Frame()
	if builds != 1 || cleanups != 0 || open.Peek() || !p.Signal().Peek() {
		t.Fatalf("builds=%d cleanups=%d open=%v", builds, cleanups, open.Peek())
	}
	p.Hold(false)
	tt.Frame()
	if cleanups != 1 {
		t.Errorf("cleanups=%d", cleanups)
	}
}

func TestRemovedModalHostRetiresWithoutInput(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	var owner, panel ui.Element
	var live func() bool
	tt := ui.NewTester(func() {
		owner = MountModalHost(ui.Current(), open, func(_, el ui.Element, guard func() bool) {
			panel = el.Modal().Style(s.Size(100))
			live = guard
		})
	}, 300, 200)
	defer tt.Close()
	old := live
	open.Set(false)
	tt.Frame()
	open.Set(true)
	tt.Frame()
	if old() || !live() {
		t.Fatal("wrong modal instance")
	}
	owner.Remove()
	tt.Frame()
	tt.Frame()
	if open.Peek() || panel.Valid() || live() {
		t.Fatal("removed owner retained modal")
	}
}

func TestScopeKeyReuseAcrossIdleGC(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(true)
	var first weak.Pointer[scopeKeyHub]
	tt := ui.NewTester(func() {
		scope := ui.Column()
		ui.Show(show, func() {
			c := ui.Current()
			registerScopeKey(c, scope, func(ui.KeyEvent) bool { return false })
			winMu.Lock()
			current := lookupWinTableLocked(weak.Make(c)).keyHubs[scope.ID()]
			winMu.Unlock()
			if first == (weak.Pointer[scopeKeyHub]{}) {
				first = current
			} else if first != current {
				t.Error("new key forwarder on live scope")
			}
		})
	}, 240, 80)
	defer tt.Close()
	for range 2 {
		show.Set(false)
		tt.Frame()
		runtime.GC()
		runtime.GC()
		show.Set(true)
		tt.Frame()
	}
}

func BenchmarkScopeRegistration(b *testing.B) {
	ui.TakeTurn(b)
	for b.Loop() {
		b.StopTimer()
		tt := ui.NewTester(func() {
			scopes := make([]ui.Element, 2000)
			for i := range scopes {
				scopes[i] = ui.Box()
			}
			b.StartTimer()
			for _, scope := range scopes {
				registerScopeKey(ui.Current(), scope, func(ui.KeyEvent) bool { return false })
			}
			b.StopTimer()
		}, 100, 100)
		tt.Close()
		b.StartTimer()
	}
}

func TestAnchorSlotUnpublishedReplacement(t *testing.T) {
	ui.TakeTurn(t)
	a, b := ui.NewSignal(true), ui.NewSignal(false)
	slot := NewAnchorSlot()
	tt := ui.NewTester(func() {
		ui.Show(a, func() { slot.Bind(ui.Box()) })
		ui.Show(b, func() { slot.Bind(ui.Box()) })
		_ = slot.Get()
	}, 100, 100)
	defer tt.Close()
	b.Set(true)
	ui.Flush()
	a.Set(false)
	ui.Flush()
	b.Set(false)
	ui.Flush()
	tt.Frame()
	tt.Frame()
	if slot.Peek() != (ui.Element{}) {
		t.Fatal("stale published anchor")
	}
}

func TestHoverSignalSubscriptionStartsNextTransition(t *testing.T) {
	ui.TakeTurn(t)
	var hub *HoverHub
	var calls int
	tt := ui.NewTester(func() {
		hub = NewHoverHub()
		// Keep the subscription owner mounted through the next transition.
		subscribed := false
		ui.Watch(func() bool { return hub.Hovered().Get() || subscribed }, func(in, _ bool) {
			if in {
				initial, _ := hub.Subscribe(func(bool) { calls++ })
				subscribed = initial
			}
		})
	}, 100, 100)
	defer tt.Close()
	hub.Dispatch(true)
	if calls != 0 || len(hub.entries) != 1 {
		t.Fatal("duplicate current transition")
	}
	hub.Dispatch(false)
	if calls != 1 {
		t.Fatal("missing next transition")
	}
}

func TestLeaveGraceClockHandoff(t *testing.T) {
	ui.TakeTurn(t)
	var g LeaveGrace
	var zero time.Time
	if !g.Hold(zero, time.Second) || !g.Active() || g.Hold(zero.Add(time.Second), time.Second) {
		t.Error("zero origin lost")
	}
	expired := 0
	tt := ui.NewTester(func() {
		g.Reset()
		g.Start(time.Second, func() { expired++ })
		if g.Hold(ui.Current().Now().Add(time.Second), time.Second) || g.Active() {
			t.Error("expired manual hold retained timer")
		}
	}, 100, 100)
	defer tt.Close()
	tt.Advance(2 * time.Second)
	if expired != 0 {
		t.Error("timer fired after manual expiry")
	}
	var other LeaveGrace
	tt2 := ui.NewTester(func() {
		other.Hold(ui.Current().Now(), time.Second)
		other.Start(time.Second, func() { expired++ })
	}, 100, 100)
	defer tt2.Close()
	tt2.Advance(2 * time.Second)
	if expired != 1 || other.Active() {
		t.Error("manual hold prevented timer expiry")
	}
	if got := HoverDelayFor(2*time.Second, 1<<62, 0); got != 1<<63-1 {
		t.Errorf("overflow delay %v", got)
	}
}

func TestScopeRegistryPrunesShortLivedKeys(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(false)
	var table *winTable
	tt := ui.NewTester(func() {
		c := ui.Current()
		registerScopeKey(c, ui.Column(), func(ui.KeyEvent) bool { return false })
		winMu.Lock()
		table = lookupWinTableLocked(weak.Make(c))
		winMu.Unlock()
		ui.Show(mounted, func() {
			for range 64 {
				registerScopeKey(c, ui.Box(), func(ui.KeyEvent) bool { return false })
			}
		})
	}, 100, 100)
	defer tt.Close()
	for range 8 {
		mounted.Set(true)
		tt.Frame()
		mounted.Set(false)
		tt.Frame()
		runtime.GC()
	}
	winMu.Lock()
	count := len(table.keyHubs)
	winMu.Unlock()
	if count > 128 {
		t.Fatalf("registry retained %d keys with only one persistent scope", count)
	}
}

func TestOwnerTracksRepeatedDirectionChanges(t *testing.T) {
	ui.TakeTurn(t)
	var parent, child ui.Element
	tt := ui.NewTester(func() {
		parent = ui.Box().Direction(ui.LeftToRight)
		parent.Children(func() {
			Owner(nil, func(ui.Element) { child = ui.Box().Style(s.Position(s.Absolute), s.InsetStart(10), s.Size(20)) })
		})
	}, 200, 80)
	defer tt.Close()
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight, ui.RightToLeft} {
		parent.Direction(dir)
		tt.Frame()
		if x := child.Bounds().X; (x > 100) != (dir == ui.RightToLeft) {
			t.Fatalf("direction %v: x=%v", dir, x)
		}
	}
}

func BenchmarkOwnerMount(b *testing.B) {
	ui.TakeTurn(b)
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() { ui.Show(show, func() { Owner(nil) }) }, 100, 80)
	defer tt.Close()
	for b.Loop() {
		show.Set(true)
		ui.Flush()
		show.Set(false)
		ui.Flush()
	}
}

func TestSubmenuSlotLifetime(t *testing.T) {
	ui.TakeTurn(t)
	lead := ui.NewSignal(true)
	check := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		trigger := ui.Button("menu")
		ui.Show(lead, func() { SubmenuSourceFor[int](trigger) })
		slot := SubmenuSourceFor[int](trigger)
		ui.Show(check, func() {
			if SubmenuSourceFor[int](trigger) != slot {
				t.Error("lost slot while second owner was alive")
			}
		})
	}, 180, 80)
	lead.Set(false)
	tt.Frame()
	check.Set(true)
	tt.Frame()
	tt.Close()
}

func TestTemporarySubmenuSlot(t *testing.T) {
	ui.TakeTurn(t)
	tt := ui.NewTester(func() {
		trigger := ui.Button("menu")
		ui.Current().Post(func() {
			before := submenuWindowCount()
			WithSubmenuSource[int](trigger, nil, func() {})
			if submenuWindowCount() != before {
				t.Error("temporary submenu slot outlived callback")
			}
		})
	}, 180, 80)
	defer tt.Close()
}
