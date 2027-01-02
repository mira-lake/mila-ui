package gauge_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeHiddenAndClippedStopScheduling(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			hidden := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(240), s.Height(240), s.Overflow(s.Clip)).Children(func() {
					theme.WithReducedMotion(reduced, func() {
						dial := gauge.Gauge(67.0, gauge.Options{
							Label: prop.Str("Usage"),
						})
						if mode == "hidden" {
							dial.Hidden(hidden)
						} else {
							dial.Style(s.Dynamic(func() s.Attr {
								if hidden.Get() {
									return s.Pose(s.Transform{Y: 400})
								}
								return s.Attr{}
							}))
						}
					})
				})
			}, testkit.WithSize(240, 240))

			h.Advance(100 * time.Millisecond)
			hidden.Set(true)
			h.Frame()
			assertGaugeSettled(t, h)

			hidden.Set(false)
			h.Frame()
			if gaugeScheduled(h) {
				t.Error("elapsed Gauge restarted animation when visible again")
			}
			restored := bytes.Clone(h.Image().Pix)
			reduced.Set(true)
			h.Frame()
			if !bytes.Equal(restored, h.Image().Pix) {
				t.Error("visible Gauge differs from its exact settled reading")
			}
		})
	}
}

func TestGaugeRemountDoesNotReuseAnotherInstancesMotion(t *testing.T) {
	visible := ui.NewSignal(true)
	view := func(vis *ui.Signal[bool]) func() {
		return func() {
			ui.Row().Children(func() {
				ui.Column().Style(s.Width(240), s.Height(240)).Children(func() {
					ui.Show(vis, func() {
						gauge.Gauge(67.0, gauge.Options{Label: prop.Str("First")})
					})
				})
				ui.Column().Style(s.Width(240), s.Height(240)).Children(func() {
					gauge.Gauge(42.0, gauge.Options{Label: prop.Str("Second")})
				})
			})
		}
	}

	window := testkit.New(t, view(visible), testkit.WithSize(480, 240))
	window.Advance(time.Second)
	settled := bytes.Clone(window.Image().Pix)

	visible.Set(false)
	window.Frame()
	assertGaugeSettled(t, window)
	if _, ok := window.AccessByRole(ui.RoleMeter, "First"); ok {
		t.Fatal("unmounted Gauge retained semantics")
	}

	visible.Set(true)
	window.Frame()
	freshVis := ui.NewSignal(true)
	fresh := testkit.New(t, view(freshVis), testkit.WithSize(480, 240))
	if !gaugeScheduled(window) {
		t.Fatal("remounted Gauge reused its settled motion")
	}
	const halfRow = 240 * 4
	remountedPixels, freshPixels := window.Image().Pix, fresh.Image().Pix
	for i := 0; i < len(settled); i += 2 * halfRow {
		painted := remountedPixels[i : i+2*halfRow]
		if !bytes.Equal(painted[:halfRow], freshPixels[i:i+halfRow]) ||
			!bytes.Equal(painted[halfRow:], settled[i+halfRow:i+2*halfRow]) {
			t.Fatal("Gauge motion leaked across sibling or window identities")
		}
	}
}

func TestGaugeRapidRetargetsPreservePaintContinuity(t *testing.T) {
	thresholds := []gauge.GaugeThreshold{
		{From: 0, Label: "Available", Tone: gauge.Success},
		{From: 70, Label: "High", Tone: gauge.Warning},
	}
	value := ui.NewSignal(67.0)
	h := testkit.New(t, func() {
		gauge.Gauge(value, gauge.Options{
			Label:      prop.Str("Usage"),
			Decimals:   2,
			Thresholds: constThresholds(thresholds),
		})
	}, testkit.WithSize(240, 240))

	for _, target := range []float64{95, 20, 80, 0, 100} {
		h.Advance(64 * time.Millisecond)
		h.AssertBudget("retarget paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			value.Set(target)
			h.Frame()
		})
		fact := h.MustAccessByRole(ui.RoleMeter, "Usage")
		if fact.Now != target || fact.Min != 0 || fact.Max != 100 || fact.Focusable {
			t.Errorf("retarget to %g lost exact nonfocusable host fact: %+v", target, fact)
		}
	}
	h.Advance(time.Second)
	assertGaugeSettled(t, h)
}

