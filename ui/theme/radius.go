package theme

import "math"

// RadiusStyle selects the global corner-radius personality across controls,
// cards, and floating panels. The zero value is RadiusCompact.
type RadiusStyle uint8

const (
	// RadiusCompact is the zero-value default: restrained small corners (2/3/4/5/6).
	RadiusCompact RadiusStyle = iota
	// RadiusSharp removes container and control rounding for crisp square corners (0/0/0/0/0).
	RadiusSharp
	// RadiusSoft applies generous rounding calibrated to the 24-44 DIP height ladder (3/5/8/10/12).
	RadiusSoft
)

// RadiusTokens hold the resolved corner-radius ladder for an adopted appearance.
// Pill stays 999 across all styles so true pills and circular controls remain locked.
type RadiusTokens struct {
	Style   RadiusStyle
	Micro   float32
	Small   float32
	Control float32
	Card    float32
	Panel   float32
	Pill    float32
}

// RadiusTokensFor returns the corner-radius ladder for style without allocation.
// Unknown style values normalize to RadiusCompact.
func RadiusTokensFor(style RadiusStyle) RadiusTokens {
	switch style {
	case RadiusSharp:
		return RadiusTokens{Style: RadiusSharp, Micro: 0, Small: 0, Control: 0, Card: 0, Panel: 0, Pill: RadiusPill}
	case RadiusSoft:
		return RadiusTokens{Style: RadiusSoft, Micro: 3, Small: 5, Control: 8, Card: 10, Panel: 12, Pill: RadiusPill}
	default:
		return RadiusTokens{Style: RadiusCompact, Micro: RadiusMicro, Small: RadiusSmall, Control: RadiusControl, Card: RadiusCard, Panel: RadiusPanel, Pill: RadiusPill}
	}
}

// OuterRadius returns the strictly concentric outer corner radius for a
// container wrapping a child of radius inner across edge distance inset
// (padding plus outer border width). Square children (inner <= 0) keep a sharp
// outer container (0); full capsule pills (inner >= RadiusPill) remain
// RadiusPill; non-finite inputs return 0.
func OuterRadius(inner, inset float32) float32 {
	if math.IsNaN(float64(inner)) || math.IsInf(float64(inner), 0) || inner <= 0 {
		return 0
	}
	if inner >= RadiusPill {
		return RadiusPill
	}
	if math.IsNaN(float64(inset)) || math.IsInf(float64(inset), 0) {
		return 0
	}
	if inset < 0 {
		inset = 0
	}
	return inner + inset
}
func radiusFromControl(control float32) RadiusTokens {
	style := RadiusCompact
	switch {
	case control <= 0:
		style = RadiusSharp
	case control >= 8:
		style = RadiusSoft
	}
	radius := RadiusTokensFor(style)
	radius.Control = max(0, control)
	return radius
}
