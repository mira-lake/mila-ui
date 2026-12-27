package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SeamInk returns the resting stroke between adjoining panes.
func SeamInk(tok *theme.Tokens) s.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// ActiveSeamInk returns the hover or drag stroke between adjoining panes.
func ActiveSeamInk(tok *theme.Tokens) s.Color {
	if tok.Traits.StrokeElevation {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

// QuietActionEdges returns the hover and press strokes of a quiet action.
func QuietActionEdges(tok *theme.Tokens) (hover, press s.Color) {
	if tok.HighContrast {
		return tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	}
	return s.Transparent, s.Transparent
}

// SelectedActionEdge keeps the snapshot's selection outline for quiet actions.
func SelectedActionEdge(tok *theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Selection.Outline
	}
	return s.Transparent
}

// FilledEdge returns the visible stroke width, independent of layout space.
func FilledEdge(tok *theme.Tokens, focused bool) (s.Color, float32) {
	if focused || tok.HighContrast {
		return tok.Border.Strong, theme.BorderWidthBase
	}
	return s.Transparent, 0
}

// DangerTileEdge separates a destructive icon tile from its backdrop.
func DangerTileEdge(tok *theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Status.Danger.Text
	}
	return tok.Status.Danger.Border
}

// FocusPlan controls the native keyboard focus indicator.
type FocusPlan struct{ NativeRing bool }

// ComposerFocus keeps the outer ring off where a perimeter stroke supplies focus.
func ComposerFocus(tok *theme.Tokens) FocusPlan {
	return FocusPlan{NativeRing: !tok.Traits.StrokeElevation}
}

// NavRest returns the background of an idle, unselected destination.
func NavRest(tok *theme.Tokens) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		return tok.Surface.Canvas
	}
	return s.Transparent
}

// NavOutline gives focus priority over the selected stroke. A host that
// explicitly requests the selection overlay has already opted into it.
func NavOutline(tok *theme.Tokens, focused, selected, selectionOverlay bool) (ink s.Color, width float32, draw bool) {
	if focused {
		return tok.Focus.Ring, tok.Focus.Width, true
	}
	if (selectionOverlay || tok.Traits.StrokeElevation) && tok.HighContrast && selected {
		return tok.Selection.Border, 1, true
	}
	return s.Color{}, 0, false
}

// EmptyTrack returns the rail behind a meter's populated segments.
func EmptyTrack(tok *theme.Tokens, subtle bool) s.Color {
	if tok.Traits.FlatRestingSurfaces {
		return tok.Surface.Well
	}
	if subtle {
		return tok.Border.Subtle
	}
	return tok.Border.Base
}

// ReserveFill leaves the hatch and perimeter at full ink strength.
func ReserveFill(ink, surface s.Color) s.Color { return ink.Mix(surface, .88) }
