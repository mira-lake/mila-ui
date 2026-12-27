package theme

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
)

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

// IsZero reports whether r is the default RadiusCompact style.
func (r RadiusStyle) IsZero() bool { return r == RadiusCompact }

// String returns the canonical string name of the radius style.
func (r RadiusStyle) String() string {
	switch r {
	case RadiusSharp:
		return "sharp"
	case RadiusSoft:
		return "soft"
	default:
		return "compact"
	}
}

// MarshalJSON encodes RadiusStyle as its canonical string name.
func (r RadiusStyle) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

// UnmarshalJSON decodes a string radius style ("", "compact", "sharp", "soft") or null.
func (r *RadiusStyle) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*r = RadiusCompact
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return err
	}
	switch s {
	case "", "compact":
		*r = RadiusCompact
	case "sharp":
		*r = RadiusSharp
	case "soft":
		*r = RadiusSoft
	default:
		return fmt.Errorf("theme: unknown radius style %q", s)
	}
	return nil
}

// RadiusTokens hold the resolved corner-radius ladder for an adopted appearance.
// Pill stays 999 across all styles so true pills and circular controls remain locked.
type RadiusTokens struct {
	// Style is the normalized corner-radius personality backing this ladder.
	Style RadiusStyle
	// Micro is the smallest corner radius in DIPs for status bars, ticks, and inline match highlights.
	Micro float32
	// Small is the corner radius in DIPs for tags, compact chips, and inner controls.
	Small float32
	// Control is the standard corner radius in DIPs for buttons, inputs, and interactive rows.
	Control float32
	// Card is the corner radius in DIPs for cards, callouts, and framed sections.
	Card float32
	// Panel is the corner radius in DIPs for floating panels, menus, and dialogs.
	Panel float32
	// Pill is the capsule corner radius (RadiusPill) for fully rounded badges and pills.
	Pill float32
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
		return RadiusTokens{Style: RadiusCompact, Micro: radiusMicro, Small: radiusSmall, Control: radiusControl, Card: radiusCard, Panel: radiusPanel, Pill: RadiusPill}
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
	if math.IsNaN(float64(inset)) || math.IsInf(float64(inset), 0) {
		return 0
	}
	if inner >= RadiusPill {
		return RadiusPill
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
