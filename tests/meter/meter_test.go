package meter_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUsageColorForAppearance(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts theme.AppearanceOptions
	}{
		{"Light", theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{"Dark", theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{"OLED", theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{"HighContrastLight", theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}},
		{"HighContrastDark", theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}},
		{"HighContrastOLED", theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := theme.NewAppearance(tc.opts)
			tok := a.TokensPtr()
			accent := tok.Accent
			want := [...]s.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
			for index, color := range want {
				for _, i := range []int{index, index + len(want)} {
					if got := meter.UsageColor(tok, i); got != color {
						t.Errorf("UsageColor slot %d = %v, want %v", i, got, color)
					}
					if tc.name == "Light" && meter.UsageColor(nil, i) != color {
						t.Errorf("nil tokens Light slot %d = %v, want %v", i, meter.UsageColor(nil, i), color)
					}
				}
			}
			if got := meter.UsageColor(tok, -1); got != want[0] {
				t.Errorf("negative slot = %v, want %v", got, want[0])
			}
		})
	}
}

func TestUsageMeterKnownUnknownAndOverage(t *testing.T) {
	for _, tc := range []struct {
		name        string
		used, limit float64
		unknown     bool
		want        string
	}{
		{"zero", 0, 20, false, "0.0%"},
		{"ordinary", 12.4, 20, false, "62.0%"},
		{"near", 18.6, 20, false, "接近额度上限"},
		{"over", 24, 20, false, "120.0%"},
		{"unknown", 0, 20, true, "用量未知"},
		{"bad-limit", 10, 0, false, "用量未知"},
		{"negative", -1, 20, false, "用量未知"},
		{"nan", math.NaN(), 20, false, "用量未知"},
		{"infinite", 10, math.Inf(1), false, "用量未知"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				meter.UsageMeter(tc.used, tc.limit, meter.UsageMeterOptions{
					Label:   prop.Str("Storage"),
					Unit:    prop.Str("GB"),
					Unknown: prop.Flag(tc.unknown),
				})
			}, testkit.WithSize(320, 250), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			if !tt.HasText(tc.want) {
				t.Fatalf("missing %q", tc.want)
			}
			if tc.name == "over" && !tt.HasText("超出额度 4.0 GB") {
				t.Fatal("overage was hidden")
			}
		})
	}
}

func TestUsageMeterUnknownRailDiffersFromKnownZero(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		skin := theme.Theme(dark)
		unknownSig := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				meter.UsageMeter(0.0, 20.0, meter.UsageMeterOptions{
					Label:   prop.Str("Storage"),
					Unknown: unknownSig.Get,
				})
			})
		}, testkit.WithSize(230, 120), testkit.WithMode(mode))
		tt := h.Tester
		label, ok := tt.Find("用量未知")
		if !ok {
			t.Fatal("missing unknown reading")
		}
		if _, ok := tt.AccessByRole(ui.RoleMeter, ""); ok {
			t.Fatal("unknown observation acquired a numeric range")
		}
		top := int(label.Y + label.H + theme.SpaceControl)
		unknown := tt.Image()
		background := unknown.RGBAAt(0, 0)
		var dashes, gaps int
		for x := 22; x < 200; x++ {
			if unknown.RGBAAt(x, top) == background {
				gaps++
			} else {
				dashes++
			}
		}
		if dashes == 0 || gaps == 0 || unknown.RGBAAt(100, top+int(theme.CapacityTrackHeight)/2) != background {
			t.Fatalf("dark=%t: unavailable rail needs a dashed edge and empty center (dashes=%d gaps=%d)", dark, dashes, gaps)
		}
		unknownSig.Set(false)
		tt.Frame()
		rail, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 0.0% · 剩余 20.0")
		if !ok {
			t.Fatal("known zero lost its numeric range")
		}
		px := tt.Image().RGBAAt(100, int(rail.Bounds.Y+rail.Bounds.H/2))
		if px.R != skin.Border.R || px.G != skin.Border.G || px.B != skin.Border.B {
			t.Fatalf("dark=%t: known zero should retain its continuous remaining rail, got %v", dark, px)
		}
	}
}

func TestUsageMeterBreakdownMismatchFallback(t *testing.T) {
	parts := ui.NewSignalFunc([]meter.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4},
		{ID: "cache", Label: "Cache", Value: 2},
	}, nil)
	compact := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.DynamicOn(compact.Get, func(isCompact bool) {
			meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
				Label:    prop.Str("Storage"),
				Unit:     prop.Str("GB"),
				Segments: parts.Get,
				Compact:  isCompact,
			})
		})
	}, testkit.WithSize(320, 350), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if tt.HasText("分类合计与总用量不一致") || !tt.HasText("Documents") {
		t.Fatal("valid breakdown rejected")
	}
	parts.Set([]meter.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4},
		{ID: "cache", Label: "Cache", Value: 3},
	})
	tt.Frame()
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("60.0%") || !tt.HasText("3.0 GB") {
		t.Fatal("mismatch hid actual amounts or fabricated a new total")
	}
	parts.Set([]meter.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4},
		{ID: "cache", Label: "Cache", Value: math.NaN()},
	})
	tt.Frame()
	if !tt.HasText("用量未知") || !tt.HasText("60.0%") {
		t.Fatal("invalid part corrupted total")
	}
	compact.Set(true)
	tt.Frame()
	if tt.HasText("Documents") {
		t.Fatal("compact meter retained legends")
	}
}

