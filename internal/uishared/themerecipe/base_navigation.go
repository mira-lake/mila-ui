package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LinkUnderlineOffset leaves room for ink that extends below the baseline.
func LinkUnderlineOffset(fontSize float32) float32 {
	return 0.5 + fontSize/5
}

type CalendarFocusPlan struct {
	Ring, Separator s.Color
	Width           float32
}

func CalendarFocus(tok *theme.Tokens) CalendarFocusPlan {
	if tok == nil {
		return CalendarFocusPlan{}
	}
	width := tok.Focus.Width
	if width <= 0 {
		width = theme.BorderWidthStrong
	}
	sep := tok.Action.OnPrimary
	if tok.Mode != theme.AppearanceLight {
		sep = tok.Surface.Canvas
	}
	return CalendarFocusPlan{Ring: tok.Focus.Ring, Separator: sep, Width: width}
}

func RangeMiddleBorder(tok *theme.Tokens) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if tok.HighContrast {
		return s.Of(s.BorderColor(tok.Selection.Border), s.BorderWidth(1, 0, 1, 0))
	}
	if tok.Traits.StrokeElevation {
		return s.Of(s.BorderColor(tok.Border.Subtle), s.BorderWidth(1, 0, 1, 0))
	}
	return s.Attr{}
}

func TreeSelectionFill(tok *theme.Tokens, active bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if active {
		return tok.Selection.Surface.Over(tok.Surface.Canvas)
	}
	if tok.Traits.FlatRestingSurfaces {
		return tok.Recipes.SelectableRow(true, false, false, false, false).Fill
	}
	return tok.Surface.Hover
}

type SelectionMarkPlan struct {
	InsetX, InsetY, Width, Radius float32
	Color                         s.Color
}

func SelectionMark(tok *theme.Tokens, selected bool, insetX, insetY, width, radius float32) SelectionMarkPlan {
	if tok == nil {
		return SelectionMarkPlan{}
	}
	if !selected || !tok.Traits.StrokeElevation {
		return SelectionMarkPlan{}
	}
	return SelectionMarkPlan{InsetX: insetX, InsetY: insetY, Width: width, Radius: radius, Color: tok.Selection.Mark}
}

type TimelinePlan struct {
	Gap, OuterRadius, Stroke, CoreRadius float32
}

func TimelineMarker(tok *theme.Tokens, selected bool) TimelinePlan {
	if tok == nil {
		return TimelinePlan{}
	}
	if !selected {
		return TimelinePlan{Gap: 3.5, OuterRadius: 3.5, Stroke: 1.5}
	}
	if tok.Traits.StrokeElevation {
		return TimelinePlan{Gap: 5, OuterRadius: 5, Stroke: 1, CoreRadius: 2.75}
	}
	return TimelinePlan{Gap: 4.5, OuterRadius: 5.5, CoreRadius: 3.25}
}
