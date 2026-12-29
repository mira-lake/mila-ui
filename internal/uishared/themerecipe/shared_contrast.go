package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FitInk keeps preferred when it meets minContrast on the opaque backdrop.
// Otherwise it moves the RGB toward a high-contrast pole, retaining as much
// of the preferred hue as possible. The fallback can supply a closer endpoint
// on that side of the backdrop. If the requested ratio is impossible, the
// higher-contrast black or white pole is returned. Resolve symbolic colors first.
func FitInk(preferred, backdrop s.Color, minContrast float64, fallback s.Color) s.Color {
	passes := func(c s.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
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

const (
	focusedPerimeterTrackMix          float32 = 0.42
	focusedPerimeterTrackStrokedMix   float32 = 0.67
	focusedPerimeterTrackHighContrast float32 = 0.73
)

// FocusedPerimeterTrack returns the subdued used-segment stroke paired with a
// focused perimeter active color by mixing active toward backdrop (falling back
// to Canvas when unset). Under high contrast it enforces WCAG non-text 3:1
// against Canvas and backdrop.
func FocusedPerimeterTrack(tok *theme.Tokens, active, backdrop s.Color) s.Color {
	if tok == nil || active.A == 0 {
		return s.Color{}
	}
	if !backdrop.IsSet() {
		backdrop = tok.Surface.Canvas
	}
	hc := tok.HighContrast
	ratio := focusedPerimeterTrackMix
	switch {
	case hc:
		ratio = focusedPerimeterTrackHighContrast
	case tok.Traits.StrokeElevation:
		ratio = focusedPerimeterTrackStrokedMix
	}
	dim := backdrop.Mix(active, ratio)
	if hc {
		dim = FitInk(dim, tok.Surface.Canvas, theme.ContrastNonText, active)
		if backdrop != tok.Surface.Canvas {
			dim = FitInk(dim, backdrop, theme.ContrastNonText, active)
		}
	}
	return dim
}
