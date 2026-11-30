package compare

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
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

type motionKind uint8

const (
	motionGlide motionKind = iota
	motionKey
	motionFlick
)

const (
	defaultPosition  float64 = 0.5
	defaultKeyStep   float64 = 0.05
	minCoarseKeyStep float64 = 0.15

	dragThresholdDIP float32 = 2.5
	flickMinSpeedDIP float32 = 420
	handleHitHalfDIP float32 = 16
	edgeHitWidthDIP  float32 = 20
	edgeHitHalfHDIP  float32 = 34
	edgeSnapMargin   float32 = 0.03
	wipeFadeMargin   float32 = 0.04
	settledEpsilon   float32 = 0.0005
)

var (
	compareGlideSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0, Precision: 0.0005},
	}
	compareKeySpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: theme.DurationNormal, Bounce: 0, Precision: 0.0005},
	}
	compareHoverAnim = ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut}
	comparePressAnim = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}

	percentLabels = func() [101]string {
		var out [101]string
		for i := range out {
			out[i] = strconv.Itoa(i) + "%"
		}
		return out
	}()
)

func formatPercent(pct float64) string {
	n := int(math.Round(pct))
	if n < 0 {
		n = 0
	} else if n > 100 {
		n = 100
	}
	return percentLabels[n]
}

func wipeSpring(duration time.Duration) ui.Animation {
	d := duration
	if d <= 0 {
		d = theme.DurationRelease
	}
	return ui.Animation{
		Spring: ui.SpringOptions{Duration: d, Bounce: 0, Precision: 0.0005},
	}
}

func flickSpring(velocity float32) ui.Animation {
	return ui.Animation{
		Spring: ui.SpringOptions{
			Duration:  theme.DurationSpring,
			Bounce:    0,
			Precision: 0.0005,
			Velocity:  velocity,
		},
	}
}

func finiteFloat64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func finiteFloat32(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

func clampPosition(v float64) float64 {
	if math.IsNaN(v) {
		return defaultPosition
	}
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func clamp01(v float32) float32 {
	if !finiteFloat32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func sanitizeRadius(r float32) float32 {
	if !finiteFloat32(r) || r <= 0 {
		return 0
	}
	return r
}

func resolveKeyStep(step float64) (fine, coarse float64) {
	fine = defaultKeyStep
	if finiteFloat64(step) && step > 0 && step <= 1 {
		fine = step
	}
	coarse = min(1.0, max(fine*3, minCoarseKeyStep))
	return fine, coarse
}

func sameFloat(a, b float64) bool {
	return a == b || (math.IsNaN(a) && math.IsNaN(b))
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

func dividerXFor(shown, width float32, rtl bool) float32 {
	if width <= 0 {
		return 0
	}
	if rtl {
		return (1 - shown) * width
	}
	return shown * width
}

func posFromX(x, width float32, rtl bool) float64 {
	if width <= 0 || !finiteFloat32(x) {
		return defaultPosition
	}
	frac := float64(x / width)
	if rtl {
		frac = 1 - frac
	}
	return clampPosition(frac)
}

// clampFlickVelocity bounds release velocity below the critically damped
// overshoot threshold (w * dist) so flicking into 0 or 1 preserves wrist
// momentum while settling monotonically without hidden clamping bounce.
func clampFlickVelocity(vPos, dist float32) float32 {
	if !finiteFloat32(vPos) || dist <= 0 {
		return 0
	}
	w := float32(2 * math.Pi / theme.DurationSpring.Seconds())
	limit := min(float32(12), w*dist*0.92)
	if vPos > limit {
		return limit
	}
	if vPos < -limit {
		return -limit
	}
	return vPos
}

func atEdge(shown float32) bool {
	return shown <= settledEpsilon || shown >= 1-settledEpsilon
}

func edgeProximity(shown float32) float32 {
	d := min(shown, 1-shown)
	return 1 - smoothstep(0, edgeSnapMargin, d)
}

// stepPosition applies delta to cur in full float64 precision, clamping to
// [0, 1] and snapping residual IEEE-754 endpoint drift without truncating fine
// caller step sizes or existing caller precision.
func stepPosition(cur, delta float64) float64 {
	next := clampPosition(cur + delta)
	eps := min(1e-12, math.Abs(delta)*1e-3)
	if next <= eps {
		return 0
	}
	if 1-next <= eps {
		return 1
	}
	return next
}
