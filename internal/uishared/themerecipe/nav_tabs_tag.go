package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PluckedTabSeam returns the baseline seam color for plucked tabs.
func PluckedTabSeam(tok *theme.Tokens, compact bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Hairline
	}
	if compact && tok.Mode == theme.AppearanceDark {
		return tok.Border.Hairline
	}
	return tok.Border.Subtle
}

// PluckedTabWidths returns the selected and inactive stroke widths for plucked
// tabs.
func PluckedTabWidths(tok *theme.Tokens) (selected, inactive float32) {
	if tok != nil && tok.HighContrast {
		return 2.25, 1.75
	}
	return 2, 1.5
}

// SelectedTabBackground returns the background fill for an active tab surface.
func SelectedTabBackground(tok *theme.Tokens, isLine, isPlucked, textOnly, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	flat := tok.Traits.FlatRestingSurfaces
	switch {
	case isPlucked || textOnly:
		return s.Transparent
	case isLine && flat:
		switch {
		case pressed:
			return tok.Surface.Pressed
		case hovered:
			return tok.Surface.Hover
		default:
			return s.Transparent
		}
	case pressed:
		return tok.Selection.SurfacePressed
	case hovered:
		return tok.Selection.SurfaceHover
	case flat:
		return tok.Selection.Surface
	case !isLine:
		return tok.Surface.Raised
	default:
		return s.Transparent
	}
}

// DeckTabIdleBorder returns the perimeter border color for an unselected deck
// tab across stroke elevation, pressed, and hover states.
func DeckTabIdleBorder(tok *theme.Tokens, disabled, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Transparent
	}
	switch {
	case tok.Traits.StrokeElevation && (hovered || pressed):
		if disabled || !tok.HighContrast {
			return s.Transparent
		}
		if pressed {
			return tok.Action.GhostBorderPressed
		}
		return tok.Action.GhostBorderHover
	case pressed:
		return tok.Action.GhostBorderPressed
	case hovered && tok.Selection.Outline.A != 0:
		return tok.Action.GhostBorderHover
	default:
		return s.Transparent
	}
}

// AnimatedPillSelectedMarkInk softens a selected pill mark ink toward its
// backdrop, falling back to RestingSurface(Surface.Inset) when transparent.
func AnimatedPillSelectedMarkInk(tok *theme.Tokens, fg, bg s.Color) s.Color {
	if tok == nil {
		return fg
	}
	backdrop := bg
	if backdrop.A == 0 {
		backdrop = tok.RestingSurface(tok.Surface.Inset)
	}
	return fg.Mix(backdrop, .24)
}

// SolidTagFace returns the surface, ink, border, hover, and press colors for a
// solid tag. Non-light default warning tags pair Tone.Mark with Canvas ink.
func SolidTagFace(tok *theme.Tokens, tone theme.Tone, warning, customColor bool) (bg, fg, edge, hoverBg, pressBg s.Color) {
	if tok != nil && warning && !customColor && tok.Mode != theme.AppearanceLight {
		return tone.Mark, tok.Surface.Canvas, tone.Mark, tone.Text, FitInk(tone.Fill, tok.Surface.Canvas, theme.ContrastAAA, tone.Mark)
	}
	return tone.Fill, tone.OnFill, tone.Fill, tone.FillHover, tone.FillPressed
}

// UndoPendingIconAttr returns the face override attributes layered onto a
// pending icon-only non-primary undo button.
func UndoPendingIconAttr(tok *theme.Tokens) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.Traits.StrokeElevation {
		return s.Of(
			s.Background(tok.Surface.Canvas),
			s.BorderColor(tok.Border.Subtle),
			s.Hover(s.Background(tok.Surface.Canvas), s.BorderColor(tok.Action.GhostBorderHover)),
		)
	}
	return s.Of(
		s.Background(tok.Action.GhostPressed),
		s.Hover(s.Background(tok.Action.GhostPressed)),
	)
}

// UndoActiveBorder returns the canvas border painted over an active undo
// button (pending, committing, or succeeded).
func UndoActiveBorder(tok *theme.Tokens, isPrimary, isDanger, isQuiet, iconOnly, succeeded, hovered, pressed bool) s.Color {
	if tok == nil {
		return s.Transparent
	}
	if tok.Traits.StrokeElevation {
		return undoStrokeBorder(tok.Action, tok.Border.Subtle, tok.Status.Success.Border, isPrimary, isDanger, isQuiet, iconOnly, succeeded, hovered, pressed)
	}
	if succeeded {
		return tok.Status.Success.Border
	}
	return s.Transparent
}

// UndoRetractColors returns the retracting well and stroke border colors for
// an idle retracting undo button.
func UndoRetractColors(tok *theme.Tokens, isPrimary, isDanger, isQuiet, iconOnly, hovered, pressed bool) (wellBg, wellBorder, strokeBorder s.Color) {
	wellBg, wellBorder, strokeBorder = s.Transparent, s.Transparent, s.Transparent
	if tok == nil {
		return wellBg, wellBorder, strokeBorder
	}
	stroke := tok.Traits.StrokeElevation
	if iconOnly && !isPrimary && !hovered && !pressed {
		if stroke {
			wellBorder = tok.Border.Subtle
		} else {
			wellBg = tok.Action.GhostPressed
		}
	}
	if stroke && (hovered || pressed || (!isQuiet && !iconOnly)) {
		strokeBorder = undoStrokeBorder(tok.Action, tok.Border.Subtle, tok.Status.Success.Border, isPrimary, isDanger, isQuiet, iconOnly, false, hovered, pressed)
	}
	return wellBg, wellBorder, strokeBorder
}

func undoStrokeBorder(
	action theme.ActionTokens,
	borderSubtle, successBorder s.Color,
	isPrimary, isDanger, isQuiet, iconOnly, succeeded, hovered, pressed bool,
) s.Color {
	if succeeded {
		return successBorder
	}
	switch {
	case isPrimary:
		return s.Transparent
	case isDanger:
		return action.DangerBorder
	case iconOnly || isQuiet:
		if pressed {
			return action.GhostBorderPressed
		}
		if hovered {
			return action.GhostBorderHover
		}
		return borderSubtle
	default:
		if pressed {
			return action.SecondaryBorderPressed
		}
		if hovered {
			return action.SecondaryBorderHover
		}
		return action.SecondaryBorder
	}
}
