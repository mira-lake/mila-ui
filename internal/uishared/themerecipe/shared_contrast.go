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

// FocusedPerimeterTrack returns the subdued used-segment stroke paired with a
// focused perimeter active color. It steps active back toward the closer outer
// canvas or card surface so both segments read as one focused ring while
// remaining distinct. On pure-black OLED canvases a monochrome ring lifts above
// the resting control outline so the entire perimeter brightens on focus. High
// contrast enforces WCAG non-text 3:1 against both canvas and cardSurface.
func FocusedPerimeterTrack(tok *theme.Tokens, active, cardSurface s.Color, monochrome, highContrast bool) s.Color {
	if tok == nil || active.A == 0 {
		return s.Color{}
	}
	canvas := tok.Surface.Canvas
	if canvas.A < 255 {
		canvas = theme.WithAlpha8(canvas, 255)
	}
	surface := cardSurface
	if !surface.IsSet() {
		surface = tok.Surface.Raised
	}
	if surface.A < 255 {
		surface = theme.Composite(surface, canvas)
	}
	if active.A < 255 {
		active = theme.Composite(active, canvas)
	}

	// Start interpolation from the backdrop closer in luminance to active so
	// contrast rises monotonically against both canvas and card surface.
	actLum := theme.RelativeLuminance(active)
	canvLum := theme.RelativeLuminance(canvas)
	surfLum := theme.RelativeLuminance(surface)
	anchor := canvas
	if (actLum > canvLum && surfLum > canvLum && surfLum < actLum) ||
		(actLum < canvLum && surfLum < canvLum && surfLum > actLum) {
		anchor = surface
	}

	actCanvasCR := theme.ContrastRatio(active, canvas)
	actSurfaceCR := theme.ContrastRatio(active, surface)
	const (
		segmentRatio  = 3.05
		minCanvasCR   = 1.72
		minSurfaceCR  = 1.60
		oledLiftScale = 1.65
		oledMaxRatio  = 1.50
		hcFloor       = theme.ContrastNonText + 0.08
	)
	targetCanvas := max(minCanvasCR, actCanvasCR/segmentRatio)
	targetSurface := max(minSurfaceCR, actSurfaceCR/segmentRatio)
	if monochrome && canvLum == 0 {
		lift := min(theme.ContrastRatio(tok.Border.Control, canvas)*oledLiftScale, actCanvasCR/oledMaxRatio)
		targetCanvas = max(targetCanvas, lift)
		targetSurface = max(targetSurface, lift)
	}
	if highContrast {
		targetCanvas = max(targetCanvas, hcFloor)
		targetSurface = max(targetSurface, hcFloor)
	}
	targetCanvas = min(targetCanvas, actCanvasCR)
	targetSurface = min(targetSurface, actSurfaceCR)

	lo, hi := float32(0), float32(1)
	best := active
	for range 14 {
		mid := (lo + hi) * 0.5
		cand := anchor.Mix(active, mid)
		if theme.ContrastRatio(cand, canvas) >= targetCanvas && theme.ContrastRatio(cand, surface) >= targetSurface {
			best, hi = cand, mid
		} else {
			lo = mid
		}
	}
	return best
}
