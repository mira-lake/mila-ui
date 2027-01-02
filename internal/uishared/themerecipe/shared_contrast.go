package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FitInk keeps preferred when it meets minContrast on the opaque backdrop.
// Otherwise it moves the RGB toward a high-contrast pole, retaining as much
// of the preferred hue as possible. The fallback can supply a closer endpoint
// on that side of the backdrop. If the requested ratio is impossible, the
// higher-contrast black or white pole is returned. Resolve symbolic colors first.
func FitInk(preferred, backdrop s.Color, minContrast float64, fallback s.Color) s.Color {
	passes := func(c s.Color) bool { return theme.ContrastRatio(c, backdrop) >= minContrast }
	if passes(preferred) {
		return preferred
	}
	pole := theme.ContrastPole(backdrop)
	if !passes(pole) {
		return pole
	}
	preferred = theme.WithAlpha8(preferred, 255)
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

func usageTrack(
	border theme.BorderTokens,
	unknown, isHover, stroked, darkElevated bool,
) s.Color {
	switch {
	case unknown && !stroked:
		if isHover {
			return border.Control
		}
		return border.Base
	case !unknown && darkElevated:
		if isHover {
			return border.Strong
		}
		return border.Control
	case isHover:
		return border.Subtle
	default:
		return border.Hairline
	}
}

// UsagePerimeter resolves the used track and remaining arc before focus.
func UsagePerimeter(tok *theme.Tokens, tone theme.Tone, semantic, unknown, depleted, hovered bool, amount float32) (s.Color, s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	stroked, hc := tok.Traits.StrokeElevation, tok.HighContrast
	// Keep standard pure black quiet until focus.
	elevated := (!stroked || hc) && theme.RelativeLuminance(tok.Surface.Canvas) < 0.5
	if unknown {
		return usageTrack(tok.Border, true, hovered, stroked, elevated), s.Color{}
	}

	// A partial tint can fall on either side of the track. In high contrast
	// hold both base colors steady and lift only a fully tinted bright arc.
	hover := hovered && (depleted || !hc || amount <= 0)
	track := usageTrack(tok.Border, false, hover, stroked, elevated)
	var arc s.Color
	if semantic {
		switch {
		case stroked && hover:
			arc = tone.Mark.Mix(tok.Text.Primary, 0.14)
		case stroked:
			arc = tone.Mark
		case hover:
			arc = tone.Border.Mix(tone.Mark, 0.85)
		default:
			arc = tone.Border.Mix(tone.Mark, 0.68)
		}
	} else {
		if elevated && !depleted && amount == 0 {
			track = tok.Border.Control
		}
		switch {
		case elevated && hover:
			arc = tok.Border.Strong.Mix(tok.Text.Primary, 0.92)
		case elevated:
			arc = tok.Border.Strong.Mix(tok.Text.Primary, 0.84)
		case hover && stroked:
			arc = tok.Text.Tertiary
		case hover:
			arc = tok.Text.Secondary
		default:
			arc = tok.Text.Muted
		}
	}
	if amount <= 0 {
		return track, arc
	}
	plan := tok.Accent.Green
	ink := plan.Border
	if hc {
		ink = plan.Text
		if hovered && amount >= 1 {
			bg := theme.Composite(track, tok.Surface.Canvas)
			if theme.RelativeLuminance(ink) > theme.RelativeLuminance(bg) {
				ink = ink.MixOklab(tok.Text.Primary, 0.10)
			}
		}
	} else if hovered {
		ink = plan.Border.Mix(plan.Mark, 0.65)
	}
	return track, tok.TintColor(ink, arc, theme.TintAmount(amount))
}

// FocusedPlanArc retains the focused quota hue across surface treatments.
func FocusedPlanArc(tok *theme.Tokens, base s.Color, amount float32) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if amount <= 0 {
		return base
	}
	arc := tok.Accent.Green.Mark
	if tok.Traits.StrokeElevation || tok.HighContrast {
		arc = tok.Accent.Green.Text
	}
	return tok.TintColor(arc, base, theme.TintAmount(amount))
}

const (
	focusedPerimeterTrackMix          float32 = 0.42
	focusedPerimeterTrackStrokedMix   float32 = 0.67
	focusedPerimeterTrackHighContrast float32 = 0.73
)

// FocusedPerimeterTrack returns the subdued used-segment stroke paired with a
// focused perimeter active color by mixing active toward backdrop (falling back
// to Canvas when unset). Under high contrast it enforces WCAG non-text 3:1
// against Canvas and backdrop.
func FocusedPerimeterTrack(tok *theme.Tokens, active, backdrop s.Color) s.Color {
	if tok == nil || active.A == 0 {
		return s.Color{}
	}
	if !backdrop.IsSet() {
		backdrop = tok.Surface.Canvas
	}
	hc := tok.HighContrast
	ratio := focusedPerimeterTrackMix
	switch {
	case hc:
		ratio = focusedPerimeterTrackHighContrast
	case tok.Traits.StrokeElevation:
		ratio = focusedPerimeterTrackStrokedMix
	}
	dim := backdrop.Mix(active, ratio)
	if hc {
		dim = FitInk(dim, tok.Surface.Canvas, theme.ContrastNonText, active)
		if backdrop != tok.Surface.Canvas {
			dim = FitInk(dim, backdrop, theme.ContrastNonText, active)
		}
	}
	return dim
}
