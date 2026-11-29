package codechrome_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGutterGeometryHelpers(t *testing.T) {
	font := codechrome.EditorFont(ui.Font{})
	if font.Family != "monospace" || font.Size != 13 {
		t.Fatalf("default EditorFont = %+v, want monospace 13", font)
	}
	if lh := codechrome.LineHeight(ui.Font{}, 0, 1); lh != 20 {
		t.Fatalf("LineHeight(default, scale=1) = %v, want 20", lh)
	}
	if gw := codechrome.GutterWidth(8, 10); gw != 36 {
		t.Fatalf("GutterWidth(8, 10) = %v, want 36", gw)
	}
	if gw := codechrome.GutterWidth(8, 10000); gw != 52 {
		t.Fatalf("GutterWidth(8, 10000) = %v, want 52", gw)
	}
	if right := codechrome.GutterNumberRight(10, 52, 8); right != 54 {
		t.Fatalf("GutterNumberRight(10, 52, 8) = %v, want 54", right)
	}
}

func TestSolveDiffGutterTintMatchesCodeRowFill(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
		dark bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, true},
		{"oled", theme.AppearanceBlack, true},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tok := theme.TokensFor(app.Theme)
			bg := tok.Surface.Inset
			if got := codechrome.IsDarkBackground(bg); got != tc.dark {
				t.Fatalf("IsDarkBackground(%v) = %t, want %t", bg, got, tc.dark)
			}
			lineT, gutterT := float32(0.12), float32(0.09)
			if tc.dark {
				lineT, gutterT = 0.20, 0.15
			}
			for _, ink := range []ui.Color{tok.Diff.AddedText, tok.Diff.DeletedText} {
				want := bg.MixOklab(ink, lineT)
				base := bg.MixOklab(ink, gutterT)
				tint := codechrome.SolveDiffGutterTint(bg, ink, tc.dark)
				if tint.A == 0 {
					t.Fatalf("SolveDiffGutterTint returned transparent for %v on %v", ink, bg)
				}
				got := tint.Over(base)
				for _, diff := range []int{
					int(got.R) - int(want.R),
					int(got.G) - int(want.G),
					int(got.B) - int(want.B),
				} {
					if math.Abs(float64(diff)) > 2 {
						t.Errorf("composited gutter %v differs from row %v (base %v, tint %v)", got, want, base, tint)
						break
					}
				}
			}
		})
	}
}
