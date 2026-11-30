package actioncluster

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Layout selects how expanded action circles arrange around the trigger circle.
type Layout uint8

const (
	// LayoutAuto picks a safe fan or 90-degree corner quadrant from the trigger's
	// current viewport position.
	LayoutAuto Layout = iota
	// LayoutFanUp fans actions in a symmetric arc above the trigger.
	LayoutFanUp
	// LayoutFanDown fans actions in a symmetric arc below the trigger.
	LayoutFanDown
	// LayoutFanLeft fans actions in a symmetric arc to the left of the trigger.
	LayoutFanLeft
	// LayoutFanRight fans actions in a symmetric arc to the right of the trigger.
	LayoutFanRight
	// LayoutCornerTopLeft arranges actions across the upper-left 90-degree
	// quadrant, suited for bottom-right anchors.
	LayoutCornerTopLeft
	// LayoutCornerTopRight arranges actions across the upper-right 90-degree
	// quadrant, suited for bottom-left anchors.
	LayoutCornerTopRight
	// LayoutCornerBottomLeft arranges actions across the lower-left 90-degree
	// quadrant, suited for top-right anchors.
	LayoutCornerBottomLeft
	// LayoutCornerBottomRight arranges actions across the lower-right 90-degree
	// quadrant, suited for top-left anchors.
	LayoutCornerBottomRight
	// LayoutLineUp stacks actions vertically upward from the trigger.
	LayoutLineUp
	// LayoutLineDown stacks actions vertically downward from the trigger.
	LayoutLineDown
	// LayoutLineLeft arranges actions horizontally leftward from the trigger.
	LayoutLineLeft
	// LayoutLineRight arranges actions horizontally rightward from the trigger.
	LayoutLineRight
)

func (l Layout) core() clustercore.Layout {
	cl := clustercore.Layout(l)
	if !cl.Valid() {
		return clustercore.LayoutAuto
	}
	return cl
}

// Valid reports whether l is a recognized layout mode.
func (l Layout) Valid() bool {
	return clustercore.Layout(l).Valid()
}

// String returns the canonical lowercase identifier for l.
func (l Layout) String() string {
	return clustercore.Layout(l).String()
}

// Size selects the diameter scale of the trigger and secondary action circles.
type Size uint8

const (
	// SizeMedium uses a 44 DIP trigger and 40 DIP action circles.
	SizeMedium Size = iota
	// SizeSmall uses a compact 36 DIP trigger and 32 DIP action circles suited for
	// header and corner toolbar slots.
	SizeSmall
	// SizeLarge uses a spacious 52 DIP trigger and 46 DIP action circles.
	SizeLarge
)

// TriggerDiameter returns the trigger button diameter in DIPs.
func (s Size) TriggerDiameter() float32 {
	switch s {
	case SizeSmall:
		return theme.ControlHeightMedium
	case SizeLarge:
		return theme.ControlHeightLarge + theme.SpaceTight
	default:
		return theme.ControlHeightLarge
	}
}

// ItemDiameter returns the secondary action circle diameter in DIPs.
func (s Size) ItemDiameter() float32 {
	switch s {
	case SizeSmall:
		return theme.ControlHeightSmall + theme.SpaceMicro
	case SizeLarge:
		return theme.ControlHeightLarge + theme.SpaceHairline
	default:
		return theme.ControlHeightMedium + theme.SpaceMicro
	}
}

// IconSize returns the glyph size rendered inside each circle in DIPs.
func (s Size) IconSize() float32 {
	switch s {
	case SizeSmall:
		return theme.IconSmall
	case SizeLarge:
		return theme.IconLarge
	default:
		return theme.IconDefault
	}
}

func (s Size) defaultGap() float64 {
	switch s {
	case SizeSmall:
		return float64(theme.SpaceTight)
	case SizeLarge:
		return float64(theme.SpaceControl)
	default:
		return float64(theme.SpaceTight + theme.SpaceHairline)
	}
}

// StatusTone selects an optional semantic status dot on a secondary action circle.
type StatusTone uint8

const (
	// StatusNone omits any status indicator dot.
	StatusNone StatusTone = iota
	// StatusSuccess indicates an active or healthy state.
	StatusSuccess
	// StatusInfo indicates an informational or background state.
	StatusInfo
	// StatusWarning indicates a warning or pending state.
	StatusWarning
	// StatusDanger indicates an error or critical state.
	StatusDanger
)

// Item defines one secondary circular action in the cluster.
// Keep ID stable and unique within a cluster. Label provides both the
// accessible name and hover/focus tooltip.
type Item struct {
	ID    string
	Label string
	Icon  *ui.SVG
	// Shortcut optionally binds an unmodified single alphanumeric key (such as
	// "1", "2", or "3") while expanded and renders a compact corner key badge.
	Shortcut string
	// Active highlights the circle as a toggled or selected state.
	Active bool
	// Status optionally renders a semantic status dot at the lower-trailing rim.
	Status StatusTone
	// Pulse enables a gentle breathing ring around a non-zero Status dot when
	// motion is permitted.
	Pulse bool
	// KeepOpen keeps the cluster expanded after activating this item.
	KeepOpen bool
	// Danger applies destructive semantic styling to the item.
	Danger bool
	// Disabled renders the item unavailable and skips it in keyboard navigation.
	Disabled bool
	// OnAction optionally runs when this item is activated, in addition to
	// Options.OnSelect.
	OnAction func()
}

// Options configures a floating action cluster rendered by Cluster.
// Its zero value is safe: LayoutAuto, SizeMedium, click/keyboard toggle, and
// localized fallback accessible labels.
type Options struct {
	// Label sets the trigger accessible name and tooltip while collapsed.
	Label string
	// CloseLabel sets the trigger accessible name and tooltip while expanded.
	CloseLabel string
	// Icon optionally replaces the default vector "+" trigger glyph while
	// collapsed. When nil, the built-in "+" smoothly rotates 45 degrees into "x".
	Icon *ui.SVG
	// CloseIcon optionally replaces the default vector "x" glyph while expanded.
	CloseIcon *ui.SVG
	// Layout selects the expansion geometry (defaults to LayoutAuto).
	Layout Layout
	// Size selects the circle diameter ladder (defaults to SizeMedium).
	Size Size
	// Orbit optionally overrides the radial separation for fan and corner layouts
	// in DIPs. Non-positive values derive spacing from Size.
	Orbit float32
	// HoverOpen optionally opens the cluster after a brief pointer dwell over the
	// trigger and retracts once the pointer leaves the cluster corridor.
	HoverOpen bool
	// Disabled makes the trigger unavailable and closes any open expansion.
	Disabled bool
	// ReduceMotion snaps transitions immediately in addition to system
	// Preferences.ReduceMotion.
	ReduceMotion bool
	// Appearance optionally overrides theme tokens when matching c.Theme().
	Appearance *theme.Appearance
	// OnSelect runs whenever an enabled item is activated.
	OnSelect func(id string)
}
