package paintutil

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FitInk keeps preferred when it meets minContrast on the opaque backdrop.
// Otherwise it moves the RGB toward a high-contrast pole, retaining as much
// of the preferred hue as possible. The fallback can supply a closer endpoint
// on that side of the backdrop. If the requested ratio is impossible, the
// higher-contrast black or white pole is returned.
func FitInk(preferred, backdrop ui.Color, minContrast float64, fallback ui.Color) ui.Color {
	passes := func(c ui.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
	if passes(preferred) {
		return preferred
	}
	pole := theme.ContrastPole(backdrop)
	if !passes(pole) {
		return pole
	}
	preferred = theme.WithAlpha8(preferred, 255)
	if passes(preferred) {
		return preferred
	}
	end := pole
	luminance := theme.RelativeLuminance(backdrop)
	if fallback.A == 255 && passes(fallback) &&
		(theme.RelativeLuminance(pole) > luminance) == (theme.RelativeLuminance(fallback) > luminance) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := preferred.Mix(end, mid); passes(candidate) {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}

// FitAnimatedInk chooses the more readable of offInk and onInk against the
// current opaque animation surface, fitting its hue when both inks miss the floor.
func FitAnimatedInk(surface, offInk, onInk ui.Color, minContrast float64) ui.Color {
	preferred := theme.ContrastInk(surface, offInk, onInk)
	return FitInk(preferred, surface, minContrast, ui.Transparent)
}

// ApplyInverseFloating paints an inverse floating element with its paired ink
// and card shadow. It adds the floating border when the fill alone cannot
// distinguish the element from its canvas.
func ApplyInverseFloating(tok theme.Tokens, el ui.Element) ui.Element {
	el.Background(tok.Surface.Inverse).TextColor(tok.Text.OnInverse)
	tok.Shadow.Card.Apply(el)
	if theme.ContrastRatio(tok.Surface.Inverse, tok.Surface.Canvas) < theme.ContrastNonText {
		el.Border(theme.BorderWidthBase, tok.Border.Floating)
	}
	return el
}
