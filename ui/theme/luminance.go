package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

// RelativeLuminance returns linearized sRGB luminance from zero to one.
// Alpha is ignored; composite translucent colors before comparing contrast.
func RelativeLuminance(color s.Color) float64 {
	return designcore.Luminance(channels(color))
}

// ScaleAlpha multiplies the color's existing opacity by factor, using MyGo's
// Color.Alpha clamping. A fully transparent color remains transparent.
func ScaleAlpha(color s.Color, factor float32) s.Color {
	return WithAlpha8(color, channels(color).ScaleAlpha(factor).A)
}
