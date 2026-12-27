package theme

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Supplemental spacing tokens fill the high-frequency gaps in the 4-DIP grid
// alongside SpaceMicro (4), SpaceInline (6), SpaceControl (12), SpaceSection (24),
// and SpacePage (32). Prefer 4-DIP multiples for new layouts; SpaceInline (6) is
// retained for compact icon+label pairs.
const (
	// SpaceHairline is a 2 DIP micro gap for tight icon-badge or stacked detail pairs.
	SpaceHairline float32 = 2
	// SpaceTight is an 8 DIP gap between closely related controls or heading/body pairs.
	SpaceTight float32 = 8
	// SpaceGroup is a 16 DIP gap between related interface groups and standard card padding.
	SpaceGroup float32 = 16
	// SpacePanel is a 20 DIP inner padding for reading surfaces and spacious panels.
	SpacePanel float32 = 20
)

// Corner radius scale shared across indicators, controls, cards, floating panels
// and capsule pills. radiusPanel (6) remains defined in theme.go. All three
// appearances share this exact small-radius ladder with zero shape shift.
const (
	// radiusMicro is a 2 DIP corner radius for compact status bars and ticks.
	radiusMicro float32 = 2
	// radiusSmall is a 3 DIP corner radius for tags, compact chips and inner controls.
	radiusSmall float32 = 3
	// radiusControl is the standard 4 DIP corner radius for buttons, inputs and rows.
	radiusControl float32 = 4
	// radiusCard is a 5 DIP corner radius for cards, callouts and grouped sections.
	radiusCard float32 = 5
	// RadiusPill produces a full-capsule corner radius on bounded controls and badges.
	RadiusPill float32 = 999
)

// NestedRadius returns the strictly concentric inner corner radius for a child
// inset inside a rounded container: max(0, outer - max(0, inset)), where inset is the
// full edge distance (container padding plus container border width). Full
// capsule pills (outer >= RadiusPill) remain RadiusPill; non-finite or
// non-positive outer radii return 0.
func NestedRadius(outer, inset float32) float32 {
	if math.IsNaN(float64(outer)) || math.IsInf(float64(outer), 0) || outer <= 0 {
		return 0
	}
	if outer >= RadiusPill {
		return RadiusPill
	}
	if math.IsNaN(float64(inset)) || math.IsInf(float64(inset), 0) {
		return 0
	}
	if inset < 0 {
		inset = 0
	}
	inner := outer - inset
	if inner <= 0 {
		return 0
	}
	return inner
}

// ControlSize selects a fixed control height and associated icon size.
type ControlSize int

const (
	// ControlMedium is the standard 36 DIP control.
	ControlMedium ControlSize = iota
	// ControlSmall is the compact 28 DIP control.
	ControlSmall
	// ControlLarge is the 44 DIP control for touch and spacious surfaces.
	ControlLarge
	// ControlCompact is the 24 DIP high-density control.
	ControlCompact
	// ControlMini is the 20 DIP micro control.
	ControlMini
)

// Height returns the control height in DIPs, defaulting to ControlMedium.
func (s ControlSize) Height() float32 {
	switch s {
	case ControlMini:
		return ControlHeightMini
	case ControlCompact:
		return ControlHeightCompact
	case ControlSmall:
		return ControlHeightSmall
	case ControlLarge:
		return ControlHeightLarge
	default:
		return ControlHeightMedium
	}
}

// IconSize returns the associated glyph size in DIPs, defaulting to ControlMedium.
func (s ControlSize) IconSize() float32 {
	switch s {
	case ControlMini, ControlCompact:
		return IconMicro
	case ControlSmall:
		return IconSmall
	case ControlLarge:
		return IconLarge
	default:
		return IconDefault
	}
}

// Control height ladder shared by buttons, inputs, and toolbar items so
// single-row controls align cleanly at every density. Note that framed
// containers such as segmented groups add outer track padding around inner
// items of these heights.
const (
	// ControlHeightMini is a 20 DIP micro height for inline chip actions and compact clear triggers.
	ControlHeightMini float32 = 20
	// ControlHeightCompact is a 24 DIP dense height for inline chips and table tools.
	ControlHeightCompact float32 = 24
	// ControlHeightSmall is a 28 DIP compact desktop control height.
	ControlHeightSmall float32 = 28
	// ControlHeightMedium is the standard 36 DIP control height.
	ControlHeightMedium float32 = 36
	// ControlHeightLarge is a 44 DIP spacious or touch-friendly control height.
	ControlHeightLarge float32 = 44
)

