package mount_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHelpersSingleArgPropBindings(t *testing.T) {
	ui.TakeTurn(t)
	optText := ui.NewSignal("")
	hidden := ui.NewSignal(false)
	dis := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			mount.Text(nil)
			mount.Text(prop.Str("StaticText"))
			mount.OptionalText(nil)
			mount.OptionalText(optText.Get)

			child := ui.ButtonBase().Style(s.Size(40, 20))
			mount.BindDisabled(child, nil)
			mount.BindDisabled(child, dis.Get)
			mount.BindHidden(child, nil)
			mount.BindHidden(child, hidden.Get)
			mount.BindLabel(child, nil)
			mount.BindLabel(child, prop.Str("ChildBtn"))
			mount.BindDescription(child, nil)
			mount.BindDescription(child, prop.Str("ChildDesc"))
			mount.BindTooltip(child, nil)
			mount.BindTooltip(child, prop.Str("ChildTip"))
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

func TestBindBusyFocusShieldAndCallerDisabledPreservation(t *testing.T) {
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
			mount.BindBusy(noop, nil, prop.True)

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
				mount.BindBusy(btn, busy.Get, prop.True, ui.KeyDown)
			})

			noTabBtn = ui.ButtonBase().Label("NoTab").TabStop(false).Style(s.Size(60, 24))
			mount.BindBusy(noTabBtn, busy.Get, nil)

			staticBusyEl = ui.ButtonBase().Label("StaticBusy").Style(s.Size(60, 24))
			mount.BindBusy(staticBusyEl, prop.True, prop.True)
		})
	}, 160, 180)
	t.Cleanup(tt.Close)
	tt.Frame()

	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("BindBusy(prop.True) triggered static effects: %v", got)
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
		t.Fatal("BindBusy did not blur focused element when becoming busy")
	}
	tt.ClickAt(btn.Bounds().Center())
	tt.Frame()
	if btnClicks != 1 || parentClicks != 0 {
		t.Fatalf("busy click leaked: btnClicks=%d parentClicks=%d", btnClicks, parentClicks)
	}

	// Caller's .Disabled(true) MUST survive busy true -> false (BindBusy never writes .Disabled).
	callerDis.Set(true)
	busy.Set(false)
	tt.Frame()
	tt.ClickAt(btn.Bounds().Center())
	tt.Frame()
	if btnClicks != 1 {
		t.Fatalf("caller Disabled(true) was unlocked by BindBusy exit: btnClicks=%d", btnClicks)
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
			t.Fatal("BindBusy exit promoted a TabStop(false) control into Tab order")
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
		mount.MirrorDirection(el, dirSig)
		mirr, commit = mount.MirrorString(source.Get, func(next string) {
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
		mount.WatchSize(el, &last, func(w, h bool) {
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
		pacer         *mount.FramePacer
	)

	tt := ui.NewTester(func() {
		c := ui.Current()
		mount.AfterFirstLayout(func() { afterCalls++ })
		cancelEarly := mount.AfterFirstLayout(func() { canceledCalls++ })
		cancelEarly()

		pacer = mount.NewFrameWake(c, func() { wakeCalls++ })

		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			trigger = ui.ButtonBase().Label("Trigger").Style(s.Size(60, 20))
			body := ui.Column().Style(s.Size(80, 40)).Hidden(func() bool { return !open.Get() })
			body.Children(func() {
				innerBtn = ui.ButtonBase().Label("Inside").Style(s.Size(60, 20))
			})
			mount.RestoreDisclosureFocus(open, body, trigger, disabled)

			mount.ForStrings(keys.Get, func(k string) {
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
