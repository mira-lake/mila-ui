package theme

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
)

// WCAG 2.1 contrast ratio floors enforced across Mila UI semantic tokens.
const (
	// ContrastNormalText is the WCAG AA minimum ratio for body and UI text.
	ContrastNormalText float64 = designcore.ContrastNormalText
	// ContrastLargeText is the WCAG AA minimum ratio for large headings.
	ContrastLargeText float64 = 3.0
	// ContrastNonText is the WCAG 1.4.11 minimum ratio for icons, strokes and marks.
	ContrastNonText float64 = 3.0
	// ContrastAAA is the WCAG AAA target ratio for enhanced readability.
	ContrastAAA float64 = 7.0
)

func channels(c ui.Color) designcore.RGBA {
	return designcore.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func nativeColor(c designcore.RGBA) ui.Color {
	return ui.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

var nativeFitter = designcore.Fitter[ui.Color]{
	Channels: channels, FromRGBA: nativeColor, WithAlpha: WithAlpha8,
}

func adjustContrast(col, backdrop ui.Color, floor float64, lighten bool) ui.Color {
	return nativeFitter.AdjustContrast(col, backdrop, floor, lighten)
}

// Composite blends a straight-alpha foreground color onto an opaque background.
func Composite(foreground, background ui.Color) ui.Color {
	if foreground.A == 255 {
		return foreground // Preserve the native gamut of an opaque foreground.
	}
	return nativeColor(designcore.Composite(channels(foreground), channels(background)))
}

// ContrastRatio returns the WCAG 2.1 contrast ratio (1.0 to 21.0) between
// foreground and an opaque background color. Translucent foregrounds are
// composited onto background first; callers evaluating a translucent backing
// surface must composite that backing surface onto its underlying canvas via
// Composite before passing it as background.
func ContrastRatio(foreground, background ui.Color) float64 {
	return designcore.ContrastRatio(channels(foreground), channels(background))
}

// ContrastInk selects whichever of lightInk or darkInk yields the higher WCAG
// contrast ratio on an opaque background.
func ContrastInk(background, lightInk, darkInk ui.Color) ui.Color {
	if ContrastRatio(lightInk, background) >= ContrastRatio(darkInk, background) {
		return lightInk
	}
	return darkInk
}

// ContrastPole returns the opaque black or white endpoint with greater
// contrast on the effective backdrop.
func ContrastPole(backdrop ui.Color) ui.Color {
	return nativeColor(designcore.Pole(channels(backdrop)))
}

// ContrastGrade classifies a WCAG contrast ratio into AAA, AA, AA Large, or Fail.
func ContrastGrade(ratio float64) string {
	switch {
	case ratio >= ContrastAAA:
		return "AAA"
	case ratio >= ContrastNormalText:
		return "AA"
	case ratio >= ContrastNonText:
		return "AA Large"
	default:
		return "Fail"
	}
}

// ContrastGradeFor classifies a WCAG contrast ratio according to the target
// role's contrast requirement so non-text UI boundaries and marks report
// "AA UI" instead of the typography-specific "AA Large" label.
func ContrastGradeFor(ratio float64, kind ContrastKind) string {
	switch kind {
	case ContrastRequireNonText:
		if ratio >= ContrastNonText {
			return "AA UI"
		}
		return "Fail"
	case ContrastRequireLargeText:
		switch {
		case ratio >= ContrastAAA:
			return "AAA"
		case ratio >= ContrastNormalText:
			return "AA"
		case ratio >= ContrastLargeText:
			return "AA Large"
		default:
			return "Fail"
		}
	case ContrastRequireText:
		switch {
		case ratio >= ContrastAAA:
			return "AAA"
		case ratio >= ContrastNormalText:
			return "AA"
		default:
			return "Fail"
		}
	default:
		return ContrastGrade(ratio)
	}
}

// FormatHex formats a color as lowercase #rrggbb, appending opacity percentage
// when alpha is less than opaque.
func FormatHex(color ui.Color) string {
	hex := fmt.Sprintf("#%02x%02x%02x", color.R, color.G, color.B)
	if color.A < 255 {
		pct := int(math.Round(float64(color.A) / 255 * 100))
		return fmt.Sprintf("%s · %d%%", hex, pct)
	}
	return hex
}
