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
func (tok Tokens) OLEDFrameStyle(radius float32, state OLEDFrameState) s.Attr {
	edge := tok.oledFrameBorder(state)
	if state > OLEDFrameFocus {
		state = OLEDFrameRest
	}
	if frames := tok.Recipes.frames; frames != nil && frames.edges[state] == edge {
		switch radius {
		case frames.card:
			return frames.styles[0][state]
		case frames.panel:
			return frames.styles[1][state]
		}
	}
	return frameStyle(radius, edge)
}

type oledFrames struct {
	card, panel float32
	edges       [3]s.Color
	styles      [2][3]s.Attr
}

func buildFrames(tok *Tokens) *oledFrames {
	f := &oledFrames{card: tok.Radius.Card, panel: tok.Radius.Panel}
	for i := range f.edges {
		edge := tok.oledFrameBorder(OLEDFrameState(i))
		f.edges[i] = edge
		f.styles[0][i] = frameStyle(f.card, edge)
		f.styles[1][i] = frameStyle(f.panel, edge)
	}
	return f
}

func frameStyle(radius float32, edge s.Color) s.Attr {
	return s.Of(
		s.Background(rgb000000),
		s.BorderWidth(BorderWidthBase),
		s.BorderColor(edge),
		s.Radius(radius),
		s.Shadow(s.BoxShadow{}),
	)
}
