package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SubNavPillPlan holds the resolved colors, radius, border draw guard, and
// vertical indicator inset for a sliding sub-navigation pill underlay.
type SubNavPillPlan struct {
	// Face is the pill fill color.
	Face s.Color
	// Edge is the pill perimeter border color.
	Edge s.Color
	// Mark is the active indicator bar color.
	Mark s.Color
	// Radius is the pill corner radius in DIP.
	Radius float32
	// MarkInset is the vertical indicator bar inline-start inset in DIP.
	MarkInset float32
	// DrawBorder reports whether the pill perimeter border should be painted.
	DrawBorder bool
}

// TabCountPlan describes whether a sub-navigation tab count renders as a plain
// tabular numeral rather than a framed badge chip.
type TabCountPlan struct {
	// DrawPlainCount reports whether the count should mount as an unboxed numeral.
	DrawPlainCount bool
}

// DisclosureHoverMark returns the hover indicator bar geometry for a
// disclosure trigger under stroke elevation.
func DisclosureHoverMark(tok *theme.Tokens, x, y, w, h, padY float32, flatSurface, rtl bool) RectMarkPlan {
	if tok == nil || !tok.Traits.StrokeElevation || w <= 0 || h <= 0 {
		return RectMarkPlan{}
	}
	insetY := min(padY, h*0.24)
	barH := max(float32(0), h-insetY*2)
	if barH <= 0 {
		return RectMarkPlan{}
	}
	mx := x + 1.5
	if rtl {
		mx = x + w - 3
	}
	if flatSurface {
		if rtl {
			mx = x + w - 1.5
		} else {
			mx = x
		}
	}
	return RectMarkPlan{
		X:      mx,
		Y:      y + insetY,
		W:      1.5,
		H:      barH,
		Radius: 0.75,
		Color:  tok.Border.Control,
		Draw:   true,
	}
}

// StackedValuePillAttr returns the padding, radius, and background attributes
// for a stacked settings value pill.
func StackedValuePillAttr(tok *theme.Tokens, modified, disabled bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	valBg := tok.Surface.Inset
	padH := float32(7)
	if modified {
		valBg = tok.Selection.Surface
	}
	if disabled {
		valBg = tok.Disabled.Surface
	}
	if tok.Traits.FlatRestingSurfaces {
		valBg = s.Transparent
		padH = 0
	}
	return s.Of(
		s.Padding(2, padH),
		s.Radius(tok.Radius.Small),
		s.Background(valBg),
	)
}

// ResetActionAttr returns the interactive face attributes for a settings reset
// action button.
func ResetActionAttr(tok *theme.Tokens, active, section bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	bg, edge, ink := tok.Status.Info.Surface, s.Transparent, tok.Status.Info.Text
	var hover, pressed s.Attr
	switch {
	case tok.Traits.StrokeElevation:
		bg, ink = s.Transparent, tok.Text.Tertiary
		if section {
			ink = tok.Text.Secondary
		} else if active {
			edge, ink = tok.Border.Subtle, tok.Action.OnGhost
		}
		hover = s.Hover(s.BorderColor(tok.Action.GhostBorderHover), s.TextColor(tok.Action.OnGhost))
		pressed = s.Pressed(s.BorderColor(tok.Action.GhostBorderPressed), s.TextColor(tok.Action.OnGhost))
	case section:
		hover = s.Hover(s.Background(tok.Selection.SurfaceHover), s.BorderColor(tok.Selection.Border), s.TextColor(tok.Selection.Text))
		pressed = s.Pressed(s.Background(tok.Selection.SurfacePressed), s.BorderColor(tok.Selection.Border), s.TextColor(tok.Selection.Text))
	default:
		if active {
			bg, ink = tok.Selection.Surface, tok.Selection.Text
		}
		hover = s.Hover(s.Background(tok.Selection.SurfaceHover), s.TextColor(tok.Selection.Text))
		pressed = s.Pressed(s.Background(tok.Selection.SurfacePressed), s.TextColor(tok.Selection.Text))
	}
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.BorderColor(edge),
		s.TextColor(ink),
		hover,
		pressed,
		s.Disabled(
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Disabled.Text),
			s.Cursor(s.CursorDefault),
		),
	)
}

// SubNavPill returns the colors, corner radius, border guard, and vertical
// mark inset for a sliding sub-navigation pill underlay.
func SubNavPill(tok *theme.Tokens, vertical, disabled bool) SubNavPillPlan {
	if tok == nil {
		return SubNavPillPlan{}
	}
	radius := tok.Radius.Card
	face, edge, mark := tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark
	if !vertical {
		radius = tok.Radius.Control
		face = tok.Surface.ActivePill
	}
	if disabled {
		face, edge, mark = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
	}
	stroke := tok.Traits.StrokeElevation
	inset := float32(3)
	if stroke {
		inset = 2
	}
	return SubNavPillPlan{
		Face:       face,
		Edge:       edge,
		Mark:       mark,
		Radius:     radius,
		MarkInset:  inset,
		DrawBorder: !stroke || !vertical,
	}
}

// SubNavCountBadge reports whether sub-navigation tab counts should mount as
// unboxed tabular numerals.
func SubNavCountBadge(tok *theme.Tokens) TabCountPlan {
	if tok == nil {
		return TabCountPlan{}
	}
	return TabCountPlan{DrawPlainCount: tok.Traits.FlatRestingSurfaces}
}

// SubNavTabPerimeter returns the hover or press perimeter border color for a
// sub-navigation tab overlay under stroke elevation.
func SubNavTabPerimeter(tok *theme.Tokens, vertical, active, disabled, hovered, pressed bool) s.Color {
	if tok == nil || disabled || !tok.Traits.StrokeElevation || (!vertical && active) {
		return s.Color{}
	}
	return quietActionBorder(tok.HighContrast, tok.Action, false, hovered, pressed)
}

func quietActionBorder(highContrast bool, action theme.ActionTokens, disabled, hovered, pressed bool) s.Color {
	if disabled || !highContrast {
		return s.Transparent
	}
	if pressed {
		return action.GhostBorderPressed
	}
	if hovered {
		return action.GhostBorderHover
	}
	return s.Transparent
}
