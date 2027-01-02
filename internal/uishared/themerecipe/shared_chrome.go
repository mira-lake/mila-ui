package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SeamInk returns the resting stroke between adjoining panes.
func SeamInk(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// ActiveSeamInk returns the hover or drag stroke between adjoining panes.
func ActiveSeamInk(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Strong
	}
	return tok.Action.Primary
}

// QuietActionEdges returns the hover and press strokes of a quiet action.
func QuietActionEdges(tok *theme.Tokens) (hover, press s.Color) {
	if tok == nil {
		return s.Color{}, s.Color{}
	}
	if tok.HighContrast {
		return tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed
	}
	return s.Transparent, s.Transparent
}

// SelectedActionEdge keeps the snapshot's selection outline for quiet actions.
func SelectedActionEdge(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.HighContrast {
		return tok.Selection.Outline
	}
	return s.Transparent
}

// FilledEdge returns the resting or focused border of an enabled filled field.
func FilledEdge(tok *theme.Tokens, focused bool) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if focused || tok.HighContrast {
		return tok.Border.Strong
	}
	return s.Transparent
}

// EditableTriggerSurface returns FieldSurface in Light mode and fallback in
// other appearances so dark and pure-black triggers preserve their resting fill.
func EditableTriggerSurface(tok *theme.Tokens, fallback s.Color) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Mode == theme.AppearanceLight {
		return tok.FieldSurface()
	}
	return fallback
}

// DangerTileEdge separates a destructive icon tile from its backdrop.
func DangerTileEdge(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.HighContrast {
		return tok.Status.Danger.Text
	}
	return tok.Status.Danger.Border
}

// FocusPlan controls the native keyboard focus indicator.
type FocusPlan struct{ NativeRing bool }

// ComposerFocus keeps the outer ring off where a perimeter stroke supplies focus.
func ComposerFocus(tok *theme.Tokens) FocusPlan {
	if tok == nil {
		return FocusPlan{}
	}
	return FocusPlan{NativeRing: !tok.Traits.StrokeElevation}
}

// RingPlan places a native focus ring.
type RingPlan struct {
	NativeRing bool
	Offset     float32
}

// FilterFocus insets the native ring inside an inline filter. A perimeter
// stroke supplies focus instead and keeps the toolbar's outer offset, which
// still reserves room when focus scrolls the button into view.
func FilterFocus(tok *theme.Tokens) RingPlan {
	if tok == nil {
		return RingPlan{}
	}
	if tok.Traits.StrokeElevation {
		return RingPlan{Offset: 1}
	}
	return RingPlan{NativeRing: true, Offset: -3}
}

// NavRest returns the background of an idle, unselected destination.
func NavRest(tok *theme.Tokens) s.Color {
	if tok == nil {
		return s.Color{}
	}
	if tok.Traits.FlatRestingSurfaces {
		return tok.Surface.Canvas
	}
	return s.Transparent
}

// NavOutline gives focus priority over the selected stroke. A host that
// explicitly requests the selection overlay has already opted into it.
func NavOutline(tok *theme.Tokens, focused, selected, selectionOverlay bool) (ink s.Color, width float32, draw bool) {
	if tok == nil {
		return s.Color{}, 0, false
	}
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
	if tok == nil {
		return s.Color{}
	}
	if tok.Traits.FlatRestingSurfaces || tok.HighContrast {
		return tok.Surface.Well
	}
	if subtle {
		return tok.Border.Subtle
	}
	return tok.Border.Base
}

// ReserveFill leaves the hatch and perimeter at full ink strength.
func ReserveFill(ink, surface s.Color) s.Color { return ink.Mix(surface, .88) }
