package theme_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScaleAlphaPreservesExistingTransparency(t *testing.T) {
	for _, tc := range []struct {
		alpha uint8
		scale float32
		want  uint8
	}{
		{255, .5, 128},
		{128, .5, 64},
		{32, .5, 16},
		{128, 1, 128},
		{128, 2, 255},
		{128, -1, 0},
		{0, 2, 0},
	} {
		color := theme.WithAlpha8(s.RGB(80, 120, 160), tc.alpha)
		got := theme.ScaleAlpha(color, tc.scale)
		if got.A != tc.want || got.R != color.R || got.G != color.G || got.B != color.B {
			t.Errorf("ScaleAlpha(%v, %v) = %v, want original RGB and alpha %d", color, tc.scale, got, tc.want)
		}
	}
}

func TestOpacityPreferenceSurvivesBlackMode(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true, HighContrastDiff: true, PanelMaterial: theme.PanelTranslucent}
	black := theme.NewAppearance(opts)
	if black.Options != opts || black.Overlay != s.RGB(0, 0, 0) {
		t.Fatal("black material or retained preference changed")
	}
	opts = black.Options
	opts.Mode = theme.AppearanceLight
	light := theme.NewAppearance(opts)
	if light.Options != opts || light.Overlay.A >= 255 {
		t.Fatal("returning to light lost the overlay preference")
	}
}
