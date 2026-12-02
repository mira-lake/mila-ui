package codechrome

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// EditorFont applies the native editor font defaults when unset.
func EditorFont(font ui.Font) ui.Font {
	if font.Family == "" {
		font.Family = theme.DefaultMonoFont
	}
	if !(font.Size > 0) {
		font.Size = 13
	}
	return font
}

// LineHeight returns the pixel-snapped row height matching the native editor layout.
func LineHeight(font ui.Font, lineHeight, scale float32) float32 {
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

// DiffGutterWidth returns the native diff-editor line-number gutter width for
// lineCount, including the 6-DIP change-bar margin added by native diff decor.
func DiffGutterWidth(charWidth float32, lineCount int) float32 {
	if !(charWidth > 0) {
		return 0
	}
	digits := gutterDigits(lineCount)
	w := float32(digits)*charWidth + charWidth*1.5 + 4 + 6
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
func MeasureCharSize(p *ui.Painter, font ui.Font) (width, height float32) {
	font = EditorFont(font)
	return p.MeasureText(0, ui.Span{Text: "0", Font: font.Family, Size: font.Size, Weight: font.Weight, Italic: font.Italic})
}

// MeasureCharWidth measures the monospace digit advance used by native editor gutters.
func MeasureCharWidth(p *ui.Painter, font ui.Font) float32 {
	w, _ := MeasureCharSize(p, font)
	return w
}

// PaintGutterNumber paints a single 1-based line number aligned with the native gutter.
func PaintGutterNumber(p *ui.Painter, paneX, gutterW, charWidth, rowY, rowH float32, font ui.Font, lineNumber int, ink ui.Color) {
	if lineNumber <= 0 || !(gutterW > 0) || !(rowH > 0) {
		return
	}
	font = EditorFont(font)
	span := ui.Span{Text: strconv.Itoa(lineNumber), Font: font.Family, Size: font.Size, Weight: font.Weight, Italic: font.Italic, Color: ink}
	w, h := p.MeasureText(0, span)
	x := GutterNumberRight(paneX, gutterW, charWidth) - w
	y := rowY + (rowH-h)/2
	p.RichText(x, y, 0, span)
}

// IsDarkBackground reports whether bg uses the native diff editor's dark tint curve.
func IsDarkBackground(bg ui.Color) bool {
	return 0.2126*float64(bg.R)+0.7152*float64(bg.G)+0.0722*float64(bg.B) < 128
}

// SolveDiffGutterTint computes the translucent tint in ink's own hue that lifts
// the native diff gutter fill to match the adjacent code row fill without
// altering ink-colored line numbers or gutter change bars.
func SolveDiffGutterTint(bg, ink ui.Color, dark bool) ui.Color {
	if bg.A == 0 || ink.A == 0 {
		return ui.Color{}
	}
	lineT, gutterT := float32(0.12), float32(0.09)
	if dark {
		lineT, gutterT = 0.20, 0.15
	}
	lineCol := bg.MixOklab(ink, lineT)
	gutterCol := bg.MixOklab(ink, gutterT)
	dr := float64(ink.R) - float64(gutterCol.R)
	dg := float64(ink.G) - float64(gutterCol.G)
	db := float64(ink.B) - float64(gutterCol.B)
	den := dr*dr + dg*dg + db*db
	if den <= 0 {
		return ui.Color{}
	}
	num := (float64(lineCol.R)-float64(gutterCol.R))*dr +
		(float64(lineCol.G)-float64(gutterCol.G))*dg +
		(float64(lineCol.B)-float64(gutterCol.B))*db
	alpha := float32(max(0.0, min(1.0, num/den)))
	if alpha <= 0 {
		return ui.Color{}
	}
	return ink.Alpha(alpha)
}