func TestUsageMeterTrackGeometryAndNativeRange(t *testing.T) {
	segs := []meter.UsageSegment{
		{ID: "a", Label: "Long category label with wrapping", Value: 4, Color: meter.UsageColor(nil, 0)},
		{ID: "b", Label: "Other", Value: 2, Color: meter.UsageColor(nil, 1)},
	}
	for _, width := range []int{210, 390} {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(float32(width)), s.Padding(12)).Children(func() {
				meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
					Label:    prop.Str("Storage"),
					Unit:     prop.Str("GB"),
					Segments: func() []meter.UsageSegment { return segs },
				})
			})
		}, testkit.WithSize(700, 500), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
		if !ok {
			t.Fatal("missing native meter metadata")
		}
		b := node.Bounds
		if b.X < 12 || b.X+b.W > float32(width)-11 || b.W <= 0 {
			t.Fatalf("meter escapes actual parent: %+v", b)
		}
		img := tt.Image()
		for _, sample := range []struct {
			x     float32
			color s.Color
		}{{.2, meter.UsageColor(nil, 0)}, {.5, meter.UsageColor(nil, 1)}, {.8, theme.Theme(false).Border}} {
			r, g, bl, _ := img.At(int(b.X+b.W*sample.x), int(b.Y+b.H/2)).RGBA()
			if uint8(r>>8) != sample.color.R || uint8(g>>8) != sample.color.G || uint8(bl>>8) != sample.color.B {
				t.Fatalf("capacity fraction rendered incorrectly at %.1f: %x %x %x", sample.x, r, g, bl)
			}
		}
	}
}

func TestUsageMeterFloatingPointBreakdownAtLimit(t *testing.T) {
	segs := []meter.UsageSegment{{ID: "a", Value: .1}, {ID: "b", Value: .2}}
	h := testkit.New(t, func() {
		meter.UsageMeter(.3, .3, meter.UsageMeterOptions{
			Segments: func() []meter.UsageSegment { return segs },
		})
	}, testkit.WithSize(320, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if tt.HasText("用量未知") || tt.HasText("分类合计与总用量不一致") || !tt.HasText("100.0%") {
		t.Fatal("floating point sum hid a known at-limit track")
	}
}

func TestUsageMeterZeroDoesNotAcceptTinyNonzeroComposition(t *testing.T) {
	segs := []meter.UsageSegment{{ID: "a", Value: 1e-10}}
	h := testkit.New(t, func() {
		meter.UsageMeter(0.0, 1e-12, meter.UsageMeterOptions{
			Segments: func() []meter.UsageSegment { return segs },
		})
	}, testkit.WithSize(320, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("0.0%") {
		t.Fatal("tiny nonzero composition fabricated a full bar for zero usage")
	}
}

func TestUsageMeterTransparentAndLightDarkSegmentColorFallback(t *testing.T) {
	red := s.RGB(220, 40, 40)
	cases := []struct {
		name      string
		color     s.Color
		darkIsRed bool
	}{
		{"transparent", s.Transparent, false},
		{"rgba-zero-alpha", s.RGBA(244, 55, 80, 0), false},
		{"lightdark-transparent-light", s.LightDark(s.Transparent, red), true},
		{"lightdark-rgba-zero-light", s.LightDark(s.RGBA(244, 55, 80, 0), red), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			segs := []meter.UsageSegment{
				{ID: "a", Label: "Alpha", Value: 6, Color: tc.color},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(8)).Children(func() {
					meter.UsageMeter(6.0, 10.0, meter.UsageMeterOptions{
						Label:    prop.Str("Storage"),
						Segments: func() []meter.UsageSegment { return segs },
					})
				})
			}, testkit.WithSize(340, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			for _, step := range []struct {
				stage     string
				mode      theme.AppearanceMode
				expectRed bool
			}{
				{"light", theme.AppearanceLight, false},
				{"dark", theme.AppearanceDark, tc.darkIsRed},
			} {
				h.SetMode(step.mode)
				h.SettleFrames(3)
				tok := theme.Resolve(step.mode, false)
				want := meter.UsageColor(tok, 0)
				if step.expectRed {
					want = red
				}
				rail := h.MustAccessByRole(ui.RoleMeter, "")
				midY := int(rail.Bounds.Y + rail.Bounds.H/2)
				obsPx := h.Image().RGBAAt(int(rail.Bounds.X+rail.Bounds.W*.25), midY)
				freePx := h.Image().RGBAAt(int(rail.Bounds.X+rail.Bounds.W*.85), midY)
				if obsPx == freePx {
					t.Fatalf("%s: UsageMeter segment vanished into free rail (%v)", step.stage, obsPx)
				}
				if meterColorDist(obsPx, want) > 4 {
					t.Fatalf("%s: UsageMeter segment pixel = %v, want %v", step.stage, obsPx, want)
				}
				leg := h.MustAccessByRole(ui.RoleToggleButton, "Alpha, 6.0")
				if !h.AreaHasColor(leg.Bounds, want, 6) {
					t.Fatalf("%s: UsageMeter legend swatch missing expected color %v", step.stage, want)
				}
			}
		})
	}
}
