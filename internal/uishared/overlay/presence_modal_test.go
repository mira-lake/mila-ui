package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPresenceRefusableDismissAndAvailability(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	avail := ui.NewSignal(true)
	refuse := true
	dismissals := 0
	var p *Presence

	tt := ui.NewTester(func() {
		p = NewPresence(open, avail.Get, func() {
			dismissals++
			if refuse {
				open.Set(true)
			}
		})
		ui.DialogBase(p.Signal(), func(back, panel ui.Element) {
			back.Style(s.Size(200))
			panel.Modal().Style(s.Size(100))
		})
	}, 320, 240)
	defer tt.Close()
	tt.Frame()

	if !p.Signal().Peek() {
		t.Fatal("expected initial presence true")
	}

	// Refused dismiss: onDismiss runs once, reopens open, presentation stays true.
	p.Signal().Set(false)
	tt.Frame()
	if dismissals != 1 || !open.Peek() || !p.Signal().Peek() {
		t.Fatalf("after refused dismiss: dismissals=%d open=%v present=%v", dismissals, open.Peek(), p.Signal().Peek())
	}

	// Unavailable hides layer without mutating open or firing onDismiss.
	avail.Set(false)
	tt.Frame()
	if dismissals != 1 || !open.Peek() || p.Signal().Peek() {
		t.Fatalf("while unavailable: dismissals=%d open=%v present=%v", dismissals, open.Peek(), p.Signal().Peek())
	}
	avail.Set(true)
	tt.Frame()
	if !p.Signal().Peek() {
		t.Fatal("expected presence restored when available again")
	}

	// Hold keeps presentation mounted after dismissal until Hold(false).
	refuse = false
	p.Hold(true)
	p.RequestDismiss()
	tt.Frame()
	if dismissals != 2 || open.Peek() || !p.Signal().Peek() {
		t.Fatalf("while held: dismissals=%d open=%v present=%v", dismissals, open.Peek(), p.Signal().Peek())
	}
	p.Hold(false)
	tt.Frame()
	if p.Signal().Peek() {
		t.Fatal("expected presentation false after Hold(false)")
	}
}

func TestMountModalHostRetiresOnDisabledAndUnmount(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var liveFn func() bool

	tt := ui.NewTester(func() {
		ui.Show(mounted, func() {
			ui.Box().Style(s.Size(300)).Disabled(disabled).Children(func() {
				MountModalHost(ui.Current(), open, func(back, panel ui.Element, live func() bool) {
					liveFn = live
					back.Style(s.Size(300))
					panel.Modal().Style(s.Size(160))
				})
			})
		})
	}, 400, 300)
	defer tt.Close()
	tt.Frame()

	if !open.Peek() || liveFn == nil || !liveFn() {
		t.Fatalf("expected live modal host, open=%v liveFn=%v", open.Peek(), liveFn != nil)
	}

	// Disabling an ancestor retires the modal automatically.
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if open.Peek() {
		t.Fatal("expected MountModalHost to close open when ancestor disables")
	}

	// Re-enable and reopen, then unmount owner -> retires open.
	disabled.Set(false)
	tt.Frame()
	open.Set(true)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("expected modal reopened")
	}
	mounted.Set(false)
	tt.Frame()
	if open.Peek() {
		t.Fatal("expected MountModalHost to close open on unmount")
	}
}

func TestMountModalHostFrame1SizeBeforeInViewStaysOpen(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	hideHost := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		// Register Size before any InView watcher in this window so MyGo
		// publishes Size signals ahead of InView on Frame 1.
		early := ui.Box().Style(s.Size(20, 20))
		_ = early.Size()
		ui.Box().Style(s.Size(300, 200)).Hidden(hideHost).Children(func() {
			MountModalHost(ui.Current(), open, func(back, panel ui.Element, _ func() bool) {
				back.Style(s.Size(300, 200))
				panel.Modal().Style(s.Size(160, 100))
			})
		})
	}, 400, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if !open.Peek() {
		t.Fatal("MountModalHost prematurely closed on Frame 1 when Size published before InView")
	}

	// Genuinely hiding the host container still retires open after signals settle.
	hideHost.Set(true)
	tt.Frame()
	tt.Frame()
	if open.Peek() {
		t.Fatal("MountModalHost did not close open when host became hidden")
	}
}

func TestModalInScrolledContent(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(false)
	var scroll, owner ui.Element
	tt := ui.NewTester(func() {
		scroll = ui.ScrollView().Style(s.Size(300, 120))
		scroll.Children(func() {
			ui.Column().Style(s.Size(300, 600)).Children(func() {
				owner = MountModalHost(nil, open, func(_, panel ui.Element, _ func() bool) { panel.Style(s.Size(120, 60)) })
			})
		})
	}, 340, 200)
	defer tt.Close()
	scroll.ScrollTo(0, 180)
	tt.Frame()
	if owner.Bounds().Y >= 0 {
		t.Fatal("content did not scroll")
	}
	open.Set(true)
	tt.Frame()
	tt.Frame()
	if !open.Peek() {
		t.Error("modal closed while host was visible")
	}
}

func TestModalGuardDuringSizePublication(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	var live func() bool
	checked := false
	tt := ui.NewTester(func() {
		_ = ui.Box().Style(s.Size(10)).Size()
		ui.AfterFrame(func() {
			if !checked && live != nil {
				checked = true
				if live() || !open.Peek() {
					t.Error("pending visibility must block input without closing")
				}
			}
		})
		MountModalHost(nil, open, func(_, panel ui.Element, guard func() bool) {
			panel.Style(s.Size(120, 60))
			live = guard
		})
	}, 320, 200)
	defer tt.Close()
	if !checked || !open.Peek() {
		t.Error("lost modal before first visibility")
	}
}
