package theme

import s "github.com/egoist/mygo/style"

// OLEDFrameState selects the border luminance tier of an OLED pure-black
// container across resting, hovered, and focused states.
type OLEDFrameState uint8

const (
	// OLEDFrameRest renders a quiet dark-gray perimeter hairline at rest.
	OLEDFrameRest OLEDFrameState = iota
	// OLEDFrameHover lifts the perimeter hairline slightly on hover.
	OLEDFrameHover
	// OLEDFrameFocus elevates the perimeter hairline for active or focused containers.
	OLEDFrameFocus
)

var (
	oledEdgeRest  = s.RGB(0x2E, 0x2E, 0x2E)
	oledEdgeHover = s.RGB(0x45, 0x45, 0x45)
	oledEdgeFocus = s.RGB(0x5C, 0x5C, 0x5C)
)

// OLEDFrameBorder returns the 1-DIP perimeter border color for an OLED
// pure-black container in standard or high-contrast appearances with zero
// per-call allocations.
func (tok Tokens) OLEDFrameBorder(state OLEDFrameState) s.Color {
	return tok.oledFrameBorder(state)
}

func (tok *Tokens) oledFrameBorder(state OLEDFrameState) s.Color {
	if tok.HighContrast {
		switch state {
		case OLEDFrameHover:
			return tok.Border.Strong
		case OLEDFrameFocus:
			return tok.Focus.Ring
		default:
			return tok.Border.Base
		}
	}
	switch state {
	case OLEDFrameHover:
		return oledEdgeHover
	case OLEDFrameFocus:
		return oledEdgeFocus
	default:
		return oledEdgeRest
	}
}

// OLEDFrameStyle returns a style.Attr styling a pure #000000 OLED container
// with a uniform 1-DIP perimeter border, the requested corner radius, and zero
// shadow. Pair with Element.Material(nil) when switching away from a translucent
// floating material.
//
// Deprecated: Use FrameStyle on pure-black tokens for a fixed black frame,
// or on the current tokens for an appearance-aware card.
func (tok Tokens) OLEDFrameStyle(radius float32, state OLEDFrameState) s.Attr {
	if state > OLEDFrameFocus {
		state = OLEDFrameRest
	}
	return tok.frameStyle(radius, state, true)
}

// FrameStyle returns a card face with a 1-DIP border and the given radius.
// Focus takes precedence over hover. Stroke elevation uses a pure black
// face and clears the shadow. Nil tokens or empty frame inputs set no attributes.
func (tok *Tokens) FrameStyle(radius float32, hovered, focused bool) s.Attr {
	if tok == nil || (!tok.Traits.StrokeElevation && tok.Surface.Card == (s.Color{}) &&
		tok.Border.Frame == (s.Color{}) && tok.Border.FrameHover == (s.Color{}) &&
		tok.Border.FrameFocus == (s.Color{}) && tok.Shadow.Card == (ShadowSpec{})) {
		return s.Attr{}
	}
	state := OLEDFrameRest
	if focused {
		state = OLEDFrameFocus
	} else if hovered {
		state = OLEDFrameHover
	}
	return tok.frameStyle(radius, state, tok.Traits.StrokeElevation)
}

type framePaint struct {
	face, edge s.Color
	shadow     ShadowSpec
}

func (tok *Tokens) framePaint(state OLEDFrameState, stroke bool) framePaint {
	if stroke {
		return framePaint{face: rgb000000, edge: tok.oledFrameBorder(state)}
	}
	edge := tok.Border.Frame
	switch state {
	case OLEDFrameHover:
		edge = tok.Border.FrameHover
	case OLEDFrameFocus:
		edge = tok.Border.FrameFocus
	}
	return framePaint{tok.Surface.Card, edge, tok.Shadow.Card}
}

//go:noinline
func (p framePaint) style(radius float32) s.Attr {
	return s.Of(s.Background(p.face), s.BorderWidth(BorderWidthBase), s.BorderColor(p.edge), s.Radius(radius), p.shadow.Attr())
}

func (tok *Tokens) frameStyle(radius float32, state OLEDFrameState, stroke bool) s.Attr {
	paint := tok.framePaint(state, stroke)
	if frames := tok.Recipes.frames; frames != nil && frames.paint[state] == paint {
		switch radius {
		case frames.card:
			return frames.styles[0][state]
		case frames.panel:
			return frames.styles[1][state]
		}
	}
	return paint.style(radius)
}

type frameRecipes struct {
	card, panel float32
	paint       [3]framePaint
	styles      [2][3]s.Attr
}

func buildFrames(tok *Tokens) *frameRecipes {
	f := &frameRecipes{card: tok.Radius.Card, panel: tok.Radius.Panel}
	for i := range f.paint {
		paint := tok.framePaint(OLEDFrameState(i), tok.Traits.StrokeElevation)
		f.paint[i] = paint
		f.styles[0][i] = paint.style(f.card)
		f.styles[1][i] = paint.style(f.panel)
	}
	return f
}
