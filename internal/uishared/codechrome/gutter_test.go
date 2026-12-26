package codechrome_test

import (
	"math"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkGutterWidth(b *testing.B) {
	for _, lines := range []int{100, 100_000, math.MaxInt} {
		b.Run("code/"+strconv.Itoa(lines), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				codechrome.GutterWidth(7.8, lines)
			}
		})
	}
}

func TestGutterWidthsAtDecimalBoundaries(t *testing.T) {
	counts := []int{math.MinInt, -1, 0, 1, math.MaxInt}
	for n := 10; ; n *= 10 {
		counts = append(counts, n-1, n, n+1)
		if n > math.MaxInt/10 {
			break
		}
	}
	for _, n := range counts {
		digits := max(3, len(strconv.Itoa(max(n, 1))))
		for _, width := range []float32{-1, 0, float32(math.NaN()), .125, 7.8, 8, 1<<24 + 2, math.MaxFloat32} {
			var want float32
			if width > 0 {
				w := float32(digits)*width + width*1.5 + 4
				want = float32(math.Ceil(float64(w)))
			}
			got := codechrome.GutterWidth(width, n)
			if got != want {
				t.Errorf("%d lines at width %g: gutter %v, want %v", n, width, got, want)
			}
		}
		if n >= 100 {
			if allocs := testing.AllocsPerRun(100, func() {
				codechrome.GutterWidth(7.8, n)
			}); allocs != 0 {
				t.Errorf("%d lines: gutter width allocated %g times, want zero", n, allocs)
			}
		}
	}
}

func TestGutterGeometryHelpers(t *testing.T) {
	font := codechrome.EditorFont(editor.Font{})
	if font.Family != "monospace" || font.Size != 13 {
		t.Fatalf("default EditorFont = %+v, want monospace 13", font)
	}
	if lh := codechrome.LineHeight(editor.Font{}, 0, 1); lh != 20 {
		t.Fatalf("LineHeight(default, scale=1) = %v, want 20", lh)
	}
	if gw := codechrome.GutterWidth(8, 10); gw != 40 {
		t.Fatalf("GutterWidth(8, 10) = %v, want 40", gw)
	}
	if gw := codechrome.GutterWidth(8, 10000); gw != 56 {
		t.Fatalf("GutterWidth(8, 10000) = %v, want 56", gw)
	}
	if gw := codechrome.GutterWidth(7.8, 10); gw != 40 {
		t.Fatalf("GutterWidth(7.8, 10) = %v, want ceil(39.1)=40", gw)
	}
	if right := codechrome.GutterNumberRight(10, 56, 8); right != 58 {
		t.Fatalf("GutterNumberRight(10, 56, 8) = %v, want 58", right)
	}
}

