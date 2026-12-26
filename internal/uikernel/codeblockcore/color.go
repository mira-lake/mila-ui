package codeblockcore

import (
	"image/color"
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

// WCAG 2.1 contrast ratio floors enforced across code block surfaces and inks.
const (
	contrastNormalText = designcore.ContrastNormalText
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

func rgb(r, g, b uint8) color.RGBA {
	return color.RGBA{R: r, G: g, B: b, A: 0xff}
}

func toDesignRGBA(c color.RGBA) designcore.RGBA {
	return designcore.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func fromDesignRGBA(c designcore.RGBA) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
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
	return fromDesignRGBA(designcore.Composite(toDesignRGBA(foreground), toDesignRGBA(background)))
}

// mixRGBA interpolates all four channels in encoded sRGB, matching ui.Color.Mix.
func mixRGBA(c, o color.RGBA, t float32) color.RGBA {
	return fromDesignRGBA(toDesignRGBA(c).Mix(toDesignRGBA(o), t))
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
	return fromDesignRGBA(toDesignRGBA(c).ScaleAlpha(a))
}

func relativeLuminance(c color.RGBA) float64 {
	return designcore.Luminance(toDesignRGBA(c))
}

func contrastRatio(foreground, background color.RGBA) float64 {
	return designcore.ContrastRatio(toDesignRGBA(foreground), toDesignRGBA(background))
}

func contrastInk(background color.RGBA) color.RGBA {
	return fromDesignRGBA(designcore.ContrastInk(toDesignRGBA(background), toDesignRGBA(whiteInk), toDesignRGBA(blackInk)))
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

func dualContrast(ink, bg1, bg2 color.RGBA) float64 {
	return min(contrastRatio(ink, bg1), contrastRatio(ink, bg2))
}

// bestGrayDual maximizes min(contrastRatio(c, bg1), contrastRatio(c, bg2))
// across opaque sRGB grays, returning the optimal color and its minimum ratio.
func bestGrayDual(bg1, bg2 color.RGBA) (color.RGBA, float64) {
	darkBg, lightBg := bg1, bg2
	if relativeLuminance(darkBg) > relativeLuminance(lightBg) {
		darkBg, lightBg = lightBg, darkBg
	}
	bestC := blackInk
	bestR := dualContrast(blackInk, darkBg, lightBg)
	if r := dualContrast(whiteInk, darkBg, lightBg); r > bestR {
		bestC, bestR = whiteInk, r
	}
	lo, hi := 0, 255
	for lo <= hi {
		mid := int(uint(lo+hi) >> 1)
		c := rgb(uint8(mid), uint8(mid), uint8(mid))
		rDark := contrastRatio(c, darkBg)
		rLight := contrastRatio(c, lightBg)
		if r := min(rDark, rLight); r > bestR {
			bestC, bestR = c, r
		}
		if rDark < rLight {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return bestC, bestR
}

// fitInkDual fits preferred so it remains readable on both bg1 and bg2.
// Existing passing results from the initially weaker backdrop are preserved
// unchanged whenever both backdrops already meet WCAG normal-text contrast
// (4.5:1); only when the first candidate falls short on the other backdrop do
// subsequent steps pursue full minContrast headroom, common feasible poles,
// feasible preferred/fallback inks, and optimal dual-contrast gray fallback.
func fitInkDual(preferred, bg1, bg2 color.RGBA, minContrast float64, fallback color.RGBA) color.RGBA {
	if math.IsNaN(minContrast) || bg1 == bg2 {
		return fitInk(preferred, bg1, minContrast, fallback)
	}
	keepFloor := min(minContrast, contrastNormalText)
	primaryBg, otherBg := bg1, bg2
	if contrastRatio(preferred, bg2) < contrastRatio(preferred, bg1) {
		primaryBg, otherBg = bg2, bg1
	}
	cand1 := fitInk(preferred, primaryBg, minContrast, fallback)
	if dualContrast(cand1, bg1, bg2) >= keepFloor {
		return cand1
	}
	cand2 := fitInk(preferred, otherBg, minContrast, fallback)
	if dualContrast(cand2, bg1, bg2) >= minContrast {
		return cand2
	}
	bestPole := whiteInk
	bestPoleR := dualContrast(whiteInk, bg1, bg2)
	if r := dualContrast(blackInk, bg1, bg2); r > bestPoleR || (r == bestPoleR && contrastInk(primaryBg) == blackInk) {
		bestPole, bestPoleR = blackInk, r
	}
	opaque := preferred
	opaque.A = 255
	fitToward := func(target float64) (color.RGBA, bool) {
		if bestPoleR < target {
			return color.RGBA{}, false
		}
		if dualContrast(opaque, bg1, bg2) >= target {
			return opaque, true
		}
		end := bestPole
		if fallback.A == 255 && dualContrast(fallback, bg1, bg2) >= target {
			poleBright := bestPole == whiteInk
			maxL := max(relativeLuminance(bg1), relativeLuminance(bg2))
			minL := min(relativeLuminance(bg1), relativeLuminance(bg2))
			fbL := relativeLuminance(fallback)
			if (poleBright && fbL >= maxL) || (!poleBright && fbL <= minL) {
				end = fallback
			}
		}
		lo, hi := float32(0), float32(1)
		best := end
		for range 12 {
			mid := (lo + hi) * .5
			if c := mixRGBA(opaque, end, mid); dualContrast(c, bg1, bg2) >= target {
				best, hi = c, mid
			} else {
				lo = mid
			}
		}
		return best, true
	}
	if c, ok := fitToward(minContrast); ok {
		return c
	}
	if dualContrast(cand2, bg1, bg2) >= keepFloor {
		return cand2
	}
	if dualContrast(opaque, bg1, bg2) >= keepFloor {
		return opaque
	}
	if minContrast > contrastNormalText {
		if c, ok := fitToward(contrastNormalText); ok {
			return c
		}
	}
	if fallback.A == 255 && dualContrast(fallback, bg1, bg2) >= keepFloor {
		return fallback
	}
	best, bestR := bestGrayDual(bg1, bg2)
	for _, c := range [...]color.RGBA{cand1, cand2, opaque} {
		if r := dualContrast(c, bg1, bg2); r > bestR {
			best, bestR = c, r
		}
	}
	if fallback.A == 255 {
		if r := dualContrast(fallback, bg1, bg2); r > bestR {
			best = fallback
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
