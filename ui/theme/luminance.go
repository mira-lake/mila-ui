package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Theme resolution compares many colors in the same frame. Each sRGB channel
// has only 256 values, so compute the transfer function once per value.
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

// RelativeLuminance returns linearized sRGB luminance from zero to one.
// Alpha is ignored; composite translucent colors before comparing contrast.
func RelativeLuminance(color ui.Color) float64 {
	return .2126*srgbLuminance[color.R] + .7152*srgbLuminance[color.G] + .0722*srgbLuminance[color.B]
}

// ScaleAlpha multiplies the color's existing opacity by factor, using MyGo's
// Color.Alpha clamping. A fully transparent color remains transparent.
func ScaleAlpha(color ui.Color, factor float32) ui.Color {
	return color.Alpha(factor)
}
