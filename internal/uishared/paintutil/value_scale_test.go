package paintutil

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueScaleModesAndBoundaries(t *testing.T) {
	cases := []struct {
		name         string
		mode         theme.AppearanceMode
		wantFloor    float32
		wantOutline  bool
		wantLegBdr   bool
		checkDarkMin bool
	}{
		{"light", theme.AppearanceLight, 0.24, false, false, false},
		{"dark", theme.AppearanceDark, 0.18, false, true, true},
		{"black", theme.AppearanceBlack, 0.26, true, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.Resolve(tc.mode, false)
			scale := NewValueScale(tok, tok.Native, s.Color{}, tok.Status.Success.Mark)
			if scale.floorWeight != tc.wantFloor {
				t.Fatalf("floorWeight = %v, want %v", scale.floorWeight, tc.wantFloor)
			}
			if scale.ZeroOutline != tc.wantOutline {
				t.Fatalf("ZeroOutline = %t, want %t", scale.ZeroOutline, tc.wantOutline)
			}
			if got := scale.LegendZeroBorder.A > 0; got != tc.wantLegBdr {
				t.Fatalf("LegendZeroBorder visible = %t, want %t", got, tc.wantLegBdr)
			}

			levels := scale.Levels()
			if levels[0] != scale.Base {
				t.Fatalf("level 0 = %v, want base %v", levels[0], scale.Base)
			}
			if levels[4] != scale.accent {
				t.Fatalf("level 4 = %v, want accent %v", levels[4], scale.accent)
			}
			for i := 1; i <= 3; i++ {
				if got, want := levels[i], scale.Value(float32(i)/4); got != want {
					t.Fatalf("level %d = %v, want Value(%v) = %v", i, got, float32(i)/4, want)
				}
			}

			// Nonpositive and NaN inputs return Base; >= 1 and +Inf return Accent.
			for _, v := range []float32{
				0,
				float32(math.Copysign(0, -1)),
				-0.5,
				float32(math.Inf(-1)),
				float32(math.NaN()),
			} {
				if got := scale.Value(v); got != scale.Base {
					t.Fatalf("Value(%v) = %v, want Base %v", v, got, scale.Base)
				}
			}
			for _, v := range []float32{
				1,
				1.5,
				float32(math.Inf(1)),
			} {
				if got := scale.Value(v); got != scale.accent {
					t.Fatalf("Value(%v) = %v, want Accent %v", v, got, scale.accent)
				}
			}

			if tc.checkDarkMin {
				if ratio := theme.ContrastRatio(levels[1], levels[0]); ratio < 1.8 {
					t.Fatalf("%s level 1 contrast against base = %.2f, want >= 1.8", tc.name, ratio)
				}
			}
		})
	}
}

func TestValueScaleShadeDarkensOnBuiltinModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		scale := NewValueScale(tok, tok.Native, s.Color{}, tok.Status.Neutral.Mark)
		top := scale.Value(0.5)
		for _, noShade := range []float32{1, 1.5, float32(math.Inf(1)), float32(math.NaN())} {
			if got := scale.Shade(top, noShade); got != top {
				t.Fatalf("%s Shade(%v) = %v, want %v", mode, noShade, got, top)
			}
		}
		if got, want := scale.Shade(top, -1), scale.Shade(top, 0); got != want {
			t.Fatalf("%s Shade(-1) = %v, want Shade(0) = %v", mode, got, want)
		}
		if got, want := scale.Shade(top, float32(math.Inf(-1))), scale.Shade(top, 0); got != want {
			t.Fatalf("%s Shade(-Inf) = %v, want Shade(0) = %v", mode, got, want)
		}
		side := scale.Shade(top, 0.61)
		if theme.RelativeLuminance(side) >= theme.RelativeLuminance(top) {
			t.Fatalf("%s side luminance %.4f was not darker than top %.4f",
				mode, theme.RelativeLuminance(side), theme.RelativeLuminance(top))
		}
	}
}

func TestValueScaleRespectsExplicitCustomThemePolarityAndFlatness(t *testing.T) {
	// Custom theme 1: Dark=true with bright surfaces must keep dark polarity
	// (floor 0.18, dark empty facet, dark shade target, legend border, no OLED outline)
	// rather than flipping to light based on surface luminance.
	t.Run("dark-flag-with-light-surfaces", func(t *testing.T) {
		custom := *ui.DarkTheme()
		custom.Dark = true
		custom.Background = s.RGB(232, 232, 228)
		custom.Surface = s.RGB(242, 242, 238)
		tok := theme.TokensPtrFor(&custom)
		if tok.Mode != theme.AppearanceDark {
			t.Fatalf("tok.Mode = %q, want %q", tok.Mode, theme.AppearanceDark)
		}
		scale := NewValueScale(tok, &custom, s.Color{}, tok.Status.Neutral.Mark)
		if scale.floorWeight != 0.18 {
			t.Fatalf("floorWeight = %v, want 0.18 for explicit dark theme", scale.floorWeight)
		}
		if scale.ZeroOutline {
			t.Fatal("non-black dark theme unexpectedly enabled ZeroOutline")
		}
		if scale.EmptyFacet != Color(&custom, tok.Border.Subtle) {
			t.Fatalf("EmptyFacet = %v, want Border.Subtle %v", scale.EmptyFacet, Color(&custom, tok.Border.Subtle))
		}
		if scale.shadeTarget != scale.Base || scale.shadeStrength != 0.20 {
			t.Fatalf("shade = (%v, %v), want (Base %v, 0.20)", scale.shadeTarget, scale.shadeStrength, scale.Base)
		}
		if scale.LegendZeroBorder != Color(&custom, tok.Border.Subtle) {
			t.Fatalf("LegendZeroBorder = %v, want Border.Subtle %v", scale.LegendZeroBorder, Color(&custom, tok.Border.Subtle))
		}
	})

	// Custom theme 2: Non-black themes whose Background == Surface must NOT be
	// misclassified as flat OLED surfaces (no spurious zero-level outline or 0.26 floor).
	for _, tc := range []struct {
		name      string
		dark      bool
		bg        s.Color
		wantFloor float32
	}{
		{"light-equal-bg-surface", false, s.RGB(244, 243, 238), 0.24},
		{"dark-equal-bg-surface", true, s.RGB(30, 30, 32), 0.18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var custom ui.Theme
			if tc.dark {
				custom = *ui.DarkTheme()
			} else {
				custom = *ui.LightTheme()
			}
			custom.Background = tc.bg
			custom.Surface = tc.bg
			tok := theme.TokensPtrFor(&custom)
			if tok.Surface.Subtle != tok.Surface.Canvas {
				t.Fatalf("test setup expected Subtle == Canvas, got %v vs %v", tok.Surface.Subtle, tok.Surface.Canvas)
			}
			scale := NewValueScale(tok, &custom, s.Color{}, tok.Status.Success.Mark)
			if scale.ZeroOutline {
				t.Fatalf("%s: non-black theme with Background==Surface must not enable ZeroOutline", tc.name)
			}
			if scale.floorWeight != tc.wantFloor {
				t.Fatalf("%s: floorWeight = %v, want %v", tc.name, scale.floorWeight, tc.wantFloor)
			}
		})
	}
}
