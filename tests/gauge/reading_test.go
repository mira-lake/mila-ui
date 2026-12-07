package gauge_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/gauge"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestGaugeSettledPaintPreservesExactReading(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("compact=%t/reduced=%t", compact, reduced), func(t *testing.T) {
				for _, tc := range []struct {
					name            string
					actual, painted gauge.Options
					fact            string
				}{
					{
						name: "threshold-round-trip",
						actual: gauge.Options{Value: 29, Thresholds: []gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.GaugeSuccess},
							{From: 29, Label: "High", Tone: gauge.GaugeWarning},
						}},
						painted: gauge.Options{Value: 29, Thresholds: []gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.GaugeSuccess},
							{From: 28, Label: "High", Tone: gauge.GaugeWarning},
						}},
						fact: "29% · High",
					},
					{
						name:    "range-endpoint-cancellation",
						actual:  gauge.Options{Min: -1e17, Max: 1, Value: 1, Unit: "u"},
						painted: gauge.Options{Max: 1, Value: 1, Unit: "u"},
						fact:    "1u",
					},
				} {
					t.Run(tc.name, func(t *testing.T) {
						makeTester := func(o gauge.Options) *ui.Tester {
							o.Compact, o.ReduceMotion = compact, reduced
							// Keep compact custom-range width differences out of the
							// comparison: the readout is left-aligned in a fixed parent.
							return ui.NewTester(func(c *ui.Context) {
								c.SetTheme(themeui.Theme(false))
								gauge.Gauge(c, o).AlignSelf(ui.Start)
							}, 480, 240)
						}
						actual, painted := makeTester(tc.actual), makeTester(tc.painted)
						actual.Advance(time.Second)
						painted.Advance(time.Second)
						fact, ok := actual.AccessByRole(ui.RoleMeter, "")
						if !ok || fact.Value != tc.fact {
							t.Fatalf("Gauge fact = %+v, found %t; want %q", fact, ok, tc.fact)
						}
						if tc.name == "threshold-round-trip" && !compact {
							// Non-compact gauges render a subtle threshold tick at From,
							// so 29% and 28% ticks differ on the ring while the center
							// readout and band caption below the ring must match exactly.
							aImg, pImg := actual.Image(), painted.Image()
							bounds := aImg.Bounds()
							for y := bounds.Min.Y + 144; y < bounds.Max.Y; y++ {
								for x := bounds.Min.X; x < bounds.Max.X; x++ {
									if aImg.RGBAAt(x, y) != pImg.RGBAAt(x, y) {
										t.Fatalf("settled Gauge band caption differs at (%d,%d)", x, y)
									}
								}
							}
						} else if !bytes.Equal(actual.Image().Pix, painted.Image().Pix) {
							t.Error("settled Gauge paint differs from the exact supplied reading/band")
						}
						if actual.FramePending() {
							t.Error("settled Gauge still requests frames")
						}
					})
				}
			})
		}
	}
}

func TestGaugeFiniteBoundsAndEqualThresholdStarts(t *testing.T) {
	for _, tc := range []struct {
		name string
		o    gauge.Options
		want string
	}{
		{"overflowing-range", gauge.Options{Min: -math.MaxFloat64, Max: math.MaxFloat64}, ""},
		{"nonfinite-bound", gauge.Options{Max: math.Inf(1)}, ""},
		{"equal-starts", gauge.Options{Min: -20, Max: 120, Value: 36, Unit: "°C", Thresholds: []gauge.GaugeThreshold{
			{From: 36, Label: "First"},
			{From: math.Inf(-1), Label: "Invalid"},
			{From: 0, Label: "Lower"},
			{From: 36, Label: "Last"},
		}}, "36°C · Last"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Label, tc.o.ReduceMotion = "Reading", true
			tt := ui.NewTester(func(c *ui.Context) { gauge.Gauge(c, tc.o) }, 240, 240)
			fact, ok := tt.AccessByRole(ui.RoleMeter, "Reading")
			if tc.want == "" {
				if ok {
					t.Errorf("invalid Gauge exposes meter: %+v", fact)
				}
				if group, found := tt.AccessByRole(ui.RoleGroup, "Reading"); !found || group.Value == "" {
					t.Errorf("invalid Gauge unavailable state = %+v, found %t", group, found)
				}
				return
			}
			if !ok || fact.Value != tc.want || fact.Min != -20 || fact.Max != 120 || fact.Now != 36 || fact.Focusable {
				t.Errorf("Gauge fact = %+v, found %t; want exact range/value and %q without focus", fact, ok, tc.want)
			}
		})
	}
}

func TestGaugeAnimatedPercentFollowsRingAcrossFiniteRanges(t *testing.T) {
	makeTester := func(lo, hi float64, compact bool) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			c.SetTheme(themeui.Theme(false))
			gauge.Gauge(c, gauge.Options{
				Value: hi, Min: lo, Max: hi, Decimals: 1, Compact: compact,
				Thresholds: []gauge.GaugeThreshold{
					{From: lo, Label: "Available", Tone: gauge.GaugeSuccess},
					{From: hi, Label: "Full", Tone: gauge.GaugeWarning},
				},
			})
		}, 240, 240)
	}
	for _, limits := range []struct {
		name   string
		lo, hi float64
	}{
		{"one-subnormal-step", -math.SmallestNonzeroFloat64, 0},
		{"near-maximum-span", -math.MaxFloat64 / 2, math.MaxFloat64 / 2},
	} {
		for _, compact := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/compact=%t", limits.name, compact), func(t *testing.T) {
				actual := makeTester(limits.lo, limits.hi, compact)
				ordinary := makeTester(0, 100, compact)
				for _, step := range []time.Duration{80 * time.Millisecond, 120 * time.Millisecond, time.Second} {
					actual.Advance(step)
					ordinary.Advance(step)
					if !bytes.Equal(actual.Image().Pix, ordinary.Image().Pix) {
						t.Errorf("percent readout or threshold diverges from the ring after advancing %s", step)
					}
				}
				fact, ok := actual.AccessByRole(ui.RoleMeter, "")
				if !ok || fact.Min != limits.lo || fact.Max != limits.hi || fact.Now != limits.hi || fact.Value != "100.0% · Full" {
					t.Errorf("extreme finite range fact = %+v, found %t", fact, ok)
				}
				if actual.FramePending() {
					t.Error("extreme finite range still requests frames")
				}
			})
		}
	}
}

func TestGaugeSettledThresholdDoesNotFlashOnRetarget(t *testing.T) {
	for _, tc := range []struct {
		name               string
		lo, hi, from, next float64
		unit               string
	}{
		{"interior-threshold", 0, 100, 29, 70, ""},
		{"subnormal-fraction", 0, 1, math.SmallestNonzeroFloat64, 1, ""},
		{"exact-upper-endpoint", -1e17, 1, 1, -1e17, "u"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := tc.from
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeui.Theme(false))
				gauge.Gauge(c, gauge.Options{
					Value: value, Min: tc.lo, Max: tc.hi, Unit: tc.unit,
					Thresholds: []gauge.GaugeThreshold{{From: tc.from, Label: "Reached", Tone: gauge.GaugeWarning}},
				})
			}, 240, 240)
			tt.Advance(time.Second)
			before := bytes.Clone(tt.Image().Pix)
			value = tc.next
			tt.Frame()
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Error("retarget changed the settled ring, readout or threshold before time advanced")
			}
		})
	}
}
