package theme

import "github.com/egoist/mygo/ui"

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
	oledEdgeRest  = ui.Hex("#2e2e2e")
	oledEdgeHover = ui.Hex("#454545")
	oledEdgeFocus = ui.Hex("#5c5c5c")
)

// OLEDFrameBorder returns the 1-DIP perimeter border color for an OLED
// pure-black container in standard or high-contrast appearances with zero
// per-call allocations.
func (tok Tokens) OLEDFrameBorder(state OLEDFrameState) ui.Color {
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

// ApplyOLEDFrame styles el as a pure #000000 OLED container with a uniform
// 1-DIP perimeter border, the requested corner radius, and zero shadow.
// It clears any active material before applying the solid black fill.
func (tok Tokens) ApplyOLEDFrame(el ui.Element, radius float32, state OLEDFrameState) ui.Element {
	return el.
		LinearGradient(ui.LinearGradient{}).
		Background(rgb000000).
		Border(BorderWidthBase, tok.OLEDFrameBorder(state)).
		Radius(radius).
		NoShadow()
}
