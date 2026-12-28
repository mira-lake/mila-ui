package gauge_test

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func gaugeScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func drainGaugePacer(h *testkit.Harness) {
	if h.Timers() > 0 {
		h.Advance(40 * time.Millisecond)
	}
}

func assertGaugeSettled(t *testing.T, h *testkit.Harness) {
	t.Helper()
	drainGaugePacer(h)
	snap := bytes.Clone(h.Image().Pix)
	h.AssertBudget("gauge idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(time.Second)
	})
	if gaugeScheduled(h) || !bytes.Equal(snap, h.Image().Pix) {
		t.Fatalf("settled gauge kept scheduling or mutating pixels: scheduled=%v changed=%v", gaugeScheduled(h), !bytes.Equal(snap, h.Image().Pix))
	}
}

func constFloat(v float64) func() float64 {
	return func() float64 { return v }
}

func constThresholds(ts []gauge.GaugeThreshold) func() []gauge.GaugeThreshold {
	return func() []gauge.GaugeThreshold { return ts }
}

func constTone(t gauge.Tone) func() gauge.Tone {
	return func() gauge.Tone { return t }
}

func TestGaugePaintOnlyRetargetAndSettled(t *testing.T) {
	value := ui.NewSignal(67.0)
	h := testkit.New(t, func() {
		gauge.Gauge(value, gauge.Options{
			Label: prop.Str("Usage"),
			Thresholds: constThresholds([]gauge.GaugeThreshold{
				{From: 0, Label: "Normal"},
				{From: 70, Label: "High", Tone: gauge.Warning},
			}),
		})
	}, testkit.WithSize(240, 240))

	a := h.MustAccessByRole(ui.RoleMeter, "Usage")
	if a.Value != "67% · Normal" || a.Focusable {
		t.Fatalf("incorrect meter fact: %+v", a)
	}
	pixels := bytes.Clone(h.Image().Pix)
	h.AssertBudget("gauge paint-only motion", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(150 * time.Millisecond)
	})
	if bytes.Equal(pixels, h.Image().Pix) {
		t.Fatal("animation should change pixels without rebuilding")
	}

	value.Set(95)
	h.Frame()
	a = h.MustAccessByRole(ui.RoleMeter, "Usage")
	if a.Value != "95% · High" {
		t.Fatalf("accessible reading must expose current host fact: %+v", a)
	}
	h.Advance(120 * time.Millisecond)
	value.Set(20)
	h.Frame()
	h.Advance(time.Second)
	assertGaugeSettled(t, h)
	if value.Peek() != 20 {
		t.Fatalf("gauge mutated host value: %v", value.Peek())
	}
}

func TestGaugeInvalidUnknownAndZero(t *testing.T) {
	cases := []struct {
		name  string
		val   float64
		o     gauge.Options
		want  string
		known bool
	}{
		{"zero", 0, gauge.Options{}, "0%", true},
		{"clamp", 150, gauge.Options{}, "100%", true},
		{"units", 36, gauge.Options{Min: constFloat(-20), Max: constFloat(120), Unit: prop.Str("°C"), Decimals: 1}, "36.0°C", true},
		{"nan", math.NaN(), gauge.Options{}, "", false},
		{"infinity", math.Inf(1), gauge.Options{}, "", false},
		{"bounds", 0, gauge.Options{Min: constFloat(5), Max: constFloat(5)}, "", false},
		{"reverse", 0, gauge.Options{Min: constFloat(20), Max: constFloat(10)}, "", false},
		{"unknown", 0, gauge.Options{Unknown: prop.True}, "", false},
		{"negative-size", 50, gauge.Options{Size: -20}, "50%", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Label = prop.Str("Reading")
			h := testkit.New(t, func() { gauge.Gauge(tc.val, tc.o) }, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
			a, ok := h.AccessByRole(ui.RoleMeter, "Reading")
			if tc.known {
				if !ok || a.Value != tc.want {
					t.Fatalf("wrong reading: %+v", a)
				}
			} else {
				if ok {
					t.Fatal("unavailable data must not claim a numerical meter")
				}
				a = h.MustAccessByRole(ui.RoleGroup, "Reading")
				if a.Value == "" {
					t.Fatal("unavailable reading needs a named state")
				}
			}
			assertGaugeSettled(t, h)
		})
	}
}

