package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StackPanelSurface returns the surface attribute for a floating notification
// or stacked card at the given tucked state and stack depth.
func StackPanelSurface(tok *theme.Tokens, tucked bool, depth int) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.Traits.StrokeElevation {
		if tucked {
			return tok.FrameStyle(tok.Radius.Panel, false, false)
		}
		return tok.FloatingStyle()
	}
	surface, border := tok.Surface.Overlay, tok.Border.Floating
	if tucked {
		surface, border = tok.Surface.Base, tok.Border.Subtle
		if depth > 1 {
			surface, border = tok.Surface.Inset, tok.Border.Hairline
		}
		surface = theme.WithAlpha8(surface, tok.Surface.Overlay.A)
	}
	if tok.HighContrast {
		border = tok.Border.Strong
	}
	shadowAttr := tok.FloatingElevationStyle()
	if tucked {
		shadowAttr = tok.Shadow.Card.Attr()
	}
	return s.Of(
		s.Background(surface),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(border),
		s.Radius(tok.Radius.Panel),
		shadowAttr,
	)
}

// FloatingPanelBorderOverride returns a high-contrast border color override
// for non-stroke-elevation floating popovers, and an empty attribute otherwise.
func FloatingPanelBorderOverride(tok *theme.Tokens) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if !tok.Traits.StrokeElevation && tok.HighContrast {
		return s.BorderColor(tok.Border.Strong)
	}
	return s.Attr{}
}

// ListInsetSurface returns Surface.Inset in dark mode and Surface.Canvas
// otherwise.
func ListInsetSurface(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Mode == theme.AppearanceDark {
		return tok.Surface.Inset
	}
	return tok.Surface.Canvas
}

// ChromeSurface returns the desktop shell chrome fill for tok.
func ChromeSurface(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	fill := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceDark {
		fill = tok.Surface.Inset
	}
	return tok.RestingSurface(fill)
}

// StrokeBorderWidth returns a 1-DIP border width under stroke elevation and 0
// otherwise.
func StrokeBorderWidth(tok *theme.Tokens) float32 {
	if tok != nil && tok.Traits.StrokeElevation {
		return 1
	}
	return 0
}

// ActivePillColors returns the fill and border colors for a filled status pill.
// Flat resting surfaces use Surface.ActivePill and Border.Frame; other
// appearances use tone.Surface and tone.Border.
func ActivePillColors(tok *theme.Tokens, tone theme.Tone) (bg, border s.Color) {
	if tok != nil && tok.Traits.FlatRestingSurfaces {
		return tok.Surface.ActivePill, tok.Border.Frame
	}
	return tone.Surface, tone.Border
}

// NeutralAccentPair returns the resting and lit ink colors for a neutral
// accent-lit field. Non-light appearances keep both inks at Text.Primary;
// light appearances pair Text.Primary with Action.InlineText.
func NeutralAccentPair(tok *theme.Tokens) (base, lit s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	if tok.Mode != theme.AppearanceLight {
		return tok.Text.Primary, tok.Text.Primary
	}
	return tok.Text.Primary, tok.Action.InlineText
}
