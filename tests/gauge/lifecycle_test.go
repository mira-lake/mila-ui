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
