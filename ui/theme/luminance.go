package theme

import (
	"github.com/egoist/mygo/ui"
	"math"
)

// RelativeLuminance renders or updates theme elements.
func RelativeLuminance(color ui.Color) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= .04045 {
			return s / 12.92
		}
		return math.Pow((s+.055)/1.055, 2.4)
	}
	return .2126*linear(color.R) + .7152*linear(color.G) + .0722*linear(color.B)
}

// ScaleAlpha renders or updates theme elements.
func ScaleAlpha(color ui.Color, factor float32) ui.Color {
	if color.A == 0 {
		return color
	}
	return color.Alpha((float32(color.A) / 255) * factor)
}
