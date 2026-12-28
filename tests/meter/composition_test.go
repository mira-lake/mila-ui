package meter_test

import (
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompositionTrackValidationAndNoInlineLegends(t *testing.T) {
	for _, tc := range []struct {
		total, amount float64
		valid         bool
	}{
		{100, 46.4, true},
		{100, 0, true},
		{-1, 20, false},
		{0, 0, false},
		{10, 20, false},
		{math.NaN(), 1, false},
		{math.Inf(1), 1, false},
		{100, -1, false},
		{100, math.NaN(), false},
		{100, math.Inf(1), false},
		{100, 101, false},
	} {
		tt := testkit.New(t, func() {
			meter.CompositionTrack(
				tc.total,
				[]meter.CompositionPart{{Text: "track legend", Amount: tc.amount, Color: s.Palette.Accent}},
				meter.CompositionOptions{Fallback: prop.Str("invalid track")},
			)
		}, testkit.WithSize(390, 200))
		if tt.HasText("invalid track") == tc.valid {
			t.Fatalf("validation differs: %+v", tc)
		}
		if tt.HasText("track legend") {
			t.Fatal("CompositionTrack rendered inline legend text")
		}
	}
}

func TestCompositionInPlaceSliceMutation(t *testing.T) {
	partsBacking := []meter.CompositionPart{
		{Amount: 30, Color: s.Palette.Accent, Text: "Initial 30%"},
	}
	partsSig := ui.NewSignalFunc(partsBacking, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			meter.CompositionTrack(100.0, partsSig, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	if tt.HasText("Invalid") {
		t.Fatalf("valid initial composition track rendered fallback: %v", tt.Texts())
	}

	// Mutate backing slice in-place and notify without changing slice header.
	partsBacking[0].Amount = 150
	partsSig.Set(partsBacking)
	tt.Frame()

	if !tt.HasText("Invalid") {
		t.Fatalf("in-place composition slice mutation did not propagate to CompositionTrack: %v", tt.Texts())
	}
}

func TestCompositionTrackTypedNilAndConstantClosures(t *testing.T) {
	var (
		nilFloatSig *ui.Signal[float64]
		nilPartsSig *ui.Signal[[]meter.CompositionPart]
		nilPartsFn  func() []meter.CompositionPart
	)
	staticParts := []meter.CompositionPart{{Amount: 50, Color: s.Palette.Accent, Text: "Half"}}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			meter.CompositionTrack(nilFloatSig, nilPartsSig, meter.CompositionOptions{Fallback: prop.Str("Missing total")})
			meter.CompositionTrack(100.0, nilPartsFn, meter.CompositionOptions{Fallback: prop.Str("Fallback")})
			meter.CompositionTrack(
				func() float64 { return 100 },
				func() []meter.CompositionPart { return staticParts },
				meter.CompositionOptions{Fallback: prop.Str("None")},
			)
		})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	if !h.HasText("Missing total") || h.HasText("Fallback") || h.HasText("None") {
		t.Fatalf("unexpected composition fallback: %v", h.Texts())
	}
}

func TestCompositionTrackSymbolicColors(t *testing.T) {
	var track ui.Element
	testkit.AssertMeterThemeSwitch(t, func() {
		track = meter.CompositionTrack(100.0, []meter.CompositionPart{
			{Amount: 40, Color: s.Palette.Accent, Text: "Used 40%"},
			{Amount: 20, Color: s.Palette.Danger, Text: "Error 20%"},
		}, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
	}, func(tt *ui.Tester, stage string, _ *ui.Theme, want s.Color) {
		r := track.Bounds()
		testkit.AssertMeterPixel(t, tt, stage, "CompositionTrack", int(r.X+r.W*.2), int(r.Y+r.H/2), want)
	})
}

func TestCompositionTrackFloatingPointSumTolerance(t *testing.T) {
	tenTenths := make([]meter.CompositionPart, 10)
	for i := range tenTenths {
		tenTenths[i] = meter.CompositionPart{Amount: 0.1, Color: s.RGB(40, 120, 200)}
	}
	for _, tc := range []struct {
		name  string
		total float64
		parts []meter.CompositionPart
		valid bool
	}{
		{
			name:  "0.1+0.2=0.3",
			total: 0.3,
			parts: []meter.CompositionPart{
				{Amount: 0.1, Color: s.RGB(40, 120, 200)},
				{Amount: 0.2, Color: s.RGB(200, 80, 40)},
			},
			valid: true,
		},
		{
			name:  "ten-tenths",
			total: 1.0,
			parts: tenTenths,
			valid: true,
		},
		{
			name:  "true-overflow",
			total: 0.3,
			parts: []meter.CompositionPart{
				{Amount: 0.1, Color: s.RGB(40, 120, 200)},
				{Amount: 0.201, Color: s.RGB(200, 80, 40)},
			},
			valid: false,
		},
		{
			name:  "float-overflow",
			total: math.MaxFloat64,
			parts: []meter.CompositionPart{
				{Amount: math.MaxFloat64, Color: s.RGB(40, 120, 200)},
				{Amount: math.MaxFloat64, Color: s.RGB(200, 80, 40)},
			},
			valid: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				meter.CompositionTrack(tc.total, tc.parts, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
			}, testkit.WithSize(300, 80))
			if h.HasText("Invalid") == tc.valid {
				t.Fatalf("%s: valid=%v, got texts=%v", tc.name, tc.valid, h.Texts())
			}
		})
	}
}

