package mount

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHelpersSingleArgPropBindings(t *testing.T) {
	ui.TakeTurn(t)
	optText := ui.NewSignal("")
	dis := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			Text(nil)
			Text(prop.Str("StaticText"))
			OptionalText(nil)
			OptionalText(optText.Get)

			child := ui.ButtonBase().Style(s.Size(40, 20))
			BindDisabled(child, nil)
			BindDisabled(child, dis.Get)
			BindLabel(child, nil)
			BindLabel(child, prop.Str("ChildBtn"))
			BindDescription(child, nil)
			BindDescription(child, prop.Str("ChildDesc"))
			BindTooltip(child, nil)
			BindTooltip(child, prop.Str("ChildTip"))
		})
	}, 120, 80)
	t.Cleanup(tt.Close)
	tt.Frame()

	if !tt.HasText("StaticText") {
		t.Fatal("mount.Text(prop.Str) did not render")
	}
	if tt.HasText("DynamicOpt") {
		t.Fatal("mount.OptionalText rendered when empty")
	}
	optText.Set("DynamicOpt")
	tt.Frame()
	if !tt.HasText("DynamicOpt") {
		t.Fatal("mount.OptionalText did not appear when non-empty")
	}
	optText.Set("")
	tt.Frame()
	if tt.HasText("DynamicOpt") {
		t.Fatal("mount.OptionalText did not hide when cleared")
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("unexpected static effects: %v", got)
	}
}

func TestBindLockoutRetainsFocusOnlyWhileRequested(t *testing.T) {
	locked, retain := ui.NewSignal(false), ui.NewSignal(true)
	var b ui.Element
	tt := newTester(t, func() {
		b = ui.Button("Save")
		BindLockoutWithFocus(b, locked.Get, nil, prop.True, retain.Get)
	})
	tt.Key(0, ui.KeyTab)
	locked.Set(true)
	tt.Frame()
	if !b.FocusVisible() {
		t.Fatal("lockout dropped keyboard focus")
	}
	retain.Set(false)
	tt.Frame()
	if b.Focused() {
		t.Fatal("lockout kept focus after retention ended")
	}
}

func TestBindLockoutFocusShieldAndCallerDisabledPreservation(t *testing.T) {
	ui.TakeTurn(t)
	busy := ui.NewSignal(false)
	callerDis := ui.NewSignal(false)
	var (
		parentClicks int
		btnClicks    int
		extraKeys    int
		btn          ui.Element
		noTabBtn     ui.Element
		staticBusyEl ui.Element
	)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			// Nil busy installs zero bindings.
			noop := ui.ButtonBase().Label("Noop").Style(s.Size(60, 24))
			BindLockout(noop, nil, nil, prop.True)

			parent := ui.ButtonBase().Label("Parent").Style(s.Size(100, 40)).OnClick(func() {
				parentClicks++
			})
			parent.Children(func() {
				btn = ui.ButtonBase().Label("Save").Style(s.Size(80, 30)).
					Disabled(callerDis).
					OnClick(func() { btnClicks++ }).
					OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeyDown {
							extraKeys++
							return true
						}
						return false
					})
				BindLockout(btn, busy.Get, busy.Get, prop.True, ui.KeyDown)
			})

			noTabBtn = ui.ButtonBase().Label("NoTab").TabStop(false).Style(s.Size(60, 24))
			BindLockout(noTabBtn, busy.Get, busy.Get, nil)

			staticBusyEl = ui.ButtonBase().Label("StaticBusy").Style(s.Size(60, 24))
			BindLockout(staticBusyEl, prop.True, prop.True, prop.True)
		})
	}, 160, 180)
	t.Cleanup(tt.Close)
	tt.Frame()

	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("BindLockout(prop.True) triggered static effects: %v", got)
	}

	// Enabled + not busy: click and extra key work.
	tt.ClickAt(btn.Bounds().Center())
	btn.Focus()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if btnClicks != 1 || extraKeys != 1 {
		t.Fatalf("initial active btn: clicks=%d extraKeys=%d", btnClicks, extraKeys)
	}

	// Entering busy blurs focus, blocks clicks and parent click-through, and suppresses keys.
	busy.Set(true)
	tt.Frame()
	if btn.Focused() {
		t.Fatal("BindLockout did not blur focused element when becoming busy")
	}
	tt.ClickAt(btn.Bounds().Center())
	tt.Frame()
	if btnClicks != 1 || parentClicks != 0 {
		t.Fatalf("busy click leaked: btnClicks=%d parentClicks=%d", btnClicks, parentClicks)
	}

	// Caller's .Disabled(true) MUST survive busy true -> false (BindLockout never writes .Disabled).
	callerDis.Set(true)
	busy.Set(false)
	tt.Frame()
	tt.ClickAt(btn.Bounds().Center())
	tt.Frame()
	if btnClicks != 1 {
		t.Fatalf("caller Disabled(true) was unlocked by BindLockout exit: btnClicks=%d", btnClicks)
	}

	// Re-enabling caller Disabled restores clickability.
	callerDis.Set(false)
	tt.Frame()
	tt.ClickAt(btn.Bounds().Center())
	tt.Frame()
	if btnClicks != 2 {
		t.Fatalf("button did not recover after caller Disabled(false): btnClicks=%d", btnClicks)
	}

	// TabStop(false) element MUST NOT enter Tab order after a busy cycle.
	for range 6 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if noTabBtn.Focused() {
			t.Fatal("BindLockout exit promoted a TabStop(false) control into Tab order")
		}
	}
}

