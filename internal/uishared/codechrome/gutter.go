package codechrome

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// EditorFont applies the native editor font defaults when unset.
func EditorFont(font editor.Font) editor.Font {
	if font.Family == "" {
		font.Family = theme.DefaultMonoFont
	}
	if !(font.Size > 0) {
		font.Size = 13
	}
	return font
}

// EditorFontAttr builds the native style attribute for font, applying default
// monospace family and size when unset.
func EditorFontAttr(font editor.Font) s.Attr {
	font = EditorFont(font)
	var attrs [5]s.Attr
	n := 0
	attrs[n] = s.Font(font.Family)
	n++
	attrs[n] = s.FontSize(font.Size)
	n++
	if font.Weight > 0 {
		attrs[n] = s.FontWeight(s.Weight(font.Weight))
		n++
	}
	if font.Italic {
		attrs[n] = s.Italic(true)
		n++
	}
	if font.Features != "" {
		attrs[n] = s.FontFeatures(font.Features)
		n++
	}
	return s.Of(attrs[:n]...)
}

// LineHeight returns the pixel-snapped row height matching the native editor layout.
func LineHeight(font editor.Font, lineHeight, scale float32) float32 {
	font = EditorFont(font)
	if !(lineHeight > 0) {
		lineHeight = 1.5
	}
	if !(scale > 0) {
		scale = 1
	}
	return float32(math.Round(float64(font.Size*lineHeight*scale))) / scale
}

// GutterWidth returns the native editor line-number gutter width for lineCount
// when folding and diff decorations are absent (matching CodeBlock).
func GutterWidth(charWidth float32, lineCount int) float32 {
	if !(charWidth > 0) {
		return 0
	}
	digits := gutterDigits(lineCount)
	w := float32(digits)*charWidth + charWidth*1.5 + 4
	return float32(math.Ceil(float64(w)))
}

func gutterDigits(n int) int {
	digits := 3
	for ; n >= 1000; n /= 10 {
		digits++
	}
	return digits
}

// GutterNumberRight returns the right-alignment anchor for native gutter line numbers.
func GutterNumberRight(paneX, gutterW, charWidth float32) float32 {
	return paneX + gutterW - 4 - charWidth*0.5
}

// MeasureCharSize measures the monospace digit advance and single-line height
// used by native editor gutters with normalized editor font parameters.
func MeasureCharSize(p *ui.Painter, font editor.Font) (width, height float32) {
	if p == nil {
		return 0, 0
	}
	l := p.ShapeText("0", EditorFontAttr(font), 0)
	if l == nil {
		return 0, 0
	}
	return l.Width, l.Height
}

// MeasureCharWidth measures the monospace digit advance used by native editor gutters.
func MeasureCharWidth(p *ui.Painter, font editor.Font) float32 {
	w, _ := MeasureCharSize(p, font)
	return w
}

// PaintGutterNumber paints a single 1-based line number aligned with the native gutter.
func PaintGutterNumber(p *ui.Painter, paneX, gutterW, charWidth, rowY, rowH float32, font editor.Font, lineNumber int, ink s.Color) {
	if p == nil || lineNumber <= 0 || !(gutterW > 0) || !(rowH > 0) {
		return
	}
	l := p.ShapeText(strconv.Itoa(lineNumber), EditorFontAttr(font), 0)
	if l == nil {
		return
	}
	x := GutterNumberRight(paneX, gutterW, charWidth) - l.Width
	y := rowY + (rowH-l.Height)/2
	p.Text(l, x, y, paintutil.Color(p.Theme(), ink))
}

func extendedRGB(c s.Color) (r, g, b float64) {
	if wr, wg, wb, ok := c.Wide(); ok {
		return float64(wr), float64(wg), float64(wb)
	}
	return float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255
}

// IsDarkBackground reports whether concrete color bg uses the native diff
// editor's dark tint curve. Resolve symbolic theme colors (style.Palette or
// style.LightDark) first via t.Resolve or IsDarkBackgroundInTheme.
func IsDarkBackground(bg s.Color) bool {
	r, g, b := extendedRGB(bg)
	return 0.2126*r+0.7152*g+0.0722*b < 128.0/255.0
}

// IsDarkBackgroundInTheme resolves bg against t before reporting whether it
// uses the native diff editor's dark tint curve.
func IsDarkBackgroundInTheme(t *ui.Theme, bg s.Color) bool {
	return IsDarkBackground(paintutil.Color(t, bg))
}

// SolveDiffGutterTint computes the translucent tint in ink's own hue that lifts
// the native diff gutter fill to match the adjacent code row fill without
// altering ink-colored line numbers or gutter change bars. Projection operates
// in extended sRGB matching style.Color.Over, accounting for translucent base
// and ink colors while preserving wide-gamut RGB components. Resolve symbolic
// theme colors first via t.Resolve or SolveDiffGutterTintInTheme.
func SolveDiffGutterTint(bg, ink s.Color, dark bool) s.Color {
	if bg.A == 0 || ink.A == 0 {
		return s.Color{}
	}
	lineT, gutterT := float32(0.12), float32(0.09)
	if dark {
		lineT, gutterT = 0.20, 0.15
	}
	mixBg, mixInk := bg, ink
	wide := bg.IsWide() || ink.IsWide()
	if !wide {
		mixBg = theme.WithAlpha8(bg, 255)
		mixInk = theme.WithAlpha8(ink, 255)
	}
	lineCol := mixBg.MixOklab(mixInk, lineT)
	gutterCol := mixBg.MixOklab(mixInk, gutterT)
	gutterA := gutterCol.A
	if !wide {
		gutterA = uint8(float32(bg.A)*(1-gutterT) + float32(ink.A)*gutterT + 0.5)
	}
	if gutterA == 0 {
		return s.Color{}
	}
	lr, lg, lb := extendedRGB(lineCol)
	gr, gg, gb := extendedRGB(gutterCol)
	ir, ig, ib := extendedRGB(ink)
	dr := ir - gr
	dg := ig - gg
	db := ib - gb
	den := dr*dr + dg*dg + db*db
	if den <= 0 {
		return s.Color{}
	}
	num := (lr-gr)*dr + (lg-gg)*dg + (lb-gb)*db
	w := max(0.0, min(1.0, num/den))
	if w <= 0 {
		return s.Color{}
	}
	// Invert source-over weight w = a / (a + ba*(1-a)) to obtain the absolute
	// source alpha over the gutter fill's alpha ba.
	ba := float64(gutterA) / 255
	alpha := (w * ba) / (1 - w*(1-ba))
	alpha8 := uint8(255)
	if alpha < 1 {
		alpha8 = uint8(alpha*255 + 0.5)
	}
	if alpha8 == 0 {
		return s.Color{}
	}
	return theme.WithAlpha8(ink, alpha8)
}

// SolveDiffGutterTintInTheme resolves symbolic bg and ink colors against t
// before computing the diff gutter tint.
func SolveDiffGutterTintInTheme(t *ui.Theme, bg, ink s.Color, dark bool) s.Color {
	return SolveDiffGutterTint(paintutil.Color(t, bg), paintutil.Color(t, ink), dark)
}