func TestGaugeCompactStableBoundsAndIndependentWindows(t *testing.T) {
	valueA := ui.NewSignal(0.0)
	valueB := ui.NewSignal(100.0)

	a := testkit.New(t, func() {
		gauge.Gauge(valueA, gauge.Options{Label: prop.Str("Context"), Compact: true, Decimals: 1})
	}, testkit.WithSize(390, 80), testkit.WithReduceMotion(true))
	r := a.MustAccessNamed("Context")
	a.AssertBudget("compact value change keeps bounds", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		valueA.Set(100)
		a.Frame()
	})
	next := a.MustAccessNamed("Context")
	if r.Bounds.W != next.Bounds.W || r.Bounds.H != next.Bounds.H || next.Value != "100.0%" {
		t.Fatalf("compact reading shifted layout: %+v -> %+v", r.Bounds, next.Bounds)
	}

	b := testkit.New(t, func() {
		gauge.Gauge(valueB, gauge.Options{Label: prop.Str("Context"), Compact: true, Decimals: 1})
	}, testkit.WithSize(390, 80), testkit.WithReduceMotion(true))
	valueA.Set(25)
	a.Frame()
	aa := a.MustAccessNamed("Context")
	bb := b.MustAccessNamed("Context")
	if !strings.HasPrefix(aa.Value, "25.0") || bb.Value != "100.0%" {
		t.Fatalf("window state leaked: a=%q b=%q", aa.Value, bb.Value)
	}
}

func TestGaugeFullReadingCoversTrack(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, compact := range []bool{false, true} {
		t.Run(fmt.Sprintf("compact=%t", compact), func(t *testing.T) {
			value := ui.NewSignal(0.0)
			h := testkit.New(t, func() {
				gauge.Gauge(value, gauge.Options{Compact: compact})
			}, testkit.WithSize(240, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			trackPixels := func() int {
				n := 0
				p := h.Image().Pix
				for i := 0; i < len(p); i += 4 {
					if p[i] == tok.Border.Base.R && p[i+1] == tok.Border.Base.G && p[i+2] == tok.Border.Base.B {
						n++
					}
				}
				return n
			}
			if trackPixels() < 5 {
				t.Fatal("empty ring has no visible track")
			}
			value.Set(100)
			h.Frame()
			if n := trackPixels(); n != 0 {
				t.Fatalf("full ring left %d track pixels exposed", n)
			}
		})
	}
}

func TestGaugeSystemReducedMotionAndDisabledStopAnimation(t *testing.T) {
	value := ui.NewSignal(67.0)
	h := testkit.New(t, func() {
		gauge.Gauge(value, gauge.Options{Label: prop.Str("Usage")})
	}, testkit.WithSize(240, 240))
	h.Advance(80 * time.Millisecond)
	h.SetReduceMotion(true)
	h.Frame()
	assertGaugeSettled(t, h)

	value.Set(100)
	h.Frame()
	assertGaugeSettled(t, h)

	// Ancestor disabled freezes motion without scheduling frames.
	disabled := ui.NewSignal(false)
	val2 := ui.NewSignal(67.0)
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Height(240)).Disabled(disabled).Children(func() {
			gauge.Gauge(val2, gauge.Options{Label: prop.Str("Usage")})
		})
	}, testkit.WithSize(240, 240))
	h2.Advance(80 * time.Millisecond)
	disabled.Set(true)
	h2.Frame()
	assertGaugeSettled(t, h2)
	val2.Set(30)
	h2.Frame()
	assertGaugeSettled(t, h2)
}

