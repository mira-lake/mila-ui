package gauge_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestGaugeSettledPaintPreservesExactReading(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("compact=%t/reduced=%t", compact, reduced), func(t *testing.T) {
				for _, tc := range []struct {
					name                string
					actualVal, paintVal float64
					actual, painted     gauge.Options
					fact                string
				}{
					{
						name:      "threshold-round-trip",
						actualVal: 29,
						actual: gauge.Options{Thresholds: constThresholds([]gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.Success},
							{From: 29, Label: "High", Tone: gauge.Warning},
						})},
						paintVal: 29,
						painted: gauge.Options{Thresholds: constThresholds([]gauge.GaugeThreshold{
							{From: 0, Label: "Normal", Tone: gauge.Success},
							{From: 28, Label: "High", Tone: gauge.Warning},
						})},
						fact: "29% · High",
					},
					{
						name:      "range-endpoint-cancellation",
						actualVal: 1,
						actual:    gauge.Options{Min: constFloat(-1e17), Max: constFloat(1), Unit: prop.Str("u")},
						paintVal:  1,
						painted:   gauge.Options{Max: constFloat(1), Unit: prop.Str("u")},
						fact:      "1u",
					},
				} {
					t.Run(tc.name, func(t *testing.T) {
						makeHarness := func(v float64, o gauge.Options) *testkit.Harness {
							o.Compact = compact
							return testkit.New(t, func() {
								gauge.Gauge(v, o).Style(s.AlignSelf(s.Start))
							}, testkit.WithSize(480, 240), testkit.WithReduceMotion(reduced))
						}
						actual, painted := makeHarness(tc.actualVal, tc.actual), makeHarness(tc.paintVal, tc.painted)
						actual.Advance(time.Second)
						painted.Advance(time.Second)
						fact := actual.MustAccessByRole(ui.RoleMeter, "")
						if fact.Value != tc.fact {
							t.Fatalf("Gauge fact = %+v; want %q", fact, tc.fact)
						}
						if !bytes.Equal(actual.Image().Pix, painted.Image().Pix) {
							t.Error("settled Gauge paint differs from the exact supplied reading/band")
						}
						assertGaugeSettled(t, actual)
					})
				}
			})
		}
	}
}

func TestGaugeFiniteBoundsAndEqualThresholdStarts(t *testing.T) {
	for _, tc := range []struct {
		name string
		val  float64
		o    gauge.Options
		want string
	}{
		{"overflowing-range", 0, gauge.Options{Min: constFloat(-math.MaxFloat64), Max: constFloat(math.MaxFloat64)}, ""},
		{"nonfinite-bound", 0, gauge.Options{Max: constFloat(math.Inf(1))}, ""},
		{"equal-starts", 36, gauge.Options{Min: constFloat(-20), Max: constFloat(120), Unit: prop.Str("°C"), Thresholds: constThresholds([]gauge.GaugeThreshold{
			{From: 36, Label: "First"},
			{From: math.Inf(-1), Label: "Invalid"},
			{From: 0, Label: "Lower"},
			{From: 36, Label: "Last"},
		})}, "36°C · Last"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Label = prop.Str("Reading")
			h := testkit.New(t, func() { gauge.Gauge(tc.val, tc.o) }, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
			fact, ok := h.AccessByRole(ui.RoleMeter, "Reading")
			if tc.want == "" {
				if ok {
					t.Errorf("invalid Gauge exposes meter: %+v", fact)
				}
				group := h.MustAccessByRole(ui.RoleGroup, "Reading")
				if group.Value == "" {
					t.Errorf("invalid Gauge unavailable state = %+v", group)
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
	makeHarness := func(lo, hi float64, compact bool) *testkit.Harness {
		return testkit.New(t, func() {
			gauge.Gauge(hi, gauge.Options{
				Min: constFloat(lo), Max: constFloat(hi), Decimals: 1, Compact: compact,
				Thresholds: constThresholds([]gauge.GaugeThreshold{
					{From: lo, Label: "Available", Tone: gauge.Success},
					{From: hi, Label: "Full", Tone: gauge.Warning},
				}),
			})
		}, testkit.WithSize(240, 240))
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
				actual := makeHarness(limits.lo, limits.hi, compact)
				ordinary := makeHarness(0, 100, compact)
				for _, step := range []time.Duration{80 * time.Millisecond, 120 * time.Millisecond, time.Second} {
					actual.Advance(step)
					ordinary.Advance(step)
					if !bytes.Equal(actual.Image().Pix, ordinary.Image().Pix) {
						t.Errorf("percent readout or threshold diverges from the ring after advancing %s", step)
					}
				}
				fact := actual.MustAccessByRole(ui.RoleMeter, "")
				if fact.Min != limits.lo || fact.Max != limits.hi || fact.Now != limits.hi || fact.Value != "100.0% · Full" {
					t.Errorf("extreme finite range fact = %+v", fact)
				}
				assertGaugeSettled(t, actual)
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
		{"rounding-tie", 0, 75, 10.5, 0, "u"},
		{"collapsed-fractions", -1e17, 1, 0, -1e17, "u"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.from)
			bands := []gauge.GaugeThreshold{{From: tc.from, Label: "Reached", Tone: gauge.Warning}}
			if tc.from < tc.hi {
				bands = append(bands, gauge.GaugeThreshold{From: tc.hi, Label: "Full", Tone: gauge.Danger})
			}
			h := testkit.New(t, func() {
				gauge.Gauge(value, gauge.Options{
					Min:        constFloat(tc.lo),
					Max:        constFloat(tc.hi),
					Unit:       prop.Str(tc.unit),
					Thresholds: constThresholds(bands),
				})
			}, testkit.WithSize(240, 240))
			h.Advance(time.Second)
			before := bytes.Clone(h.Image().Pix)
			value.Set(tc.next)
			h.Frame()
			if !bytes.Equal(before, h.Image().Pix) {
				t.Error("retarget changed the settled ring, readout or threshold before time advanced")
			}
		})
	}
}

func TestGaugeRangeChangePreservesReading(t *testing.T) {
	for _, limits := range [][2]float64{{0, 200}, {20, 160}} {
		t.Run(fmt.Sprint(limits), func(t *testing.T) {
			bounds := ui.NewSignal([2]float64{0, 100})
			view := func() {
				gauge.Gauge(50.0, gauge.Options{
					Min:        func() float64 { return bounds.Get()[0] },
					Max:        func() float64 { return bounds.Get()[1] },
					Unit:       prop.Str("u"),
					Thresholds: constThresholds([]gauge.GaugeThreshold{{From: 75, Label: "High", Tone: gauge.Danger}}),
				})
			}
			h := testkit.New(t, view, testkit.WithSize(240, 240))
			h.Advance(time.Second)
			bounds.Set(limits)
			h.Frame()
			ref := testkit.New(t, view, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
			for _, step := range []time.Duration{0, 100 * time.Millisecond} {
				h.Advance(step)
				if !bytes.Equal(h.Image().Pix, ref.Image().Pix) || h.MustAccessByRole(ui.RoleMeter, "").Value != "50u" {
					t.Errorf("range change painted a different reading or band at %s", step)
				}
			}
		})
	}
}
