package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChipOutline also serves summaries that paint inside the text budget.
type ChipOutline struct {
	Width, Radius float32
	Color         s.Color
}

func ChipBorder(tok *theme.Tokens, disabled bool) ChipOutline {
	if tok == nil {
		return ChipOutline{}
	}
	return chipBorder(tok.Radius, tok.Border, tok.Disabled, disabled)
}

func chipBorder(radius theme.RadiusTokens, border theme.BorderTokens, disabled theme.DisabledTokens, off bool) ChipOutline {
	edge := border.Subtle
	if off {
		edge = disabled.Border
	}
	return ChipOutline{Width: theme.BorderWidthBase, Radius: radius.Small, Color: edge}
}

// Chip returns the resting face of a compact neutral item.
func Chip(tok *theme.Tokens) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	edge := chipBorder(tok.Radius, tok.Border, tok.Disabled, false)
	return s.Of(
		s.Background(tok.Surface.Raised),
		s.BorderWidth(edge.Width), s.BorderColor(edge.Color),
		s.Radius(edge.Radius), tok.Shadow.Subtle.Attr(),
	)
}

// DisabledChip keeps labels readable while removing elevation.
func DisabledChip(tok *theme.Tokens) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	return s.Disabled(s.Background(tok.Disabled.Surface), s.BorderColor(tok.Disabled.Border),
		s.TextColor(tok.Text.Muted), s.Shadow(s.BoxShadow{}))
}

func ChipCloseInk(tok *theme.Tokens, disabled bool) s.Color {
	if tok == nil {
		return s.Transparent
	}
	if disabled {
		return tok.Disabled.Icon
	}
	return tok.Text.Muted
}

func ChipHoverBorder(border theme.BorderTokens) s.Color {
	if border.Control == border.Subtle {
		return border.Strong
	}
	return border.Control
}

// NeutralTagBorder keeps static and removable items on the same perimeter
// when the stroke alone defines their elevation.
func NeutralTagBorder(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Transparent
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Subtle
	}
	return tok.Status.Neutral.Border
}

func ChipFocus(tok *theme.Tokens) FocusPlan {
	return FocusPlan{NativeRing: tok != nil && !tok.Traits.StrokeElevation}
}

func chipFocusStroke(focus theme.FocusTokens) s.Attr {
	if focus.Width > theme.BorderWidthStrong {
		return theme.InsideStrokeStyle(focus.Width-theme.BorderWidthBase, focus.Ring)
	}
	return s.Attr{}
}

// DockChipFocus draws keyboard focus on the perimeter or the inner action.
func DockChipFocus(tok *theme.Tokens) (frame, body s.Attr) {
	if tok == nil {
		return
	}
	if tok.Traits.StrokeElevation {
		frame = s.FocusWithin(s.BorderColor(tok.Focus.Ring), chipFocusStroke(tok.Focus))
	} else {
		body = s.Focused(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Focus.Ring))
	}
	return
}

// ReferenceChip layers a preview trigger's interactive states over the chip.
func ReferenceChip(tok *theme.Tokens, active bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	hover, edge := tok.Surface.Hover, ChipHoverBorder(tok.Border)
	pressed, pressedEdge := tok.Surface.Pressed, tok.Border.Strong
	var selection, focus s.Attr
	if active {
		hover, edge = tok.Selection.Surface, tok.Selection.Border
		selection = s.Of(s.Background(tok.RestingSurface(hover)), s.BorderColor(edge))
	}
	if tok.Traits.StrokeElevation {
		hover, pressed = tok.Surface.Canvas, tok.Surface.Canvas
		pressedEdge = tok.Action.SecondaryBorderPressed
		focus = s.Of(s.Focused(s.BorderColor(tok.Focus.Ring)), s.FocusVisible(chipFocusStroke(tok.Focus)))
	}
	return s.Of(selection,
		s.Hover(s.Background(hover), s.BorderColor(edge)),
		s.Pressed(s.Background(pressed), s.BorderColor(pressedEdge)), focus)
}
