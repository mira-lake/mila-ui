package hold

import (
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func TestPointerHoldDeadlineAndRearm(t *testing.T) {
	ui.TakeTurn(t)
	const duration = time.Second
	var fired int
	var binding *Binding

	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		binding = Bind(b, Options{
			Duration:  func() time.Duration { return duration },
			OnConfirm: func() { fired++ },
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Idle state must schedule zero timers and zero idle frames.
	if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
		t.Fatalf("idle hold scheduled work: timers=%d frameReq=%t anim=%t", tt.Timers(), tt.FrameRequested(), tt.Animating())
	}

	// Secondary button press must not start a hold.
	tt.PressButton(ui.Point{X: 20, Y: 20}, 1, 1)
	tt.Advance(duration)
	tt.ReleaseButton(ui.Point{X: 20, Y: 20}, 1)
	if !binding.Start().Peek().IsZero() || fired != 0 {
		t.Fatal("secondary press started a hold")
	}

	// Early release cancels cleanly and leaves zero pending timers.
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(duration / 2)
	tt.Release(ui.Point{X: 20, Y: 20})
	if !binding.Start().Peek().IsZero() || fired != 0 || tt.Timers() != 0 {
		t.Fatalf("early release left active hold or timer: start=%v fired=%d timers=%d", binding.Start().Peek(), fired, tt.Timers())
	}

	// Moving pointer off button mid-hold cancels and requires fresh press.
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.MoveTo(ui.Point{X: 100, Y: 20})
	tt.Advance(duration)
	tt.Release(ui.Point{X: 100, Y: 20})
	if !binding.Start().Peek().IsZero() || fired != 0 {
		t.Fatalf("leaving bounds did not cancel hold: start=%v fired=%d", binding.Start().Peek(), fired)
	}

	// Two complete hold cycles fire once per uninterrupted hold and rearm after release.
	for want := 1; want <= 2; want++ {
		tt.Press(ui.Point{X: 20, Y: 20}, 0)
		// Tester.Advance adds a trailing 16ms frame; stop 50ms before deadline.
		tt.Advance(duration - 50*time.Millisecond)
		if binding.Start().Peek().IsZero() || fired != want-1 {
			t.Fatalf("before deadline: start=%v fired=%d", binding.Start().Peek(), fired)
		}
		tt.Advance(50 * time.Millisecond)
		if !binding.Start().Peek().IsZero() || fired != want {
			t.Fatalf("at deadline: start=%v fired=%d, want %d", binding.Start().Peek(), fired, want)
		}
		// Continuous hold after completion must not fire again.
		tt.Advance(2 * duration)
		if fired != want || tt.Timers() != 0 {
			t.Fatalf("continuous hold fired %d times (timers=%d), want %d", fired, tt.Timers(), want)
		}
		tt.Release(ui.Point{X: 20, Y: 20})
	}
}

func TestInterruptedKeyboardHoldNeedsFreshPress(t *testing.T) {
	for _, cause := range []string{"cancel", "disabled ancestor", "inactive", "duration changed", "Escape", "menu navigation"} {
		t.Run(cause, func(t *testing.T) {
			ui.TakeTurn(t)
			durationSig := ui.NewSignal(time.Second)
			activeSig := ui.NewSignal(true)
			disabledSig := ui.NewSignal(false)
			var binding *Binding
			var fired int
			menu := cause == "menu navigation"

			tt := ui.NewTester(func() {
				panel := ui.Column().Disabled(disabledSig)
				if menu {
					panel.Focusable()
				}
				panel.Children(func() {
					b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
					kb := b
					if menu {
						kb = panel
					}
					binding = Bind(b, Options{
						KeyboardTarget: kb,
						Active:         func() bool { return activeSig.Get() && kb.Focused() },
						Duration:       durationSig.Get,
						OnConfirm:      func() { fired++ },
					})
				})
			}, 120, 60)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(time.Second / 2)
			if binding.Start().Peek().IsZero() {
				t.Fatal("Space did not start the hold")
			}

			switch cause {
			case "cancel":
				binding.Cancel()
			case "disabled ancestor":
				disabledSig.Set(true)
			case "inactive":
				activeSig.Set(false)
			case "duration changed":
				durationSig.Set(2 * time.Second)
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "menu navigation":
				tt.Key(0, ui.KeyDown)
			}
			tt.Frame()
			activeSig.Set(true)
			disabledSig.Set(false)
			tt.Frame()
			tt.KeyRepeat(0, ui.KeySpace)
			tt.Advance(2 * durationSig.Peek())
			if !binding.Start().Peek().IsZero() || fired != 0 {
				t.Fatalf("interrupted hold: start=%v fired=%d", binding.Start().Peek(), fired)
			}

			tt.KeyRelease(0, ui.KeySpace)
			// Disabling the target or pressing Escape can clear focus.
			if cause == "disabled ancestor" || cause == "Escape" {
				tt.Key(0, ui.KeyTab)
			}
			tt.KeyPress(0, ui.KeyEnter)
			tt.Advance(durationSig.Peek())
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.Advance(durationSig.Peek())
			if fired != 1 {
				t.Fatalf("fresh held Enter fired %d times, want once", fired)
			}
			tt.KeyRelease(0, ui.KeyEnter)
		})
	}
}

func TestUnmountMidHoldCancelsTimerWithoutConfirm(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(true)
	fired := 0
	var binding *Binding

	tt := ui.NewTester(func() {
		ui.Show(mounted, func() {
			b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
			binding = Bind(b, Options{
				Duration:  func() time.Duration { return time.Second },
				OnConfirm: func() { fired++ },
			})
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(300 * time.Millisecond)
	if binding.Start().Peek().IsZero() || binding.Duration() != time.Second {
		t.Fatalf("active hold before unmount: start=%v duration=%v", binding.Start().Peek(), binding.Duration())
	}
	mounted.Set(false)
	tt.Frame()
	if !binding.Start().Peek().IsZero() || binding.Duration() != 0 {
		t.Fatalf("unmount mid-hold left non-zero state: start=%v duration=%v", binding.Start().Peek(), binding.Duration())
	}
	if tt.Timers() != 0 {
		t.Fatalf("unmount mid-hold left %d active timers", tt.Timers())
	}
	tt.Advance(2 * time.Second)
	if ch := lookupWindowHubs(binding.c); ch != nil {
		t.Fatalf("unmount retained window hub with %d targets", len(ch.byID))
	}
	if fired != 0 {
		t.Fatalf("unmounted hold fired %d times, want 0", fired)
	}
}

func TestSharedPanelMultipleHoldItems(t *testing.T) {
	ui.TakeTurn(t)
	const duration = time.Second
	active := ui.NewSignal(1)
	show1 := ui.NewSignal(true)
	show2 := ui.NewSignal(true)
	show3 := ui.NewSignal(false)
	var fired1, fired2, fired3, panelSpaces int
	var b1, b2, b3 *Binding

	tt := ui.NewTester(func() {
		panel := ui.Column().Focusable().Style(s.Width(s.Fill), s.Height(s.Fill))
		panel.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeySpace && ev.Mods == 0 {
				panelSpaces++
				return true
			}
			return false
		})
		panel.Children(func() {
			ui.Show(show1, func() {
				item := ui.ButtonBase().Style(s.Width(100), s.Height(24))
				b1 = Bind(item, Options{
					KeyboardTarget: panel,
					Active:         func() bool { return active.Get() == 1 && panel.Focused() },
					Duration:       func() time.Duration { return duration },
					OnConfirm:      func() { fired1++ },
				})
			})
			ui.Show(show2, func() {
				item := ui.ButtonBase().Style(s.Width(100), s.Height(24))
				b2 = Bind(item, Options{
					KeyboardTarget: panel,
					Active:         func() bool { return active.Get() == 2 && panel.Focused() },
					Duration:       func() time.Duration { return duration },
					OnConfirm:      func() { fired2++ },
				})
			})
			ui.Show(show3, func() {
				item := ui.ButtonBase().Style(s.Width(100), s.Height(24))
				b3 = Bind(item, Options{
					KeyboardTarget: panel,
					Active:         func() bool { return active.Get() == 3 && panel.Focused() },
					Duration:       func() time.Duration { return duration },
					OnConfirm:      func() { fired3++ },
				})
			})
		})
	}, 160, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Key(0, ui.KeyTab)

	// Item 1 starts holding while item 2 is also bound to the same panel.
	// A non-matching character must interrupt item 1 even though item 2 bound last.
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(400 * time.Millisecond)
	if b1.Start().Peek().IsZero() {
		t.Fatal("item 1 did not start holding")
	}
	tt.Key(0, ui.KeyX)
	tt.Advance(2 * duration)
	if !b1.Start().Peek().IsZero() || fired1 != 0 {
		t.Fatalf("non-matching character failed to interrupt item 1: start=%v fired1=%d", b1.Start().Peek(), fired1)
	}
	tt.KeyRelease(0, ui.KeySpace)

	// Fresh hold on item 1 completes cleanly.
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(duration)
	tt.KeyRelease(0, ui.KeySpace)
	if fired1 != 1 || fired2 != 0 {
		t.Fatalf("after item 1 hold: fired1=%d fired2=%d", fired1, fired2)
	}

	// Unmounting item 1 while item 2 remains mounted must preserve item 2's
	// key handling and input observation without stale handlers firing.
	active.Set(2)
	show1.Set(false)
	tt.Frame()

	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(400 * time.Millisecond)
	if b2.Start().Peek().IsZero() {
		t.Fatal("item 2 did not start holding after item 1 unmounted")
	}
	tt.Key(0, ui.KeyX)
	tt.Advance(2 * duration)
	if !b2.Start().Peek().IsZero() || fired2 != 0 {
		t.Fatalf("non-matching character failed to interrupt item 2 after item 1 unmounted: start=%v fired2=%d", b2.Start().Peek(), fired2)
	}
	tt.KeyRelease(0, ui.KeySpace)

	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(duration)
	tt.KeyRelease(0, ui.KeySpace)
	if fired1 != 1 || fired2 != 1 {
		t.Fatalf("after item 2 hold: fired1=%d fired2=%d", fired1, fired2)
	}

	// Unmounting the last item releases the panel's Space key back to the panel.
	show2.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if panelSpaces != 1 {
		t.Fatalf("panel received %d Space keys after all hold items unmounted, want 1", panelSpaces)
	}

	// Remounting a new item on the same panel after GC reuses the hub cleanly.
	runtime.GC()
	runtime.Gosched()
	active.Set(3)
	show3.Set(true)
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(duration)
	tt.KeyRelease(0, ui.KeySpace)
	if fired3 != 1 || !b3.Start().Peek().IsZero() || panelSpaces != 1 {
		t.Fatalf("remounted item 3: fired3=%d start=%v panelSpaces=%d", fired3, b3.Start().Peek(), panelSpaces)
	}
}

func TestAncestorDisabledPreservesCallerDrawOver(t *testing.T) {
	for _, drawOverBeforeBind := range []bool{true, false} {
		name := "drawOver-after-bind"
		if drawOverBeforeBind {
			name = "drawOver-before-bind"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			const duration = time.Second
			groupDisabled := ui.NewSignal(false)
			borderCol := s.RGB(240, 60, 60)
			bgCol := s.RGB(20, 20, 20)
			fired := 0
			var binding *Binding
			var item ui.Element

			tt := ui.NewTester(func() {
				panel := ui.Column().Focusable().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bgCol))
				panel.Children(func() {
					ui.Box().Disabled(groupDisabled).Style(s.Width(100), s.Height(40)).Children(func() {
						item = ui.Box().Style(s.Width(80), s.Height(30), s.Background(bgCol))
						installBorder := func() {
							item.DrawOver(func(p *ui.Painter, r ui.Rect) {
								p.Border(r, borderCol, 1, 0)
							})
						}
						if drawOverBeforeBind {
							installBorder()
						}
						binding = Bind(item, Options{
							KeyboardTarget: panel,
							Active:         func() bool { return panel.Focused() },
							Duration:       func() time.Duration { return duration },
							OnConfirm:      func() { fired++ },
						})
						if !drawOverBeforeBind {
							installBorder()
						}
					})
				})
			}, 120, 60)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			// Caller DrawOver border must still paint regardless of call order.
			r := item.Bounds()
			if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != (color.RGBA{R: 240, G: 60, B: 60, A: 255}) {
				t.Fatalf("caller DrawOver border pixel = %v, want red border", got)
			}

			// Start keyboard hold via focused panel, then disable only the item's
			// ancestor group while panel remains focused and Active remains true.
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(400 * time.Millisecond)
			if binding.Start().Peek().IsZero() {
				t.Fatal("hold did not start before ancestor disable")
			}

			groupDisabled.Set(true)
			tt.Frame()
			tt.Advance(2 * duration)
			tt.KeyRelease(0, ui.KeySpace)
			if fired != 0 || !binding.Start().Peek().IsZero() {
				t.Fatalf("disabled ancestor allowed confirm: fired=%d start=%v", fired, binding.Start().Peek())
			}
		})
	}
}

func TestPointerHoldRequiresActiveAtPressStart(t *testing.T) {
	ui.TakeTurn(t)
	const duration = time.Second
	activeSig := ui.NewSignal(false)
	fired := 0
	var binding *Binding

	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		binding = Bind(b, Options{
			Active:    activeSig.Get,
			Duration:  func() time.Duration { return duration },
			OnConfirm: func() { fired++ },
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Pressing while ineligible must not start a hold; flipping Active true
	// mid-press must not confirm when the original threshold passes.
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(400 * time.Millisecond)
	if !binding.Start().Peek().IsZero() {
		t.Fatalf("press while inactive started hold: %v", binding.Start().Peek())
	}
	activeSig.Set(true)
	tt.Frame()
	tt.Advance(2 * duration)
	tt.Release(ui.Point{X: 20, Y: 20})
	if fired != 0 || !binding.Start().Peek().IsZero() {
		t.Fatalf("mid-press activation confirmed: fired=%d start=%v", fired, binding.Start().Peek())
	}

	// A fresh press while Active is true confirms once after full duration.
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.Advance(duration)
	tt.Release(ui.Point{X: 20, Y: 20})
	if fired != 1 {
		t.Fatalf("fresh active press fired %d times, want 1", fired)
	}
}

func TestIdleHoldDoesNotSubscribeToKeys(t *testing.T) {
	ui.TakeTurn(t)
	reads := 0
	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		Bind(b, Options{Duration: func() time.Duration { reads++; return time.Second }})
	}, 120, 60)
	defer tt.Close()
	tt.Frame()
	before := reads
	tt.KeyPress(0, ui.KeyA)
	tt.KeyRelease(0, ui.KeyA)
	if reads != before {
		t.Fatalf("idle key changed duration reads from %d to %d", before, reads)
	}
	internaltest.AssertClean(t, tt)
}

func TestFirstHoldTracksKeysAcrossEnvironmentChanges(t *testing.T) {
	ui.TakeTurn(t)
	var btn ui.Element
	var h *Binding
	var fired int
	tt := ui.NewTester(func() {
		btn = ui.ButtonBase().Style(s.Size(80, 40))
		h = Bind(btn, Options{
			Duration:  func() time.Duration { return time.Second },
			OnConfirm: func() { fired++ },
		})
	}, 120, 60)
	defer tt.Close()
	btn.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	// Changing the other activation key refreshes the hold environment.
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if fired != 1 {
		t.Fatalf("first Space hold fired %d times", fired)
	}

	pt := btn.Bounds().Center()
	tt.Press(pt, 0)
	tt.KeyPress(0, ui.KeySpace)
	tt.CancelPress()
	if !h.blocked.Peek() {
		t.Fatal("pointer interruption rearmed with Space held")
	}
	tt.Press(pt, 0)
	tt.Advance(time.Second)
	tt.Release(pt)
	tt.KeyRelease(0, ui.KeySpace)
	if fired != 1 || h.blocked.Peek() {
		t.Fatalf("after release: fired=%d blocked=%v", fired, h.blocked.Peek())
	}
	internaltest.AssertClean(t, tt)
}

func TestHoldComposesWithMountObserveInput(t *testing.T) {
	t.Run("mount-before-hold", func(t *testing.T) {
		ui.TakeTurn(t)
		const duration = time.Second
		var fired, observed int
		var binding *Binding

		tt := ui.NewTester(func() {
			panel := ui.Column().Focusable().Style(s.Width(s.Fill), s.Height(s.Fill))
			mount.ObserveInput(panel, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown {
					observed++
				}
			})
			panel.Children(func() {
				item := ui.ButtonBase().Style(s.Width(80), s.Height(40))
				binding = Bind(item, Options{
					KeyboardTarget: panel,
					Active:         func() bool { return panel.Focused() },
					Duration:       func() time.Duration { return duration },
					OnConfirm:      func() { fired++ },
				})
			})
		}, 120, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Key(0, ui.KeyTab)
		observed = 0
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(400 * time.Millisecond)
		if binding.Start().Peek().IsZero() {
			t.Fatal("Space did not start the hold")
		}
		tt.Key(0, ui.KeyX)
		tt.Advance(2 * duration)
		tt.KeyRelease(0, ui.KeySpace)
		if !binding.Start().Peek().IsZero() || fired != 0 {
			t.Fatalf("hold was not interrupted: start=%v fired=%d", binding.Start().Peek(), fired)
		}
		if observed != 2 {
			t.Fatalf("mount.ObserveInput on shared KeyboardTarget saw %d keydowns, want 2", observed)
		}
	})

	t.Run("hold-before-mount", func(t *testing.T) {
		ui.TakeTurn(t)
		const duration = time.Second
		var fired, observed int
		var binding *Binding

		tt := ui.NewTester(func() {
			btn := ui.ButtonBase().Style(s.Width(80), s.Height(40))
			binding = Bind(btn, Options{
				Duration:  func() time.Duration { return duration },
				OnConfirm: func() { fired++ },
			})
			mount.ObserveInput(btn, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputKeyDown {
					observed++
				}
			})
		}, 120, 60)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Key(0, ui.KeyTab)
		observed = 0
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(400 * time.Millisecond)
		if binding.Start().Peek().IsZero() {
			t.Fatal("Space did not start the hold")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(2 * duration)
		tt.KeyRelease(0, ui.KeySpace)
		if !binding.Start().Peek().IsZero() || fired != 0 {
			t.Fatalf("Escape failed to cancel hold when mount.ObserveInput shared target: start=%v fired=%d", binding.Start().Peek(), fired)
		}
		if observed != 2 {
			t.Fatalf("mount.ObserveInput saw %d keydowns, want 2", observed)
		}
	})
}

func lookupWindowHubs(c *ui.Context) *ctxHubs {
	if c == nil {
		return nil
	}
	hubsMu.Lock()
	ch := lookupCtxHubsLocked(weak.Make(c))
	hubsMu.Unlock()
	return ch
}

func contextHubsCount() int {
	hubsMu.Lock()
	n := len(contextHubs)
	hubsMu.Unlock()
	return n
}

func hasContextHub(wp weak.Pointer[ui.Context]) bool {
	hubsMu.Lock()
	_, ok := contextHubs[wp]
	hubsMu.Unlock()
	return ok
}

//go:noinline
func armCleanupDrain() <-chan struct{} {
	drained := make(chan struct{})
	sentinel := new(int)
	runtime.AddCleanup(sentinel, func(ch chan struct{}) { close(ch) }, drained)
	return drained
}

func waitForGC(cond func() bool) bool {
	if cond() {
		return true
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		drained := armCleanupDrain()
		runtime.GC()
		runtime.Gosched()
		if cond() {
			return true
		}
		select {
		case <-drained:
			if cond() {
				return true
			}
			runtime.Gosched()
		case <-tick.C:
			if cond() {
				return true
			}
		case <-deadline.C:
			return cond()
		}
	}
}

//go:noinline
func mountUnclosedHoldWindow(t *testing.T) weak.Pointer[ui.Context] {
	t.Helper()
	var winCtx *ui.Context
	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		Bind(b, Options{
			Duration: func() time.Duration { return time.Second },
		})
	}, 120, 60)
	tt.Frame()
	wp := weak.Make(winCtx)
	if lookupWindowHubs(winCtx) == nil || !hasContextHub(wp) || contextHubsCount() != 1 {
		got := contextHubsCount()
		tt.Close()
		t.Fatalf("active hold window registration: hasHub=%t count=%d, want 1", hasContextHub(wp), got)
	}
	// Intentionally drop tt without Close() to verify GC release.
	_ = tt
	return wp
}

