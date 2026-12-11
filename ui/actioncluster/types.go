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
	// Icon optionally provides the SVG glyph rendered inside the action circle.
	// When nil, a minimal dot glyph is drawn as a fallback.
	Icon *ui.SVG
	// Shortcut optionally binds an unmodified single ASCII letter or digit (such
	// as "1", "2", or "a") while expanded and renders a compact corner key badge.
	// Leading/trailing whitespace is trimmed and ASCII letters are folded to
	// uppercase. Disabled items are skipped without claiming a key; duplicate
	// keys are ignored after the first enabled item claims them. While expanded,
	// shortcuts are suppressed whenever c.FocusTakesText() is true.
	Shortcut string
	// Active highlights the circle as a toggled or selected state.
	Active bool
	// Status optionally renders a semantic status dot at the lower-trailing rim.
	Status StatusTone
	// Pulse enables a gentle breathing ring around a non-zero Status dot when
	// motion is permitted.
	Pulse bool
	// KeepOpen keeps the cluster expanded after activating this item. When false,
	// Cluster writes open.Set(false) before invoking Options.OnSelect and
	// Item.OnAction.
	KeepOpen bool
	// Danger applies destructive semantic styling to the item.
	Danger bool
	// Disabled renders the item unavailable, skips it in keyboard navigation, and
	// prevents it from claiming Shortcut.
	Disabled bool
	// OnAction optionally runs when this item is activated, after
	// Options.OnSelect.
	OnAction func()
}

// Options configures a floating action cluster rendered by Cluster.
// Its zero value is safe: LayoutAuto, SizeMedium, click/keyboard toggle, and
// localized fallback accessible labels. Reactive *Func fields override their
// corresponding static fields when non-nil.
type Options struct {
	// Label sets the trigger accessible name and tooltip while collapsed.
	// When empty or whitespace-only, Cluster resolves a localized default:
	// Chinese ("zh*") locales use the Chinese catalog, other locales prefer any
	// host-registered mila.* override matching c.Locale(), and unmatched locales
	// fall back to English.
	Label string
	// LabelFunc reactively overrides Label when non-nil.
	LabelFunc func() string
	// CloseLabel sets the trigger accessible name and tooltip while expanded.
	// When empty or whitespace-only, it uses the same localized fallback rules as
	// Label.
	CloseLabel string
	// CloseLabelFunc reactively overrides CloseLabel when non-nil.
	CloseLabelFunc func() string
	// Icon optionally replaces the default vector "+" trigger glyph while
	// collapsed. When both Icon and CloseIcon are nil, the built-in "+" smoothly
	// rotates 45 degrees into "x". When only one of Icon or CloseIcon is set, the
	// omitted side uses the built-in "+" or "x" and cross-fades with rotation.
	Icon *ui.SVG
	// CloseIcon optionally replaces the default vector "x" glyph while expanded.
	// See Icon for single-sided override behavior.
	CloseIcon *ui.SVG
	// Layout selects the expansion geometry (defaults to LayoutAuto).
	Layout Layout
	// LayoutFunc reactively overrides Layout when non-nil.
	LayoutFunc func() Layout
	// Size selects the circle diameter ladder (defaults to SizeMedium).
	Size Size
	// SizeFunc reactively overrides Size when non-nil.
	SizeFunc func() Size
	// Orbit optionally overrides the radial separation for fan and corner layouts
	// (including LayoutAuto when it picks a fan or corner) in DIPs. Non-positive
	// or non-finite values derive spacing from Size, and small values expand to
	// avoid overlapping circles. Straight-line layouts (LayoutLine*) ignore Orbit.
	Orbit float32
	// OrbitFunc reactively overrides Orbit when non-nil.
	OrbitFunc func() float32
	// HoverOpen optionally opens the cluster by setting open.Set(true) after a
	// brief pointer dwell over the trigger (when hover input is available) and
	// retracts (open.Set(false)) after a short grace period once the pointer
	// leaves the cluster corridor. Explicit click or keyboard toggling takes
	// ownership of open until dismissed, and clicking closed suppresses immediate
	// hover re-opening until the pointer leaves the trigger.
	HoverOpen bool
	// HoverOpenFunc reactively overrides HoverOpen when non-nil.
	HoverOpenFunc func() bool
	// Disabled makes the trigger unavailable and closes any open expansion.
	Disabled bool
	// DisabledFunc reactively overrides Disabled when non-nil.
	DisabledFunc func() bool
	// ReduceMotion snaps transitions immediately in addition to system
	// Preferences.ReduceMotion.
	ReduceMotion bool
	// ReduceMotionFunc reactively overrides ReduceMotion when non-nil.
	ReduceMotionFunc func() bool
	// OnSelect runs whenever an enabled item is activated, before Item.OnAction.
	OnSelect func(id string)
}

func (o Options) label() string {
	if o.LabelFunc != nil {
		return o.LabelFunc()
	}
	return o.Label
}

func (o Options) closeLabel() string {
	if o.CloseLabelFunc != nil {
		return o.CloseLabelFunc()
	}
	return o.CloseLabel
}

func (o Options) layout() Layout {
	if o.LayoutFunc != nil {
		return o.LayoutFunc()
	}
	return o.Layout
}

func (o Options) size() Size {
	if o.SizeFunc != nil {
		return o.SizeFunc()
	}
	return o.Size
}

func (o Options) orbit() float32 {
	if o.OrbitFunc != nil {
		return o.OrbitFunc()
	}
	return o.Orbit
}

func (o Options) hoverOpen() bool {
	if o.HoverOpenFunc != nil {
		return o.HoverOpenFunc()
	}
	return o.HoverOpen
}

func (o Options) disabled() bool {
	if o.DisabledFunc != nil {
		return o.DisabledFunc()
	}
	return o.Disabled
}

func (o Options) reduceMotion() bool {
	if o.ReduceMotionFunc != nil {
		return o.ReduceMotionFunc()
	}
	return o.ReduceMotion
}