func TestGaugeAppearancesLiveThemeSwitchAndScopedTokens(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				h := testkit.New(t, func() {
					gauge.Gauge(75.0, gauge.Options{
						Label:  prop.Str("Load"),
						Detail: prop.Str("Last 5m"),
						Tone:   constTone(gauge.Accent),
					})
				}, testkit.WithSize(240, 240), testkit.WithMode(mode), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))
				h.MustAccessByRole(ui.RoleMeter, "Load")
				assertGaugeSettled(t, h)
			})
		}
	}

	darkTok := theme.Resolve(theme.AppearanceDark, false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(12), s.Padding(8)).Children(func() {
			gauge.Gauge(60.0, gauge.Options{Label: prop.Str("Root"), Size: 100})
			theme.WithTokens(ui.NewSignal(darkTok), func() {
				gauge.Gauge(60.0, gauge.Options{Label: prop.Str("Scoped"), Size: 100})
			})
		})
	}, testkit.WithSize(260, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	before := bytes.Clone(h.Image().Pix)
	h.SetMode(theme.AppearanceBlack)
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("live theme switch did not repaint gauge")
	}

	// Dynamic native ui.Themed(signal) Light -> Dark updates gauge colors live.
	subTheme := ui.NewSignal(ui.LightTheme())
	hThemed := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Padding(8)).Children(func() {
			gauge.Gauge(0.0, gauge.Options{Label: prop.Str("Sub"), Size: 100})
		})
	}, testkit.WithSize(140, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	lightPix := bytes.Clone(hThemed.Image().Pix)
	subTheme.Set(ui.DarkTheme())
	hThemed.Frame()
	hThemed.Frame()
	if bytes.Equal(lightPix, hThemed.Image().Pix) {
		t.Fatal("dynamic ui.Themed Light -> Dark did not update gauge paint")
	}
	darkSubTok := theme.TokensFor(ui.DarkTheme())
	foundDarkTrack := false
	px := hThemed.Image().Pix
	for i := 0; i < len(px); i += 4 {
		if px[i] == darkSubTok.Border.Base.R && px[i+1] == darkSubTok.Border.Base.G && px[i+2] == darkSubTok.Border.Base.B {
			foundDarkTrack = true
			break
		}
	}
	if !foundDarkTrack {
		t.Fatalf("dynamic ui.Themed dark track %v not painted", darkSubTok.Border.Base)
	}
}