func TestMirrorDirectionAndMirrorString(t *testing.T) {
	ui.TakeTurn(t)
	dirSig := ui.NewSignal(ui.RightToLeft)
	source := ui.NewSignal("alpha")
	var (
		el      ui.Element
		mirr    *ui.Signal[string]
		commit  func()
		applied []string
	)

	tt := ui.NewTester(func() {
		c := ui.Current()
		el = ui.Box().Style(s.Size(40, 20))
		MirrorDirection(el, dirSig)
		mirr, commit = MirrorString(source.Get, func(next string) {
			applied = append(applied, next)
			if next != "rejected" {
				source.Set("norm:" + next)
			}
		})
		_ = c
	}, 80, 60)
	t.Cleanup(tt.Close)
	tt.Frame()

	var observedDir ui.Direction
	el.Children(func() { observedDir = ui.Untrack(ui.Current().Direction) })
	if observedDir != ui.RightToLeft {
		t.Fatalf("initial mirrored dir = %v, want RTL", observedDir)
	}
	dirSig.Set(ui.LeftToRight)
	tt.Frame()
	el.Children(func() { observedDir = ui.Untrack(ui.Current().Direction) })
	if observedDir != ui.LeftToRight {
		t.Fatalf("updated mirrored dir = %v, want LTR", observedDir)
	}

	if mirr.Peek() != "alpha" {
		t.Fatalf("initial MirrorString = %q, want alpha", mirr.Peek())
	}
	mirr.Set("rejected")
	commit()
	if mirr.Peek() != "alpha" {
		t.Fatalf("rejected edit did not resync to alpha: got %q", mirr.Peek())
	}
	mirr.Set("beta")
	commit()
	if mirr.Peek() != "norm:beta" {
		t.Fatalf("normalized edit did not resync: got %q", mirr.Peek())
	}
	if !slices.Equal(applied, []string{"rejected", "beta"}) {
		t.Fatalf("applied = %v", applied)
	}
}

func TestWatchSizeThresholdAndAxisIsolation(t *testing.T) {
	ui.TakeTurn(t)
	wSig := ui.NewSignal(float32(100))
	hSig := ui.NewSignal(float32(50))
	var (
		last   ui.Size
		events [][2]bool
	)

	tt := ui.NewTester(func() {
		el := ui.Box().Style(s.Width(wSig), s.Height(hSig))
		WatchSize(el, &last, func(w, h bool) {
			events = append(events, [2]bool{w, h})
		})
	}, 200, 200)
	t.Cleanup(tt.Close)
	tt.Frame()

	if len(events) != 1 || events[0] != [2]bool{true, true} || last.Width != 100 || last.Height != 50 {
		t.Fatalf("initial WatchSize: events=%v last=%+v", events, last)
	}

	// Sub-threshold width change (0.3) + big height change (20) must NOT reset last.Width.
	wSig.Set(100.3)
	hSig.Set(70)
	tt.Frame()
	if len(events) != 2 || events[1] != [2]bool{false, true} || last.Width != 100 || last.Height != 70 {
		t.Fatalf("height-only change corrupted width baseline: events=%v last=%+v", events, last)
	}

	// Another +0.3 width change now totals +0.6 > 0.5 from 100, triggering width change!
	wSig.Set(100.6)
	tt.Frame()
	if len(events) != 3 || events[2] != [2]bool{true, false} || last.Width != 100.6 {
		t.Fatalf("accumulated width delta missed: events=%v last=%+v", events, last)
	}
}

