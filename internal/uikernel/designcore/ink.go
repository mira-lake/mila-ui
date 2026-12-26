package designcore

import (
	"math"
	"sort"
)

// Backdrop holds a painted surface and its precomputed relative luminance.
type Backdrop struct {
	color     RGBA
	luminance float64
}

// AppendBackdrop adds a visible fill. A translucent fill needs an opaque
// underlay before its contrast can be measured.
func AppendBackdrop(dst []Backdrop, underlay, fill RGBA) []Backdrop {
	if fill.A != 255 {
		if underlay.A != 255 {
			return dst
		}
		fill = Composite(fill, underlay)
	}
	return append(dst, Backdrop{color: fill, luminance: Luminance(fill)})
}

// AppendWash adds the faces painted by a wash over each backing surface.
func AppendWash(dst, bases []Backdrop, wash RGBA) []Backdrop {
	if wash.A == 255 {
		return AppendBackdrop(dst, RGBA{}, wash)
	}
	for _, base := range bases {
		dst = AppendBackdrop(dst, base.color, wash)
	}
	return dst
}

// MeetsContrast reports whether ink clears floor on every backing surface.
func MeetsContrast(ink RGBA, backdrops []Backdrop, floor float64) bool {
	inkLuminance := Luminance(ink)
	for _, backdrop := range backdrops {
		luminance := inkLuminance
		if ink.A != 255 {
			luminance = Luminance(Composite(ink, backdrop.color))
		}
		if luminanceContrast(luminance, backdrop.luminance) < floor {
			return false
		}
	}
	return true
}

// FitInk keeps a passing ink or increases its opacity before moving its hue
// towards a pole. On mixed-polarity surfaces it maximizes the worst pairing.
func (f Fitter[C]) FitInk(ink C, backdrops []Backdrop, lightInk bool, floor float64) C {
	c := f.Channels(ink)
	if MeetsContrast(c, backdrops, floor) {
		return ink
	}
	if c.A != 255 {
		lo, hi := int(c.A), 255
		c.A = 255
		if MeetsContrast(c, backdrops, floor) {
			for hi-lo > 1 {
				mid := (lo + hi) / 2
				c.A = uint8(mid)
				if MeetsContrast(c, backdrops, floor) {
					hi = mid
				} else {
					lo = mid
				}
			}
			return f.WithAlpha(ink, uint8(hi))
		}
		ink = f.WithAlpha(ink, 255)
	}
	for _, lighten := range [...]bool{lightInk, !lightInk} {
		if limit, ok := LuminanceLimit(backdrops, lighten, floor); ok {
			return ink.Mix(f.endpoint(lighten), f.BlendAmount(ink, limit, lighten))
		}
	}
	return f.FromRGBA(bestGrayInk(c, backdrops, floor))
}

// LuminanceLimit solves the WCAG ratio for the most restrictive backdrop
// and reports whether an ink of the requested polarity can reach it.
func LuminanceLimit(backdrops []Backdrop, lightInk bool, floor float64) (float64, bool) {
	if lightInk {
		brightest := 0.0
		for _, bg := range backdrops {
			brightest = max(brightest, bg.luminance)
		}
		limit := (brightest+.05)*floor - .05
		return limit, limit <= 1
	}
	darkest := 1.0
	for _, bg := range backdrops {
		darkest = min(darkest, bg.luminance)
	}
	limit := (darkest+.05)/floor - .05
	return limit, limit >= 0
}

// BlendAmount returns the mix towards the chosen pole needed to reach limit.
func (f Fitter[C]) BlendAmount(ink C, limit float64, lightInk bool) float32 {
	passes := func(c C) bool {
		luminance := Luminance(f.Channels(c))
		if lightInk {
			return luminance >= limit
		}
		return luminance <= limit
	}
	if passes(ink) {
		return 0
	}
	end := f.endpoint(lightInk)
	lo, hi := float32(0), float32(1)
	for range 12 {
		mid := (lo + hi) * .5
		if passes(ink.Mix(end, mid)) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}

func bestGrayInk(ink RGBA, backdrops []Backdrop, floor float64) RGBA {
	inkLuminance := Luminance(ink)
	var best RGBA
	bestV := 0
	bestRatio, bestDistance := 0.0, math.Inf(1)
	for v, luminance := range srgbLuminance {
		ratio := floor
		for _, bg := range backdrops {
			ratio = min(ratio, luminanceContrast(luminance, bg.luminance))
		}
		distance := math.Abs(luminance - inkLuminance)
		if ratio > bestRatio || (ratio == bestRatio && distance < bestDistance) {
			best, bestV, bestRatio, bestDistance = gray(uint8(v)), v, ratio, distance
		}
	}
	if bestRatio < floor {
		if near, ok := nearGrayInk(bestV, backdrops, floor); ok {
			return near
		}
	}
	return best
}

// A feasible band between two backdrops starts just above a darker
// backdrop's contrast threshold. Try RGB values nearest neutral first.
func nearGrayInk(center int, bases []Backdrop, floor float64) (RGBA, bool) {
	for _, base := range bases {
		lo := (base.luminance+.05)*floor - .05
		hi := 1.0
		for _, other := range bases {
			if other.luminance > base.luminance {
				hi = min(hi, (other.luminance+.05)/floor-.05)
			}
		}
		if lo > hi {
			continue
		}
		// Visit expanding square perimeters in red and green, solving for
		// the smallest blue channel that reaches the lower bound.
		for radius := 0; radius <= max(center, 255-center); radius++ {
			for r := max(0, center-radius); r <= min(255, center+radius); r++ {
				step := 1
				if r > center-radius && r < center+radius {
					step = 2 * radius
				}
				for g := center - radius; g <= center+radius; g += step {
					if g < 0 || g > 255 {
						continue
					}
					rg := .2126*srgbLuminance[r] + .7152*srgbLuminance[g]
					if rg > hi || rg+.0722 < lo {
						continue
					}
					b := sort.Search(256, func(i int) bool { return rg+.0722*srgbLuminance[i] >= lo })
					if b < 256 {
						cand := RGBA{uint8(r), uint8(g), uint8(b), 255}
						if MeetsContrast(cand, bases, floor) {
							return cand, true
						}
					}
				}
			}
		}
	}
	return RGBA{}, false
}

// WashOpacity returns the greatest opacity multiplier that keeps ink legible
// above a pressed wash. Apply it to the whole ramp to preserve state order.
func WashOpacity(pressed, backdrop, ink RGBA, floor float64) float32 {
	passes := func(amount float32) bool {
		return ContrastRatio(ink, Composite(pressed.ScaleAlpha(amount), backdrop)) >= floor
	}
	if passes(1) {
		return 1
	}
	lo, hi := float32(0), float32(1)
	for range 12 {
		mid := (lo + hi) * .5
		if passes(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
