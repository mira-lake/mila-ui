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
		testkit.RequireMeterIdle(t, tt, "ancestor disabled")
		limit.Set(100)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "disabled update")
		dis.Set(false)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "ancestor enabled")
	}
	limit.Set(99)
	tt.Advance(800 * time.Millisecond)
	testkit.RequireMeterIdle(t, tt, "small width change")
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
			before := testkit.UsagePixel(tt.Image(), x, y)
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
			testkit.RequireMeterIdle(t, tt, "stop")
			if stop == "window" {
				tt.SetWindowHidden(false)
			} else {
				hidden.Set(false)
				reduced.Set(false)
				disabled.Set(false)
				tt.Frame()
			}
			testkit.RequireMeterIdle(t, tt, "resume")
			if testkit.UsagePixel(tt.Image(), x, y) == before {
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
			before := testkit.UsagePixel(tt.Image(), pt.X, pt.Y)
			next := usageMotionSegments()
			next[0].Value, next[1].Value = 2, 4
			segments.Set(next)
			tt.Frame()
			tt.MoveTo(pt)
			if !tt.HasText("Documents · 占额度 20.0%") || testkit.UsagePixel(tt.Image(), pt.X, pt.Y) != before {
				t.Fatal("segment paint or hit target jumped to the final position")
			}
			tt.Advance(2 * time.Second)
			if !tt.HasText("Cache · 占额度 40.0%") || testkit.UsagePixel(tt.Image(), pt.X, pt.Y) == before {
				t.Fatal("stationary pointer did not follow the moving boundary")
			}
			testkit.RequireMeterIdle(t, tt, "settled hit target")
		})
	}
}

func TestMeterRollStop(t *testing.T) {
	testkit.AssertMeterRollStop(t, motion.SpringNumericMetric.Spring.SettleTime(), func(used *ui.Signal[float64]) ui.Element {
		return meter.UsageMeter(used, 100.0, meter.UsageMeterOptions{})
	})
}

func TestMeterStaticReadingChanges(t *testing.T) {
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
