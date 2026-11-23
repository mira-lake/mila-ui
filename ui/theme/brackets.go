package theme

import "github.com/egoist/mygo/ui"

// CornerBracketState selects the luminance tier of OLED pure-black corner
// brackets across resting, hovered, and focused containers.
type CornerBracketState uint8

const (
	// CornerBracketRest renders quiet structural corner locks at rest.
	CornerBracketRest CornerBracketState = iota
	// CornerBracketHover brightens corner locks and lifts the mid-edge hairline on hover.
	CornerBracketHover
	// CornerBracketFocus elevates corner locks to crisp white for active or focused containers.
	CornerBracketFocus
)

// CornerBracketSpec defines one concrete OLED pure-black container frame:
// a 1 DIP perimeter hairline paired with four micro-rounded 1 DIP corner
// brackets painted via DrawOver.
type CornerBracketSpec struct {
	Arm         float32
	StrokeWidth float32
	MidBorder   ui.Color
	Bracket     ui.Color
}

const (
	oledCardBracketArm  float32 = 14
	oledPanelBracketArm float32 = 18
)

var (
	oledPureBlack    = ui.Hex("#000000")
	oledPureWhite    = ui.Hex("#ffffff")
	oledMidRest      = ui.Hex("#2e2e2e")
	oledMidHover     = ui.Hex("#454545")
	oledMidFocus     = ui.Hex("#5c5c5c")
	oledBracketRest  = ui.Hex("#bdbdbd")
	oledBracketHover = ui.Hex("#e6e6e6")
)

// OLEDCornerSpec resolves the OLED pure-black container frame spec for standard
// or high-contrast appearances with zero per-call allocations or hex parsing.
func (tok Tokens) OLEDCornerSpec(panel bool, state CornerBracketState) CornerBracketSpec {
	arm := oledCardBracketArm
	if panel {
		arm = oledPanelBracketArm
	}
	if tok.HighContrast {
		mid := tok.Border.Base
		switch state {
		case CornerBracketHover:
			mid = tok.Border.Strong
		case CornerBracketFocus:
			mid = tok.Focus.Ring
		}
		return CornerBracketSpec{
			Arm:         arm,
			StrokeWidth: BorderWidthBase,
			MidBorder:   mid,
			Bracket:     oledPureWhite,
		}
	}
	spec := CornerBracketSpec{
		Arm:         arm,
		StrokeWidth: BorderWidthBase,
		MidBorder:   oledMidRest,
		Bracket:     oledBracketRest,
	}
	switch state {
	case CornerBracketHover:
		spec.MidBorder = oledMidHover
		spec.Bracket = oledBracketHover
	case CornerBracketFocus:
		spec.MidBorder = oledMidFocus
		spec.Bracket = oledPureWhite
	}
	return spec
}

// PaintCornerBrackets draws four micro-rounded L-shaped corner brackets aligned
// identically to r's continuous rounded rectangle border with zero blur, zero
// shadow, and zero extra layout nodes.
func PaintCornerBrackets(p *ui.Painter, r ui.Rect, radius float32, spec CornerBracketSpec) {
	if r.W <= 0 || r.H <= 0 || spec.Bracket.A == 0 || spec.Arm <= 0 {
		return
	}
	w := spec.StrokeWidth
	if w <= 0 {
		w = BorderWidthBase
	}
	armX := min(spec.Arm, r.W*0.5)
	armY := min(spec.Arm, r.H*0.5)
	// Expand outer clip sides by 1 DIP so snapped corner pixels are never clipped
	// while inner arm ends cut cleanly at armX/armY.
	const pad float32 = 1
	corners := [4]ui.Rect{
		{X: r.X - pad, Y: r.Y - pad, W: armX + pad, H: armY + pad},
		{X: r.X + r.W - armX, Y: r.Y - pad, W: armX + pad, H: armY + pad},
		{X: r.X - pad, Y: r.Y + r.H - armY, W: armX + pad, H: armY + pad},
		{X: r.X + r.W - armX, Y: r.Y + r.H - armY, W: armX + pad, H: armY + pad},
	}
	for _, clip := range corners {
		p.Clip(clip, 0, func() {
			p.Stroke(r, spec.Bracket, radius, w)
		})
	}
}

// ApplyCornerBrackets styles el as a pure #000000 OLED container with a 1 DIP
// dark-gray perimeter hairline, micro-rounded radius, zero shadow, and four
// corner brackets painted via DrawOver.
//
// Because MyGo's Element.DrawOver replaces any existing post-paint callback on
// el, elements that already register DrawOver (such as ui.Table or anchored
// menus) should compose PaintCornerBrackets inside a single DrawOver callback.
func ApplyCornerBrackets(el ui.Element, radius float32, spec CornerBracketSpec) ui.Element {
	return el.
		Background(oledPureBlack).
		Border(BorderWidthBase, spec.MidBorder).
		Radius(radius).
		NoShadow().
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			PaintCornerBrackets(p, r, radius, spec)
		})
}
