package theme

import (
	"github.com/egoist/mygo/ui"
	"math"
)

// RelativeLuminance returns linearized sRGB luminance from zero to one.
// Alpha is ignored; composite translucent colors before comparing contrast.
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

// ScaleAlpha multiplies the color's existing opacity by factor, using MyGo's
// Color.Alpha clamping. A fully transparent color remains transparent.
func ScaleAlpha(color ui.Color, factor float32) ui.Color {
	return color.Alpha(factor)
}