func TestAfterFirstLayoutRestoreDisclosureForStringsAndFrameWake(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	keys := ui.NewSignalFunc([]string{"one", "two"}, slices.Equal)
	var (
		afterCalls    int
		canceledCalls int
		wakeCalls     int
		trigger       ui.Element
		innerBtn      ui.Element
		pacer         *FramePacer
	)

	tt := ui.NewTester(func() {
		c := ui.Current()
		AfterFirstLayout(func() { afterCalls++ })
		cancelEarly := AfterFirstLayout(func() { canceledCalls++ })
		cancelEarly()

		pacer = NewFrameWake(c, func() { wakeCalls++ })

		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			trigger = ui.ButtonBase().Label("Trigger").Style(s.Size(60, 20))
			body := ui.Column().Style(s.Size(80, 40)).Hidden(func() bool { return !open.Get() })
			body.Children(func() {
				innerBtn = ui.ButtonBase().Label("Inside").Style(s.Size(60, 20))
			})
			RestoreDisclosureFocus(open, body, trigger, disabled)

			ForStrings(keys.Get, func(k string) {
				ui.Text("row:" + k)
			})
		})
	}, 160, 140)
	t.Cleanup(tt.Close)

	tt.Frame()
	tt.Frame()
	tt.Frame()
	if afterCalls != 1 || canceledCalls != 0 {
		t.Fatalf("AfterFirstLayout calls=%d canceledCalls=%d, want 1 and 0", afterCalls, canceledCalls)
	}

	// RestoreDisclosureFocus returns focus to trigger when open flips true -> false.
	innerBtn.Focus()
	tt.Frame()
	if !innerBtn.Focused() {
		t.Fatal("failed to focus innerBtn")
	}
	open.Set(false)
	tt.Frame()
	if !trigger.Focused() {
		t.Fatal("RestoreDisclosureFocus did not return focus to trigger")
	}

	// ForStrings updates cleanly.
	if !tt.HasText("row:one") || !tt.HasText("row:two") {
		t.Fatal("ForStrings did not render initial rows")
	}
	keys.Set([]string{"two", "three"})
	tt.Frame()
	if tt.HasText("row:one") || !tt.HasText("row:three") {
		t.Fatal("ForStrings did not update keyed rows")
	}

	// NewFrameWake fires callback on scheduled delay and respects Cancel.
	pacer.Schedule(motion.FramePace{FPS: 60, SoftwareFPS: 60}, false, 10*time.Millisecond)
	if !pacer.Pending() {
		t.Fatal("NewFrameWake did not schedule pending timer")
	}
	tt.Advance(20 * time.Millisecond)
	if wakeCalls != 1 {
		t.Fatalf("NewFrameWake wakeCalls = %d, want 1", wakeCalls)
	}
	pacer.Schedule(motion.FramePace{FPS: 60, SoftwareFPS: 60}, false, 10*time.Millisecond)
	pacer.Cancel()
	tt.Advance(20 * time.Millisecond)
	if wakeCalls != 1 {
		t.Fatalf("canceled NewFrameWake fired: wakeCalls = %d", wakeCalls)
	}
}

func TestBindLockoutPreservesDisabledSetDuringRelease(t *testing.T) {
	busy, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var button ui.Element
	clicks := 0
	tt := newTester(t, func() {
		button = ui.ButtonBase().Style(s.Size(60, 28)).Disabled(disabled).OnClick(func() { clicks++ })
		button.OnPointer(func(ev ui.PointerEvent) {
			if (ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel) && busy.Peek() {
				disabled.Set(true)
			}
		})
		BindLockout(button, busy.Get, busy.Get, prop.True)
	})
	pt := button.Bounds().Center()
	tt.Press(pt, 0)
	busy.Set(true)
	ui.Flush()
	tt.Release(pt)
	busy.Set(false)
	tt.Frame()
	tt.ClickAt(pt)
	if !disabled.Peek() || clicks != 0 {
		t.Fatalf("disabled=%v clicks=%d after lockout", disabled.Peek(), clicks)
	}
	disabled.Set(false)
	tt.Frame()
	tt.ClickAt(pt)
	if clicks != 1 {
		t.Fatalf("re-enabled clicks=%d", clicks)
	}
}

