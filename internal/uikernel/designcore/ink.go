package designcore

import "math"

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
// A NaN floor fails closed to false.
func MeetsContrast(ink RGBA, backdrops []Backdrop, floor float64) bool {
	if math.IsNaN(floor) {
		return false
	}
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
	if math.IsNaN(floor) || math.IsInf(floor, 1) {
		return 0, false
	}
	if floor <= 1 {
		if lightInk {
			return 0, true
		}
		return 1, true
	}
	if lightInk {
		brightest := 0.0
		for _, bg := range backdrops {
			brightest = max(brightest, bg.luminance)
		}
		limit := (brightest+.05)*floor - .05
		if math.IsInf(limit, 0) || math.IsNaN(limit) {
			return 0, false
		}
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
	capRatio := floor
	if math.IsNaN(capRatio) || capRatio <= 0 {
		capRatio = math.Inf(1)
	}
	best := gray(0)
	bestV := 0
	bestRatio, bestDistance := -1.0, math.Inf(1)
	for v, luminance := range srgbLuminance {
		ratio := capRatio
		for _, bg := range backdrops {
			ratio = min(ratio, luminanceContrast(luminance, bg.luminance))
		}
		distance := math.Abs(luminance - inkLuminance)
		if ratio > bestRatio || (ratio == bestRatio && distance < bestDistance) {
			best, bestV, bestRatio, bestDistance = gray(uint8(v)), v, ratio, distance
		}
	}
	if !math.IsNaN(floor) && bestRatio < floor {
		if near, ok := nearGrayInk(bestV, backdrops, floor); ok {
			return near
		}
	}
	return best
}

// nearGrayInk searches a small cube around the best gray, preferring
// the least channel spread. Test contrast directly: inverting its ratio
// can round a passing boundary color out of a narrow luminance band.
func nearGrayInk(center int, bases []Backdrop, floor float64) (RGBA, bool) {
	const radius, maxSpread = 5, 8
	lo, hi := max(0, center-radius), min(255, center+radius)
	var best RGBA
	bestSpread := maxSpread + 1
	for r := lo; r <= hi; r++ {
		for g := lo; g <= hi; g++ {
			for b := lo; b <= hi; b++ {
				spread := max(r, g, b) - min(r, g, b)
				if spread == 0 || spread >= bestSpread {
					continue
				}
				candidate := RGBA{uint8(r), uint8(g), uint8(b), 255}
				if MeetsContrast(candidate, bases, floor) {
					best, bestSpread = candidate, spread
					if spread == 1 {
						return best, true
					}
				}
			}
		}
	}
	return best, bestSpread <= maxSpread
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