func TestHoldUnclosedWindowReleasedOnGC(t *testing.T) {
	ui.TakeTurn(t)
	// Earlier tests end with Close(), which disposes cleanups while kb.Valid()
	// is still true and relies on runtime.AddCleanup to remove stale entries.
	// Drain those closed windows first so background cleanup cannot race with
	// this test's active count assertion.
	if !waitForGC(func() bool { return contextHubsCount() == 0 }) {
		t.Fatalf("stale contextHubsCount before test = %d, want 0", contextHubsCount())
	}

	wp := mountUnclosedHoldWindow(t)

	if !waitForGC(func() bool { return wp.Value() == nil && !hasContextHub(wp) && contextHubsCount() == 0 }) {
		t.Fatalf("after dropping unclosed window and GC: ctxAlive=%t hasHub=%t contextHubsCount=%d, want all released",
			wp.Value() != nil, hasContextHub(wp), contextHubsCount())
	}
}

func TestBindEnvWatchRefreshZeroAllocs(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	reads := 0
	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Width(80), s.Height(40))
		Bind(b, Options{
			Active:   func() bool { reads++; return true },
			Duration: func() time.Duration { return time.Second },
			Disabled: disabled,
		})
	}, 120, 60)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})
	tt.Frame()
	before := reads
	const runs = 50
	allocs := testing.AllocsPerRun(runs, func() {
		disabled.Notify()
		tt.Frame()
	})
	if got := reads - before; got != runs+1 {
		t.Fatalf("hold.Bind env watch evaluated %d times, want %d", got, runs+1)
	}
	if allocs != 0 {
		t.Fatalf("hold.Bind env watch refresh allocated %.0f times per frame, want 0", allocs)
	}
}