func TestGaugeMeterToGroupClearsRangeAndBoundaryLayoutWidths(t *testing.T) {
	// 1. Meter -> Group clears stale Min/Max/Now to match a freshly mounted empty Group.
	fresh := testkit.New(t, func() {
		gauge.Gauge(0.0, gauge.Options{Label: prop.Str("Reading"), Unknown: prop.True})
	}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
	wantEmpty := fresh.MustAccessByRole(ui.RoleGroup, "Reading")

	val := ui.NewSignal(42.0)
	h := testkit.New(t, func() {
		gauge.Gauge(val, gauge.Options{Label: prop.Str("Reading"), Min: constFloat(10), Max: constFloat(90)})
	}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
	meter := h.MustAccessByRole(ui.RoleMeter, "Reading")
	if meter.Min != 10 || meter.Max != 90 || meter.Now != 42 {
		t.Fatalf("initial meter range = (%v, %v, %v)", meter.Min, meter.Max, meter.Now)
	}
	val.Set(math.NaN())
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleMeter, "Reading"); ok {
		t.Fatal("NaN reading retained RoleMeter")
	}
	gotEmpty := h.MustAccessByRole(ui.RoleGroup, "Reading")
	if gotEmpty.Min != wantEmpty.Min || gotEmpty.Max != wantEmpty.Max || gotEmpty.Now != wantEmpty.Now {
		t.Fatalf("meter->group retained stale range: got (%v, %v, %v), want (%v, %v, %v)",
			gotEmpty.Min, gotEmpty.Max, gotEmpty.Now, wantEmpty.Min, wantEmpty.Max, wantEmpty.Now)
	}

	// 2. Negative finite Size clamps to 80 DIP (zero/NaN/Inf default to 144 DIP).
	hNeg := testkit.New(t, func() {
		gauge.Gauge(50.0, gauge.Options{Label: prop.Str("Small"), Size: -20}).Style(s.AlignSelf(s.Start))
	}, testkit.WithSize(240, 240), testkit.WithReduceMotion(true))
	if b := hNeg.MustAccessByRole(ui.RoleMeter, "Small").Bounds; b.W != 80 {
		t.Fatalf("negative finite Size width = %v, want 80", b.W)
	}

	// 3. Compact gauge with finite bounds + Value=NaN reserves >= 100 DIP while
	// ordinary finite value updates keep Measured == 0.
	cVal := ui.NewSignal(10.0)
	hCompact := testkit.New(t, func() {
		gauge.Gauge(cVal, gauge.Options{
			Label:   prop.Str("Compact"),
			Min:     constFloat(0),
			Max:     constFloat(100),
			Compact: true,
		}).Style(s.AlignSelf(s.Start))
	}, testkit.WithSize(300, 80), testkit.WithReduceMotion(true))

	hCompact.AssertBudget("compact finite value update zero measure", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		cVal.Set(75.0)
		hCompact.Frame()
	})
	cVal.Set(math.NaN())
	hCompact.Frame()
	if b := hCompact.MustAccessByRole(ui.RoleGroup, "Compact").Bounds; b.W < 100 {
		t.Fatalf("compact NaN with finite bounds width = %v, want >= 100", b.W)
	}
}