func TestMeasureCharSizeMatchesWidth(t *testing.T) {
	ui.TakeTurn(t)
	var charW, charH, onlyW float32
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(120), s.Height(40)).Draw(func(p *ui.Painter, _ ui.Rect) {
			charW, charH = codechrome.MeasureCharSize(p, editor.Font{})
			onlyW = codechrome.MeasureCharWidth(p, editor.Font{})
			codechrome.PaintGutterNumber(p, 0, 40, charW, 0, 20, editor.Font{}, 1, s.Palette.TextMuted)
		})
	}, 160, 80)
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if ow := tt.OwnedWrites(); len(ow) != 0 {
			t.Errorf("owned writes: %v", ow)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		tt.Close()
	})
	if !(charW > 0) || !(charH > 0) {
		t.Fatalf("MeasureCharSize returned non-positive size (%v, %v)", charW, charH)
	}
	if charW != onlyW {
		t.Fatalf("MeasureCharSize width %v != MeasureCharWidth %v", charW, onlyW)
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
			tok := app.Tokens()
			bg := tok.Surface.Inset
			if got := codechrome.IsDarkBackground(bg); got != tc.dark {
				t.Fatalf("IsDarkBackground(%v) = %t, want %t", bg, got, tc.dark)
			}
			lineT, gutterT := float32(0.12), float32(0.09)
			if tc.dark {
				lineT, gutterT = 0.20, 0.15
			}
			for _, ink := range []s.Color{tok.Diff.AddedText, tok.Diff.DeletedText} {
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

func TestDiffGutterTintSymbolicAndWideGamutOklch(t *testing.T) {
	// Symbolic style.Palette colors resolved via *InTheme must match concrete colors.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		nt := app.Tokens().Native
		concreteBg := nt.Resolve(s.Palette.Background)
		concreteInk := nt.Resolve(s.Palette.Success)

		gotDark := codechrome.IsDarkBackgroundInTheme(nt, s.Palette.Background)
		wantDark := codechrome.IsDarkBackground(concreteBg)
		if gotDark != wantDark {
			t.Fatalf("%s: IsDarkBackgroundInTheme(Palette.Background)=%t, want %t", mode, gotDark, wantDark)
		}
		gotTint := codechrome.SolveDiffGutterTintInTheme(nt, s.Palette.Background, s.Palette.Success, gotDark)
		wantTint := codechrome.SolveDiffGutterTint(concreteBg, concreteInk, wantDark)
		if gotTint != wantTint {
			t.Fatalf("%s: SolveDiffGutterTintInTheme=%v, want %v", mode, gotTint, wantTint)
		}
	}

	// Out-of-gamut s.Oklch colors whose clamped sRGB bytes collide must still
	// produce a non-zero extended-sRGB tint whose composite matches lineCol.
	wideBg := s.Oklch(0.70, 0.34, 145)
	wideInk := s.Oklch(0.86, 0.37, 145)
	if !wideBg.IsWide() || !wideInk.IsWide() {
		t.Fatalf("expected wide-gamut Oklch inputs, got bg.IsWide=%t ink.IsWide=%t", wideBg.IsWide(), wideInk.IsWide())
	}
	dark := codechrome.IsDarkBackground(wideBg)
	tint := codechrome.SolveDiffGutterTint(wideBg, wideInk, dark)
	if tint.A == 0 {
		t.Fatalf("SolveDiffGutterTint returned transparent for wide-gamut Oklch inputs")
	}
	lineT, gutterT := float32(0.12), float32(0.09)
	if dark {
		lineT, gutterT = 0.20, 0.15
	}
	want := wideBg.MixOklab(wideInk, lineT)
	base := wideBg.MixOklab(wideInk, gutterT)
	got := tint.Over(base)
	wr, wg, wb, _ := want.Wide()
	gr, gg, gb, _ := got.Wide()
	if math.Abs(float64(gr-wr)) > 0.03 || math.Abs(float64(gg-wg)) > 0.03 || math.Abs(float64(gb-wb)) > 0.03 {
		t.Fatalf("wide-gamut composited gutter (%.3f,%.3f,%.3f) differs from row (%.3f,%.3f,%.3f)", gr, gg, gb, wr, wg, wb)
	}
}

func nativeEditorMixLab(a, b s.Color, t float32) s.Color {
	rgb := s.RGB(a.R, a.G, a.B).MixOklab(s.RGB(b.R, b.G, b.B), t)
	return theme.WithAlpha8(rgb, uint8(float32(a.A)*(1-t)+float32(b.A)*t+0.5))
}

func TestSolveDiffGutterTintTranslucentColors(t *testing.T) {
	// Native diff editor mixes sRGB channels at fixed Oklab fraction and
	// interpolates alpha independently: white bg + half-alpha black ink in light
	// mode yields gutter (225,225,225,244) and line (215,215,215,240).
	white := s.RGB(255, 255, 255)
	halfBlack := s.RGBA(0, 0, 0, 128.0/255.0)
	nativeGutter := theme.WithAlpha8(s.RGB(225, 225, 225), 244)
	nativeLine := theme.WithAlpha8(s.RGB(215, 215, 215), 240)
	if got := nativeEditorMixLab(white, halfBlack, 0.09); got != nativeGutter {
		t.Fatalf("native gutter reference = %v, want %v", got, nativeGutter)
	}
	if got := nativeEditorMixLab(white, halfBlack, 0.12); got != nativeLine {
		t.Fatalf("native line reference = %v, want %v", got, nativeLine)
	}
	fixedTint := codechrome.SolveDiffGutterTint(white, halfBlack, false)
	if got := fixedTint.Over(nativeGutter); got.R != 215 || got.G != 215 || got.B != 215 {
		t.Fatalf("white bg + half black ink: Over(nativeGutter) = %v, want RGB (215,215,215) (tint %v)", got, fixedTint)
	}

	cases := []struct {
		name string
		bg   s.Color
		ink  s.Color
		dark bool
	}{
		{"white-bg-half-black-ink-light", white, halfBlack, false},
		{"white-bg-quarter-red-ink-light", white, s.RGBA(220, 40, 40, 64.0/255.0), false},
		{"dark-bg-half-green-ink-dark", s.RGB(24, 24, 28), s.RGBA(60, 210, 120, 128.0/255.0), true},
		{"translucent-bg-opaque-ink-light", s.RGBA(255, 255, 255, 0.5), s.RGB(0, 160, 80), false},
		{"translucent-bg-translucent-ink-dark", s.RGBA(30, 34, 42, 0.6), s.RGBA(240, 90, 90, 0.5), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lineT, gutterT := float32(0.12), float32(0.09)
			if tc.dark {
				lineT, gutterT = 0.20, 0.15
			}
			want := nativeEditorMixLab(tc.bg, tc.ink, lineT)
			base := nativeEditorMixLab(tc.bg, tc.ink, gutterT)
			tint := codechrome.SolveDiffGutterTint(tc.bg, tc.ink, tc.dark)
			if tint.A == 0 {
				t.Fatalf("SolveDiffGutterTint returned transparent for ink=%v on bg=%v", tc.ink, tc.bg)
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
		})
	}

	// Translucent wide-gamut Oklch ink must preserve extended RGB while matching lineCol.
	wideBg := s.Oklch(0.70, 0.34, 145)
	wideInk := s.Oklch(0.86, 0.37, 145).Alpha(0.5)
	dark := codechrome.IsDarkBackground(wideBg)
	lineT, gutterT := float32(0.12), float32(0.09)
	if dark {
		lineT, gutterT = 0.20, 0.15
	}
	want := wideBg.MixOklab(wideInk, lineT)
	base := wideBg.MixOklab(wideInk, gutterT)
	tint := codechrome.SolveDiffGutterTint(wideBg, wideInk, dark)
	if tint.A == 0 || !tint.IsWide() {
		t.Fatalf("wide-gamut translucent ink returned tint=%v (IsWide=%t)", tint, tint.IsWide())
	}
	got := tint.Over(base)
	wr, wg, wb, _ := want.Wide()
	gr, gg, gb, _ := got.Wide()
	if math.Abs(float64(gr-wr)) > 0.03 || math.Abs(float64(gg-wg)) > 0.03 || math.Abs(float64(gb-wb)) > 0.03 {
		t.Fatalf("wide-gamut translucent composited gutter (%.3f,%.3f,%.3f) differs from row (%.3f,%.3f,%.3f)", gr, gg, gb, wr, wg, wb)
	}
}