func TestHoldPointerBounds(t *testing.T) {
	ui.TakeTurn(t)
	left, width := ui.NewSignal(float32(10)), ui.NewSignal(float32(80))
	fired := 0
	var h *Binding
	tt := ui.NewTester(func() {
		b := ui.ButtonBase().Style(s.Position(s.Absolute), s.Top(10), s.Height(40),
			s.Dynamic(func() s.Attr { return s.Of(s.Left(left.Get()), s.Width(width.Get())) }))
		h = Bind(b, Options{Duration: func() time.Duration { return time.Second }, OnConfirm: func() { fired++ }})
	}, 200, 80)
	defer tt.Close()
	pt := ui.Point{X: 50, Y: 30}
	for _, tc := range []struct {
		name        string
		move        ui.Point
		width, left float32
		want        int
	}{
		{"right", ui.Point{X: 90, Y: 30}, 80, 10, 0},
		{"bottom", ui.Point{X: 50, Y: 50}, 80, 10, 0},
		{"top left", ui.Point{X: 10, Y: 10}, 80, 10, 1},
		{"inside", ui.Point{X: 89, Y: 49}, 80, 10, 1},
		{"shrink", pt, 30, 10, 0},
		{"empty", pt, 0, 10, 0},
		{"shift", pt, 80, 60, 0},
		{"still inside", pt, 60, 20, 1},
		{"latest position", ui.Point{X: 25, Y: 30}, 30, 10, 1},
	} {
		fired = 0
		tt.Press(pt, 0)
		tt.MoveTo(tc.move)
		width.Set(tc.width)
		left.Set(tc.left)
		tt.Frame()
		if tc.want == 0 && !h.Start().Peek().IsZero() {
			t.Errorf("%s: hold still active after leaving", tc.name)
		}
		width.Set(80)
		left.Set(10)
		tt.Frame()
		tt.MoveTo(pt)
		tt.Advance(time.Second)
		tt.Release(pt)
		if fired != tc.want {
			t.Errorf("%s: fired %d times, want %d", tc.name, fired, tc.want)
		}
	}
}

