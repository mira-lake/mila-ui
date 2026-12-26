package contextmeter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestMeterRollStop(t *testing.T) {
	for _, form := range []string{"percent", "summary", "headline"} {
		t.Run(form, func(t *testing.T) {
			dis := ui.NewSignal(false)
			show := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			used := ui.NewSignal(20.0)
			snap := func() contextmeter.ContextSnapshot {
				return contextmeter.ContextSnapshot{
					Used:   contextmeter.ContextAmount{Known: true, Amount: used.Get()},
					Window: contextmeter.ContextAmount{Known: true, Amount: 100},
				}
			}
			var instant func()
			h := testkit.New(t, func() {
				instant = ui.Current().DisableAnimations
				ui.Show(show.Get, func() {
					var root ui.Element
					switch form {
					case "percent":
						root = contextmeter.ContextPercent(snap)
					case "summary":
						root = contextmeter.ContextUsage(snap, nil)
					case "headline":
						root = meter.UsageMeter(used, 100.0, meter.UsageMeterOptions{})
					}
					root.Disabled(dis).Hidden(hidden)
				})
			})
			tt := h.Tester
			tt.Frame()
			change := func() {
				t.Helper()
				used.Set(100 - used.Peek())
				tt.Frame()
				if !tt.Animating() {
					t.Fatal("reading did not animate")
				}
			}
			change()
			change()
			change()
			// Disable in the spring tail, allowing for Frame and Advance
			// each stepping the tester clock by a refresh.
			tt.Advance(motion.SpringNumericMetric.Spring.SettleTime() - 4*16*time.Millisecond)
			if !tt.Animating() {
				t.Fatal("reading settled before the spring tail")
			}
			dis.Set(true)
			tt.Frame()
			// Layout disabled probe settles active transitions on Frame 1 and presents on Frame 2.
			if tt.Timers() != 0 || tt.Animating() {
				t.Fatalf("late disable frame 1: timers=%d animating=%t", tt.Timers(), tt.Animating())
			}
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "late disable")
			dis.Set(false)
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "reenable")
			change()
			tt.SetWindowHidden(true)
			testkit.RequireMeterIdle(t, tt, "hide")
			tt.SetWindowHidden(false)
			testkit.RequireMeterIdle(t, tt, "show")
			change()
			hidden.Set(true)
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "hidden element")
			hidden.Set(false)
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "visible element")
			change()
			instant()
			used.Set(50)
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "instant")
			used.Set(70)
			tt.Frame()
			if !tt.Animating() {
				t.Fatal("no motion after instant update")
			}
			show.Set(false)
			tt.Frame()
			testkit.RequireMeterIdle(t, tt, "unmount")
		})
	}
}

func TestMeterStaticReadingChanges(t *testing.T) {
	t.Run("percent", func(t *testing.T) {
		s := windowSnapshot(false)
		v := ui.NewSignalFunc(s, nil)
		h := testkit.New(t, func() { contextmeter.ContextPercent(v.Get) })
		tt := h.Tester
		tt.Frame()
		s.Used.Amount++
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "same rounded digits")
		s.Used.Amount *= 2
		v.Set(s)
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("missing roll before format change")
		}
		s.Percent = "custom"
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "format only")
		if !tt.HasText("custom") {
			t.Fatal("missing host format")
		}
		s.Used.Known = false
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "unknown")
		s.Used.Known = true
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "first known")
	})
	t.Run("track", func(t *testing.T) {
		label := ui.NewSignal("First")
		h := testkit.New(t, func() { meter.UsageMeter(20.0, 100.0, meter.UsageMeterOptions{Label: label.Get}) })
		tt := h.Tester
		tt.Frame()
		label.Set("Second")
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "label only")
	})
}