func TestGaugeNegativeZeroAndCompactRTLAndReenableMotion(t *testing.T) {
	t.Run("negative zero formats cleanly", func(t *testing.T) {
		val := ui.NewSignal(math.Copysign(0, -1))
		h := testkit.New(t, func() {
			gauge.Gauge(val, gauge.Options{
				Label: prop.Str("Temp"),
				Min:   constFloat(-10),
				Max:   constFloat(10),
				Unit:  prop.Str("°C"),
			})
		}, testkit.WithSize(200, 200), testkit.WithReduceMotion(true))
		a := h.MustAccessByRole(ui.RoleMeter, "Temp")
		if a.Value != "0°C" {
			t.Fatalf("negative zero meter value = %q, want %q", a.Value, "0°C")
		}
	})

	t.Run("compact RTL mirrors dial to right edge", func(t *testing.T) {
		val := ui.NewSignal(100.0)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12), s.Align(s.Start)).Children(func() {
				gauge.Gauge(val, gauge.Options{
					Label:   prop.Str("Load"),
					Compact: true,
					Tone:    func() gauge.Tone { return gauge.Success },
				})
			})
		}, testkit.WithSize(300, 60), testkit.WithReduceMotion(true), testkit.WithMode(theme.AppearanceLight))

		tok := h.Tokens().Peek()
		mLTR := h.MustAccessByRole(ui.RoleMeter, "Load")
		leftDialLTR := ui.Rect{X: mLTR.Bounds.X, Y: mLTR.Bounds.Y + 2, W: 18, H: 20}
		rightDialLTR := ui.Rect{X: mLTR.Bounds.X + mLTR.Bounds.W - 18, Y: mLTR.Bounds.Y + 2, W: 18, H: 20}
		if !h.AreaHasColor(leftDialLTR, tok.Status.Success.Mark, 18) || h.AreaHasColor(rightDialLTR, tok.Status.Success.Mark, 18) {
			t.Fatalf("LTR compact gauge dial not exclusively on left edge: meter=%+v", mLTR.Bounds)
		}

		h.SetDirection(ui.RightToLeft)
		h.Frame()

		m := h.MustAccessByRole(ui.RoleMeter, "Load")
		// In RTL compact mode, the ring sits at the right end (X+W-9), not left (X+9).
		leftDialRTL := ui.Rect{X: m.Bounds.X, Y: m.Bounds.Y + 2, W: 18, H: 20}
		rightDialRTL := ui.Rect{X: m.Bounds.X + m.Bounds.W - 18, Y: m.Bounds.Y + 2, W: 18, H: 20}
		if !h.AreaHasColor(rightDialRTL, tok.Status.Success.Mark, 18) || h.AreaHasColor(leftDialRTL, tok.Status.Success.Mark, 18) {
			t.Fatalf("RTL compact gauge did not mirror ring to right edge: left=%+v right=%+v meter=%+v", leftDialRTL, rightDialRTL, m.Bounds)
		}
	})

	t.Run("local subtree RTL mirrors compact dial inside LTR window", func(t *testing.T) {
		val := ui.NewSignal(100.0)
		h := testkit.New(t, func() {
			ui.Row().Direction(ui.RightToLeft).Style(s.Padding(12), s.Align(s.Start)).Children(func() {
				gauge.Gauge(val, gauge.Options{
					Label:   prop.Str("Load"),
					Compact: true,
					Tone:    func() gauge.Tone { return gauge.Success },
				})
			})
		}, testkit.WithSize(300, 60), testkit.WithReduceMotion(true), testkit.WithMode(theme.AppearanceLight))

		tok := h.Tokens().Peek()
		m := h.MustAccessByRole(ui.RoleMeter, "Load")
		leftDial := ui.Rect{X: m.Bounds.X, Y: m.Bounds.Y + 2, W: 18, H: 20}
		rightDial := ui.Rect{X: m.Bounds.X + m.Bounds.W - 18, Y: m.Bounds.Y + 2, W: 18, H: 20}
		if !h.AreaHasColor(rightDial, tok.Status.Success.Mark, 18) || h.AreaHasColor(leftDial, tok.Status.Success.Mark, 18) {
			t.Fatalf("local RTL compact gauge did not mirror ring to right edge in LTR window: left=%+v right=%+v meter=%+v", leftDial, rightDial, m.Bounds)
		}
	})

	t.Run("same-frame reenable with value update animates instead of jumping", func(t *testing.T) {
		disabled := ui.NewSignal(true)
		val := ui.NewSignal(10.0)
		h := testkit.New(t, func() {
			ui.Box().Disabled(disabled).Children(func() {
				gauge.Gauge(val, gauge.Options{
					Label: prop.Str("CPU"),
				})
			})
		}, testkit.WithSize(200, 200))
		h.Frame()
		// Re-enable and change value in the same turn before the next paint.
		disabled.Set(false)
		val.Set(90.0)
		h.Frame()
		if !gaugeScheduled(h) {
			t.Fatal("same-frame re-enable with value change jumped instead of animating")
		}
	})
}

func TestAsyncGauge(t *testing.T) {
	var src *ui.AsyncSource[float64]
	h := testkit.New(t, func() {
		value, supply := ui.NewAsyncSource[float64]()
		src = supply
		gauge.Gauge(value, gauge.Options{})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	src.Resolve(75)
	h.Frame()
	h.Frame()
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(0)
	h.Frame()
	src.Resolve(75)
	h.Frame()
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first value differs from subsequent value")
	}
}

func TestAsyncGaugeTone(t *testing.T) {
	var src *ui.AsyncSource[gauge.Tone]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[gauge.Tone]()
		src = supply
		gauge.Gauge(75, gauge.Options{Label: prop.Str("Load"), Tone: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	src.Resolve(gauge.Danger)
	h.Frame()
	if meter := h.MustAccessByRole(ui.RoleMeter, "Load"); meter.Value != "75%" || meter.Min != 0 || meter.Max != 100 || meter.Now != 75 {
		t.Fatalf("first accessible reading = %+v", meter)
	}
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(gauge.Success)
	h.Frame()
	src.Resolve(gauge.Danger)
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first tone differs")
	}
}