func TestKeyboardHoldRequiresVisibleTarget(t *testing.T) {
	ui.TakeTurn(t)
	top := ui.NewSignal(float32(500))
	var b ui.Element
	var h *Binding
	fired := 0
	tt := ui.NewTester(func() {
		b = ui.ButtonBase().Style(s.Position(s.Absolute), s.Size(80, 40), s.Dynamic(func() s.Attr { return s.Top(top.Get()) }))
		h = Bind(b, Options{Duration: func() time.Duration { return time.Second }, OnConfirm: func() { fired++ }})
	}, 120, 60)
	defer tt.Close()
	b.Focus(ui.FocusOptions{PreventScroll: true})
	tt.Frame()
	if !b.Focused() || b.InView(ui.InViewOptions{}).Peek() {
		t.Fatal("expected focused target outside viewport")
	}
	tt.KeyPress(0, ui.KeySpace)
	if !h.Start().Peek().IsZero() {
		t.Error("offscreen target began hold")
	}
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if fired != 0 {
		t.Error("offscreen target confirmed")
	}
	top.Set(0)
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	if h.Start().Peek().IsZero() {
		t.Fatal("visible target failed to start")
	}
	top.Set(500)
	tt.Frame()
	top.Set(0)
	tt.Frame()
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if fired != 0 {
		t.Error("interrupted hold confirmed")
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if fired != 1 {
		t.Errorf("fresh visible hold: %d confirmations", fired)
	}
}

func TestPanelRetiresAfterLastItem(t *testing.T) {
	ui.TakeTurn(t)
	panelVisible, itemVisible := ui.NewSignal(true), ui.NewSignal(true)
	resident := ui.NewSignal(true)
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Show(resident, func() { Bind(ui.ButtonBase(), Options{}) })
		ui.Show(panelVisible, func() {
			panel := ui.Column().Focusable()
			panel.Children(func() {
				ui.Show(itemVisible, func() { Bind(ui.ButtonBase(), Options{KeyboardTarget: panel}) })
			})
		})
	}, 120, 80)
	defer tt.Close()
	for range 5 {
		itemVisible.Set(false)
		tt.Frame()
		tt.Frame()
		panelVisible.Set(false)
		tt.Frame()
		tt.Frame()
		panelVisible.Set(true)
		itemVisible.Set(true)
		tt.Frame()
	}
	if n := len(lookupWindowHubs(c).byID); n != 2 {
		t.Errorf("retained %d targets, want 2", n)
	}

	itemVisible.Set(false)
	tt.Frame()
	tt.Frame()
	panelVisible.Set(false)
	tt.Frame()
	tt.Frame()
	resident.Set(false)
	tt.Frame()
	tt.Frame()
	if ch := lookupWindowHubs(c); ch != nil {
		t.Fatalf("after last binding retired, retained %d targets", len(ch.byID))
	}
}

