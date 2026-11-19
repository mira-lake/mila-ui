package gauge_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeHiddenAndClippedStopScheduling(t *testing.T) {
	for _, mode := range []string{"hidden", "clipped"} {
		t.Run(mode, func(t *testing.T) {
			hidden, builds := false, 0
			o := gauge.GaugeOptions{Value: 67, Label: "Usage"}
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(themeui.Theme(false))
				ui.Column(c).Size(240, 240).Clip().Children(func() {
					c.Key("usage")
					dial := gauge.Gauge(c, o)
					if mode == "hidden" {
						dial.Hidden(hidden)
					} else if hidden {
						dial.Translate(0, 400)
					}
				})
			}, 240, 240)
			tt.Advance(100 * time.Millisecond)
			hidden = true
			tt.Frame()
			before := builds
			tt.Advance(5 * time.Second)
			if tt.FramePending() || builds != before {
				t.Fatalf("out-of-view Gauge schedules frames: pending %t, builds %d -> %d", tt.FramePending(), before, builds)
			}
			hidden = false
			tt.Frame()
			if tt.FramePending() {
				t.Error("elapsed Gauge restarts animation when visible again")
			}
			restored := bytes.Clone(tt.Image().Pix)
			o.ReduceMotion = true
			tt.Frame()
			if !bytes.Equal(restored, tt.Image().Pix) {
				t.Error("visible Gauge differs from its exact settled reading")
			}
		})
	}
}

func TestGaugeRemountDoesNotReuseAnotherInstancesMotion(t *testing.T) {
	visible := true
	view := func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		ui.Row(c).Children(func() {
			ui.Column(c).Size(240, 240).Children(func() {
				if visible {
					c.Key("first")
					gauge.Gauge(c, gauge.GaugeOptions{Label: "First", Value: 67})
				}
			})
			ui.Column(c).Size(240, 240).Children(func() {
				c.Key("second")
				gauge.Gauge(c, gauge.GaugeOptions{Label: "Second", Value: 42})
			})
		})
	}
	window := ui.NewTester(view, 480, 240)
	window.Advance(time.Second)
	settled := bytes.Clone(window.Image().Pix)
	visible = false
	window.Frame()
	window.Advance(time.Second)
	if _, ok := window.AccessByRole(ui.RoleMeter, "First"); ok || window.FramePending() {
		t.Fatal("unmounted Gauge retains semantics or schedules frames")
	}
	visible = true
	window.Frame()
	fresh := ui.NewTester(view, 480, 240)
	if !window.FramePending() {
		t.Fatal("remounted Gauge reused its settled motion")
	}
	// The remounted first dial should look fresh while the second remains
	// settled. A fresh window starts both dials on its own clock.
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
	value := 67.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		c.Key("usage")
		gauge.Gauge(c, gauge.GaugeOptions{
			Value: value, Label: "Usage", Decimals: 2,
			Thresholds: []gauge.GaugeThreshold{
				{From: 0, Label: "Available", Tone: gauge.GaugeSuccess},
				{From: 70, Label: "High", Tone: gauge.GaugeWarning},
			},
		})
	}, 240, 240)
	for _, target := range []float64{95, 20, 80, 0, 100} {
		// Land exactly on a scheduled refresh so the image and clock agree
		// before the zero-elapsed retarget (Advance can end between paints).
		tt.Advance(4 * (time.Second / 60))
		before := bytes.Clone(tt.Image().Pix)
		value = target
		tt.Frame()
		if !bytes.Equal(before, tt.Image().Pix) {
			t.Errorf("retarget to %g jumps the displayed ring/readout/band", target)
		}
		fact, ok := tt.AccessByRole(ui.RoleMeter, "Usage")
		if !ok || fact.Now != target || fact.Min != 0 || fact.Max != 100 || fact.Focusable {
			t.Errorf("retarget to %g loses exact nonfocusable host fact: %+v, found %t", target, fact, ok)
		}
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Error("rapidly retargeted Gauge failed to settle")
	}
}
