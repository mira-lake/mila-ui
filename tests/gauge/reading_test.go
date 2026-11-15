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
					actual, painted gauge.GaugeOptions
					fact            string
				}{
					{
						name: "threshold-round-trip",
						actual: gauge.GaugeOptions{Value: 29, Thresholds: []gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.GaugeSuccess},
							{From: 29, Label: "High", Tone: gauge.GaugeWarning},
						}},
						painted: gauge.GaugeOptions{Value: 29, Thresholds: []gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.GaugeSuccess},
							{From: 28, Label: "High", Tone: gauge.GaugeWarning},
						}},
						fact: "29% · High",
					},
					{
						name:    "range-endpoint-cancellation",
						actual:  gauge.GaugeOptions{Min: -1e17, Max: 1, Value: 1, Unit: "u"},
						painted: gauge.GaugeOptions{Max: 1, Value: 1, Unit: "u"},
						fact:    "1u",
					},
				} {
					t.Run(tc.name, func(t *testing.T) {
						makeTester := func(o gauge.GaugeOptions) *ui.Tester {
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
						if !bytes.Equal(actual.Image().Pix, painted.Image().Pix) {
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
		o    gauge.GaugeOptions
		want string
	}{
		{"overflowing-range", gauge.GaugeOptions{Min: -math.MaxFloat64, Max: math.MaxFloat64}, ""},
		{"nonfinite-bound", gauge.GaugeOptions{Max: math.Inf(1)}, ""},
		{"equal-starts", gauge.GaugeOptions{Min: -20, Max: 120, Value: 36, Unit: "°C", Thresholds: []gauge.GaugeThreshold{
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
