package theme_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestControlSize(t *testing.T) {
	for _, tc := range []struct {
		name         string
		size         theme.ControlSize
		height, icon float32
	}{
		{"medium", theme.ControlMedium, 36, 16},
		{"small", theme.ControlSmall, 28, 14},
		{"large", theme.ControlLarge, 44, 20},
		{"compact", theme.ControlCompact, 24, 12},
		{"mini", theme.ControlMini, 20, 12},
		{"negative fallback", theme.ControlSize(-1), 36, 16},
		{"unknown fallback", theme.ControlSize(99), 36, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.size.Height(); got != tc.height {
				t.Errorf("Height() = %v, want %v", got, tc.height)
			}
			if got := tc.size.IconSize(); got != tc.icon {
				t.Errorf("IconSize() = %v, want %v", got, tc.icon)
			}
		})
	}
}

func TestWithAlpha8(t *testing.T) {
	for _, tc := range []struct {
		name  string
		color ui.Color
		alpha uint8
	}{
		{"opaque to transparent", ui.RGB(12, 34, 56), 0},
		{"transparent to opaque", ui.RGBA(90, 80, 70, 0), 255},
		{"replace partial", ui.RGBA(1, 2, 3, 90), 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := theme.WithAlpha8(tc.color, tc.alpha)
			want := tc.color
			want.A = tc.alpha
			if got != want {
				t.Errorf("WithAlpha8(%v, %d) = %v, want %v", tc.color, tc.alpha, got, want)
			}
		})
	}
}

func TestDefaultAccent(t *testing.T) {
	for _, options := range allPresetCombos() {
		t.Run(comboName(options), func(t *testing.T) {
			preset := options.LightPreset
			if options.Mode == theme.AppearanceDark {
				preset = options.DarkPreset
			}
			want := theme.NewAppearance(options).Theme.Accent
			if got := theme.DefaultAccent(options.Mode, preset, options.HighContrast); got != want {
				t.Errorf("DefaultAccent() = %v, want %v", got, want)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		mode   theme.AppearanceMode
		preset theme.PresetID
	}{
		{"unknown mode", "unknown", theme.PresetPaperInk},
		{"unknown light preset", theme.AppearanceLight, "unknown"},
		{"unknown dark preset", theme.AppearanceDark, "unknown"},
		{"black ignores preset", theme.AppearanceBlack, theme.PresetPaperInk},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, highContrast := range []bool{false, true} {
				want := theme.NewAppearance(theme.AppearanceOptions{
					Mode: tc.mode, LightPreset: tc.preset, DarkPreset: tc.preset, HighContrast: highContrast,
				}).Theme.Accent
				if got := theme.DefaultAccent(tc.mode, tc.preset, highContrast); got != want {
					t.Errorf("DefaultAccent(highContrast=%t) = %v, want %v", highContrast, got, want)
				}
			}
		})
	}
}

func TestTransparentOverlayContracts(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			app.Overlay = ui.Transparent
			want := ui.Transparent
			if mode == theme.AppearanceBlack {
				want = app.Theme.Background
			}
			if got := app.Tokens().Surface.Overlay; got != want {
				t.Errorf("transparent overlay resolved to %v, want %v", got, want)
			}

			ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				reducedWant := want
				if mode != theme.AppearanceBlack {
					reducedWant = theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Overlay
					reducedWant.A = 255
				}
				if got := theme.TokensOf(c).Surface.Overlay; got != reducedWant {
					t.Errorf("reduced-transparency overlay resolved to %v, want %v", got, reducedWant)
				}
			}, 80, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceTransparency: true}})
		})
	}
}

func TestPrimaryBordersMatchActionFaceAlgorithm(t *testing.T) {
	for _, options := range accentCombos() {
		t.Run(fmt.Sprintf("%s/accent=%v", comboName(options), options.Accent), func(t *testing.T) {
			tok := theme.NewAppearance(options).Tokens()
			for _, tc := range []struct {
				name string
				bg   ui.Color
				got  ui.Color
			}{
				{"rest", tok.Action.Primary, tok.Action.PrimaryBorder},
				{"hover", tok.Action.PrimaryHover, tok.Action.PrimaryBorderHover},
				{"pressed", tok.Action.PrimaryPressed, tok.Action.PrimaryBorderPressed},
			} {
				want := expectedPrimaryBorder(tok, tc.bg)
				if tc.got != want {
					t.Errorf("%s border = %v, want %v", tc.name, tc.got, want)
				}
			}
		})
	}
}

func expectedPrimaryBorder(tok theme.Tokens, bg ui.Color) ui.Color {
	surround := tok.Surface.Inset
	switch tok.Mode {
	case theme.AppearanceDark:
		surround = tok.Surface.Raised
	case theme.AppearanceBlack:
		surround = tok.Surface.Canvas
	}
	overlay := theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas))
	if theme.ContrastRatio(bg, overlay) < theme.ContrastRatio(bg, surround) {
		surround = overlay
	}
	floor := theme.ContrastNonText
	if tok.HighContrast {
		floor = theme.ContrastNormalText
	}
	return expectedFitInk(bg, surround, floor, tok.Border.Strong)
}

func expectedFitInk(preferred, backdrop ui.Color, minContrast float64, fallback ui.Color) ui.Color {
	passes := func(c ui.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
	if passes(preferred) {
		return preferred
	}
	pole := theme.ContrastPole(backdrop)
	if !passes(pole) {
		return pole
	}
	preferred.A = 255
	if passes(preferred) {
		return preferred
	}
	end := pole
	luminance := theme.RelativeLuminance(backdrop)
	if fallback.A == 255 && passes(fallback) &&
		(theme.RelativeLuminance(pole) > luminance) == (theme.RelativeLuminance(fallback) > luminance) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := preferred.Mix(end, mid); passes(candidate) {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}