func TestGaugeInactiveWindowSnapsMountUpdateAndMidFlight(t *testing.T) {
	thresholds := constThresholds([]gauge.GaugeThreshold{
		{From: 0, Label: "Normal", Tone: gauge.Success},
		{From: 70, Label: "High", Tone: gauge.Danger},
	})
	settledInactiveRef := func(t *testing.T, val float64) []byte {
		t.Helper()
		h := testkit.New(t, func() {
			gauge.Gauge(val, gauge.Options{
				Label:      prop.Str("Usage"),
				Thresholds: thresholds,
			})
		}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
		h.SetWindowActive(false)
		h.Frame()
		return bytes.Clone(h.Image().Pix)
	}

	t.Run("mount-while-inactive", func(t *testing.T) {
		want75 := settledInactiveRef(t, 75)
		mounted := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				gauge.Gauge(75.0, gauge.Options{
					Label:      prop.Str("Usage"),
					Thresholds: thresholds,
				})
			})
		}, testkit.WithSize(240, 240))
		h.SetWindowActive(false)
		h.Frame()

		mounted.Set(true)
		h.Frame()
		if gaugeScheduled(h) {
			t.Fatalf("inactive mounted gauge scheduled animation: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		if !bytes.Equal(h.Image().Pix, want75) {
			t.Fatal("gauge mounted while WindowActive==false froze visually instead of snapping to 75%")
		}
		h.AssertClean()
	})

	t.Run("update-while-inactive", func(t *testing.T) {
		want85 := settledInactiveRef(t, 85)
		value := ui.NewSignal(20.0)
		h := testkit.New(t, func() {
			gauge.Gauge(value, gauge.Options{
				Label:      prop.Str("Usage"),
				Thresholds: thresholds,
			})
		}, testkit.WithSize(240, 240))
		h.Advance(time.Second)
		assertGaugeSettled(t, h)

		h.SetWindowActive(false)
		h.Frame()
		value.Set(85)
		h.Frame()
		if gaugeScheduled(h) {
			t.Fatalf("inactive updated gauge scheduled animation: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		if !bytes.Equal(h.Image().Pix, want85) {
			t.Fatal("gauge updated while WindowActive==false froze visually on old value")
		}
		h.AssertClean()
	})

	t.Run("deactivate-mid-flight", func(t *testing.T) {
		want90 := settledInactiveRef(t, 90)
		value := ui.NewSignal(10.0)
		h := testkit.New(t, func() {
			gauge.Gauge(value, gauge.Options{
				Label:      prop.Str("Usage"),
				Thresholds: thresholds,
			})
		}, testkit.WithSize(240, 240))
		h.Advance(time.Second)
		assertGaugeSettled(t, h)

		value.Set(90)
		h.Frame()
		h.Advance(64 * time.Millisecond)
		if !gaugeScheduled(h) {
			t.Fatal("expected gauge animating mid-flight before window deactivation")
		}

		h.SetWindowActive(false)
		if gaugeScheduled(h) {
			t.Fatalf("gauge deactivated mid-flight left pending timer/frame immediately: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		h.Frame()
		if gaugeScheduled(h) {
			t.Fatalf("gauge deactivated mid-flight left pending timer/frame before drain: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		if !bytes.Equal(h.Image().Pix, want90) {
			t.Fatal("gauge deactivated mid-flight froze partway instead of snapping to 90%")
		}
		assertGaugeSettled(t, h)

		// Reactivating must not replay stale motion; subsequent updates still animate.
		h.SetWindowActive(true)
		h.Frame()
		if gaugeScheduled(h) {
			t.Fatal("reactivating settled gauge replayed stale animation")
		}
		value.Set(35)
		h.Frame()
		if !gaugeScheduled(h) {
			t.Fatal("reactivated gauge did not animate next update")
		}
		h.Advance(time.Second)
		assertGaugeSettled(t, h)
		h.AssertClean()
	})

	t.Run("low-maxfps-deactivate-cancels-timer", func(t *testing.T) {
		value := ui.NewSignal(20.0)
		h := testkit.New(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: 2})
			gauge.Gauge(value, gauge.Options{
				Label:      prop.Str("Usage"),
				Thresholds: thresholds,
			})
		}, testkit.WithSize(240, 240))
		h.Advance(2 * time.Second)
		assertGaugeSettled(t, h)

		value.Set(90)
		h.Frame()
		if !gaugeScheduled(h) {
			t.Fatal("expected paced timer while animating under MaxFPS=2")
		}

		h.SetWindowActive(false)
		if gaugeScheduled(h) {
			t.Fatalf("deactivating under MaxFPS=2 left pending timer: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		h.SetWindowActive(true)
		h.Advance(200 * time.Millisecond)
		if gaugeScheduled(h) {
			t.Fatalf("reactivating under MaxFPS=2 kept stale timer: animating=%v frame=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}

		value.Set(35)
		h.Frame()
		if !gaugeScheduled(h) {
			t.Fatal("gauge under MaxFPS=2 did not animate next update after reactivation")
		}
		h.Advance(2 * time.Second)
		assertGaugeSettled(t, h)
		h.AssertClean()
	})
}
