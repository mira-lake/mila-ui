package meter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextPercentUpdatesJustBeyondClip(t *testing.T) {
	v := ui.NewSignalFunc(windowSnapshot(false), nil)
	y := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(140), s.Height(32), s.Overflow(s.Clip)).Children(func() {
			meter.ContextPercent(v.Get).Style(s.Position(s.Absolute), s.Top(y.Get))
		})
	}, testkit.WithSize(300, 160), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	y.Set(33)
	tt.Frame()
	v.Set(windowSnapshot(true))
	tt.Frame()
	if hasPendingWork(tt) {
		t.Fatal("fully clipped percentage started rolling")
	}
	y.Set(0)
	tt.Frame()
	if hasPendingWork(tt) || !tt.HasText("25.7%") {
		t.Fatal("returning to view did not present the current percentage at rest")
	}
	v.Set(windowSnapshot(false))
	tt.Frame()
	if !hasPendingWork(tt) {
		t.Fatal("visible percentage did not resume rolling on the next change")
	}
}

func TestUsageMeterPinnedHighlightSurvivesClipping(t *testing.T) {
	o := usageMotionOptions()
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Button("Outside")
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).TrackScroll(scroll).Scrollbars(false).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() { meter.UsageMeter(6.0, 10.0, o) })
				ui.Box().Style(s.Height(400), s.NoShrink(true))
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Frame()
	node, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing usage track")
	}
	b := node.Bounds
	x, y := b.X+b.W*.5, b.Y+b.H/2
	initial := usagePixel(tt.Image(), x, y)
	for _, name := range []string{"Documents, 4.0 GB", "Outside"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	tt.MoveTo(ui.Point{X: 419, Y: 239})
	tt.Advance(time.Second)
	pinned := usagePixel(tt.Image(), x, y)
	if initial == pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pin did not dim the other segment")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	if hasPendingWork(tt) || usagePixel(tt.Image(), x, y) == pinned {
		t.Fatal("pinned track did not scroll out of view at rest")
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if hasPendingWork(tt) || usagePixel(tt.Image(), x, y) != pinned || !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pinned highlight did not return at its settled opacity")
	}
}

func TestMeterUpdatesSettleWhileUnavailable(t *testing.T) {
	for _, form := range []string{"ring", "percent", "window", "usage", "context usage", "bar", "reading", "capacity reading"} {
		t.Run(form, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			updated := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			initial, next := windowSnapshot(false), windowSnapshot(true)
			st := meter.NewContextCapacityState(initial)
			snapFn := func() meter.ContextSnapshot {
				if updated.Get() {
					return next
				}
				return initial
			}
			usedFn := func() float64 { return snapFn().Used.Amount }
			winFn := func() float64 { return snapFn().Window.Amount }
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Scrollbars(false).Children(func() {
					col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Disabled(disabled)
					col.Children(func() {
						switch form {
						case "ring":
							meter.ContextRing(snapFn)
						case "percent":
							meter.ContextPercent(snapFn)
						case "window":
							meter.ContextWindow(st, meter.ContextWindowOptions{})
						case "usage":
							meter.UsageMeter(usedFn, winFn, meter.UsageMeterOptions{})
						case "context usage":
							meter.ContextUsage(snapFn, nil)
						case "reading":
							meter.ReadingRow(usedFn, winFn, meter.ReadingRowOptions{})
						case "bar":
							meter.CapacityBar(usedFn, winFn, meter.CapacityBarOptions{})
						case "capacity reading":
							meter.CapacityReading(usedFn, winFn, meter.CapacityReadingOptions{})
						}
					})
					col.Disabled(func() bool { return disabled.Get() || lateDisabled.Get() })
					ui.Box().Style(s.Height(600), s.NoShrink(true))
				})
			}, testkit.WithSize(360, 500), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.Frame()
			change := func(state string, moving bool) {
				t.Helper()
				nextFlag := !updated.Peek()
				updated.Set(nextFlag)
				if form == "window" {
					target := initial
					if nextFlag {
						target = next
					}
					if !st.Update(st.Snapshot().Ref, target) {
						t.Fatal("window snapshot update rejected")
					}
				}
				tt.Frame()
				if hasPendingWork(tt) != moving {
					t.Fatalf("%s update: pending = %v, want %v (req=%v timers=%d anim=%v)", state, hasPendingWork(tt), moving, tt.FrameRequested(), tt.Timers(), tt.Animating())
				}
			}
			checkSettled := func(state string) {
				t.Helper()
				if hasPendingWork(tt) {
					t.Fatalf("%s retained a transition (req=%v timers=%d anim=%v)", state, tt.FrameRequested(), tt.Timers(), tt.Animating())
				}
			}
			change("visible", true)
			tt.Advance(50 * time.Millisecond)
			disabled.Set(true)
			tt.Frame()
			if tt.Timers() != 0 || tt.Animating() {
				t.Fatalf("disabled mid-transition frame 1: timers=%d animating=%v", tt.Timers(), tt.Animating())
			}
			tt.Frame()
			checkSettled("disabled mid-transition")
			change("disabled", false)
			disabled.Set(false)
			tt.Frame()
			checkSettled("enabled")
			change("enabled", true)
			lateDisabled.Set(true)
			tt.Frame()
			if tt.Timers() != 0 || tt.Animating() {
				t.Fatalf("disabled after children frame 1: timers=%d animating=%v", tt.Timers(), tt.Animating())
			}
			tt.Frame()
			checkSettled("disabled after children")
			change("disabled after children", false)
			lateDisabled.Set(false)
			tt.Frame()
			checkSettled("enabled after children")
			change("enabled after children", true)
			tt.SetWindowActive(false)
			checkSettled("inactive")
			change("inactive", false)
			tt.SetWindowActive(true)
			checkSettled("reactivated")
			tt.SetWindowHidden(true)
			change("hidden", false)
			tt.SetWindowHidden(false)
			checkSettled("shown")
			scroll.ScrollTo(0, scroll.MaxY())
			tt.Frame()
			change("offscreen", false)
			scroll.ScrollTo(0, 0)
			tt.Frame()
			checkSettled("back in view")
			change("back in view", true)
			tt.Advance(2 * time.Second)
			checkSettled("finished")
		})
	}
}
