package theme_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverlayOpacityOnlyChangesOverlayAlpha(t *testing.T) {
	options := theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true, HighContrastDiff: true}
	base := theme.NewAppearance(options)
	for _, tc := range []struct {
		name string
		in   float32
		want uint8
	}{
		{"default", 0, 255},
		{"negative", -1, 128},
		{"below minimum", .1, 128},
		{"minimum", .5, 128},
		{"translucent", .75, 191},
		{"opaque", 1, 255},
		{"above maximum", 2, 255},
		{"nan", float32(math.NaN()), 255},
		{"positive infinity", float32(math.Inf(1)), 255},
		{"negative infinity", float32(math.Inf(-1)), 128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := options
			options.OverlayOpacity = tc.in
			a := theme.NewAppearance(options)
			want := base.Overlay
			want.A = tc.want
			if a.Overlay != want {
				t.Errorf("overlay = %v, want %v", a.Overlay, want)
			}
			if *a.Theme != *base.Theme || *a.Editor != *base.Editor {
				t.Error("overlay opacity changed window or editor roles")
			}
		})
	}
}

func TestOverlayColorPreservesExplicitTransparency(t *testing.T) {
	fallback := ui.Hex("#12345680")
	first := &theme.Appearance{Overlay: ui.Hex("#33557700")}
	later := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	for _, tc := range []struct {
		name        string
		appearances []*theme.Appearance
		want        ui.Color
	}{
		{"absent", nil, fallback},
		{"nil first", []*theme.Appearance{nil, later}, fallback},
		{"transparent first", []*theme.Appearance{first, later}, first.Overlay},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := theme.OverlayColor(fallback, tc.appearances); got != tc.want {
				t.Errorf("OverlayColor = %v, want %v", got, tc.want)
			}
		})
	}
}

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
		color := ui.Color{R: 80, G: 120, B: 160, A: tc.alpha}
		got := theme.ScaleAlpha(color, tc.scale)
		if got.A != tc.want || got.R != color.R || got.G != color.G || got.B != color.B {
			t.Errorf("ScaleAlpha(%v, %v) = %v, want original RGB and alpha %d", color, tc.scale, got, tc.want)
		}
	}
}

func TestOpacityPreferenceSurvivesBlackMode(t *testing.T) {
	opts := theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true, HighContrastDiff: true, OverlayOpacity: .85}
	black := theme.NewAppearance(opts)
	if black.Options != opts || black.Overlay != ui.RGB(0, 0, 0) {
		t.Fatal("black material or retained preference changed")
	}
	opts = black.Options
	opts.Mode = theme.AppearanceLight
	light := theme.NewAppearance(opts)
	if light.Options != opts || light.Overlay.A != ui.RGB(255, 255, 255).Alpha(.85).A {
		t.Fatal("returning to light lost the overlay preference")
	}
}