// Border stroke widths in DIPs.
const (
	// BorderWidthBase is the standard 1 DIP neutral or semantic hairline stroke.
	BorderWidthBase float32 = 1
	// BorderWidthStrong is a 2 DIP emphasized stroke for active frames and focus rings.
	BorderWidthStrong float32 = 2
)

// Finite motion durations in milliseconds. Honor system ReduceMotion by snapping
// to DurationInstant while preserving clear state indicators. DurationPress and
// DurationRelease preserve the tactile press/release feel established by buttons
// and tags alongside the standard transition ladder.
const (
	// DurationInstant disables transition time when reduced motion is requested.
	DurationInstant time.Duration = 0
	// DurationPress is 60 ms for immediate tactile press compression on buttons and tags.
	DurationPress time.Duration = 60 * time.Millisecond
	// DurationFast is 120 ms for immediate hover, focus and micro-indicator feedback.
	DurationFast time.Duration = 120 * time.Millisecond
	// DurationNormal is 180 ms for popovers, menus, disclosures and active indicators.
	DurationNormal time.Duration = 180 * time.Millisecond
	// DurationSlow is 260 ms for dialogs, drawers and larger surface transitions.
	DurationSlow time.Duration = 260 * time.Millisecond
	// DurationSpring is 320 ms for finite layout reorder and elastic settles.
	DurationSpring time.Duration = 320 * time.Millisecond
	// DurationRelease is 450 ms for elastic spring release recovery on tactile controls.
	DurationRelease time.Duration = 450 * time.Millisecond
)

// ShadowSpec defines one elevation shadow layer. A zero-alpha Color indicates
// no shadow (for example in OLED Pure Black, where elevation relies on strokes).
type ShadowSpec struct {
	// X is the horizontal shadow offset in DIPs.
	X float32
	// Y is the vertical shadow offset in DIPs.
	Y float32
	// Blur is the Gaussian blur radius in DIPs.
	Blur float32
	// Spread expands or contracts the shadow footprint in DIPs.
	Spread float32
	// Color is the shadow RGBA color; zero alpha disables the shadow.
	Color s.Color
}

// Paint draws the shadow around box using radius for each corner.
func (sh ShadowSpec) Paint(p *ui.Painter, box ui.Rect, radius float32) {
	if sh.Color.A != 0 {
		p.Shadow(box, radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
	}
}

// BoxShadow converts sh to a style.BoxShadow. When sh.Color has zero alpha, it
// returns a zero BoxShadow so s.Shadow clears previously applied shadows.
func (sh ShadowSpec) BoxShadow() s.BoxShadow {
	if sh.Color.A == 0 {
		return s.BoxShadow{}
	}
	return s.BoxShadow{
		X:      sh.X,
		Y:      sh.Y,
		Blur:   sh.Blur,
		Spread: sh.Spread,
		Color:  sh.Color,
	}
}

// Attr returns a style.Attr applying sh. When sh.Color has zero alpha (such as
// Shadow.None or every shadow in OLED Pure Black), it explicitly clears
// previously applied shadows via s.Shadow(s.BoxShadow{}).
func (sh ShadowSpec) Attr() s.Attr {
	return s.Shadow(sh.BoxShadow())
}

// ShadowTokens define the five-step elevation shadow ladder across appearances,
// plus LightSubtle for light-only hairline lift. Every level collapses to
// transparent in OLED Pure Black.
type ShadowTokens struct {
	// None represents a disabled shadow with zero alpha.
	None ShadowSpec
	// Subtle is a light hairline lift for low-elevation resting surfaces.
	Subtle ShadowSpec
	// Card is the standard elevation shadow for cards and raised containers.
	Card ShadowSpec
	// Floating is the elevation shadow for menus, popovers, and floating panels.
	Floating ShadowSpec
	// Modal is the deepest elevation shadow for dialogs and modal sheets.
	Modal ShadowSpec
	// LightSubtle matches Subtle in AppearanceLight and is zero in AppearanceDark
	// and AppearanceBlack so light-only card shadows need no mode branch.
	LightSubtle ShadowSpec
}
