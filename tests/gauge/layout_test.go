package gauge_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestGaugeTextFitsDial(t *testing.T) {
	for _, size := range []float32{80, 144} {
		for _, unit := range []string{"", strings.Repeat("W", 30)} {
			t.Run(fmt.Sprintf("%g/unit=%d", size, len(unit)), func(t *testing.T) {
				label := strings.Repeat("W", 14)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Align(s.Center)).Children(func() {
						gauge.Gauge(100.0, gauge.Options{
							Size: size, Decimals: 2, Unit: prop.Str(unit),
							Thresholds: constThresholds([]gauge.GaugeThreshold{{Label: label}}),
						}).Style(s.AlignSelf(s.Center))
					})
				}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
				m := h.MustAccessByRole(ui.RoleMeter, "")
				if unit == "" {
					unit = "%"
				}
				if m.Value != "100.00"+unit+" · "+label {
					t.Fatalf("incomplete meter text %q", m.Value)
				}
				img := h.Image()
				bg := img.RGBAAt(0, 0)
				var outRead, outLabel bool
				for y := 0; y < img.Bounds().Dy(); y++ {
					for x := 0; x < img.Bounds().Dx(); x++ {
						if (float32(x) < m.Bounds.X || float32(x) >= m.Bounds.X+size) && img.RGBAAt(x, y) != bg {
							if float32(y) < m.Bounds.Y+size {
								outRead = true
							} else {
								outLabel = true
							}
						}
					}
				}
				if outRead || outLabel {
					t.Errorf("paint outside %v: readout=%t caption=%t", m.Bounds, outRead, outLabel)
				}
			})
		}
	}
}

func TestGaugeCompactLocaleWidth(t *testing.T) {
	unit := ui.NewSignal("°C")
	h := testkit.New(t, func() {
		gauge.Gauge(100.0, gauge.Options{
			Compact: true, Decimals: 2, Unit: unit.Get,
			Thresholds: constThresholds([]gauge.GaugeThreshold{{Label: "高温 (High)"}}),
		}).Style(s.AlignSelf(s.Start))
	}, testkit.WithSize(420, 100), testkit.WithReduceMotion(true))
	t.Cleanup(func() { h.SetLocale("") })
	for _, locale := range []string{"zh-Hans", "ja", "zh-Hans"} {
		h.SetLocale(locale)
		h.Frame()
		got := h.MustAccessByRole(ui.RoleMeter, "").Bounds.W
		unit.Set("u")
		h.Frame()
		unit.Set("°C")
		h.Frame()
		if want := h.MustAccessByRole(ui.RoleMeter, "").Bounds.W; got != want {
			t.Errorf("%s width %v, remeasured %v", locale, got, want)
		}
	}
}

func TestGaugeOnlyReachableCaptionsReserveSpace(t *testing.T) {
	for _, compact := range []bool{false, true} {
		t.Run(fmt.Sprint(compact), func(t *testing.T) {
			long := strings.Repeat("W", 14)
			bands := ui.NewSignal(false)
			h := testkit.New(t, func() {
				gauge.Gauge(100.0, gauge.Options{Size: 80, Compact: compact, Thresholds: func() []gauge.GaugeThreshold {
					if !bands.Get() {
						return nil
					}
					return []gauge.GaugeThreshold{
						{From: math.NaN(), Label: long}, {From: 110, Label: long},
						{From: -5, Label: long}, {From: -2, Label: long}, {From: -2, Tone: gauge.Success},
					}
				}}).Style(s.AlignSelf(s.Start))
			}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
			before := h.MustAccessByRole(ui.RoleMeter, "").Bounds
			bands.Set(true)
			h.Frame()
			if got := h.MustAccessByRole(ui.RoleMeter, "").Bounds; got != before {
				t.Errorf("unused captions changed bounds from %v to %v", before, got)
			}
		})
	}
}

func TestGaugeValueUpdateReadsOnce(t *testing.T) {
	for _, compact := range []bool{false, true} {
		t.Run(fmt.Sprint(compact), func(t *testing.T) {
			v := ui.NewSignal(50.0)
			var calls [6]int
			h := testkit.New(t, func() {
				gauge.Gauge(func() float64 { calls[0]++; return v.Get() }, gauge.Options{
					Compact:    compact,
					Min:        func() float64 { calls[1]++; return 0 },
					Max:        func() float64 { calls[2]++; return 100 },
					Unit:       func() string { calls[3]++; return "u" },
					Tone:       func() gauge.Tone { calls[4]++; return gauge.Success },
					Thresholds: func() []gauge.GaugeThreshold { calls[5]++; return []gauge.GaugeThreshold{{From: 55, Label: "High"}} },
				})
			}, testkit.WithSize(300, 240))
			calls = [6]int{}
			v.Set(55)
			h.Frame()
			if got := h.MustAccessByRole(ui.RoleMeter, "").Value; got != "55u · High" {
				t.Errorf("meter value %q", got)
			}
			if calls != [6]int{1} {
				t.Errorf("calls [value min max unit tone thresholds] = %v", calls)
			}
		})
	}
}
