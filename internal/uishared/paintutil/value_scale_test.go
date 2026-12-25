package paintutil

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueScaleModesAndMonotonicity(t *testing.T) {
	cases := []struct {
		name     string
		mode     theme.AppearanceMode
		wantDark bool
		wantFlat bool
	}{
		{"light", theme.AppearanceLight, false, false},
		{"dark", theme.AppearanceDark, true, false},
		{"black", theme.AppearanceBlack, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.Resolve(tc.mode, false)
			scale := NewValueScale(tok.Native, tok.Surface.Subtle, tok.Surface.Canvas, s.Color{}, tok.Status.Success.Mark)
			if scale.IsDarkBase() != tc.wantDark {
				t.Fatalf("IsDarkBase() = %t, want %t", scale.IsDarkBase(), tc.wantDark)
			}
			if scale.FlatBase() != tc.wantFlat {
				t.Fatalf("FlatBase() = %t, want %t", scale.FlatBase(), tc.wantFlat)
			}

			levels := scale.Levels()
			if levels[0] != scale.Base {
				t.Fatalf("level 0 = %v, want base %v", levels[0], scale.Base)
			}
			if levels[4] != scale.Accent {
				t.Fatalf("level 4 = %v, want accent %v", levels[4], scale.Accent)
			}
			for i := 1; i <= 3; i++ {
				if got, want := levels[i], scale.Value(float32(i)/4); got != want {
					t.Fatalf("level %d = %v, want Value(%v) = %v", i, got, float32(i)/4, want)
				}
			}
			if got := scale.Value(0); got != scale.Base {
				t.Fatalf("Value(0) = %v, want %v", got, scale.Base)
			}
			if got := scale.Value(-0.5); got != scale.Base {
				t.Fatalf("Value(-0.5) = %v, want %v", got, scale.Base)
			}
			if got := scale.Value(float32(math.NaN())); got != scale.Base {
				t.Fatalf("Value(NaN) = %v, want %v", got, scale.Base)
			}
			if got := scale.Value(1.5); got != scale.Accent {
				t.Fatalf("Value(1.5) = %v, want %v", got, scale.Accent)
			}
			if tc.wantDark {
				if ratio := theme.ContrastRatio(levels[1], levels[0]); ratio < 1.8 {
					t.Fatalf("%s level 1 contrast against base = %.2f, want >= 1.8", tc.name, ratio)
				}
			}
		})
	}
}

func TestValueScaleShadeDarkensOnLightAndDarkBases(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		scale := NewValueScale(tok.Native, tok.Surface.Subtle, tok.Surface.Canvas, s.Color{}, tok.Status.Neutral.Mark)
		top := scale.Value(0.5)
		if got := scale.Shade(top, tok.Border.Strong, 1); got != top {
			t.Fatalf("%s Shade(1) = %v, want %v", mode, got, top)
		}
		if got := scale.Shade(top, tok.Border.Strong, float32(math.NaN())); got != top {
			t.Fatalf("%s Shade(NaN) = %v, want %v", mode, got, top)
		}
		side := scale.Shade(top, tok.Border.Strong, 0.61)
		if theme.RelativeLuminance(side) >= theme.RelativeLuminance(top) {
			t.Fatalf("%s side luminance %.4f was not darker than top %.4f",
				mode, theme.RelativeLuminance(side), theme.RelativeLuminance(top))
		}
	}
}
