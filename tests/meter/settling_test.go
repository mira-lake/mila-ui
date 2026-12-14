package meter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func requireMeterIdle(t *testing.T, tt *ui.Tester, phase string) {
	t.Helper()
	if hasPendingWork(tt) {
		t.Fatalf("%s: timers=%d requested=%t animating=%t", phase, tt.Timers(), tt.FrameRequested(), tt.Animating())
	}
}

func TestMeterRollStop(t *testing.T) {
	for _, form := range []string{"percent", "summary", "headline"} {
		t.Run(form, func(t *testing.T) {
			dis := ui.NewSignal(false)
			show := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			used := ui.NewSignal(20.0)
			snap := func() meter.ContextSnapshot {
				return meter.ContextSnapshot{
					Used:   meter.ContextAmount{Known: true, Amount: used.Get()},
					Window: meter.ContextAmount{Known: true, Amount: 100},
				}
			}
			var instant func()
			h := testkit.New(t, func() {
				instant = ui.Current().DisableAnimations
				ui.Show(show.Get, func() {
					var root ui.Element
					switch form {
					case "percent":
						root = meter.ContextPercent(snap)
					case "summary":
						root = meter.ContextUsage(snap, nil)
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
			requireMeterIdle(t, tt, "late disable")
			dis.Set(false)
			tt.Frame()
			requireMeterIdle(t, tt, "reenable")
			change()
			tt.SetWindowHidden(true)
			requireMeterIdle(t, tt, "hide")
			tt.SetWindowHidden(false)
			requireMeterIdle(t, tt, "show")
			change()
			hidden.Set(true)
			tt.Frame()
			requireMeterIdle(t, tt, "hidden element")
			hidden.Set(false)
			tt.Frame()
			requireMeterIdle(t, tt, "visible element")
			change()
			instant()
			used.Set(50)
			tt.Frame()
			requireMeterIdle(t, tt, "instant")
			used.Set(70)
			tt.Frame()
			if !tt.Animating() {
				t.Fatal("no motion after instant update")
			}
			show.Set(false)
			tt.Frame()
			requireMeterIdle(t, tt, "unmount")
		})
	}
}

func TestMeterStaticReadingChanges(t *testing.T) {
	t.Run("percent", func(t *testing.T) {
		s := windowSnapshot(false)
		v := ui.NewSignalFunc(s, nil)
		h := testkit.New(t, func() { meter.ContextPercent(v.Get) })
		tt := h.Tester
		tt.Frame()
		s.Used.Amount++
		v.Set(s)
		tt.Frame()
		requireMeterIdle(t, tt, "same rounded digits")
		s.Used.Amount *= 2
		v.Set(s)
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("missing roll before format change")
		}
		s.Percent = "custom"
		v.Set(s)
		tt.Frame()
		requireMeterIdle(t, tt, "format only")
		if !tt.HasText("custom") {
			t.Fatal("missing host format")
		}
		s.Used.Known = false
		v.Set(s)
		tt.Frame()
		requireMeterIdle(t, tt, "unknown")
		s.Used.Known = true
		v.Set(s)
		tt.Frame()
		requireMeterIdle(t, tt, "first known")
	})
	t.Run("track", func(t *testing.T) {
		label := ui.NewSignal("First")
		h := testkit.New(t, func() { meter.UsageMeter(20.0, 100.0, meter.UsageMeterOptions{Label: label.Get}) })
		tt := h.Tester
		tt.Frame()
		label.Set("Second")
		tt.Frame()
		requireMeterIdle(t, tt, "label only")
	})
}

func TestMeterTrackSpringStop(t *testing.T) {
	dis := ui.NewSignal(false)
	limit := ui.NewSignal(100.0)
	h := testkit.New(t, func() {
		ui.Column().Disabled(dis).Children(func() {
			meter.UsageMeter(20.0, limit, meter.UsageMeterOptions{})
		})
	})
	tt := h.Tester
	tt.Frame()
	for i := range 2 {
		limit.Set(50)
		tt.Frame()
		h.AssertBudget("moving track", testkit.Budget{
			Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Restyled: testkit.Zero,
		}, func() { tt.Advance(80 * time.Millisecond) })
		if !tt.Animating() {
			t.Fatalf("track failed to animate on transition %d", i)
		}
		dis.Set(true)
		tt.Frame()
		// Layout disabled probe settles active springs on Frame 1 and presents on Frame 2.
		if tt.Timers() != 0 || tt.Animating() {
			t.Fatalf("ancestor disabled frame 1: timers=%d animating=%t", tt.Timers(), tt.Animating())
		}
		tt.Frame()
		requireMeterIdle(t, tt, "ancestor disabled")
		limit.Set(100)
		tt.Frame()
		requireMeterIdle(t, tt, "disabled update")
		dis.Set(false)
		tt.Frame()
		requireMeterIdle(t, tt, "ancestor enabled")
	}
	limit.Set(99)
	tt.Advance(800 * time.Millisecond)
	requireMeterIdle(t, tt, "small width change")
}

func TestMeterTrackResume(t *testing.T) {
	for _, stop := range []string{"hide", "reduce", "disable", "window"} {
		t.Run(stop, func(t *testing.T) {
			hidden := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			limit := ui.NewSignal(100.0)
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					meter.UsageMeter(20.0, limit, meter.UsageMeterOptions{}).Disabled(disabled).Hidden(hidden)
				})
			})
			tt := h.Tester
			tt.Frame()
			m, ok := tt.AccessByRole(ui.RoleMeter, "")
			if !ok {
				t.Fatal("no track")
			}
			x, y := m.Bounds.X+m.Bounds.W*.33, m.Bounds.Y+m.Bounds.H/2
			before := usagePixel(tt.Image(), x, y)
			limit.Set(50)
			tt.Frame()
			switch stop {
			case "window":
				tt.SetWindowHidden(true)
			case "hide":
				hidden.Set(true)
			case "reduce":
				reduced.Set(true)
			case "disable":
				disabled.Set(true)
			}
			if stop != "window" {
				tt.Frame()
			}
			if stop == "disable" {
				if tt.Timers() != 0 || tt.Animating() {
					t.Fatalf("disable frame 1: timers=%d animating=%t", tt.Timers(), tt.Animating())
				}
				tt.Frame()
			}
			requireMeterIdle(t, tt, "stop")
			if stop == "window" {
				tt.SetWindowHidden(false)
			} else {
				hidden.Set(false)
				reduced.Set(false)
				disabled.Set(false)
				tt.Frame()
			}
			requireMeterIdle(t, tt, "resume")
			if usagePixel(tt.Image(), x, y) == before {
				t.Fatal("track kept intermediate width on resume")
			}
		})
	}
}

