package gauge_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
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
		{From: 0, Label: "Available", Tone: gauge.GaugeSuccess},
		{From: 70, Label: "High", Tone: gauge.GaugeWarning},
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