func TestLockoutCancelsAfterPressHandlers(t *testing.T) {
	var b ui.Element
	var before, after []ui.PointerEventKind
	clicks := 0
	tt := newTester(t, func() {
		ui.Row().Style(s.Padding(12)).Children(func() {
			b = ui.ButtonBase().Style(s.Size(60, 28), s.HitSlop(8)).OnClick(func() { clicks++ })
			b.OnPointer(func(ev ui.PointerEvent) { before = append(before, ev.Kind) })
			BindLockout(b, prop.True, nil, prop.True)
			b.OnPointer(func(ev ui.PointerEvent) { after = append(after, ev.Kind) })
		})
	})
	tt.ClickAt(ui.Point{X: b.Bounds().X - 3, Y: b.Bounds().Center().Y})
	want := []ui.PointerEventKind{ui.PointerPress, ui.PointerCancel}
	if clicks != 0 || !slices.Equal(before, want) || !slices.Equal(after, want) {
		t.Fatalf("before=%v after=%v want=%v clicks=%d", before, after, want, clicks)
	}
}

func TestLockoutForgetsConsumedMenuPress(t *testing.T) {
	open, busy := ui.NewSignal(false), ui.NewSignal(false)
	var trigger, child ui.Element
	presses, cancels := 0, 0
	tt := newTester(t, func() {
		menu := ui.MenuBase(open)
		trigger = menu.Trigger.Style(s.Size(72, 32))
		trigger.Children(func() {
			child = ui.ButtonBase().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(15)).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					presses++
				}
				if ev.Kind == ui.PointerCancel {
					cancels++
				}
			})
		})
		BindLockout(trigger, busy.Get, nil, prop.True)
		menu.Popup(func(ui.Element) { menu.Item().Style(s.Size(70, 24)) })
	})
	tt.ClickAt(trigger.Bounds().Center())
	if !open.Peek() {
		t.Fatal("menu did not consume the press")
	}
	open.Set(false)
	tt.Frame()
	busy.Set(true)
	tt.Frame()
	busy.Set(false)
	tt.Frame()
	tt.Press(child.Bounds().Center(), 0)
	busy.Set(true)
	tt.Frame()
	tt.Release(child.Bounds().Center())
	if presses != 1 || cancels != 0 {
		t.Fatalf("later child presses=%d cancels=%d", presses, cancels)
	}
}

func TestDisclosurePreservesExternalFocus(t *testing.T) {
	open := ui.NewSignal(true)
	var inside, outside ui.Element
	var c *ui.Context
	tt := newTester(t, func() {
		c = ui.Current()
		trigger := ui.Button("Expand")
		body := ui.Column().Hidden(func() bool { return !open.Get() })
		body.Children(func() { inside = ui.Button("Inside") })
		outside = ui.Button("Outside")
		RestoreDisclosureFocus(open, body, trigger, nil)
	})
	inside.Focus()
	tt.Frame()
	c.Post(func() { outside.Focus(); open.Set(false) })
	tt.Frame()
	if !outside.Focused() {
		t.Fatal("collapse stole focus")
	}
}

func TestKeyHintEmptyKeys(t *testing.T) {
	tt := newTester(t, func() { MountKeyHints(ui.Current(), []KeyHint{{Keys: []string{"", "K", ""}, Caption: "Open"}}) })
	if _, ok := tt.AccessByRole(ui.RoleGroup, "K Open"); !ok {
		t.Fatal("missing normalized hint")
	}
}

func TestInvalidRegistrationPreservesOwner(t *testing.T) {
	retired := 0
	newTester(t, func() {
		b := Bind(1.0, func(float64) { retired++ })
		b.Set(math.NaN(), nil)
		if retired != 0 {
			t.Fatal("invalid key retired live owner")
		}
		b.Close()
		if retired != 1 {
			t.Fatal("lost live owner")
		}
	})
}

func TestDisclosurePreservesOverlayFocus(t *testing.T) {
	open := ui.NewSignal(true)
	var inside, outside ui.Element
	var c *ui.Context
	tt := newTester(t, func() {
		c = ui.Current()
		ui.DialogBase(ui.NewSignal(true), func(_, panel ui.Element) {
			trigger := ui.Button("Expand")
			body := ui.Column().Hidden(func() bool { return !open.Get() })
			body.Children(func() { inside = ui.Button("Inside") })
			outside = ui.Button("Outside")
			RestoreDisclosureFocus(open, body, trigger, nil)
		})
	})
	inside.Focus()
	tt.Frame()
	if !inside.Focused() {
		t.Fatal("cannot focus body")
	}
	c.Post(func() { outside.Focus(); open.Set(false) })
	tt.Frame()
	if !outside.Focused() {
		t.Fatal("collapse stole focus in dialog")
	}
}
