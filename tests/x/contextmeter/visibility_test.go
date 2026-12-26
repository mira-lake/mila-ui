package contextmeter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextPercentUpdatesJustBeyondClip(t *testing.T) {
	v := ui.NewSignalFunc(windowSnapshot(false), nil)
	y := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(140), s.Height(32), s.Overflow(s.Clip)).Children(func() {
			contextmeter.ContextPercent(v.Get).Style(s.Position(s.Absolute), s.Top(y.Get))
		})
	}, testkit.WithSize(300, 160), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	y.Set(33)
	tt.Frame()
	v.Set(windowSnapshot(true))
	tt.Frame()
	if testkit.HasPendingWork(tt) {
		t.Fatal("fully clipped percentage started rolling")
	}
	y.Set(0)
	tt.Frame()
	if testkit.HasPendingWork(tt) || !tt.HasText("25.7%") {
		t.Fatal("returning to view did not present the current percentage at rest")
	}
	v.Set(windowSnapshot(false))
	tt.Frame()
	if !testkit.HasPendingWork(tt) {
		t.Fatal("visible percentage did not resume rolling on the next change")
	}
}

func TestMeterUpdatesSettleWhileUnavailable(t *testing.T) {
	t.Run("window", checkWindowAvailability)
	for _, form := range []string{"ring", "percent", "context usage"} {
		t.Run(form, func(t *testing.T) {
			updated := ui.NewSignal(false)
			initial, next := windowSnapshot(false), windowSnapshot(true)
			snapFn := func() contextmeter.ContextSnapshot {
				if updated.Get() {
					return next
				}
				return initial
			}
			testkit.AssertMeterAvailability(t, func() {
				switch form {
				case "ring":
					contextmeter.ContextRing(snapFn)
				case "percent":
					contextmeter.ContextPercent(snapFn)
				case "context usage":
					contextmeter.ContextUsage(snapFn, nil)
				}
			}, func() {
				updated.Set(!updated.Peek())
			})
		})
	}
}

// The grid observes inherited availability after painting. Drain at most one
// notification frame, while requiring timers and motion to stop immediately.
func checkWindowAvailability(t *testing.T) {
	st := newWindowState(false, true)
	early, late := ui.NewSignal(false), ui.NewSignal(false)
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Disabled(early)
			col.Children(func() { contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{}) })
			col.Disabled(func() bool { return early.Get() || late.Get() })
			ui.Box().Style(s.Height(600), s.NoShrink(true))
		})
	}, testkit.WithSize(360, 500)).Tester
	settled := func() {
		t.Helper()
		if tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
			tt.Frame()
		}
		testkit.RequireMeterIdle(t, tt, "window")
	}
	tt.Frame()
	next := true
	change := func(moving bool) {
		t.Helper()
		if !st.Update(st.Snapshot().Ref, windowSnapshot(next)) {
			t.Fatal("update rejected")
		}
		next = !next
		tt.Frame()
		if testkit.HasPendingWork(tt) != moving {
			t.Fatalf("pending work after update, want %t", moving)
		}
	}
	change(true)
	tt.Advance(50 * time.Millisecond)
	for _, toggle := range []func(bool){
		early.Set, late.Set,
		func(block bool) { tt.SetWindowActive(!block) },
	} {
		toggle(true)
		tt.Frame()
		settled()
		change(false)
		toggle(false)
		tt.Frame()
		settled()
		change(true)
	}
	tt.SetWindowHidden(true)
	change(false)
	tt.SetWindowHidden(false)
	settled()
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	change(false)
	scroll.ScrollTo(0, 0)
	tt.Frame()
	settled()
	change(true)
	tt.Advance(2 * time.Second)
	settled()
}
