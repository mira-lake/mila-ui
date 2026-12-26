package contextmeter_test

import (
	"testing"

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
	for _, form := range []string{"ring", "percent", "window", "context usage"} {
		t.Run(form, func(t *testing.T) {
			updated := ui.NewSignal(false)
			initial, next := windowSnapshot(false), windowSnapshot(true)
			st := contextmeter.NewContextCapacityState(initial)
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
				case "window":
					contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
				case "context usage":
					contextmeter.ContextUsage(snapFn, nil)
				}
			}, func() {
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
			})
		})
	}
}
