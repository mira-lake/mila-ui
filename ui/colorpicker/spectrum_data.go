package colorpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Full-saturation, full-value sRGB stops for the HSV hue rail.
var hueGradientStops = [7]ui.GradientStop{
	{Color: s.RGB(255, 0, 0), At: 0},
	{Color: s.RGB(255, 255, 0), At: 1.0 / 6.0},
	{Color: s.RGB(0, 255, 0), At: 2.0 / 6.0},
	{Color: s.RGB(0, 255, 255), At: 3.0 / 6.0},
	{Color: s.RGB(0, 0, 255), At: 4.0 / 6.0},
	{Color: s.RGB(255, 0, 255), At: 5.0 / 6.0},
	{Color: s.RGB(255, 0, 0), At: 1},
}

var (
	spectrumWhite       = s.RGB(255, 255, 255)
	spectrumBlack       = s.RGB(0, 0, 0)
	spectrumTransparent = s.Transparent
	valueGradient       = ui.LinearGradient{From: spectrumTransparent, To: spectrumBlack, Angle: 180}

	lightChecker = [2]s.Color{spectrumWhite, s.RGB(220, 218, 211)}
	darkChecker  = [2]s.Color{s.RGB(52, 52, 48), s.RGB(34, 34, 31)}

	// The two sample inks stay neutral against user-supplied colors.
	sampleLightInk = spectrumWhite
	sampleDarkInk  = s.RGB(24, 24, 22)
)
