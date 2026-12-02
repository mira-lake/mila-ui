package codechrome_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkGutterWidth(b *testing.B) {
	for _, measure := range []struct {
		name  string
		width func(float32, int) float32
	}{{"code", codechrome.GutterWidth}, {"diff", codechrome.DiffGutterWidth}} {
		for _, lines := range []int{100, 100_000, math.MaxInt} {
			b.Run(measure.name+"/"+strconv.Itoa(lines), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					measure.width(7.8, lines)
				}
			})
		}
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
			var want [2]float32
			if width > 0 {
				w := float32(digits)*width + width*1.5 + 4
				want = [2]float32{float32(math.Ceil(float64(w))), float32(math.Ceil(float64(w + 6)))}
			}
			got := [2]float32{codechrome.GutterWidth(width, n), codechrome.DiffGutterWidth(width, n)}
			if got != want {
				t.Errorf("%d lines at width %g: gutters %v, want %v", n, width, got, want)
			}
		}
		if n >= 100 {
			if allocs := testing.AllocsPerRun(100, func() {
				codechrome.GutterWidth(7.8, n)
				codechrome.DiffGutterWidth(7.8, n)
			}); allocs != 0 {
				t.Errorf("%d lines: gutter widths allocated %g times, want zero", n, allocs)
			}
		}
	}
}

func TestGutterGeometryHelpers(t *testing.T) {
	font := codechrome.EditorFont(ui.Font{})
	if font.Family != "monospace" || font.Size != 13 {
		t.Fatalf("default EditorFont = %+v, want monospace 13", font)
	}
	if lh := codechrome.LineHeight(ui.Font{}, 0, 1); lh != 20 {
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
	if dgw := codechrome.DiffGutterWidth(8, 10); dgw != 46 {
		t.Fatalf("DiffGutterWidth(8, 10) = %v, want 46", dgw)
	}
	if dgw := codechrome.DiffGutterWidth(8, 10000); dgw != 62 {
		t.Fatalf("DiffGutterWidth(8, 10000) = %v, want 62", dgw)
	}
	if dgw := codechrome.DiffGutterWidth(7.8, 10); dgw != 46 {
		t.Fatalf("DiffGutterWidth(7.8, 10) = %v, want ceil(45.1)=46", dgw)
	}
	if right := codechrome.GutterNumberRight(10, 56, 8); right != 58 {
		t.Fatalf("GutterNumberRight(10, 56, 8) = %v, want 58", right)
	}
}

func TestMeasureCharSizeMatchesWidth(t *testing.T) {
	var charW, charH, onlyW float32
	ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(120, 40).Draw(func(p *ui.Painter, _ ui.Rect) {
			charW, charH = codechrome.MeasureCharSize(p, ui.Font{})
			onlyW = codechrome.MeasureCharWidth(p, ui.Font{})
		})
	}, 160, 80)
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
