package compare

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Interaction selects which region of Compare responds to pointer dragging.
type Interaction uint8

const (
	// SurfaceDrag lets pointer presses and drags anywhere on the viewport move
	// the divider, and clicks glide it to the clicked position. Child controls
	// inside before and after ignore pointer and keyboard input.
	SurfaceDrag Interaction = iota
	// HandleOnly restricts pointer dragging to the divider rail and handle band
	// so interactive controls inside the visible portions of before and after
	// remain directly clickable, scrollable and focusable.
	HandleOnly
)

// EdgeBehavior controls how Compare presents its divider and handle when
// resting at either edge (0 or 1).
type EdgeBehavior uint8

const (
	// EdgePeek collapses the divider into a compact centered edge grab tab at
	// 0 and 1 so users can always pull the hidden viewport back into view
	// without obstructing edge scrollbars or corner controls.
	EdgePeek EdgeBehavior = iota
	// EdgeHide fades out the divider line and handle when resting at 0 or 1.
	// In HandleOnly mode, pointer and keyboard input also pass through cleanly
	// until host controls move the position back from the edge.
	EdgeHide
)

// Pane identifies which viewport slot is active in Wipe.
type Pane uint8

const (
	// Before shows the leading viewport (equivalent to position 1 in Compare).
	Before Pane = iota
	// After shows the trailing viewport (equivalent to position 0 in Compare).
	After
)

// Options configures a horizontal Compare viewport. Its zero value enables
// surface-wide dragging, flick-to-edge inertia, edge-peeking handles, square
// corners and standard keyboard stepping.
type Options struct {
	// Label supplies the accessible name of the slider control. When empty, a
	// localized default name is used.
	Label string
	// BeforeLabel and AfterLabel optionally paint restrained corner badges on
	// the leading and trailing top corners. Empty strings omit the badge.
	// Badges dissolve automatically before the divider reaches them.
	BeforeLabel string
	AfterLabel  string
	// Interaction chooses between SurfaceDrag (default) and HandleOnly.
	Interaction Interaction
	// Edge selects how the divider rests at 0 and 1 (default EdgePeek).
	Edge EdgeBehavior
	// Radius sets the viewport's outer corner radius in DIPs. Zero or negative
	// values render flush square corners suitable for full-bleed workbench panes.
	Radius float32
	// Step overrides the single-arrow keyboard increment in normalized [0, 1]
	// units. Zero, negative, >1, or non-finite values default to 0.05 (5%).
	// Coarse steps (Shift+arrow, PageUp/PageDown) use min(1.0, max(fine*3, 0.15)).
	Step float64
	// DisableFlick disables release-velocity flick-to-edge inertia so every
	// pointer drag stops exactly where released.
	DisableFlick bool
	// Disabled suppresses pointer and keyboard interaction, cancels any
	// uncommitted drag (restoring *position to the drag origin if not externally
	// overwritten), and settles active motion immediately.
	Disabled bool
	// ReduceMotion suppresses spring glide and hover/press transitions for this
	// instance, converging with the system ReduceMotion preference.
	ReduceMotion bool
	// OnChange runs when user interaction changes *position (or local state when
	// position is nil). Pointer/gesture edits (drag updates past threshold,
	// flicks, clicks, double-clicks, and PressCanceled reverts that actually
	// change *position) commit at tree end so a late ancestor Disabled(true)
	// vetoes them; keyboard shortcut edits write and fire OnChange immediately
	// inside the shortcut callback. For flicks, OnChange compares the target
	// edge against *position, while OnCommit compares the target edge against
	// the drag origin, so either callback may fire without the other.
	OnChange func()
	// OnCommit runs once when an edit finishes with a changed value (before any
	// visual spring glide settles). Pointer/gesture commits (slow-drag release,
	// flick, click, double-click) run at tree end and can be vetoed by a late
	// ancestor Disabled(true); keyboard shortcut commits run immediately after
	// OnChange inside the shortcut callback. Also runs when position is nil.
	OnCommit func()
}

// WipeOptions configures a programmatic Wipe curtain transition. Its zero value
// renders flush square corners, animates with a zero-bounce spring, and honors
// the system ReduceMotion preference.
type WipeOptions struct {
	// Radius sets the viewport's outer corner radius in DIPs. Zero renders flush
	// square corners suitable for embedded workbench panes.
	Radius float32
	// Duration overrides the sweep spring period. Zero or non-positive values
	// default to theme.DurationRelease.
	Duration time.Duration
	// ReduceMotion skips the animated sweep and switches immediately,
	// converging with the system ReduceMotion preference.
	ReduceMotion bool
}

var (
	compareGlideSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0, Precision: comparecore.SpringPrecision},
	}
	compareKeySpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: theme.DurationNormal, Bounce: 0, Precision: comparecore.SpringPrecision},
	}
	compareHoverAnim = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
	comparePressAnim = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}
)

func wipeSpring(duration time.Duration, velocity float32) ui.Animation {
	return ui.Animation{
		Spring: ui.SpringOptions{
			Duration:  duration,
			Bounce:    0,
			Precision: comparecore.SpringPrecision,
			Velocity:  velocity,
		},
	}
}

func flickSpring(velocity float32) ui.Animation {
	return ui.Animation{
		Spring: ui.SpringOptions{
			Duration:  theme.DurationSpring,
			Bounce:    0,
			Precision: comparecore.SpringPrecision,
			Velocity:  velocity,
		},
	}
}

func toCoreInteraction(mode Interaction) comparecore.Interaction {
	if mode == HandleOnly {
		return comparecore.HandleOnly
	}
	return comparecore.SurfaceDrag
}

func toCoreEdge(edge EdgeBehavior) comparecore.EdgeBehavior {
	if edge == EdgeHide {
		return comparecore.EdgeHide
	}
	return comparecore.EdgePeek
}

func toCorePane(pane Pane) comparecore.Pane {
	if pane == After {
		return comparecore.After
	}
	return comparecore.Before
}
