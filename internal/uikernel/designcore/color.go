package designcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ContrastNormalText is the WCAG AA minimum ratio for normal text.
const ContrastNormalText = 4.5

// RGBA is an eight-bit straight-alpha sRGB color.
type RGBA struct{ R, G, B, A uint8 }

// Mix interpolates all four channels in encoded sRGB, rounding to the nearest byte.
func (c RGBA) Mix(other RGBA, amount float32) RGBA {
	t := kernelbase.Clamp32(amount, 0, 1)
	channel := func(a, b uint8) uint8 {
		return uint8(float32(a)*(1-t) + float32(b)*t + .5)
	}
	return RGBA{channel(c.R, other.R), channel(c.G, other.G), channel(c.B, other.B), channel(c.A, other.A)}
}

// ScaleAlpha multiplies the current opacity by factor and clamps it to a byte.
func (c RGBA) ScaleAlpha(factor float32) RGBA {
	alpha := kernelbase.Clamp32(float32(c.A)/255*factor, 0, 1)
	c.A = uint8(alpha*255 + .5)
	return c
}

// Composite paints foreground onto an opaque background and rounds its channels
// before luminance is measured. The background's alpha is ignored.
func Composite(foreground, background RGBA) RGBA {
	if foreground.A == 255 {
		return foreground
	}
	if foreground.A == 0 {
		background.A = 255
		return background
	}
	alpha := float64(foreground.A) / 255
	blend := func(fg, bg uint8) uint8 {
		return uint8(math.Round(float64(fg)*alpha + float64(bg)*(1-alpha)))
	}
	return RGBA{blend(foreground.R, background.R), blend(foreground.G, background.G), blend(foreground.B, background.B), 255}
}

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

// Luminance returns relative luminance in linear sRGB, ignoring alpha.
//
//go:noinline
func Luminance(c RGBA) float64 {
	return .2126*srgbLuminance[c.R] + .7152*srgbLuminance[c.G] + .0722*srgbLuminance[c.B]
}

// ContrastRatio measures the WCAG ratio of foreground over an opaque backdrop.
func ContrastRatio(foreground, background RGBA) float64 {
	return luminanceContrast(Luminance(Composite(foreground, background)), Luminance(background))
}

//go:noinline
func luminanceContrast(l1, l2 float64) float64 {
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + .05) / (l2 + .05)
}

func gray(v uint8) RGBA { return RGBA{v, v, v, 255} }

// Pole selects the more legible of opaque white and black.
func Pole(bg RGBA) RGBA {
	if ContrastRatio(gray(255), bg) >= ContrastRatio(gray(0), bg) {
		return gray(255)
	}
	return gray(0)
}

// ContrastInk selects whichever of light or dark achieves higher WCAG contrast
// over opaque backdrop bg, breaking ties in favor of light.
func ContrastInk(bg, light, dark RGBA) RGBA {
	if ContrastRatio(light, bg) >= ContrastRatio(dark, bg) {
		return light
	}
	return dark
}

// Mixable preserves the backend's color representation during interpolation.
type Mixable[C any] interface {
	comparable
	Mix(C, float32) C
}

// Fitter measures contrast in sRGB while preserving a renderer's native gamut
// when blending colors or changing only their opacity.
type Fitter[C Mixable[C]] struct {
	Channels  func(C) RGBA
	FromRGBA  func(RGBA) C
	WithAlpha func(C, uint8) C
}

func (f Fitter[C]) endpoint(light bool) C {
	if light {
		return f.FromRGBA(gray(255))
	}
	return f.FromRGBA(gray(0))
}

// AdjustContrast preserves a passing color, otherwise blending towards white
// or black until the requested ratio is reached or the endpoint is exhausted.
func (f Fitter[C]) AdjustContrast(ink, backdrop C, floor float64, lighten bool) C {
	bg := f.Channels(backdrop)
	if ContrastRatio(f.Channels(ink), bg) >= floor {
		return ink
	}
	return firstPassingMix(ink, f.endpoint(lighten), 16, func(c C) bool {
		return ContrastRatio(f.Channels(c), bg) >= floor
	})
}

// firstPassingMix bisects the ramp from a failing start toward end.
// If no intermediate shade passes, retain the endpoint.
func firstPassingMix[C Mixable[C]](start, end C, steps int, passes func(C) bool) C {
	best := end
	lo, hi := float32(0), float32(1)
	for range steps {
		mid := (lo + hi) * .5
		if c := start.Mix(end, mid); passes(c) {
			best, hi = c, mid
		} else {
			lo = mid
		}
	}
	return best
}