func TestCompositionTrackDynamicUpdatePreservesElements(t *testing.T) {
	red := s.RGB(220, 40, 40)
	blue := s.RGB(40, 100, 220)
	parts := ui.NewSignalFunc([]meter.CompositionPart{
		{Amount: 20, Color: red},
		{Amount: 30, Color: blue},
	}, nil)
	var track ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			track = meter.CompositionTrack(100.0, parts, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(340, 80), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	before := h.Stats()
	parts.Set([]meter.CompositionPart{
		{Amount: 60, Color: red},
		{Amount: 20, Color: blue},
	})
	h.Frame()
	after := h.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("numeric update rebuilt/measured CompositionTrack: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}
	b := track.Bounds()
	px := h.Image().RGBAAt(int(b.X+b.W*.50), int(b.Y+b.H/2))
	if meterColorDist(px, red) > 4 {
		t.Fatalf("updated segment color missing at 50%%: got %v want %v", px, red)
	}

	// Publishing an identical new slice should not repaint or rebuild.
	beforeSame := h.Stats()
	parts.Set([]meter.CompositionPart{
		{Amount: 60, Color: red},
		{Amount: 20, Color: blue},
	})
	h.Frame()
	afterSame := h.Stats()
	if afterSame.Made != beforeSame.Made || afterSame.Painted != beforeSame.Painted {
		t.Fatalf("identical slice update caused extra work: made=%d painted=%d", afterSame.Made-beforeSame.Made, afterSame.Painted-beforeSame.Painted)
	}
}

func BenchmarkCompositionTrackDynamicUpdate(b *testing.B) {
	mk := func(shift float64) []meter.CompositionPart {
		out := make([]meter.CompositionPart, 8)
		for i := range out {
			out[i] = meter.CompositionPart{
				Amount: 8 + float64(i%3) + shift*0.1,
				Color:  s.RGB(uint8(30+i*25), uint8(80+i*15), 180),
			}
		}
		return out
	}
	parts := ui.NewSignalFunc(mk(0), nil)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.CompositionTrack(100.0, parts, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(400, 80), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	var i int
	for b.Loop() {
		parts.Set(mk(float64(i % 10)))
		h.Frame()
		i++
	}
}

func TestCompositionTransparentPartUsesPalette(t *testing.T) {
	var track ui.Element
	red := s.RGB(220, 40, 40)
	h := testkit.New(t, func() {
		track = meter.CompositionTrack(10.0, []meter.CompositionPart{
			{Amount: 4, Color: s.LightDark(s.RGBA(50, 80, 90, 0), red)},
		}, meter.CompositionOptions{})
	}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		h.SetMode(mode)
		h.SettleFrames(2)
		want := red
		if mode == theme.AppearanceLight {
			want = meter.UsageColor(theme.Resolve(mode, false), 0)
		}
		b := track.Bounds()
		testkit.AssertMeterPixel(t, h.Tester, string(mode), "CompositionTrack", int(b.X+b.W*.2), int(b.Y+b.H/2), want)
	}
}

func TestCompositionTrackReleasesReplacedLegendText(t *testing.T) {
	makeInitial := func() ([]meter.CompositionPart, weak.Pointer[byte]) {
		backing := strings.Repeat("legend-payload-", 4096)
		slice := backing[:12]
		return []meter.CompositionPart{
			{Text: slice, Amount: 50, Color: s.RGB(40, 120, 200)},
		}, weak.Make(unsafe.StringData(backing))
	}
	initParts, weakBacking := makeInitial()
	partsSig := ui.NewSignalFunc(initParts, nil)
	initParts = nil

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			meter.CompositionTrack(100.0, partsSig, meter.CompositionOptions{Fallback: prop.Str("Invalid")})
		})
	}, testkit.WithSize(340, 80), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Replace with geometrically identical part carrying a short independent Text.
	partsSig.Set([]meter.CompositionPart{
		{Text: strings.Clone("short"), Amount: 50, Color: s.RGB(40, 120, 200)},
	})
	h.Frame()

	testkit.WaitUntil(t, nil, 500*time.Millisecond, func() bool {
		runtime.GC()
		return weakBacking.Value() == nil
	})
}
