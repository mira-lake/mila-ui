package codeblockcore

import (
	"image/color"
	"math"
)

// WCAG 2.1 contrast ratio floors enforced across code block surfaces and inks.
const (
	contrastNormalText = 4.5
	contrastNonText    = 3.0
	// Keep a little headroom for highlighting and 8-bit compositing.
	syntaxContrast = contrastNormalText + 0.45
)

// Editor palettes use translucent selection and scrollbar inks on opaque faces.
const (
	// SelectionAlpha is the 8-bit opacity applied to named palette selection fills.
	SelectionAlpha uint8 = 64
	// ScrollbarAlpha is the 8-bit opacity applied to named palette scrollbar thumbs.
	ScrollbarAlpha uint8 = 51
)

var (
	whiteInk                  = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	blackInk                  = color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}
	transparentEditorInkColor = color.RGBA{R: 1}
)

var srgbLuminance = func() [256]float64 {
	var table [256]float64
	for v := range table {
		s := float64(v) / 255
		if s <= .04045 {
			table[v] = s / 12.92
		} else {
			table[v] = math.Pow((s+.055)/1.055, 2.4)
		}
	}
	return table
}()

func rgb(r, g, b uint8) color.RGBA {
	return color.RGBA{R: r, G: g, B: b, A: 0xff}
}

// TransparentSentinel returns a non-zero fully transparent color.
// MyGo treats an all-zero color as a request for the default editor ink.
func TransparentSentinel() color.RGBA {
	return transparentEditorInkColor
}

// Composite blends a straight-alpha foreground color onto an opaque background
// and rounds channels before luminance is measured. The background's alpha is
// ignored.
func Composite(foreground, background color.RGBA) color.RGBA {
	if foreground.A == 255 {
		return foreground
	}
	if foreground.A == 0 {
		background.A = 255
		return background
	}
	alpha := float64(foreground.A) / 255
	inv := 1 - alpha
	return color.RGBA{
		R: uint8(math.Round(float64(foreground.R)*alpha + float64(background.R)*inv)),
		G: uint8(math.Round(float64(foreground.G)*alpha + float64(background.G)*inv)),
		B: uint8(math.Round(float64(foreground.B)*alpha + float64(background.B)*inv)),
		A: 255,
	}
}

// mixRGBA interpolates all four channels in encoded sRGB, matching ui.Color.Mix.
func mixRGBA(c, o color.RGBA, t float32) color.RGBA {
	if math.IsNaN(float64(t)) || t <= 0 {
		t = 0
	} else if t >= 1 {
		t = 1
	}
	inv := 1 - t
	return color.RGBA{
		R: uint8(float32(c.R)*inv + float32(o.R)*t + 0.5),
		G: uint8(float32(c.G)*inv + float32(o.G)*t + 0.5),
		B: uint8(float32(c.B)*inv + float32(o.B)*t + 0.5),
		A: uint8(float32(c.A)*inv + float32(o.A)*t + 0.5),
	}
}

// overRGBA composites c over base using sRGB interpolation, matching ui.Color.Over.
func overRGBA(c, base color.RGBA) color.RGBA {
	a := float32(c.A) / 255
	o := mixRGBA(c, base, 1-a)
	o.A = base.A
	return o
}

// scaleAlphaRGBA multiplies c's opacity by a with clamping, matching ui.Color.Alpha.
func scaleAlphaRGBA(c color.RGBA, a float32) color.RGBA {
	scaled := float32(c.A) / 255 * a
	switch {
	case math.IsNaN(float64(scaled)) || scaled <= 0:
		c.A = 0
	case scaled >= 1:
		c.A = 255
	default:
		c.A = uint8(scaled*255 + 0.5)
	}
	return c
}

func relativeLuminance(c color.RGBA) float64 {
	return .2126*srgbLuminance[c.R] + .7152*srgbLuminance[c.G] + .0722*srgbLuminance[c.B]
}

func contrastRatio(foreground, background color.RGBA) float64 {
	l1 := relativeLuminance(Composite(foreground, background))
	l2 := relativeLuminance(background)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + .05) / (l2 + .05)
}

func contrastInk(background color.RGBA) color.RGBA {
	if contrastRatio(whiteInk, background) >= contrastRatio(blackInk, background) {
		return whiteInk
	}
	return blackInk
}

// readableInk pulls c toward ink in 8% steps until it meets WCAG normal-text
// contrast on background, falling back to ink or the higher-contrast black/white pole.
func readableInk(c, background, ink color.RGBA) color.RGBA {
	for range 25 {
		if contrastRatio(c, background) >= contrastNormalText {
			return c
		}
		c = mixRGBA(c, ink, .08)
	}
	if contrastRatio(ink, background) >= contrastNormalText {
		return ink
	}
	return contrastInk(background)
}

// fitInk keeps preferred when it meets minContrast on the opaque backdrop.
// Otherwise it moves the RGB toward a high-contrast pole, retaining as much
// of the preferred hue as possible. The fallback can supply a closer endpoint
// on that side of the backdrop. If the requested ratio is impossible, the
// higher-contrast black or white pole is returned.
func fitInk(preferred, backdrop color.RGBA, minContrast float64, fallback color.RGBA) color.RGBA {
	if math.IsNaN(minContrast) {
		return preferred
	}
	if contrastRatio(preferred, backdrop) >= minContrast {
		return preferred
	}
	pole := contrastInk(backdrop)
	if contrastRatio(pole, backdrop) < minContrast {
		return pole
	}
	preferred.A = 255
	if contrastRatio(preferred, backdrop) >= minContrast {
		return preferred
	}
	end := pole
	luminance := relativeLuminance(backdrop)
	if fallback.A == 255 && contrastRatio(fallback, backdrop) >= minContrast &&
		(relativeLuminance(pole) > luminance) == (relativeLuminance(fallback) > luminance) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := mixRGBA(preferred, end, mid); contrastRatio(candidate, backdrop) >= minContrast {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}

// DeriveDiffHunkInk adjusts diff @@ hunk headers in calm cool metadata ink so
// red stays reserved for deleted lines and failure semantics.
func DeriveDiffHunkInk(hunkInk, activeLine, background, text color.RGBA) color.RGBA {
	return readableInk(hunkInk, Composite(activeLine, background), text)
}

// GutterNumberInk selects the most legible line-number ink over a highlighted
// gutter row background, cascading from preferred to fallback to the
// higher-contrast black or white pole.
func GutterNumberInk(preferred, fallback, rowBg color.RGBA) color.RGBA {
	ink := preferred
	if contrastRatio(ink, rowBg) < contrastNormalText {
		ink = fallback
	}
	if contrastRatio(ink, rowBg) < contrastNormalText {
		ink = contrastInk(rowBg)
	}
	return ink
}
