package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TabStrokeWidths holds the active and inactive stroke widths for plucked tabs.
type TabStrokeWidths struct {
	// Selected is the active tab underline stroke width in DIP.
	Selected float32
	// Inactive is the inactive hover or press stroke width in DIP.
	Inactive float32
}

// SolidTagPlan holds the resolved colors for a solid tag face.
type SolidTagPlan struct {
	// Bg is the resting background fill color.
	Bg s.Color
	// Fg is the foreground ink color.
	Fg s.Color
	// Edge is the perimeter border color.
	Edge s.Color
	// HoverBg is the hovered background fill color.
	HoverBg s.Color
	// PressBg is the pressed background fill color.
	PressBg s.Color
}

// UndoRetractPlan holds the retracting well and stroke border colors for an
// idle retracting undo button.
type UndoRetractPlan struct {
	// WellBg is the retracting icon-only well background color.
	WellBg s.Color
	// WellBorder is the retracting icon-only well border color.
	WellBorder s.Color
	// StrokeBorder is the active stroke-elevation border color.
	StrokeBorder s.Color
}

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
func PluckedTabWidths(tok *theme.Tokens) TabStrokeWidths {
	if tok != nil && tok.HighContrast {
		return TabStrokeWidths{Selected: 2.25, Inactive: 1.75}
	}
	return TabStrokeWidths{Selected: 2, Inactive: 1.5}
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
		return quietActionBorder(tok.HighContrast, tok.Action, disabled, hovered, pressed)
	case pressed:
		return tok.Action.GhostBorderPressed
	case hovered && tok.Selection.Outline.A != 0:
		return tok.Action.GhostBorderHover
	default:
		return s.Transparent
	}
}

// TabStripSeam returns the bottom seam border color for a compact tab strip.
func TabStripSeam(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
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
func SolidTagFace(tok *theme.Tokens, tone theme.Tone, warning, customColor bool) SolidTagPlan {
	if tok != nil && warning && !customColor && tok.Mode != theme.AppearanceLight {
		return SolidTagPlan{
			Bg:      tone.Mark,
			Fg:      tok.Surface.Canvas,
			Edge:    tone.Mark,
			HoverBg: tone.Text,
			PressBg: fitInk(tone.Fill, tok.Surface.Canvas, theme.ContrastAAA, tone.Mark),
		}
	}
	return SolidTagPlan{
		Bg:      tone.Fill,
		Fg:      tone.OnFill,
		Edge:    tone.Fill,
		HoverBg: tone.FillHover,
		PressBg: tone.FillPressed,
	}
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
		return undoStrokeBorder(tok.Action, tok.Border, tok.Status.Success, isPrimary, isDanger, isQuiet, iconOnly, succeeded, hovered, pressed)
	}
	if succeeded {
		return tok.Status.Success.Border
	}
	return s.Transparent
}

// UndoRetractColors returns the retracting well and stroke border colors for
// an idle retracting undo button.
func UndoRetractColors(tok *theme.Tokens, isPrimary, isDanger, isQuiet, iconOnly, hovered, pressed bool) UndoRetractPlan {
	plan := UndoRetractPlan{
		WellBg:       s.Transparent,
		WellBorder:   s.Transparent,
		StrokeBorder: s.Transparent,
	}
	if tok == nil {
		return plan
	}
	stroke := tok.Traits.StrokeElevation
	if iconOnly && !isPrimary && !hovered && !pressed {
		if stroke {
			plan.WellBorder = tok.Border.Subtle
		} else {
			plan.WellBg = tok.Action.GhostPressed
		}
	}
	if stroke && (hovered || pressed || (!isQuiet && !iconOnly)) {
		plan.StrokeBorder = undoStrokeBorder(tok.Action, tok.Border, tok.Status.Success, isPrimary, isDanger, isQuiet, iconOnly, false, hovered, pressed)
	}
	return plan
}

func undoStrokeBorder(
	action theme.ActionTokens,
	border theme.BorderTokens,
	success theme.Tone,
	isPrimary, isDanger, isQuiet, iconOnly, succeeded, hovered, pressed bool,
) s.Color {
	if succeeded {
		return success.Border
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
		return border.Subtle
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
