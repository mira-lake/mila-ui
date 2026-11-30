package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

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
	radius := tok.Radius.Card
	if panel {
		radius = tok.Radius.Panel
		arm = oledPanelBracketArm
	}
	arm = cornerArm(arm, radius)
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

func cornerArm(base, radius float32) float32 {
	return max(base, float32(math.Ceil(1.528665*float64(radius)+6.3)))
}

func finiteFloat32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// PaintCornerBrackets draws four micro-rounded L-shaped corner brackets aligned
// identically to r's continuous rounded rectangle border with zero blur, zero
// shadow, and zero extra layout nodes.
func PaintCornerBrackets(p *ui.Painter, r ui.Rect, radius float32, spec CornerBracketSpec) {
	if p == nil || spec.Bracket.A == 0 ||
		!finiteFloat32(r.X) || !finiteFloat32(r.Y) || !finiteFloat32(r.W) || !finiteFloat32(r.H) ||
		!(r.W > 0) || !(r.H > 0) || !finiteFloat32(spec.Arm) || !(spec.Arm > 0) {
		return
	}
	w := spec.StrokeWidth
	if !finiteFloat32(w) || !(w > 0) {
		w = BorderWidthBase
	}
	if !finiteFloat32(radius) || !(radius > 0) {
		radius = 0
	}
	halfW := r.W * 0.5
	halfH := r.H * 0.5
	arm := cornerArm(spec.Arm, radius)
	armX := min(arm, halfW)
	armY := min(arm, halfH)
	// Fast path: when all four arms meet along both axes, one continuous stroke
	// paints the exact perimeter without four clip passes.
	if armX >= halfW && armY >= halfH {
		p.Stroke(r, spec.Bracket, radius, w)
		return
	}
	// Expand outer clip sides by at least 1 DIP (or half stroke width) so snapped
	// corner pixels are never clipped while inner arm ends cut cleanly at armX/armY.
	pad := max(float32(1), w*0.5)
	corners := [4]ui.Rect{
		{X: r.X - pad, Y: r.Y - pad, W: armX + pad, H: armY + pad},
		{X: r.X + r.W - armX, Y: r.Y - pad, W: armX + pad, H: armY + pad},
		{X: r.X - pad, Y: r.Y + r.H - armY, W: armX + pad, H: armY + pad},
		{X: r.X + r.W - armX, Y: r.Y + r.H - armY, W: armX + pad, H: armY + pad},
	}
	clips := corners[:]
	switch {
	case armX == halfW:
		corners[1] = corners[2]
		corners[0].W = r.W + 2*pad
		corners[1].W = r.W + 2*pad
		clips = corners[:2]
	case armY == halfH:
		corners[0].H = r.H + 2*pad
		corners[1].H = r.H + 2*pad
		clips = corners[:2]
	}
	for _, clip := range clips {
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