func TestMeterTrackHitDuringReflow(t *testing.T) {
	for _, d := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(d.String(), func(t *testing.T) {
			opts := usageMotionOptions()
			opts.Compact = true
			segments := ui.NewSignalFunc(usageMotionSegments(), nil)
			opts.Segments = segments.Get
			h := testkit.New(t, func() {
				ui.Column().Direction(d).Children(func() { meter.UsageMeter(6.0, 10.0, opts) })
			})
			tt := h.Tester
			tt.Frame()
			m, ok := tt.AccessByRole(ui.RoleMeter, "")
			if !ok || m.Bounds.W <= 0 {
				t.Fatal("missing track")
			}
			x := m.Bounds.X + m.Bounds.W*.3
			if d == ui.RightToLeft {
				x = m.Bounds.X + m.Bounds.W*.7
			}
			pt := ui.Point{X: x, Y: m.Bounds.Y + m.Bounds.H/2}
			before := usagePixel(tt.Image(), pt.X, pt.Y)
			next := usageMotionSegments()
			next[0].Value, next[1].Value = 2, 4
			segments.Set(next)
			tt.Frame()
			tt.MoveTo(pt)
			if !tt.HasText("Documents · 占额度 20.0%") || usagePixel(tt.Image(), pt.X, pt.Y) != before {
				t.Fatal("segment paint or hit target jumped to the final position")
			}
			tt.Advance(2 * time.Second)
			if !tt.HasText("Cache · 占额度 40.0%") || usagePixel(tt.Image(), pt.X, pt.Y) == before {
				t.Fatal("stationary pointer did not follow the moving boundary")
			}
			requireMeterIdle(t, tt, "settled hit target")
		})
	}
}