func TestDisabledHoldSettles(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().Disabled(disabled).Children(func() {
			Bind(ui.ButtonBase().Style(s.Size(80, 40)), Options{Duration: func() time.Duration { return time.Second }})
		})
	}, 120, 60)
	defer tt.Close()
	for _, blocked := range []bool{true, false, true} {
		disabled.Set(blocked)
		tt.Frame()
		tt.Frame()
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("disabled=%t: scheduled work after two frames", blocked)
		}
	}
	internaltest.AssertClean(t, tt)
}

func TestActiveOverridesFocus(t *testing.T) {
	ui.TakeTurn(t)
	var other ui.Element
	active := ui.NewSignal(true)
	calls := 0
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			b := ui.ButtonBase().Style(s.Size(80, 40))
			Bind(b, Options{Active: active.Get, Duration: func() time.Duration { return time.Second }, OnConfirm: func() { calls++ }})
			other = ui.Button("Other")
		})
	}, 200, 60)
	defer tt.Close()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	other.Focus()
	tt.Advance(time.Second)
	if calls != 1 {
		t.Fatalf("eligible hold confirmed %d times", calls)
	}
}

func TestHoldValidationCannotReviveCanceledAttempt(t *testing.T) {
	for _, via := range []string{"pointer", "key", "deadline", "unmount"} {
		t.Run(via, func(t *testing.T) {
			ui.TakeTurn(t)
			var b ui.Element
			var binding *Binding
			var armed bool
			var hits, checks int
			shown := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Show(shown, func() {
					b = ui.Button("Act")
					binding = Bind(b, Options{
						Duration: func() time.Duration {
							if armed {
								armed = false
								checks++
								if via == "unmount" {
									shown.Set(false)
									ui.Flush()
								} else {
									binding.Cancel()
								}
							}
							return time.Second
						},
						OnConfirm: func() { hits++ },
					})
				})
			}, 120, 60)
			defer tt.Close()
			b.Focus()
			tt.Frame()
			armed = via == "pointer" || via == "key"
			at := b.Bounds().Center()
			if via == "key" {
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(at, 0)
			}
			if via == "deadline" || via == "unmount" {
				armed = true
			}
			tt.Advance(time.Second)
			if hits != 0 || checks != 1 {
				t.Fatalf("hits=%d checks=%d", hits, checks)
			}
			if via == "unmount" {
				return
			}
			if via == "key" {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(at)
			}
			tt.Press(at, 0)
			tt.Advance(time.Second)
			if hits != 1 {
				t.Fatalf("fresh hold hits=%d", hits)
			}
		})
	}
}
